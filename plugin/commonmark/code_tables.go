package commonmark

import (
	"strconv"
	"strings"

	"github.com/soulteary/html-to-markdown/v2/internal/domutils"
	"golang.org/x/net/html"
)

func hasClass(n *html.Node, class string) bool {
	for _, name := range strings.Fields(domutils.GetAttributeOr(n, "class", "")) {
		if name == class {
			return true
		}
	}
	return false
}

// unwrapCodeTables recognizes the two-column gutter/code layout used by
// syntax highlighters. Ordinary data tables, even those with code, are retained.
func unwrapCodeTables(n *html.Node) {
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		unwrapCodeTables(child)
		child = next
	}
	if n.Type != html.ElementNode || n.Data != "table" || n.Parent == nil {
		return
	}
	pre := codeBlockInTable(n)
	if pre == nil {
		return
	}
	pre.Parent.RemoveChild(pre)
	n.Parent.InsertBefore(pre, n)
	n.Parent.RemoveChild(n)
}

func codeBlockInTable(table *html.Node) *html.Node {
	rows := elementsNamed(table, "tr")
	if len(rows) != 1 {
		return nil
	}
	row := rows[0]
	cells := codeTableCells(row)
	if len(cells) != 2 || !hasClass(cells[0], "gutter") || !hasClass(cells[1], "code") {
		return nil
	}
	if !validCodeTableLayout(table, row, cells) {
		return nil
	}
	gutter := elementsNamed(cells[0], "pre")
	code := elementsNamed(cells[1], "pre")
	if len(gutter) != 1 || len(code) != 1 {
		return nil
	}
	numbers, _ := getCodeWithoutTags(gutter[0])
	source, _ := getCodeWithoutTags(code[0])
	if !matchesCodeLineNumbers(numbers, source) {
		return nil
	}
	return code[0]
}

func elementsNamed(root *html.Node, name string) []*html.Node {
	return domutils.FindAllNodes(root, func(n *html.Node) bool { return domutils.NodeName(n) == name })
}

func codeTableCells(row *html.Node) []*html.Node {
	var cells []*html.Node
	for n := row.FirstChild; n != nil; n = n.NextSibling {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data != "td" {
			return nil
		}
		cells = append(cells, n)
	}
	return cells
}

// Reject captions, extra text, and nested tables that resemble code output.
func validCodeTableLayout(table, row *html.Node, cells []*html.Node) bool {
	for _, parent := range []*html.Node{table, row.Parent, row, cells[0], cells[1]} {
		for child := parent.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.TextNode && strings.TrimSpace(child.Data) != "" {
				return false
			}
			if child.Type == html.ElementNode && !allowedCodeTableElement(table, row, parent, child) {
				return false
			}
		}
	}
	return true
}

func allowedCodeTableElement(table, row, parent, child *html.Node) bool {
	switch parent {
	case table:
		return child.Data == "tbody" || child.Data == "tr"
	case row.Parent:
		return child == row
	case row:
		return true // codeTableCells already validated the element children.
	default:
		return child.Data == "pre"
	}
}

func matchesCodeLineNumbers(numbers, source []byte) bool {
	lines := strings.Split(strings.TrimSpace(string(numbers)), "\n")
	var previous int
	for i, line := range lines {
		value, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil || value < 0 || (i > 0 && value != previous+1) {
			return false
		}
		previous = value
	}
	return len(lines) == len(strings.Split(strings.TrimSuffix(string(source), "\n"), "\n"))
}
