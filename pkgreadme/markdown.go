package pkgreadme

import (
	"go/doc/comment"
	"regexp"
	"strings"
)

const (
	// lineLength is the longest line of a paragraph.
	lineLength = 80
	// headingLevel is the level of a heading of the package comment, below
	// the title of the README.
	headingLevel = "## "
	space        = " "
	one          = 1
	// all asks for every match.
	all = -1
)

// startsBlock matches a word that Markdown reads as the start of a list, a
// heading or a quote when it is the first of a line.
var startsBlock = regexp.MustCompile(`^([-+*>=]+|#+|\d+[.)])$`)

// special matches the characters that Markdown gives a meaning in plain text.
var special = regexp.MustCompile("[\\\\`*<\\[\\]]")

// edgeUnderscore matches an underscore at the start or the end of a word. One
// inside a word has no meaning in Markdown.
var edgeUnderscore = regexp.MustCompile(`(^|\s)_|_(\W|$)`)

// inline prints text as one line. A doc link becomes a reference link, such as
// [Render]; footer writes its address.
func (p *page) inline(text []comment.Text) string {
	var out strings.Builder

	for _, part := range text {
		switch part := part.(type) {
		case comment.Plain:
			out.WriteString(escape(string(part)))
		case comment.Italic:
			out.WriteString("*" + escape(string(part)) + "*")
		case *comment.Link:
			out.WriteString(p.webLink(part))
		case *comment.DocLink:
			out.WriteString(p.docLink(part))
		default:
		}
	}

	return strings.Join(strings.Fields(out.String()), space)
}

func (p *page) webLink(target *comment.Link) string {
	if target.Auto {
		return "<" + target.URL + ">"
	}

	return link(p.inline(target.Text), target.URL)
}

func (p *page) docLink(target *comment.DocLink) string {
	address := target.DefaultURL(referenceSite)
	if target.ImportPath == "" {
		address = p.reference(strings.TrimPrefix(address, "#"))
	}

	label := "[" + p.inline(target.Text) + "]"
	p.links[label] = address

	return label
}

func escape(text string) string {
	text = special.ReplaceAllString(text, `\$0`)

	return edgeUnderscore.ReplaceAllString(text, `$1\_$2`)
}

// block prints one block and ends it with a newline.
func (p *page) block(block comment.Block) string {
	switch block := block.(type) {
	case *comment.Paragraph:
		return wrap(p.inline(block.Text), "") + newline
	case *comment.Heading:
		return headingLevel + p.inline(block.Text) + newline
	case *comment.Code:
		return fenced(
			language(block.Text),
			untab(strings.TrimRight(block.Text, newline)),
		)
	case *comment.List:
		return p.list(block)
	default:
		return ""
	}
}

func (p *page) list(list *comment.List) string {
	items := make([]string, none, len(list.Items))
	for _, item := range list.Items {
		items = append(items, p.item(item))
	}

	separator := newline
	if list.BlankBetween() {
		separator = paragraphEnd
	}

	return strings.Join(items, separator) + newline
}

// item prints one item of a list. A doc comment holds only paragraphs in an
// item.
func (p *page) item(item *comment.ListItem) string {
	marker := "- "
	if item.Number != "" {
		marker = item.Number + ". "
	}

	indent := strings.Repeat(space, len(marker))

	var paragraphs []string

	for _, block := range item.Content {
		paragraph, isParagraph := block.(*comment.Paragraph)
		if isParagraph {
			paragraphs = append(
				paragraphs, wrap(p.inline(paragraph.Text), indent),
			)
		}
	}

	return marker + strings.Join(paragraphs, paragraphEnd+indent)
}

// goCode matches code that is clearly Go: a declaration, an assignment or an
// import.
var goCode = regexp.MustCompile(
	`(?m)^\s*(package|func|import|type|var|const)\s|:=`,
)

// language returns the language that GitHub uses to color a code block.
func language(text string) string {
	if goCode.MatchString(text) {
		return "go"
	}

	return "text"
}

// wrap breaks text into lines of at most lineLength characters. Every line but
// the first starts with indent. It breaks no line before a word that Markdown
// would read as the start of a block.
func wrap(text, indent string) string {
	var out strings.Builder

	length := len(indent)

	for index, word := range strings.Fields(text) {
		size := len([]rune(word))

		switch {
		case index == first:
		case length+len(space)+size > lineLength &&
			!startsBlock.MatchString(word):
			out.WriteString(newline + indent)

			length = len(indent)
		default:
			out.WriteString(space)

			length += len(space)
		}

		out.WriteString(word)

		length += size
	}

	return out.String()
}

// cell prints a doc comment as one table cell.
func (p *page) cell(text string) string {
	var parts []string

	for _, block := range p.pkg.Parser().Parse(text).Content {
		switch block := block.(type) {
		case *comment.Paragraph:
			parts = append(parts, p.inline(block.Text))
		case *comment.List:
			items := strings.ReplaceAll(p.list(block), "\n- ", "; ")
			parts = append(parts, strings.TrimPrefix(items, "- "))
		default:
		}
	}

	line := strings.Join(strings.Fields(strings.Join(parts, space)), space)

	return strings.ReplaceAll(line, "|", `\|`)
}

// indentation matches the tabs at the start of a line.
var indentation = regexp.MustCompile(`(?m)^\t+`)

// untab indents code with spaces, because the tab stops of a web page are too
// wide for code. It does the same in a raw string that spans lines: a README
// with tabs breaks rule MD010 of markdownlint, which each repository checks.
func untab(text string) string {
	return indentation.ReplaceAllStringFunc(text, func(tabs string) string {
		return strings.Repeat("    ", len(tabs))
	})
}

// fence is the shortest mark of a code block.
const fence = "```"

// backticks matches the marks that would end a code block or a code span.
var backticks = regexp.MustCompile("`+")

// longest returns the length of the longest run of backticks in text.
func longest(text string) int {
	length := none
	for _, run := range backticks.FindAllString(text, all) {
		length = max(length, len(run))
	}

	return length
}

// fenced prints a code block, with a fence that text does not hold.
func fenced(language, text string) string {
	mark := strings.Repeat("`", max(len(fence), longest(text)+one))

	return mark + language + newline + text + newline + mark + newline
}

func row(cells ...string) string {
	return "| " + strings.Join(cells, " | ") + " |\n"
}

func code(text string) string {
	mark := strings.Repeat("`", longest(text)+one)
	if len(mark) > one {
		mark, text = mark+space, text+space
	}

	// The mark at the end has its space before it.
	return mark + strings.ReplaceAll(text, "|", `\|`) + strings.TrimSpace(mark)
}

func link(text, address string) string {
	return "[" + text + "](" + address + ")"
}
