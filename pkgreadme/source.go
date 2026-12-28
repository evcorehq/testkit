package pkgreadme

import (
	"go/ast"
	"go/doc"
	"go/scanner"
	"go/token"
	"regexp"
	"slices"
	"strings"
)

// packageClause matches the start of the code of a file.
var packageClause = regexp.MustCompile(`(?m)^package `)

// outsideRaw changes code, but not its raw strings: their tabs and line ends
// are part of the value.
func outsideRaw(code string, change func(string) string) string {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(code))

	var (
		scan scanner.Scanner
		out  strings.Builder
		done int
	)

	scan.Init(file, []byte(code), nil, first)

	for {
		pos, kind, literal := scan.Scan()
		if kind == token.EOF {
			break
		}

		if kind == token.STRING && strings.HasPrefix(literal, "`") {
			start := file.Offset(pos)
			out.WriteString(change(code[done:start]))
			out.WriteString(literal)

			done = start + len(literal)
		}
	}

	out.WriteString(change(code[done:]))

	return out.String()
}

// directive matches a note to the linter at the end of a line.
var directive = regexp.MustCompile(`(?m)[ \t]*//nolint\b.*$`)

// withoutDirectives returns code without what only a linter reads.
func withoutDirectives(text string) string {
	return directive.ReplaceAllString(text, "")
}

// outputComment matches the comment that holds the output of an example.
var outputComment = regexp.MustCompile(`(?i)^\s*(unordered )?output:`)

// withoutOutput returns the comments of an example but the output.
func withoutOutput(comments []*ast.CommentGroup) []*ast.CommentGroup {
	return slices.DeleteFunc(
		slices.Clone(comments),
		func(group *ast.CommentGroup) bool {
			return outputComment.MatchString(group.Text())
		},
	)
}

// fieldNames returns the names of a line of a struct. An embedded field has the
// name of its type.
func fieldNames(field *ast.Field) []string {
	if len(field.Names) == none {
		return []string{embeddedName(field.Type)}
	}

	names := make([]string, none, len(field.Names))
	for _, name := range field.Names {
		names = append(names, name.Name)
	}

	return names
}

func embeddedName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	case *ast.StarExpr:
		return embeddedName(expr.X)
	case *ast.IndexExpr:
		return embeddedName(expr.X)
	case *ast.IndexListExpr:
		return embeddedName(expr.X)
	default:
		return ""
	}
}

// hasDeclarations reports whether a program declares more than its imports and
// its main function.
func hasDeclarations(program *ast.File) bool {
	return slices.ContainsFunc(program.Decls, func(decl ast.Decl) bool {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			return decl.Tok != token.IMPORT
		case *ast.FuncDecl:
			return decl.Name.Name != commandName
		default:
			return false
		}
	})
}

// isFilledIn reports whether the name of a struct says that a caller fills it
// in.
func isFilledIn(name string) bool {
	return strings.HasSuffix(name, "Fields") ||
		strings.HasSuffix(name, "Config") ||
		strings.HasSuffix(name, "Options")
}

// typeSpec returns the specification of a declaration of one type.
func typeSpec(decl *ast.GenDecl) *ast.TypeSpec {
	for _, spec := range decl.Specs {
		typ, isType := spec.(*ast.TypeSpec)
		if isType {
			return typ
		}
	}

	return nil
}

func structOf(decl *ast.GenDecl) *ast.StructType {
	spec := typeSpec(decl)
	if spec == nil {
		return nil
	}

	structure, isStruct := spec.Type.(*ast.StructType)
	if !isStruct {
		return nil
	}

	return structure
}

func isInterface(decl *ast.GenDecl) bool {
	spec := typeSpec(decl)
	if spec == nil {
		return false
	}

	_, isInterface := spec.Type.(*ast.InterfaceType)

	return isInterface
}

// valueEntries returns the exported constants or variables of one line of a
// declaration. A name without a comment of its own takes the comment of the
// declaration.
func valueEntries(value *doc.Value, spec ast.Spec) []entry {
	line, isValue := spec.(*ast.ValueSpec)
	if !isValue {
		return nil
	}

	text := line.Doc.Text()
	if text == "" {
		text = line.Comment.Text()
	}

	if text == "" {
		text = value.Doc
	}

	var entries []entry

	for _, name := range line.Names {
		if name.IsExported() {
			entries = append(entries, entry{name.Name, name.Name, text})
		}
	}

	return entries
}
