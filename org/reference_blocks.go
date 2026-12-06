package org

import (
	"fmt"
	"strings"
)

// ReferenceBlockError reports a malformed reference-block/anchor pair
// (see Configuration.ReferenceBlocks). It is a distinct type so a
// downstream converter can fail loudly instead of falling back to its
// tolerant parse path.
type ReferenceBlockError struct{ msg string }

func (e *ReferenceBlockError) Error() string { return e.msg }

type referenceResolver struct {
	d         *Document
	protocols map[string]bool
	blocks    map[[2]string]Block
	matched   map[[2]string]bool
}

// isReferenceProtocol reports whether protocol is one of the configured
// ReferenceBlocks protocols. Called while parsing to defer such links.
func (d *Document) isReferenceProtocol(protocol string) bool {
	for _, p := range d.ReferenceBlocks {
		if p == protocol {
			return true
		}
	}
	return false
}

// resolveReferenceBlocks hoists each configured reference block's
// paragraph content into the description of the matching link and
// removes the block from the tree. It runs once, after parsing, so
// the resulting AST is what Document.Write (and any other Writer)
// serializes.
func (d *Document) resolveReferenceBlocks(nodes []Node) []Node {
	if len(d.ReferenceBlocks) == 0 || d.Error != nil {
		return nodes
	}
	r := &referenceResolver{
		d:         d,
		protocols: map[string]bool{},
		blocks:    map[[2]string]Block{},
		matched:   map[[2]string]bool{},
	}
	for _, proto := range d.ReferenceBlocks {
		r.protocols[proto] = true
	}
	nodes = r.filter(nodes)
	if d.Error != nil {
		return nodes
	}
	r.attach(nodes)
	if d.Error != nil {
		return nodes
	}
	for key, b := range r.blocks {
		if !r.matched[key] {
			r.fail("%s: block %q has no matching [[%s:%s]] anchor",
				strings.ToLower(b.Name), key[1], key[0], key[1])
		}
	}
	return nodes
}

func (r *referenceResolver) fail(format string, args ...any) {
	if r.d.Error == nil {
		r.d.Error = &ReferenceBlockError{msg: fmt.Sprintf(format, args...)}
	}
}

// filter collects reference blocks (dropping them from the tree) and
// recurses into the containers a block can be nested in. Containers
// are rebuilt in place; node values are copied on the way out.
func (r *referenceResolver) filter(nodes []Node) []Node {
	out := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		switch n := n.(type) {
		case Block:
			if proto, ok := r.d.ReferenceBlocks[strings.ToLower(n.Name)]; ok {
				r.addBlock(proto, n)
				continue
			}
			out = append(out, n)
		case Headline:
			n.Children = r.filter(n.Children)
			out = append(out, n)
		case List:
			n.Items = r.filter(n.Items)
			out = append(out, n)
		case ListItem:
			n.Children = r.filter(n.Children)
			out = append(out, n)
		case DescriptiveListItem:
			n.Term = r.filter(n.Term)
			n.Details = r.filter(n.Details)
			out = append(out, n)
		default:
			out = append(out, n)
		}
		if r.d.Error != nil {
			return out
		}
	}
	return out
}

func (r *referenceResolver) addBlock(proto string, b Block) {
	name := strings.ToLower(b.Name)
	if len(b.Parameters) == 0 || strings.TrimSpace(b.Parameters[0]) == "" {
		r.fail("%s: a #+begin_%s block needs an id", name, name)
		return
	}
	key := [2]string{proto, b.Parameters[0]}
	if _, dup := r.blocks[key]; dup {
		r.fail("%s: duplicate block %q", name, b.Parameters[0])
		return
	}
	r.blocks[key] = b
}

// attach sets each reference link's description from its block; the
// containers are rebuilt so the modified link nodes are written.
func (r *referenceResolver) attach(nodes []Node) {
	for i, n := range nodes {
		switch n := n.(type) {
		case RegularLink:
			if !r.protocols[n.Protocol] {
				break
			}
			id := strings.TrimPrefix(n.URL, n.Protocol+":")
			key := [2]string{n.Protocol, id}
			if r.matched[key] {
				r.fail("%s: duplicate anchor %q", n.Protocol, id)
				break
			}
			b, ok := r.blocks[key]
			if !ok {
				r.fail("%s: anchor %q has no block", n.Protocol, id)
				break
			}
			if n.Description != nil {
				r.fail("%s: %q has a description; put the body in a #+begin_%s block",
					n.Protocol, id, n.Protocol)
				break
			}
			desc, err := referenceBlockDescription(b)
			if err != nil {
				r.fail("%s: %q: %v", n.Protocol, id, err)
				break
			}
			n.Description = desc
			r.matched[key] = true
			// The parser deferred ResolveLink for reference protocols;
			// run the reference hook now that the body is attached, so a
			// render hook (e.g. one emitting a margin-note panel) sees
			// the body. It receives the parsed document, whose tables
			// are complete; nil falls back to ResolveLink.
			if r.d.ResolveReferenceLink != nil {
				nodes[i] = r.d.ResolveReferenceLink(r.d, n.Protocol, desc, n.URL)
			} else if r.d.ResolveLink != nil {
				nodes[i] = r.d.ResolveLink(n.Protocol, desc, n.URL)
			} else {
				nodes[i] = n
			}
		case Paragraph:
			r.attach(n.Children)
			nodes[i] = n
		case Headline:
			r.attach(n.Children)
			nodes[i] = n
		case List:
			r.attach(n.Items)
			nodes[i] = n
		case ListItem:
			r.attach(n.Children)
			nodes[i] = n
		case DescriptiveListItem:
			r.attach(n.Term)
			r.attach(n.Details)
			nodes[i] = n
		}
		if r.d.Error != nil {
			return
		}
	}
}

// referenceBlockDescription flattens a reference block's paragraph
// children into the inline nodes a link description can hold. Any
// other top-level node is a block body, which a link description
// cannot carry.
func referenceBlockDescription(b Block) ([]Node, error) {
	var desc []Node
	for _, child := range b.Children {
		p, ok := child.(Paragraph)
		if !ok {
			return nil, fmt.Errorf("only paragraph text may be a reference body")
		}
		desc = append(desc, p.Children...)
	}
	return desc, nil
}
