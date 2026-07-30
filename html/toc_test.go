package html

import (
	"strings"
	"testing"

	"golang.org/x/net/html/atom"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello, World!", "hello-world"},
		{"Section 1: Overview", "section-1-overview"},
		{"  Trim Me  ", "trim-me"},
		{"Multiple   Spaces", "multiple-spaces"},
		{"Ünïcödé", "n-c-d"},
		{"", "section"},
		{"API & SDK", "api-sdk"},
		{"123 Numbers", "123-numbers"},
	}
	for _, tt := range tests {
		actual := Slugify(tt.input)
		if actual != tt.expected {
			t.Errorf("Slugify(%q) = %q, want %q", tt.input, actual, tt.expected)
		}
	}
}

func TestToCHeadingsGetIDs(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body>
<h1>Title</h1>
<h2>First Section</h2>
<p>Content</p>
<h3>Subsection</h3>
<h2>Second Section</h2>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	toc := ToC(doc)
	if toc == nil {
		t.Fatal("expected non-nil ToC")
	}

	// Verify that headings now have id attributes.
	h2s := FindAll(doc, IsAtom(atom.H2))
	if len(h2s) != 2 {
		t.Fatalf("expected 2 h2 headings, got %d", len(h2s))
	}
	for i, h := range h2s {
		id := Attr(h, "id")
		if id == "" {
			t.Fatalf("h2 #%d has no id attribute", i)
		}
	}

	h3s := FindAll(doc, IsAtom(atom.H3))
	if len(h3s) != 1 {
		t.Fatalf("expected 1 h3 heading, got %d", len(h3s))
	}
	if id := Attr(h3s[0], "id"); id == "" {
		t.Fatal("h3 has no id attribute")
	}

	// h1 should NOT get an id (we skip it).
	h1s := FindAll(doc, IsAtom(atom.H1))
	if len(h1s) != 1 {
		t.Fatalf("expected 1 h1 heading, got %d", len(h1s))
	}
	if id := Attr(h1s[0], "id"); id != "" {
		t.Fatalf("h1 should not have an id, got %q", id)
	}
}

func TestToCExistingIDs(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body>
<h2 id="existing">First Section</h2>
<h2>Second Section</h2>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	toc := ToC(doc)
	if toc == nil {
		t.Fatal("expected non-nil ToC")
	}

	h2s := FindAll(doc, IsAtom(atom.H2))
	if id := Attr(h2s[0], "id"); id != "existing" {
		t.Errorf("expected existing id to be preserved, got %q", id)
	}
	if id := Attr(h2s[1], "id"); id == "" {
		t.Error("expected second h2 to get an id")
	}
}

func TestToCDuplicateHeadings(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body>
<h2>Duplicate</h2>
<h2>Duplicate</h2>
<h2>Duplicate</h2>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	toc := ToC(doc)
	if toc == nil {
		t.Fatal("expected non-nil ToC")
	}

	h2s := FindAll(doc, IsAtom(atom.H2))
	ids := make(map[string]bool)
	for i, h := range h2s {
		id := Attr(h, "id")
		if id == "" {
			t.Fatalf("h2 #%d has no id", i)
		}
		if ids[id] {
			t.Fatalf("duplicate id found: %s", id)
		}
		ids[id] = true
	}
}

func TestToCNoHeadings(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body>
<h1>Title</h1>
<p>Just some text.</p>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	toc := ToC(doc)
	if toc != nil {
		t.Fatal("expected nil ToC for document with no h2-h6 headings")
	}
}

func TestToCNestedStructure(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body>
<h2>Top</h2>
<h3>Sub A</h3>
<h4>Deep</h4>
<h2>Top 2</h2>
<h3>Sub B</h3>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	toc := ToC(doc)
	if toc == nil {
		t.Fatal("expected non-nil ToC")
	}

	// The nav should contain at least one <ol>.
	ols := FindAll(toc, IsAtom(atom.Ol))
	if len(ols) < 1 {
		t.Fatalf("expected at least one <ol>, got %d", len(ols))
	}

	// The top-level <ol> should have 2 <li> children (for "Top" and "Top 2").
	topOl := ols[0]
	liCount := 0
	for child := topOl.FirstChild; child != nil; child = child.NextSibling {
		if child.DataAtom == atom.Li {
			liCount++
		}
	}
	if liCount != 2 {
		t.Errorf("expected 2 top-level <li> elements, got %d", liCount)
	}

	// The first <li> should contain a nested <ol> (for Sub A and Deep).
	firstLi := findFirstChild(topOl, IsAtom(atom.Li))
	if firstLi == nil {
		t.Fatal("expected first <li>")
	}
	nestedOl := findFirstChild(firstLi, IsAtom(atom.Ol))
	if nestedOl == nil {
		t.Fatal("expected nested <ol> under first <li>")
	}
	nestedLiCount := 0
	for child := nestedOl.FirstChild; child != nil; child = child.NextSibling {
		if child.DataAtom == atom.Li {
			nestedLiCount++
		}
	}
	if nestedLiCount != 1 {
		t.Errorf("expected 1 <li> in nested <ol>, got %d", nestedLiCount)
	}

	// Links should point to the heading IDs.
	links := FindAll(toc, IsAtom(atom.A))
	if len(links) != 5 {
		t.Errorf("expected 5 <a> links, got %d", len(links))
	}
	for i, a := range links {
		href := Attr(a, "href")
		if href == "" || href[0] != '#' {
			t.Errorf("link %d has invalid href: %q", i, href)
		}
	}
}

func TestInjectToC(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body>
<div class="body">
<h2>Section</h2>
<p>Content</p>
</div>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	toc := ToC(doc)
	if toc == nil {
		t.Fatal("expected non-nil ToC")
	}

	InjectToC(doc, toc)

	// The ToC should be inside the div.body.
	container := Find(doc, All(IsAtom(atom.Div), HasAttr("class", "body")))
	if container == nil {
		t.Fatal("could not find div.body")
	}

	// The first element child should be the nav.
	nav := findFirstChild(container, IsAtom(atom.Nav))
	if nav == nil {
		t.Fatal("expected <nav> to be injected into div.body")
	}

	// Verify the nav has class="toc".
	if Attr(nav, "class") != "toc" {
		t.Errorf("expected nav class=toc, got %q", Attr(nav, "class"))
	}
}

func TestInjectToCFallbackToBody(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body>
<h2>Section</h2>
<p>Content</p>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	toc := ToC(doc)
	if toc == nil {
		t.Fatal("expected non-nil ToC")
	}

	InjectToC(doc, toc)

	body := Find(doc, IsAtom(atom.Body))
	if body == nil {
		t.Fatal("could not find <body>")
	}

	nav := findFirstChild(body, IsAtom(atom.Nav))
	if nav == nil {
		t.Fatal("expected <nav> to be injected into <body> as fallback")
	}
}

func TestInjectToCNilSafe(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<!DOCTYPE html>
<html><body></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	// Should not panic.
	InjectToC(doc, nil)
}

// findFirstChild returns the first child of n that matches f, or nil.
func findFirstChild(n *Node, f func(*Node) bool) *Node {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if f(child) {
			return child
		}
	}
	return nil
}
