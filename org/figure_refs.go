package org

// indexFigures records the ordinal of every named captioned figure in
// document order. The ordinal sequence matches WriteNodeWithMeta's
// figureCount when that option is enabled: every captioned
// NodeWithMeta increments the count, and only a captioned standalone
// image is a link target.
//
// A figure can be wrapped either way:
//
//	#+NAME: fig:x        -> NodeWithName{Node: NodeWithMeta}
//	#+CAPTION: ...
//
// or the name can be an affiliated keyword next to CAPTION:
//
//	#+CAPTION: ...
//	#+LABEL: fig:x       -> NodeWithMeta{Meta.Name: fig:x}
//
// Emacs takes the last name keyword seen for an element, so the inner
// Meta.Name wins over an outer NodeWithName.
func (d *Document) indexFigures(nodes []Node) {
	d.FigureOrdinals = map[string]int{}
	count := 0

	var walkMeta func(NodeWithMeta, string)
	walkMeta = func(n NodeWithMeta, outerName string) {
		if len(n.Meta.Caption) == 0 {
			return
		}
		count++
		name := n.Meta.Name
		if name == "" {
			name = outerName
		}
		if name == "" || !figureNode(n.Node) {
			return
		}
		d.FigureOrdinals[name] = count
	}

	var walk func(Node)
	walk = func(n Node) {
		switch v := n.(type) {
		case NodeWithName:
			if m, ok := v.Node.(NodeWithMeta); ok {
				walkMeta(m, v.Name)
				return
			}
			walk(v.Node)
		case NodeWithMeta:
			walkMeta(v, "")
		case Headline:
			for _, c := range v.Children {
				walk(c)
			}
		case List:
			for _, c := range v.Items {
				walk(c)
			}
		case ListItem:
			for _, c := range v.Children {
				walk(c)
			}
		case DescriptiveListItem:
			for _, c := range v.Term {
				walk(c)
			}
			for _, c := range v.Details {
				walk(c)
			}
		case Block:
			for _, c := range v.Children {
				walk(c)
			}
		case Example:
			for _, c := range v.Children {
				walk(c)
			}
		case Drawer:
			for _, c := range v.Children {
				walk(c)
			}
		}
	}
	for _, n := range nodes {
		walk(n)
	}
}

// figureNode reports whether n is a standalone image/video paragraph,
// using the same single-child test as WriteNodeWithMeta.
func figureNode(n Node) bool {
	p, ok := n.(Paragraph)
	return ok && len(p.Children) == 1 && isImageOrVideoLink(p.Children[0])
}
