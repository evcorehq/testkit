package pkgreadme

import (
	"go/ast"
	"go/doc"
	"go/printer"
	"regexp"
	"strings"
)

// printedNode is a node with the comments inside it, for go/format.
type printedNode = printer.CommentedNode

// outputComment matches the comment that starts the output of an example.
var outputComment = regexp.MustCompile(`(?i)\n[ \t]*//\s*(unordered )?output:`)

// cutOutput returns the code of an example before its output comment.
func cutOutput(text string) string {
	match := outputComment.FindStringIndex(text)
	if match == nil {
		return text
	}

	return text[:match[first]]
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
