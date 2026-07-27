package org

// RawHTML is a pre-formatted HTML fragment that HTMLWriter emits
// verbatim (no escaping) and OrgWriter emits back as an
// #+HTML: keyword for round-tripping.
//
// Consumers create RawHTML nodes from Configuration.ResolveLink or
// Configuration.ResolveCite handlers when they need to inject custom
// HTML that go-org's built-in Text{IsRaw:true} would still escape
// (see html_writer.go WriteText: IsRaw affects entity replacement,
// not HTML escaping).
//
// Introduced to support org-cite rendering and similar resolver
// outputs that need to inject pre-formatted HTML fragments.
type RawHTML struct {
	Content string
}

// String returns the Org-source representation of RawHTML, wrapped
// in an inline export block (@@html:...@@) so a round-trip via
// OrgWriter -> parser preserves the content.
func (r RawHTML) String() string { return String(r) }
