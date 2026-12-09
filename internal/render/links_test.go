package render

import (
	"reflect"
	"strings"
	"testing"

	"charm.land/glamour/v2/styles"
	"github.com/charmbracelet/x/ansi"
)

func link(url, text string) string { return ansi.SetHyperlink(url) + text + ansi.ResetHyperlink() }

func TestLinkify(t *testing.T) {
	tests := []struct{ in, want string }{
		{"see https://example.com.", "see " + link("https://example.com", "https://example.com") + "."},
		{"(http://a.example/x)", "(" + link("http://a.example/x", "http://a.example/x") + ")"},
		{"https://en.wikipedia.org/wiki/Go_(game), ok", link("https://en.wikipedia.org/wiki/Go_(game)", "https://en.wikipedia.org/wiki/Go_(game)") + ", ok"},
		{"<https://a.example/?q=1&r=2>", "<" + link("https://a.example/?q=1&r=2", "https://a.example/?q=1&r=2") + ">"},
		{"no host https:// here", "no host https:// here"},
		{"ftp://a.example and javascript:alert(1)", "ftp://a.example and javascript:alert(1)"},
	}
	for _, tt := range tests {
		if got := Linkify(tt.in); got != tt.want {
			t.Errorf("Linkify(%q)\n got %q\nwant %q", tt.in, got, tt.want)
		}
	}
}

func TestWrap_EachLineOpensAndClosesItsHyperlinks(t *testing.T) {
	url := "https://example.com/" + strings.Repeat("a", 30)
	lines := strings.Split(Wrap("see "+Linkify(url)+" end", 20), "\n")

	if len(lines) < 3 {
		t.Fatalf("lines = %q, want the URL wrapped", lines)
	}
	for i, l := range lines[1:] {
		if strings.Count(l, "\x1b]8;;"+url) != 1 || !strings.HasSuffix(strings.TrimSuffix(l, " end"), ansi.ResetHyperlink()) {
			t.Errorf("line %d = %q, want its own open and close", i+1, l)
		}
	}
}

func TestLinks_JoinsWrappedParts(t *testing.T) {
	url := "https://example.com/" + strings.Repeat("a", 30)
	lines := strings.Split(Wrap("see "+Linkify(url)+" and "+Linkify("https://b.example"), 20), "\n")

	got := Links(lines)

	if len(got) != 2 || got[0].URL != url || got[1].URL != "https://b.example" {
		t.Fatalf("links = %+v", got)
	}
	var text string
	for _, s := range got[0].Spans {
		text += ansi.Cut(lines[s.Line], s.Start, s.End)
	}
	if ansi.Strip(text) != url {
		t.Errorf("spans cover %q, want the whole URL", ansi.Strip(text))
	}
	if first := got[0].Spans[0]; first.Line != 1 || first.Start != 0 {
		t.Errorf("first span = %+v, want line 1 (after \"see\") from cell 0", first)
	}
}

func TestLinks_MarkdownLinkTextIsOneLink(t *testing.T) {
	md := "Hi [click this very long link text that wraps](https://a.example/x) and [two](https://two.example) and [three](https://a.example/x)."
	out, err := Markdown(md, 24, *styles.DefaultStyles["dark"])
	if err != nil {
		t.Fatal(err)
	}

	got := Links(strings.Split(out, "\n"))

	urls := make([]string, len(got))
	for i, l := range got {
		urls[i] = l.URL
	}
	if want := []string{"https://a.example/x", "https://two.example", "https://a.example/x"}; !reflect.DeepEqual(urls, want) {
		t.Fatalf("urls = %q, want %q", urls, want)
	}
	if len(got[0].Spans) < 2 {
		t.Errorf("first link spans = %+v, want its wrapped lines joined", got[0].Spans)
	}
}
