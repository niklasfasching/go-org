package org

import (
	"fmt"
	"strings"
)

// IncludedFiles returns the files read by #+INCLUDE directives in d,
// including files reached through nested .org includes. Paths are
// resolved relative to the document that contains the directive.
//
// Missing include files are reported as errors. Raw SRC, EXAMPLE, and
// EXPORT block bodies are not inspected, matching parseInclude.
func (d *Document) IncludedFiles() ([]string, error) {
	if d.Error != nil {
		return nil, d.Error
	}
	files := []string{}
	seen := map[string]bool{}
	var walk func([]Node) error
	walk = func(nodes []Node) error {
		for _, n := range nodes {
			switch n := n.(type) {
			case Include:
				if n.Path == "" {
					continue
				}
				if _, err := d.ReadFile(n.Path); err != nil {
					return fmt.Errorf("include %q from %s: %w", n.Path, d.Path, err)
				}
				if !seen[n.Path] {
					seen[n.Path] = true
					files = append(files, n.Path)
				}
				if strings.HasSuffix(strings.ToLower(n.Path), ".org") {
					resolved := n.Resolve()
					included, ok := resolved.(IncludedDocument)
					if !ok {
						return fmt.Errorf("could not resolve include %q from %s", n.Path, d.Path)
					}
					if err := walk(included.Nodes); err != nil {
						return err
					}
				}
			case Paragraph:
				if err := walk(n.Children); err != nil {
					return err
				}
			case Headline:
				if err := walk(n.Title); err != nil {
					return err
				}
				if err := walk(n.Children); err != nil {
					return err
				}
			case List:
				if err := walk(n.Items); err != nil {
					return err
				}
			case ListItem:
				if err := walk(n.Children); err != nil {
					return err
				}
			case DescriptiveListItem:
				if err := walk(n.Term); err != nil {
					return err
				}
				if err := walk(n.Details); err != nil {
					return err
				}
			case Block:
				if err := walk(n.Children); err != nil {
					return err
				}
				if n.Result != nil {
					if err := walk([]Node{n.Result}); err != nil {
						return err
					}
				}
			case Result:
				if n.Node != nil {
					if err := walk([]Node{n.Node}); err != nil {
						return err
					}
				}
			case Example:
				if err := walk(n.Children); err != nil {
					return err
				}
			case LatexBlock:
				if err := walk(n.Content); err != nil {
					return err
				}
			case Drawer:
				if err := walk(n.Children); err != nil {
					return err
				}
			case FootnoteDefinition:
				if err := walk(n.Children); err != nil {
					return err
				}
			case Table:
				for _, row := range n.Rows {
					for _, col := range row.Columns {
						if err := walk(col.Children); err != nil {
							return err
						}
					}
				}
			case NodeWithName:
				if n.Node != nil {
					if err := walk([]Node{n.Node}); err != nil {
						return err
					}
				}
			case NodeWithMeta:
				if n.Node != nil {
					if err := walk([]Node{n.Node}); err != nil {
						return err
					}
				}
			case IncludedDocument:
				if err := walk(n.Nodes); err != nil {
					return err
				}
			case Emphasis:
				if err := walk(n.Content); err != nil {
					return err
				}
			case InlineBlock:
				if err := walk(n.Children); err != nil {
					return err
				}
			case LatexFragment:
				if err := walk(n.Content); err != nil {
					return err
				}
			case RegularLink:
				if err := walk(n.Description); err != nil {
					return err
				}
			case FootnoteLink:
				if n.Definition != nil {
					if err := walk(n.Definition.Children); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	if err := walk(d.Nodes); err != nil {
		return nil, err
	}
	return files, nil
}
