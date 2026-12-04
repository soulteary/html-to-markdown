package converter

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/soulteary/html-to-markdown/v2/marker"
	"golang.org/x/net/html"
)

var encodedBytes = regexp.MustCompile(`(?:%[0-9a-fA-F]{2})+`)

// protectInputMarkers separates literal input from internal render markers.
// Tokens are chosen per document, so input containing private-use characters
// cannot collide with them. Restoration runs only after every post-renderer.
func protectInputMarkers(doc *html.Node, domain string) (func([]byte) []byte, func()) {
	nodes, found := findInputMarkers(doc)
	if !found {
		return func(result []byte) []byte { return result }, func() {}
	}
	bell := string(marker.MarkerEscaping)
	newline := string(marker.MarkerCodeBlockNewline)
	bellToken, newlineToken := inputMarkerTokens(nodes, domain)
	protect := strings.NewReplacer(bell, bellToken, newline, newlineToken)
	restore := strings.NewReplacer(bellToken, bell, newlineToken, newline)
	for _, n := range nodes {
		replaceInputMarkers(n, protect)
	}
	cleanup := func() {
		// Pre-renderers may move text or create new nodes. Restore both retained
		// original nodes and the current tree, without undoing normal DOM changes.
		for _, n := range nodes {
			replaceInputMarkers(n, restore)
		}
		restoreInputMarkerTree(doc, restore)
	}
	return func(result []byte) []byte {
		if result == nil {
			return nil
		}
		return []byte(restore.Replace(string(result)))
	}, cleanup
}

func replaceInputMarkers(node *html.Node, replace *strings.Replacer) {
	if node.Type == html.TextNode {
		node.Data = replace.Replace(node.Data)
	}
	for i := range node.Attr {
		node.Attr[i].Val = replace.Replace(node.Attr[i].Val)
	}
}

func restoreInputMarkerTree(node *html.Node, replace *strings.Replacer) {
	replaceInputMarkers(node, replace)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		restoreInputMarkerTree(child, replace)
	}
}

func findInputMarkers(doc *html.Node) ([]*html.Node, bool) {
	var nodes []*html.Node
	bell := string(marker.MarkerEscaping)
	newline := string(marker.MarkerCodeBlockNewline)
	containsMarker := func(text string) bool {
		return strings.Contains(text, bell) || strings.Contains(text, newline)
	}
	found := false
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		nodes = append(nodes, n)
		found = found || containsMarker(n.Data)
		for _, a := range n.Attr {
			found = found || containsMarker(a.Val)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return nodes, found
}

func inputMarkerTokens(nodes []*html.Node, domain string) (string, string) {
	var content strings.Builder
	// Relative URLs may introduce characters from the base during rendering.
	// They must be excluded just like characters already present in the DOM.
	content.WriteString(domain)
	for _, n := range nodes {
		content.WriteString(n.Data)
		for _, a := range n.Attr {
			content.WriteString(a.Val)
		}
	}
	// Pick unused private-use runes, including decoded URL bytes. Single-rune
	// tokens cannot be fabricated by merging neighboring input text nodes.
	input := content.String()
	decoded := encodedBytes.ReplaceAllStringFunc(input, func(value string) string {
		text, _ := url.PathUnescape(value)
		return text
	})
	used := map[rune]bool{
		marker.MarkerEscaping:         true,
		marker.MarkerCodeBlockNewline: true,
	}
	for _, r := range input + decoded {
		used[r] = true
	}
	candidate := rune(0xe000)
	issuedRunes := make(map[rune]bool)
	nextToken := func() string {
		for candidate <= 0x10fffd {
			if candidate == 0xf900 {
				candidate = 0xf0000
			}
			if candidate == 0xffffe {
				candidate = 0x100000
			}
			r := candidate
			candidate++
			if !used[r] {
				used[r] = true
				issuedRunes[r] = true
				return string(r)
			}
		}
		// If every private-use rune occurs, a sequence longer than all input
		// cannot be constructed by concatenating its text nodes either.
		candidate++
		// Avoid any previously issued single-rune token as the prefix, and
		// distinguish equally long fallback tokens with different suffixes.
		prefix := rune(0xe000)
		for issuedRunes[prefix] {
			prefix++
		}
		return strings.Repeat(string(prefix), utf8.RuneCountInString(input)+1) + string(0xe000+candidate-0x10fffd)
	}
	return nextToken(), nextToken()
}
