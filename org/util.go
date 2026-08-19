package org

import (
	"strconv"
	"strings"
)

func isSecondBlankLine(d *Document, i int) bool {
	if i-1 <= 0 {
		return false
	}
	t1, t2 := d.tokens[i-1], d.tokens[i]
	if t1.kind == "text" && t2.kind == "text" && t1.content == "" && t2.content == "" {
		return true
	}
	return false
}

// svgClassAttr returns ` class="org-svg"` when url names an .svg file
// (matching Emacs ox-html's org-html--format-image, which tags SVG
// images with that class), or "" otherwise. The returned string
// includes a leading space so it can be spliced directly into the
// <img> tag.
func svgClassAttr(url string) string {
	if strings.HasSuffix(strings.ToLower(url), ".svg") {
		return ` class="org-svg"`
	}
	return ""
}

func isImageOrVideoLink(n Node) bool {
	if l, ok := n.(RegularLink); ok && l.Kind() == "video" || l.Kind() == "image" {
		return true
	}
	return false
}

// standaloneImageLink returns the sole image/video link of a
// paragraph if, ignoring whitespace-only text and line-break nodes,
// its only content is that link (mirroring Emacs Org's
// org-html-standalone-image-p). Otherwise it returns nil, false.
func standaloneImageLink(children []Node) (Node, bool) {
	var link Node
	for _, c := range children {
		switch v := c.(type) {
		case LineBreak:
			// whitespace between the link and paragraph edges
		case Text:
			if strings.TrimSpace(v.Content) != "" {
				return nil, false
			}
		default:
			if !isImageOrVideoLink(c) || link != nil {
				return nil, false
			}
			link = c
		}
	}
	if link == nil {
		return nil, false
	}
	return link, true
}

// imageBasename returns the final path segment of an image URL,
// mirroring Emacs Org's file-name-nondirectory used for the alt
// attribute in org-html--format-image. Any query/fragment is kept as
// part of the basename (Org treats the whole string as a filename).
func imageBasename(url string) string {
	if i := strings.LastIndexByte(url, '/'); i >= 0 {
		return url[i+1:]
	}
	return url
}

// Parse ranges like this:
// "3-5" -> [[3, 5]]
// "3 8-10" -> [[3, 3], [8, 10]]
// "3  5 6" -> [[3, 3], [5, 5], [6, 6]]
//
// This is Hugo's hlLinesToRanges with "startLine" removed and errors
// ignored.
func ParseRanges(s string) [][2]int {
	var ranges [][2]int
	s = strings.TrimSpace(s)
	if s == "" {
		return ranges
	}
	fields := strings.Split(s, " ")
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		numbers := strings.Split(field, "-")
		var r [2]int
		if len(numbers) > 1 {
			first, err := strconv.Atoi(numbers[0])
			if err != nil {
				return ranges
			}
			second, err := strconv.Atoi(numbers[1])
			if err != nil {
				return ranges
			}
			r[0] = first
			r[1] = second
		} else {
			first, err := strconv.Atoi(numbers[0])
			if err != nil {
				return ranges
			}
			r[0] = first
			r[1] = first
		}

		ranges = append(ranges, r)
	}
	return ranges
}

func IsNewLineChar(r rune) bool {
	return r == '\n' || r == '\r'
}
