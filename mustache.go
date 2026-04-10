package ganki

import (
	"strings"
)

// MustacheRender renders a Mustache template with the given context.
// This is a minimal implementation supporting only the features needed for
// computing required fields (_req) in Anki models:
//   - {{name}} — variable interpolation (unknown keys render as empty string)
//   - {{#name}}...{{/name}} — section (renders content if value is truthy/non-empty)
//   - {{^name}}...{{/name}} — inverted section (renders content if value is falsy/empty)
//
// This matches the behavior of Python's chevron library for the subset we use.
func MustacheRender(template string, context map[string]string) string {
	var buf strings.Builder
	renderNodes(&buf, parseMustache(template), context)
	return buf.String()
}

// nodeKind represents the type of a Mustache AST node.
type nodeKind int

const (
	nodeText     nodeKind = iota // literal text
	nodeVar                      // {{name}} variable
	nodeSection                  // {{#name}}...{{/name}} section
	nodeInverted                 // {{^name}}...{{/name}} inverted section
)

// node is a node in the Mustache template AST.
type node struct {
	kind     nodeKind
	text     string // for nodeText and nodeVar
	children []node // for nodeSection and nodeInverted
}

// parseMustache parses a Mustache template into an AST.
func parseMustache(template string) []node {
	var nodes []node
	pos := 0
	for pos < len(template) {
		// Find next tag opening
		idx := strings.Index(template[pos:], "{{")
		if idx == -1 {
			// Rest is literal text
			nodes = append(nodes, node{kind: nodeText, text: template[pos:]})
			break
		}

		// Add literal text before tag
		if idx > 0 {
			nodes = append(nodes, node{kind: nodeText, text: template[pos : pos+idx]})
		}
		pos += idx + 2 // skip "{{"

		// Find tag closing
		endIdx := strings.Index(template[pos:], "}}")
		if endIdx == -1 {
			// No closing, treat rest as text
			nodes = append(nodes, node{kind: nodeText, text: "{{" + template[pos:]})
			break
		}

		tagContent := template[pos : pos+endIdx]
		pos += endIdx + 2 // skip "}}"

		if len(tagContent) == 0 {
			continue
		}

		switch tagContent[0] {
		case '#':
			// Section open
			name := strings.TrimSpace(tagContent[1:])
			closeTag := "{{/" + name + "}}"
			closeIdx := findClosingTag(template[pos:], name)
			if closeIdx == -1 {
				// No closing tag, treat as text
				nodes = append(nodes, node{kind: nodeText, text: "{{" + tagContent + "}}" + template[pos:]})
				pos = len(template)
			} else {
				inner := template[pos : pos+closeIdx]
				pos += closeIdx + len(closeTag)
				children := parseMustache(inner)
				nodes = append(nodes, node{kind: nodeSection, text: name, children: children})
			}
		case '^':
			// Inverted section open
			name := strings.TrimSpace(tagContent[1:])
			closeTag := "{{/" + name + "}}"
			closeIdx := findClosingTag(template[pos:], name)
			if closeIdx == -1 {
				nodes = append(nodes, node{kind: nodeText, text: "{{" + tagContent + "}}" + template[pos:]})
				pos = len(template)
			} else {
				inner := template[pos : pos+closeIdx]
				pos += closeIdx + len(closeTag)
				children := parseMustache(inner)
				nodes = append(nodes, node{kind: nodeInverted, text: name, children: children})
			}
		case '!':
			// Comment, ignore
		default:
			// Variable
			name := strings.TrimSpace(tagContent)
			if len(name) > 0 && name[0] == '{' {
				// Triple-stache {{{name}}} — treat as variable
				name = strings.TrimSpace(name[1:])
			}
			nodes = append(nodes, node{kind: nodeVar, text: name})
		}
	}
	return nodes
}

// findClosingTag finds the index of the matching closing tag, handling nesting.
func findClosingTag(s string, name string) int {
	closeTag := "{{/" + name + "}}"
	openTag := "{{#" + name + "}}"
	openTagAlt := "{{^" + name + "}}"

	depth := 1
	pos := 0
	for pos < len(s) {
		closeIdx := strings.Index(s[pos:], closeTag)
		if closeIdx == -1 {
			return -1
		}

		// Check for nested opens before the close
		segment := s[pos : pos+closeIdx]
		depth += strings.Count(segment, openTag) + strings.Count(segment, openTagAlt)

		if depth == 1 {
			return pos + closeIdx
		}
		depth--
		pos += closeIdx + len(closeTag)
	}
	return -1
}

// renderNodes renders a slice of AST nodes with the given context.
func renderNodes(buf *strings.Builder, nodes []node, context map[string]string) {
	for _, n := range nodes {
		switch n.kind {
		case nodeText:
			buf.WriteString(n.text)
		case nodeVar:
			if val, ok := context[n.text]; ok {
				buf.WriteString(val)
			}
			// Unknown keys render as empty string (no output)
		case nodeSection:
			val, ok := context[n.text]
			if ok && val != "" {
				renderNodes(buf, n.children, context)
			}
		case nodeInverted:
			val, ok := context[n.text]
			if !ok || val == "" {
				renderNodes(buf, n.children, context)
			}
		}
	}
}
