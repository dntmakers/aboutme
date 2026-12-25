package resumetext

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func Lines(fragment string) []string {
	root := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	nodes, err := html.ParseFragment(strings.NewReader(fragment), root)
	if err != nil {
		return nil
	}
	collector := &lineCollector{}
	for _, node := range nodes {
		collector.walk(node)
	}
	collector.flush()
	return collector.lines
}

type lineCollector struct {
	lines   []string
	current strings.Builder
}

func (c *lineCollector) walk(node *html.Node) {
	if node.Type == html.TextNode {
		c.current.WriteString(node.Data)
		return
	}
	breaks := node.Type == html.ElementNode && breaksLine(node.DataAtom)
	if breaks {
		c.flush()
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		c.walk(child)
	}
	if breaks {
		c.flush()
	}
}

func (c *lineCollector) flush() {
	if line := strings.Join(strings.Fields(c.current.String()), " "); line != "" {
		c.lines = append(c.lines, line)
	}
	c.current.Reset()
}

func breaksLine(tag atom.Atom) bool {
	switch tag {
	case atom.P, atom.Br, atom.Ul, atom.Ol, atom.Li, atom.Div, atom.Blockquote,
		atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		return true
	default:
		return false
	}
}
