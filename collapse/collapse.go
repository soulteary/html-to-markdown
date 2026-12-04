/*

The function to collapse whitespace was adapted from the "turndown" library by Dom Christie,
which was adapted from the "collapse-whitespace" library by Luc Thevenard.

It was ported from Javascript to Golang by Johannes Kaufmann for the use in the "html-to-markdown" library.
To increase performance the use of regex was replaced by custom code.

https://github.com/wooorm/collapse-white-space
https://github.com/mixmark-io/turndown
https://github.com/JohannesKaufmann/html-to-markdown

-----------

MIT License

Copyright (c) 2017 Dom Christie
Copyright (c) 2014 Luc Thevenard <lucthevenard@gmail.com>
Copyright (c) 2018 Johannes Kaufmann

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

*/

// collapse can collapse whitespace in html elements.
//
// It is a port from the Javascript library "turndown" to Golang.
package collapse

import (
	"strings"

	"github.com/soulteary/html-to-markdown/v2/internal/domutils"
	"golang.org/x/net/html"
)

func nextNode(prev *html.Node, current *html.Node, domFuncs *DomFuncs) *html.Node {
	if (prev != nil && prev.Parent == current) || domFuncs.IsPreformattedNode(current) {
		if current.NextSibling != nil {
			return current.NextSibling
		}

		return current.Parent
	}

	if current.FirstChild != nil {
		return current.FirstChild
	}
	if current.NextSibling != nil {
		return current.NextSibling
	}

	return current.Parent
}

func removeNode(node *html.Node) *html.Node {
	next := node.NextSibling
	if next == nil {
		next = node.Parent
	}

	node.Parent.RemoveChild(node)

	return next

}

type DomFuncs struct {
	IsBlockNode        func(node *html.Node) bool
	IsVoidNode         func(node *html.Node) bool
	IsPreformattedNode func(node *html.Node) bool
}

func fillDefaultDomFuncs(domFuncs *DomFuncs) *DomFuncs {
	if domFuncs == nil {
		domFuncs = &DomFuncs{}
	}
	if domFuncs.IsBlockNode == nil {
		domFuncs.IsBlockNode = defaultIsBlockNode
	}
	if domFuncs.IsVoidNode == nil {
		domFuncs.IsVoidNode = defaultIsVoidNode
	}
	if domFuncs.IsPreformattedNode == nil {
		domFuncs.IsPreformattedNode = defaultIsPreformattedNode
	}
	return domFuncs

}
func Collapse(element *html.Node, domFuncs *DomFuncs) {
	domFuncs = fillDefaultDomFuncs(domFuncs)
	// - - - - - - - - - - - - - - - - - - //

	if element.FirstChild == nil || domFuncs.IsPreformattedNode(element) {
		return
	}

	var prevText *html.Node = nil
	var keepLeadingWs = false

	var prev *html.Node = nil
	var node = nextNode(prev, element, domFuncs)

	for node != element {
		if node.Type == html.TextNode /* node.nodeType == 4 */ { // Node.TEXT_NODE or Node.CDATA_SECTION_NODE
			text := collapseText(node.Data, prevText, keepLeadingWs)

			// `text` might be empty at this point.
			if text == "" {
				node = removeNode(node)
				continue
			}

			node.Data = text

			prevText = node
		} else if node.Type == html.ElementNode { // Node.ELEMENT_NODE
			prevText, keepLeadingWs = collapseElement(node, prevText, keepLeadingWs, domFuncs)
		} else if node.Type == html.CommentNode {
			// TODO: Is this enough to keep the comments? Does this cause other problems?
		} else {
			// E.g. DoctypeNode

			node = removeNode(node)
			continue
		}

		var nextNode = nextNode(prev, node, domFuncs)
		prev = node
		node = nextNode
	}

	if prevText != nil {
		prevText.Data = strings.TrimSuffix(prevText.Data, " ")
		if prevText.Data == "" {
			removeNode(prevText)
		}
	}
}

func collapseText(raw string, previous *html.Node, keepLeadingSpace bool) string {
	text := replaceAnyWhitespaceWithSpace(raw)
	if (previous == nil || strings.HasSuffix(previous.Data, " ")) &&
		!keepLeadingSpace && text != "" && text[0] == ' ' {
		return text[1:]
	}
	return text
}

func collapseElement(node, previous *html.Node, keepLeadingSpace bool, domFuncs *DomFuncs) (*html.Node, bool) {
	if domFuncs.IsBlockNode(node) || domutils.NodeName(node) == "br" {
		if previous != nil {
			previous.Data = strings.TrimSuffix(previous.Data, " ")
		}
		return nil, false
	}
	if domFuncs.IsVoidNode(node) || domFuncs.IsPreformattedNode(node) || domutils.NodeName(node) == "code" {
		// Keep spaces around inline void, preformatted, and code elements.
		return nil, true
	}
	if previous != nil {
		return previous, false
	}
	return nil, keepLeadingSpace
}
