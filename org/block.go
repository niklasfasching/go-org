package org

import (
	"math"
	"regexp"
	"strings"
	"unicode"
)

type Block struct {
	Name       string
	Parameters []string
	Children   []Node
	Result     Node
}

type Result struct {
	Node Node
}

type Example struct {
	Children []Node
}

type LatexBlock struct {
	Content []Node
}

var exampleLineRegexp = regexp.MustCompile(`^(\s*):(\s(.*)|\s*$)`)
var beginBlockRegexp = regexp.MustCompile(`(?i)^(\s*)#\+BEGIN_(\w+)(.*)`)
var endBlockRegexp = regexp.MustCompile(`(?i)^(\s*)#\+END_(\w+)`)
var beginLatexBlockRegexp = regexp.MustCompile(`(?i)^(\s*)\\begin{([^}]+)}(\s*)$`)
var endLatexBlockRegexp = regexp.MustCompile(`(?i)^(\s*)\\end{([^}]+)}(\s*)$`)
var resultRegexp = regexp.MustCompile(`(?i)^(\s*)#\+RESULTS:`)
var exampleBlockEscapeRegexp = regexp.MustCompile(`(^|\n)([ \t]*),([ \t]*)(\*|,\*|#\+|,#\+)`)

func lexBlock(line string) (token, bool) {
	if m := beginBlockRegexp.FindStringSubmatch(line); m != nil {
		return token{"beginBlock", len(m[1]), strings.ToUpper(m[2]), m}, true
	} else if m := endBlockRegexp.FindStringSubmatch(line); m != nil {
		return token{"endBlock", len(m[1]), strings.ToUpper(m[2]), m}, true
	}
	return nilToken, false
}

func lexLatexBlock(line string) (token, bool) {
	if m := beginLatexBlockRegexp.FindStringSubmatch(line); m != nil {
		return token{"beginLatexBlock", len(m[1]), strings.ToUpper(m[2]), m}, true
	} else if m := endLatexBlockRegexp.FindStringSubmatch(line); m != nil {
		return token{"endLatexBlock", len(m[1]), strings.ToUpper(m[2]), m}, true
	}
	return nilToken, false
}

func lexResult(line string) (token, bool) {
	if m := resultRegexp.FindStringSubmatch(line); m != nil {
		return token{"result", len(m[1]), "", m}, true
	}
	return nilToken, false
}

func lexExample(line string) (token, bool) {
	if m := exampleLineRegexp.FindStringSubmatch(line); m != nil {
		return token{"example", len(m[1]), m[3], m}, true
	}
	return nilToken, false
}

func isRawTextBlock(name string) bool { return name == "SRC" || name == "EXAMPLE" || name == "EXPORT" }

func (d *Document) parseBlock(i int, parentStop stopFn) (int, Node) {
	t, start := d.tokens[i], i
	name, parameters := t.content, splitParameters(t.matches[3])
	stop := func(d *Document, i int) bool {
		return i >= len(d.tokens) || (d.tokens[i].kind == "endBlock" && d.tokens[i].content == name)
	}
	block, i := Block{name, parameters, nil, nil}, i+1
	if isRawTextBlock(name) {
		// Collect the block's raw body lines VERBATIM (do not trim by
		// the header column first). A per-line header trim that
		// counts a leading tab as one column would corrupt
		// tab-indented code before the real de-indentation runs;
		// stripCommonLeadingWhitespace below computes the true common
		// indent (tabs as 8 cols) and removes exactly that, so no
		// pre-trim is needed and lines can't underflow.
		lines := []string{}
		for ; !stop(d, i); i++ {
			lines = append(lines, d.tokens[i].matches[0])
		}
		// Strip the common leading whitespace across all non-empty
		// lines. Matches Emacs Org's default (org-src-preserve-
		// indentation nil): the min indent of content lines becomes
		// column 0. Empty lines don't participate in the min.
		// Only SRC blocks are fontified by htmlize, which expands any
		// surviving leading tabs to spaces. EXAMPLE (and org-escaped)
		// blocks are emitted verbatim, keeping their tabs.
		expandTabs := name == "SRC"
		stripped := stripCommonLeadingWhitespace(lines, expandTabs, d.tabWidth())
		// Join without an extra trailing newline: Emacs's block value
		// is the verbatim inter-marker text with its single final
		// newline removed, so leading & trailing BLANK lines are
		// preserved. The <pre>/<div> wrapper in the writer supplies
		// the surrounding newlines.
		rawText := strings.Join(stripped, "\n")
		if name == "EXAMPLE" || (name == "SRC" && len(parameters) >= 1 && parameters[0] == "org") {
			rawText = exampleBlockEscapeRegexp.ReplaceAllString(rawText, "$1$2$3$4")
		}
		block.Children = d.parseRawInline(rawText)
	} else {
		consumed, nodes := d.parseMany(i, stop)
		block.Children = nodes
		i += consumed
	}
	if i >= len(d.tokens) || d.tokens[i].kind != "endBlock" || d.tokens[i].content != name {
		return 0, nil
	}
	if name == "SRC" {
		consumed, result := d.parseSrcBlockResult(i+1, parentStop)
		block.Result = result
		i += consumed
	}
	return i + 1 - start, block
}

func (d *Document) parseLatexBlock(i int, parentStop stopFn) (int, Node) {
	t, start := d.tokens[i], i
	name, rawText, trim := t.content, "", trimIndentUpTo(int(math.Max((float64(d.baseLvl)), float64(t.lvl))))
	stop := func(d *Document, i int) bool {
		return i >= len(d.tokens) || (d.tokens[i].kind == "endLatexBlock" && d.tokens[i].content == name)
	}
	for ; !stop(d, i); i++ {
		rawText += trim(d.tokens[i].matches[0]) + "\n"
	}
	if i >= len(d.tokens) || d.tokens[i].kind != "endLatexBlock" || d.tokens[i].content != name {
		return 0, nil
	}
	rawText += trim(d.tokens[i].matches[0])
	return i + 1 - start, LatexBlock{d.parseRawInline(rawText)}
}

func (d *Document) parseSrcBlockResult(i int, parentStop stopFn) (int, Node) {
	start := i
	for ; !parentStop(d, i) && d.tokens[i].kind == "text" && d.tokens[i].content == ""; i++ {
	}
	if parentStop(d, i) || d.tokens[i].kind != "result" {
		return 0, nil
	}
	consumed, result := d.parseResult(i, parentStop)
	return (i - start) + consumed, result
}

func (d *Document) parseExample(i int, parentStop stopFn) (int, Node) {
	example, start := Example{}, i
	for ; !parentStop(d, i) && d.tokens[i].kind == "example"; i++ {
		example.Children = append(example.Children, Text{Content: d.tokens[i].content, IsRaw: true})
	}
	return i - start, example
}

func (d *Document) parseResult(i int, parentStop stopFn) (int, Node) {
	if i+1 >= len(d.tokens) {
		return 0, nil
	}
	consumed, node := d.parseOne(i+1, parentStop)
	return consumed + 1, Result{node}
}

func trimIndentUpTo(max int) func(string) string {
	return func(line string) string {
		i := 0
		for ; i < len(line) && i < max && unicode.IsSpace(rune(line[i])); i++ {
		}
		return line[i:]
	}
}

// tabWidth returns the configured tab column width, defaulting to 8
// (Emacs's default tab-width) when unset.
func (d *Document) tabWidth() int {
	if d.Configuration != nil && d.Configuration.TabWidth > 0 {
		return d.Configuration.TabWidth
	}
	return 8
}

// stripCommonLeadingWhitespace removes the maximum common indentation
// shared by every non-empty line, reproducing Emacs Org's
// org-do-remove-indentation (used by org-export-unravel-code when
// org-src-preserve-indentation is nil) followed by htmlize's tab
// expansion. tabWidth is the column width of a tab (Emacs tab-width):
//
//   - The common indent is the minimum leading-whitespace width in
//     visual columns, with tabs advancing to the next multiple of
//     tabWidth.
//   - From each line, leading whitespace characters are removed WHOLE
//     (never splitting a tab) while the cumulative removed width stays
//     within the common indent. A leading tab wider than the common
//     indent is therefore left in place rather than partially eaten.
//   - For SRC blocks (expandTabs), any surviving leading tab is then
//     expanded to spaces (tab stops at multiples of tabWidth), matching
//     htmlize's fontified output. EXAMPLE blocks keep the tab byte.
//
// Empty lines don't participate in the min & are returned unchanged.
func stripCommonLeadingWhitespace(lines []string, expandTabs bool, tabWidth int) []string {
	if tabWidth <= 0 {
		tabWidth = 8
	}
	indentColumns := func(l string) (col, off int) {
		for off < len(l) {
			switch l[off] {
			case ' ':
				col++
			case '\t':
				col += tabWidth - col%tabWidth
			default:
				return col, off
			}
			off++
		}
		return col, off
	}

	minIndent := -1
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		col, _ := indentColumns(l)
		if minIndent < 0 || col < minIndent {
			minIndent = col
		}
	}
	if minIndent < 0 {
		// No non-empty lines.
		return lines
	}
	if minIndent == 0 && !expandTabs {
		// Nothing to strip and (EXAMPLE block) no tab expansion.
		return lines
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			out[i] = l
			continue
		}
		// Remove whole leading-whitespace chars while the running
		// removed width stays <= minIndent (don't split a tab).
		removed, off := 0, 0
		for off < len(l) {
			w := 1
			if l[off] == '\t' {
				w = tabWidth - removed%tabWidth
			} else if l[off] != ' ' {
				break
			}
			if removed+w > minIndent {
				break
			}
			removed += w
			off++
		}
		rest := l[off:]
		if !expandTabs {
			// EXAMPLE blocks keep any surviving leading tab verbatim.
			out[i] = rest
			continue
		}
		// SRC blocks: expand any surviving leading tabs to spaces (tab
		// stops at multiples of tabWidth, counting from column 0) to
		// match htmlize's fontified output.
		col := 0
		j := 0
		for j < len(rest) && (rest[j] == ' ' || rest[j] == '\t') {
			if rest[j] == '\t' {
				col += tabWidth - col%tabWidth
			} else {
				col++
			}
			j++
		}
		out[i] = strings.Repeat(" ", col) + rest[j:]
	}
	return out
}

func splitParameters(s string) []string {
	parameters, parts := []string{}, strings.Split(s, " :")
	lang, rest := strings.TrimSpace(parts[0]), parts[1:]
	if lang != "" {
		xs := strings.Fields(lang)
		parameters = append(parameters, xs[0])
		for i := 1; i < len(xs); i++ {
			k, v := xs[i], ""
			if i+1 < len(xs) && xs[i+1][0] != '-' {
				v, i = xs[i+1], i+1
			}
			parameters = append(parameters, k, v)
		}
	}
	for _, p := range rest {
		kv := strings.SplitN(p+" ", " ", 2)
		parameters = append(parameters, ":"+kv[0], strings.TrimSpace(kv[1]))
	}
	return parameters
}

func (b Block) ParameterMap() map[string]string {
	if len(b.Parameters) == 0 {
		return nil
	}
	m := map[string]string{":lang": b.Parameters[0]}
	for i := 1; i+1 < len(b.Parameters); i += 2 {
		m[b.Parameters[i]] = b.Parameters[i+1]
	}
	return m
}

func (n Example) String() string    { return String(n) }
func (n Block) String() string      { return String(n) }
func (n LatexBlock) String() string { return String(n) }
func (n Result) String() string     { return String(n) }
