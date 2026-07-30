package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/rcrowley/mergician/files"
	"github.com/rcrowley/mergician/html"
)

func TestMain(t *testing.T) {
	stdout := &bytes.Buffer{}
	Main([]string{"mergician", "html/testdata/template.html", "html/testdata/article.html"}, os.Stdin, stdout)
	actual := stdout.String()
	expected := testTemplatePlusArticleHTML(t)
	if actual != expected {
		t.Fatalf("actual: %s != expected: %s", actual, expected)
	}
}

func TestParseMergeHTML(t *testing.T) {
	in, err := files.ParseSlice([]string{"html/testdata/template.html", "html/testdata/article.html"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := html.Merge(in, html.DefaultRules())
	if err != nil {
		t.Fatal(err)
	}

	actual := html.String(out)
	expected := testTemplatePlusArticleHTML(t)
	if actual != expected {
		t.Fatalf("actual: %s != expected: %s", actual, expected)
	}

	//t.Log(html.String(out))
}

func TestParseMergeMarkdown(t *testing.T) {

	// Remove the HTML and hash files. We're cheating and reusing a file from
	// another test and this ensures we don't encounter conflicts.
	if err := os.Remove("testdata/test.html"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if err := os.Remove("testdata/.test.html.sha256"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}

	in, err := files.ParseSlice([]string{"html/testdata/template.html", "testdata/test.md"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := html.Merge(in, html.DefaultRules())
	if err != nil {
		t.Fatal(err)
	}

	actual := html.String(out)
	expected := testTemplatePlusTestHTML(t) // <article>-in-<article> is weird but just an artifact of this specific test harness
	if actual != expected {
		t.Fatalf("actual: %s != expected: %s", actual, expected)
	}

	//t.Log(html.String(out))
}

func TestMainWithToC(t *testing.T) {
	stdout := &bytes.Buffer{}
	Main([]string{"mergician", "-toc", "html/testdata/template.html", "html/testdata/toc-article.html"}, os.Stdin, stdout)
	actual := stdout.String()

	// The output should contain a <nav class="toc"> element.
	if !strings.Contains(actual, `<nav class="toc">`) {
		t.Fatalf("output does not contain <nav class=\"toc\">:\n%s", actual)
	}

	// The output should contain links to the generated heading IDs.
	if !strings.Contains(actual, `href="#introduction"`) {
		t.Errorf("output does not contain link to #introduction")
	}
	if !strings.Contains(actual, `href="#main-content"`) {
		t.Errorf("output does not contain link to #main-content")
	}
	if !strings.Contains(actual, `href="#conclusion"`) {
		t.Errorf("output does not contain link to #conclusion")
	}

	// The headings should have id attributes.
	if !strings.Contains(actual, `<h2 id="introduction">`) {
		t.Errorf("output does not contain h2 with id=introduction")
	}

	// The nav should be inside the article.body container.
	if !strings.Contains(actual, `<article class="body">`) {
		t.Errorf("output does not contain article.body container")
	}
}

func testTemplatePlusArticleHTML(t *testing.T) string {
	b, err := os.ReadFile("html/testdata/template+article.html")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func testTemplatePlusTestHTML(t *testing.T) string {
	b, err := os.ReadFile("testdata/template+test.html")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
