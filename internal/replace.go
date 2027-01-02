package internal

import (
	"bytes"
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/wormi4ok/evernote2md/encoding/enex"
	"github.com/wormi4ok/evernote2md/encoding/markdown"
)

// TagReplacer allows manipulating HTML nodes in order
// to present custom tags correctly in Markdown format after conversion
type TagReplacer interface {
	ReplaceTag(node *html.Node)
}

func (c *Converter) normalizeHTML(note *enex.Note, _ *markdown.Note, rr ...TagReplacer) {
	if c.err != nil {
		return
	}
	doc, err := html.Parse(bytes.NewReader(note.Content))
	if c.err = err; err != nil {
		return
	}
	var f func(*html.Node)
	f = func(n *html.Node) {
		for _, replacer := range rr {
			replacer.ReplaceTag(n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)

	var out bytes.Buffer
	if c.err = html.Render(&out, doc); c.err != nil {
		return
	}
	note.Content = out.Bytes()
}

// Media tag replacer puts a standard HTML <img> tag
// instead of custom <en-media> tag if it is an image
// and <a> tag for everything else to be able to download it as a file
type Media struct {
	resources map[string]markdown.Resource
}

var htmlFormat = map[markdown.ResourceType]string{
	markdown.Image: `<img src="%s/%s" alt="%s" />`,
	markdown.File:  `<a href="./%s/%s">%s</a>`,
}

// NewReplacerMedia creates a Media TagReplacer using resources as a data source
func NewReplacerMedia(resources map[string]markdown.Resource) *Media {
	return &Media{resources: resources}
}

// ReplaceTag implements the TagReplacer interface
func (r *Media) ReplaceTag(n *html.Node) {
	if isMedia(n) {
		if res, ok := r.resources[hashAttr(n)]; ok {
			replaceNode(n, res)
		}
	}
}

func isMedia(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Data == "en-media"
}

func hashAttr(n *html.Node) string {
	for _, a := range n.Attr {
		if a.Key == "hash" {
			return a.Val
		}
	}

	return ""
}

func replaceNode(n *html.Node, res markdown.Resource) {
	appendMedia(n, parseOne(resourceReference(res), n))
}

func appendMedia(node, media *html.Node) {
	p := node.Parent
	p.InsertBefore(media, node)
	p.InsertBefore(parseOne(`<br/>`, node), node) // newline
}

// Since we control input, this wrapper gives a simple
// interface which will panic in case of bad strings
func parseOne(h string, context *html.Node) *html.Node {
	nodes, err := html.ParseFragment(strings.NewReader(h), context)
	if err != nil {
		panic("parseOne: " + err.Error())
	}
	return nodes[0]
}

func resourceReference(res markdown.Resource) string {
	name := html.EscapeString(res.Name)
	return fmt.Sprintf(htmlFormat[res.Type], res.Type, name, name)
}

// Code replaces div tag stylized to look like code blocks with an actual <pre> tag
type Code struct{}

// ReplaceTag implements the TagReplacer interface
func (r *Code) ReplaceTag(n *html.Node) {
	if isCode(n) {
		var f func(*html.Node)
		f = func(n *html.Node) {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				f(c)
			}
			if n.Type == html.ElementNode && n.Data == "div" {
				// The line can already end inside the div: with its own line break or with a nested div
				if !strings.HasSuffix(lastText(n), "\n") {
					p := n.Parent
					p.InsertBefore(parseOne("\n", p), n.NextSibling)
				}
				n.Attr = nil // Lines of a nested code block should not be split again
			}
		}
		f(n)
		n.Data = "pre"
		n.DataAtom = atom.Pre
	}
}

// lastText returns the last piece of text inside the node
func lastText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	for c := n.LastChild; c != nil; c = c.PrevSibling {
		if text := lastText(c); text != "" {
			return text
		}
	}
	return ""
}

func isCode(n *html.Node) bool {
	if n.Type == html.ElementNode && n.Data == "div" {
		for _, a := range n.Attr {
			if a.Key == "style" {
				return strings.Contains(a.Val, "-en-codeblock:true")
			}
		}
	}

	return false
}

// codeLineEnd is a line end inside a code block. The vertical tab cannot be
// a part of a note, because XML does not allow it, and it still counts as a space
const codeLineEnd = "\v\n"

// CodeLines marks line ends in code blocks to keep consecutive blank lines there
type CodeLines struct{}

// ReplaceTag implements the TagReplacer interface
func (*CodeLines) ReplaceTag(n *html.Node) {
	if n.Type != html.TextNode {
		return
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Data == "pre" {
			n.Data = strings.ReplaceAll(n.Data, "\n", codeLineEnd)
			return
		}
	}
}

// ExtraDiv removes extra line break in lists
type ExtraDiv struct{}

// ReplaceTag implements the TagReplacer interface
func (*ExtraDiv) ReplaceTag(n *html.Node) {
	if n.Type != html.ElementNode || n.Data != "li" {
		return
	}
	wrapper := n.FirstChild
	if wrapper != nil && wrapper.Data == "div" {
		for c := wrapper.FirstChild; c != nil; c = wrapper.FirstChild {
			wrapper.RemoveChild(c)
			if c.Data != "br" {
				n.InsertBefore(c, wrapper)
			}
		}
		n.RemoveChild(wrapper)
	}
}

// TextFormatter catches bold and italic, bold takes precedence
type TextFormatter struct{}

// ReplaceTag implements the TagReplacer interface
func (*TextFormatter) ReplaceTag(n *html.Node) {
	if isBold(n) {
		n.Data = "strong"
		n.Attr = []html.Attribute{}
	} else if isItalic(n) {
		n.Data = "i"
		n.Attr = []html.Attribute{}
	}
}

func isBold(n *html.Node) bool {
	if n.Type == html.ElementNode && n.Data == "span" {
		for _, a := range n.Attr {
			if a.Key == "style" {
				return strings.Contains(a.Val, "font-weight: bold")
			}
		}
	}

	return false
}

func isItalic(n *html.Node) bool {
	if n.Type == html.ElementNode && n.Data == "span" {
		for _, a := range n.Attr {
			if a.Key == "style" {
				return strings.Contains(a.Val, "font-style: italic")
			}
		}
	}

	return false
}

// EmptyAnchor removes anchor tags without text
type EmptyAnchor struct{}

// ReplaceTag implements the TagReplacer interface
func (*EmptyAnchor) ReplaceTag(n *html.Node) {
	if n.Type == html.ElementNode && n.Data == "a" {
		if content := n.FirstChild; content == nil {
			n.Data = "span"
		}
	}
}

// NormalizeTodo replaces style-based checkboxes with tag-based checkboxes.
type NormalizeTodo struct{}

// ReplaceTag implements the TagReplacer interface
func (*NormalizeTodo) ReplaceTag(n *html.Node) {
	for _, attr := range n.Attr {
		if attr.Key == "style" {
			const prefix = "--en-checked:"
			if idx := strings.Index(attr.Val, prefix); idx >= 0 {
				// Figure out whether this item is checked or not.
				end := attr.Val[(idx + len(prefix)):]
				semi := strings.IndexByte(end, ';')
				if semi < 0 {
					semi = len(end)
				}
				isChecked := strings.TrimSpace(end[:semi])

				// Construct a new <en-todo/> node, stealing the current node's children.
				todoNode := &html.Node{
					Type: html.ElementNode,
					Data: "en-todo",
					Attr: []html.Attribute{
						{Key: "checked", Val: isChecked},
					},
					FirstChild: n.FirstChild,
					LastChild:  n.LastChild,
				}

				for child := n.FirstChild; child != nil; child = child.NextSibling {
					child.Parent = todoNode
				}

				// Insert <en-todo/> node as only child of the parent node.
				n.FirstChild = todoNode
				n.LastChild = todoNode
			}
		}
	}
}
