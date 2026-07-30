package html

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html/atom"
)

// headingAtoms maps heading levels (2-6) to their atoms. We skip <h1> because
// it is typically the page title and not part of an in-page table of contents.
var headingAtoms = map[int]atom.Atom{
	2: atom.H2,
	3: atom.H3,
	4: atom.H4,
	5: atom.H5,
	6: atom.H6,
}

// headingLevel returns the heading level (2-6) for a node, or 0 if the node is
// not a heading we care about.
func headingLevel(n *Node) int {
	for level, a := range headingAtoms {
		if n.DataAtom == a && n.Type == ElementNode {
			return level
		}
	}
	return 0
}

// Slugify converts a string into a URL-safe slug suitable for use as an HTML
// id attribute. Non-alphanumeric characters are replaced with hyphens, the
// result is lowercased, and leading/trailing hyphens are stripped.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "section"
	}
	return s
}

// tocEntry is an intermediate representation of a heading found during the
// ToC scan.
type tocEntry struct {
	level int
	id    string
	text  string
}

// ToC walks an HTML document, finds h2-h6 headings, assigns id attributes to
// any headings that lack them, and returns a <nav class="toc"> element
// containing a nested <ol> of links to those headings.
//
// If the document contains no h2-h6 headings, ToC returns nil.
//
// ToC mutates the input document by adding id attributes to headings that
// don't already have them. This is necessary so that the generated anchor
// links actually resolve.
func ToC(n *Node) *Node {
	entries := scanHeadings(n)
	if len(entries) == 0 {
		return nil
	}
	return buildToCNav(entries)
}

// scanHeadings walks the document tree in order, collects h2-h6 headings,
// and ensures each has an id attribute.
func scanHeadings(n *Node) []tocEntry {
	var entries []tocEntry
	usedIDs := make(map[string]int)

	var walk func(*Node)
	walk = func(n *Node) {
		if level := headingLevel(n); level > 0 {
			id := Attr(n, "id")
			if id == "" {
				text := Text(n).String()
				id = Slugify(text)
				// Deduplicate: if we've seen this id before, append a suffix.
				if count, ok := usedIDs[id]; ok {
					count++
					usedIDs[id] = count
					id = fmt.Sprintf("%s-%d", id, count)
				} else {
					usedIDs[id] = 1
				}
				n.Attr = append(n.Attr, Attribute{Key: "id", Val: id})
			} else {
				usedIDs[id] = 1
			}
			entries = append(entries, tocEntry{
				level: level,
				id:    id,
				text:  Text(n).String(),
			})
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)
	return entries
}

// buildToCNav constructs a <nav class="toc"> element containing a nested <ol>
// from the collected heading entries.
func buildToCNav(entries []tocEntry) *Node {
	nav := NewNode(atom.Nav, "class", "toc")
	nav.AppendChild(NewTextNode("\n"))

	// Build the top-level <ol> and recurse.
	ol := buildToCList(entries, 2)
	if ol != nil {
		nav.AppendChild(ol)
		nav.AppendChild(NewTextNode("\n"))
	}
	return nav
}

// buildToCList recursively builds a nested <ol> structure from heading
// entries, starting at the given minimum level. It returns nil if there are
// no entries at or below the given level.
func buildToCList(entries []tocEntry, minLevel int) *Node {
	ol := NewNode(atom.Ol)
	hasChildren := false

	for i := 0; i < len(entries); {
		e := entries[i]
		if e.level < minLevel {
			break
		}
		if e.level == minLevel {
			hasChildren = true
			ol.AppendChild(NewTextNode("\n"))

			li := NewNode(atom.Li)
			a := NewNode(atom.A, "href", fmt.Sprintf("#%s", e.id))
			a.AppendChild(NewTextNode(e.text))
			li.AppendChild(a)

			// Collect sub-entries (deeper headings) that belong under this
			// heading, until we reach a heading at the same or shallower level.
			j := i + 1
			for j < len(entries) && entries[j].level > minLevel {
				j++
			}
			if j > i+1 {
				li.AppendChild(NewTextNode("\n"))
				subOl := buildToCList(entries[i+1:j], minLevel+1)
				if subOl != nil {
					li.AppendChild(subOl)
					li.AppendChild(NewTextNode("\n"))
				}
			}

			ol.AppendChild(li)
			i = j
		} else {
			// e.level > minLevel: we shouldn't reach here at the top of the
			// loop, but skip just in case.
			i++
		}
	}

	if !hasChildren {
		return nil
	}
	ol.AppendChild(NewTextNode("\n"))
	return ol
}

// InjectToC inserts the given ToC <nav> element into the document as the
// first child of the first element matching any of the default merge rule
// l-values (article/div/section with class "body"). If no such element is
// found, it inserts the ToC as the first child of <body>. If there is no
// <body>, it does nothing.
func InjectToC(doc, toc *Node) {
	if toc == nil {
		return
	}

	// Try the default merge-rule destination containers.
	for _, a := range []atom.Atom{atom.Article, atom.Div, atom.Section} {
		if container := Find(doc, All(IsAtom(a), HasAttr("class", "body"))); container != nil {
			insertFirstChild(container, toc)
			return
		}
	}

	// Fall back to <body>.
	if body := Find(doc, IsAtom(atom.Body)); body != nil {
		insertFirstChild(body, toc)
	}
}

// insertFirstChild inserts newChild as the first child of parent, pushing
// existing children down. A newline text node is inserted after the new child
// for readability.
func insertFirstChild(parent, newChild *Node) {
	if parent.FirstChild != nil {
		parent.InsertBefore(NewTextNode("\n"), parent.FirstChild)
	}
	parent.InsertBefore(newChild, parent.FirstChild)
}
