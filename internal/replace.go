package internal

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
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

	// If identifiers are missing we use resources one by one
	cnt int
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
			return
		}
		replaceNode(n, r.resources[strconv.Itoa(r.cnt)])
		r.cnt++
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
	return fmt.Sprintf(htmlFormat[res.Type], res.Type, res.Name, res.Name)
}

// Code replaces div tag stylized to look like code blocks with an actual <pre> tag
type Code struct{}

// ReplaceTag implements the TagReplacer interface
func (r *Code) ReplaceTag(n *html.Node) {
	if isCode(n) {
		var f func(*html.Node)
		f = func(n *html.Node) {
			if n.Type == html.ElementNode && n.Data == "div" {
				p := n.Parent
				p.InsertBefore(parseOne("\n", p), n.NextSibling)
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				f(c)
			}
		}
		f(n)
		n.Data = "pre"
		n.DataAtom = atom.Pre
	}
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

// ExtraDiv removes extra line break in lists
type ExtraDiv struct{}

// ReplaceTag implements the TagReplacer interface
func (*ExtraDiv) ReplaceTag(n *html.Node) {
	if hasExtraDiv(n) {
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
}

func hasExtraDiv(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Data == "li"
}

// TableCell joins the lines of a table cell with line break tags,
// because a row of a Markdown table cannot span several lines.
// It should run after all other replacers.
type TableCell struct{}

// ReplaceTag implements the TagReplacer interface
func (*TableCell) ReplaceTag(n *html.Node) {
	if n.Type != html.ElementNode || (n.Data != "td" && n.Data != "th") {
		return
	}
	// There is no single-line form for lists, code blocks and the like
	if contains(n, "ul", "ol", "pre", "blockquote", "table", "hr", "h1", "h2", "h3", "h4", "h5", "h6") {
		return
	}

	var hasContent, newLine bool
	var f func(*html.Node)
	f = func(parent *html.Node) {
		for c := parent.FirstChild; c != nil; {
			next := c.NextSibling
			switch {
			case c.Data == "br" && c.Type == html.ElementNode:
				newLine = true
				parent.RemoveChild(c)
			case contains(c, "div", "p", "br") || isLine(c):
				newLine = newLine || isLine(c)
				f(c)
				if isLine(c) {
					newLine = true
					for child := c.FirstChild; child != nil; child = c.FirstChild {
						c.RemoveChild(child)
						parent.InsertBefore(child, c)
					}
					parent.RemoveChild(c)
				}
			case !isEmpty(c):
				if hasContent && newLine {
					parent.InsertBefore(&html.Node{Type: html.ElementNode, Data: markdown.LineBreakTag}, c)
				}
				hasContent, newLine = true, false
			}
			c = next
		}
	}
	f(n)
}

func isLine(n *html.Node) bool {
	return n.Type == html.ElementNode && (n.Data == "div" || n.Data == "p")
}

// isEmpty reports whether nothing is displayed for the node
func isEmpty(n *html.Node) bool {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data) == ""
	}
	if n.Data == "img" || n.Data == "en-todo" {
		return false
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if !isEmpty(c) {
			return false
		}
	}
	return true
}

// contains reports whether the node has a descendant with one of the tags
func contains(n *html.Node, tags ...string) bool {
	for c := range n.Descendants() {
		if c.Type == html.ElementNode && slices.Contains(tags, c.Data) {
			return true
		}
	}
	return false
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
				isChecked := end[:semi]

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
