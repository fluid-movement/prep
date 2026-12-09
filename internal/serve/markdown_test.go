package serve

import (
	"strings"
	"testing"
)

// linkHTML renders one markdown link to text and returns the output.
func linkHTML(t *testing.T, dest string, from string) string {
	t.Helper()
	return string(markdown("[text]("+dest+")", links{base: "/p/key/", from: from}))
}

func TestLinkKnowledgeBundleGoesToTheEntryPage(t *testing.T) {
	got := linkHTML(t, "/decisions/01M5AAAAAAAAAAAAAAAAAAAAAA.md", "/")
	if want := `<a href="/p/key/k/decisions/01M5AAAAAAAAAAAAAAAAAAAAAA.md">text</a>`; !strings.Contains(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLinkRelativeBundleLinkResolvesFromTheEntry(t *testing.T) {
	got := linkHTML(t, "02-other.md#why", "/decisions/01M5AAAAAAAAAAAAAAAAAAAAAA.md")
	if want := `<a href="/p/key/k/decisions/02-other.md">text</a>`; !strings.Contains(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLinkIssueIDGoesToTheIssuePage(t *testing.T) {
	const id = "01M4AAAAAAAAAAAAAAAAAAAAAA"
	got := linkHTML(t, id, "/")
	if want := `<a href="/p/key/i/` + id + `">text</a>`; !strings.Contains(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLinkRepositoryIssuePathGoesToTheIssuePage(t *testing.T) {
	const id = "01M4AAAAAAAAAAAAAAAAAAAAAA"
	for _, dest := range []string{".prep/issues/" + id + "/issue.md", ".prep/issues/" + id + "/"} {
		got := linkHTML(t, dest, "/")
		if want := `<a href="/p/key/i/` + id + `">text</a>`; !strings.Contains(got, want) {
			t.Fatalf("%s: got %s, want %s", dest, got, want)
		}
	}
}

func TestLinkRelativeIssuePathGoesToTheIssuePage(t *testing.T) {
	const id = "01M4AAAAAAAAAAAAAAAAAAAAAA"
	got := linkHTML(t, "../issues/"+id+"/", "/decisions/01M5AAAAAAAAAAAAAAAAAAAAAA.md")
	if want := `<a href="/p/key/i/` + id + `">text</a>`; !strings.Contains(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLinkBundleIssuePathGoesToTheIssuePage(t *testing.T) {
	const id = "01M4AAAAAAAAAAAAAAAAAAAAAA"
	got := linkHTML(t, "/issues/"+id+"/context.md", "/decisions/01M5AAAAAAAAAAAAAAAAAAAAAA.md")
	if want := `<a href="/p/key/i/` + id + `">text</a>`; !strings.Contains(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLinkIssuePathToUnknownIDStillGoesToTheIssueRoute(t *testing.T) {
	const id = "01M9AAAAAAAAAAAAAAAAAAAAAA"
	got := linkHTML(t, ".prep/issues/"+id+"/issue.md", "/")
	if want := `<a href="/p/key/i/` + id + `">text</a>`; !strings.Contains(got, want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestLinkIssuesFolderWithoutValidIDIsPlainText(t *testing.T) {
	for _, dest := range []string{".prep/issues/notanid/issue.md", "/issues/x.md"} {
		got := linkHTML(t, dest, "/")
		if strings.Contains(got, "<a ") || !strings.Contains(got, "text") {
			t.Fatalf("%s: got %s, want the text without a link", dest, got)
		}
	}
}

func TestLinkHTTPAndHTTPSStayExternal(t *testing.T) {
	for _, dest := range []string{"https://example.com/a?b=c", "http://example.com/"} {
		got := linkHTML(t, dest, "/")
		if want := `target="_blank" rel="noopener"`; !strings.Contains(got, want) || !strings.Contains(got, `href="`+dest+`"`) {
			t.Fatalf("%s: got %s", dest, got)
		}
	}
}

func TestLinkOtherIsPlainText(t *testing.T) {
	for _, dest := range []string{"javascript:alert(1)", "mailto:someone@example.com", "notes.txt", "#section", "//example.com/x"} {
		got := linkHTML(t, dest, "/")
		if strings.Contains(got, "<a ") || !strings.Contains(got, "text") {
			t.Fatalf("%s: got %s, want the text without a link", dest, got)
		}
	}
}

func TestMarkdownRendersTableAndTaskList(t *testing.T) {
	src := "| Name | Count |\n| :--- | ---: |\n| alpha | 1 |\n\n- [x] done item\n- [ ] open item\n"
	got := string(markdown(src, links{base: "/p/key/", from: "/"}))
	for _, want := range []string{"<table>", "<th", "<td", `type="checkbox"`, "done item", "open item"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if strings.Contains(got, "style=") {
		t.Errorf("alignment is an inline style: %s", got)
	}
}

func TestMarkdownShowsRawHTMLAsText(t *testing.T) {
	src := "Run `prep guide <id>` then <id> again.\n\n<script>alert(1)</script>\n\n<div>block</div>\n"
	got := string(markdown(src, links{base: "/p/key/", from: "/"}))
	for _, want := range []string{"&lt;id&gt;", "&lt;script&gt;alert(1)&lt;/script&gt;", "&lt;div&gt;block&lt;/div&gt;"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if strings.Contains(got, "<script") || strings.Contains(got, "<div") || strings.Contains(got, "<!--") {
		t.Errorf("raw markup reached the page: %s", got)
	}
}

// BenchmarkMarkdown measures one render of a short entry-description-sized
// text, which is what a knowledge list does once per entry.
func BenchmarkMarkdown(b *testing.B) {
	src := "Use `/p/<key>/i/<id>` for issues, see [the entry](/decisions/01M5AAAAAAAAAAAAAAAAAAAAAA.md) and https://example.com.\n\n- one\n- two\n"
	l := links{base: "/p/key/", from: "/"}
	for b.Loop() {
		markdown(src, l)
	}
}
