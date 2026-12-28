package pkgreadme

import (
	"bytes"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/format"
	"go/printer"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"
)

// page writes the README of one package.
type page struct {
	source    Source
	fset      *token.FileSet
	pkg       *doc.Package
	generated map[string]bool
	// links holds the address of each doc link, by its label.
	links map[string]string
	out   strings.Builder
}

// entry is one row of the table of exported names.
type entry struct {
	name   string
	anchor string
	doc    string
}

func (p *page) render() []byte {
	p.header()
	p.overview()
	p.example()

	if p.pkg.Name != commandName {
		p.fields()
		p.names()
	}

	p.footer()

	return []byte(p.out.String())
}

func (p *page) write(texts ...string) {
	for _, text := range texts {
		p.out.WriteString(text)
	}
}

func (p *page) header() {
	p.write("# ", path.Base(p.source.ImportPath), paragraphEnd)

	if p.pkg.Name == commandName {
		p.write(
			"```sh\ngo install ", p.source.ImportPath, "@latest\n```\n\n",
		)

		return
	}

	p.write("```go\nimport \"", p.source.ImportPath, "\"\n```\n\n")

	const internal, absent = "/internal/", -1

	end := strings.LastIndex(p.source.ImportPath+slash, internal)
	if end == absent {
		return
	}

	above := p.source.ImportPath[:end]
	if above == p.source.ModulePath {
		p.write("Only this module can import this package.\n\n")

		return
	}

	p.write(
		"Only packages below `", above, "` can import this package.\n\n",
	)
}

// overview writes the package comment. For a library it stops at the first
// heading and links to the headings.
func (p *page) overview() {
	parsed := p.pkg.Parser().Parse(p.pkg.Doc)

	var topics []string

	for index, block := range parsed.Content {
		heading, isHeading := block.(*comment.Heading)
		if isHeading && p.pkg.Name != commandName {
			topics = append(topics, "- "+link(
				p.inline(heading.Text),
				p.reference("hdr-"+strings.TrimPrefix(
					heading.DefaultID(), "hdr-",
				)),
			))

			continue
		}

		if topics == nil {
			p.write(p.block(parsed.Content[index]), newline)
		}
	}

	if topics != nil {
		p.write(
			"The package reference also explains:\n\n",
			strings.Join(topics, newline),
			paragraphEnd,
		)
	}
}

func (p *page) example() {
	example := firstExample(p.pkg)
	if example == nil {
		return
	}

	p.write("## Example\n\n")

	if example.Doc != "" {
		for _, block := range p.pkg.Parser().Parse(example.Doc).Content {
			p.write(p.block(block), newline)
		}
	}

	p.write(fenced("go", outsideRaw(p.code(example), untab)), newline)

	if example.Output != "" {
		p.write(
			"Output:\n\n",
			fenced("text", strings.TrimSpace(example.Output)), newline,
		)
	}
}

// code returns the code of the example as pkg.go.dev shows it: the body of the
// function without its indentation, or a whole program if the example needs
// other declarations of its file.
func (p *page) code(example *doc.Example) string {
	file, isFile := example.Code.(*ast.File)
	if isFile && !strings.HasSuffix(file.Name.Name, "_test") {
		// Inside the package its names have no import, so the file itself is
		// the answer, not a program.
		shown := *file
		shown.Comments = withoutOutput(file.Comments)

		return p.program(&shown)
	}

	if example.Play != nil && (isFile || hasDeclarations(example.Play)) {
		return p.program(example.Play)
	}

	text := p.format(&printer.CommentedNode{
		Node: example.Code, Comments: withoutOutput(example.Comments),
	})
	text = strings.TrimSuffix(strings.TrimPrefix(text, "{"), "}")
	text = outsideRaw(text, func(code string) string {
		return strings.ReplaceAll(code, "\n\t", newline)
	})

	return strings.TrimSpace(outsideRaw(text, withoutDirectives))
}

// program returns the code of a file without its build constraint.
func (p *page) program(file *ast.File) string {
	text := p.format(file)
	start := packageClause.FindStringIndex(text)[first]

	return strings.TrimSpace(outsideRaw(text[start:], withoutDirectives))
}

// format prints a node as gofmt does, or returns "" if it cannot.
func (p *page) format(node any) string {
	var out bytes.Buffer

	err := format.Node(&out, p.fset, node)
	if err != nil {
		return ""
	}

	return out.String()
}

// fields writes one table for each struct that a caller fills in.
func (p *page) fields() {
	for _, typ := range p.pkg.Types {
		if !isFilledIn(typ.Name) || p.isGenerated(typ.Decl) {
			continue
		}

		rows := p.fieldRows(typ)
		if rows == "" {
			continue
		}

		p.write(
			"## ", typ.Name, paragraphEnd,
			"| Field | Type | What it holds |\n| --- | --- | --- |\n",
			rows, newline,
		)
	}
}

func (p *page) fieldRows(typ *doc.Type) string {
	structure := structOf(typ.Decl)
	if structure == nil {
		return ""
	}

	var rows strings.Builder

	for _, field := range structure.Fields.List {
		text := field.Doc.Text()
		if text == "" {
			text = field.Comment.Text()
		}

		for _, name := range fieldNames(field) {
			rows.WriteString(row(
				code(name), code(p.typeOf(field.Type)), p.cell(text),
			))
		}
	}

	return rows.String()
}

func (p *page) typeOf(expr ast.Expr) string {
	return strings.Join(strings.Fields(p.format(expr)), space)
}

// names writes the table of the exported names.
func (p *page) names() {
	entries := p.functions(nil, p.pkg.Funcs)

	for _, typ := range p.pkg.Types {
		if !p.isGenerated(typ.Decl) ||
			isInterface(typ.Decl) && typ.Doc != "" {
			entries = append(entries, entry{typ.Name, typ.Name, typ.Doc})
		}

		entries = p.functions(entries, typ.Funcs)
		entries = p.values(entries, typ.Consts)
		entries = p.values(entries, typ.Vars)
	}

	entries = p.values(entries, p.pkg.Consts)
	entries = p.values(entries, p.pkg.Vars)

	if len(entries) == none {
		return
	}

	p.write("## Reference\n\n| Name | What it is |\n| --- | --- |\n")

	for _, item := range entries {
		p.write(row(
			link(code(item.name), p.reference(item.anchor)),
			p.cell(p.pkg.Synopsis(item.doc)),
		))
	}

	p.write(newline)
}

func (p *page) functions(entries []entry, functions []*doc.Func) []entry {
	for _, function := range functions {
		if function.Doc != "" || !p.isGenerated(function.Decl) {
			entries = append(
				entries,
				entry{function.Name, function.Name, function.Doc},
			)
		}
	}

	return entries
}

func (p *page) values(entries []entry, values []*doc.Value) []entry {
	for _, value := range values {
		if p.isGenerated(value.Decl) {
			continue
		}

		for _, spec := range value.Decl.Specs {
			entries = append(entries, valueEntries(value, spec)...)
		}
	}

	return entries
}

func (p *page) footer() {
	if p.pkg.Name != commandName {
		p.write(
			"The full reference is on ", link("pkg.go.dev", p.reference("")),
			".\n",
		)
	}

	depth := strings.Count(
		strings.TrimPrefix(p.source.ImportPath, p.source.ModulePath), slash,
	)
	p.write(
		"This package is part of ",
		link(
			code(path.Base(p.source.ModulePath)),
			strings.Repeat("../", depth)+"README.md",
		),
		".", paragraphEnd, notice, newline,
	)

	if len(p.links) == none {
		return
	}

	p.write(newline)

	for _, label := range slices.Sorted(maps.Keys(p.links)) {
		p.write(label, ": ", p.links[label], newline)
	}
}

// reference returns the address of the package, or of one name in it.
func (p *page) reference(anchor string) string {
	address := referenceSite + slash + p.source.ImportPath
	if anchor != "" {
		address += "#" + anchor
	}

	return address
}

func (p *page) isGenerated(node ast.Node) bool {
	return p.generated[p.fset.Position(node.Pos()).Filename]
}
