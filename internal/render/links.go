package render

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Link is one hyperlink in rendered lines. A link whose text wraps has a
// span on each line it covers, in order.
type Link struct {
	URL   string
	Spans []Span
}

// Span is the cells [Start, End) of Line that show part of a link.
type Span struct{ Line, Start, End int }

// osc8 matches one OSC 8 sequence, opening (with a URL) or closing (without).
var osc8 = regexp.MustCompile(`\x1b\]8;[^;\a]*;[^\a]*\a`)

// Links finds the OSC 8 hyperlinks in lines, in reading order. Each line must
// open and close its own hyperlinks, as Wrap leaves them. Parts of one link
// on the same or the next line (same URL and parameters, as Glamour gives a
// wrapped link) are joined into one Link.
func Links(lines []string) []Link {
	var out []Link
	var lastOpen string
	for i, l := range lines {
		if !strings.Contains(l, "\x1b]8;") {
			continue
		}
		for _, m := range hyperlink.FindAllStringSubmatchIndex(l, -1) {
			url, text := l[m[4]:m[5]], l[m[6]:m[7]]
			w := ansi.StringWidth(text)
			if url == "" || w == 0 {
				continue
			}
			start := ansi.StringWidth(l[:m[0]])
			span := Span{Line: i, Start: start, End: start + w}
			open := l[m[2]:m[5]]
			if n := len(out); n > 0 && open == lastOpen {
				if prev := out[n-1].Spans[len(out[n-1].Spans)-1]; prev.Line == i || prev.Line == i-1 {
					out[n-1].Spans = append(out[n-1].Spans, span)
					continue
				}
			}
			out = append(out, Link{URL: url, Spans: []Span{span}})
			lastOpen = open
		}
	}
	return out
}

// splitHyperlinks makes each line open and close its own OSC 8 hyperlinks: a
// hyperlink still open at the end of a line is closed there and opened again
// on the next. Terminals then keep it on lines drawn apart (in a popup), and
// Links can find every part.
func splitHyperlinks(lines []string) {
	active := ""
	for i, l := range lines {
		if active != "" {
			l = active + l
		}
		if seqs := osc8.FindAllString(l, -1); len(seqs) > 0 {
			active = seqs[len(seqs)-1]
			if strings.HasSuffix(active, ";\a") { // no URL: closed
				active = ""
			}
		}
		if active != "" {
			l += ansi.ResetHyperlink()
		}
		lines[i] = l
	}
}

// bareURL is an http(s) URL in plain text; trimURL drops the punctuation
// that usually follows one in a sentence.
var bareURL = regexp.MustCompile(`(?i)\bhttps?://[^\s<>"]+`)

// Linkify wraps the http and https URLs in plain text in OSC 8 hyperlinks,
// so the terminal can open them and the reader can focus them. text must
// already be sanitized; the URLs are shown as they are.
func Linkify(text string) string {
	return bareURL.ReplaceAllStringFunc(text, func(u string) string {
		u, rest := trimURL(u)
		if strings.HasSuffix(u, "//") { // no host
			return u + rest
		}
		return ansi.SetHyperlink(u) + u + ansi.ResetHyperlink() + rest
	})
}

func trimURL(u string) (url, rest string) {
	end := len(u)
	for end > 0 {
		c := u[end-1]
		if strings.IndexByte(".,;:!?'*", c) >= 0 ||
			(c == ')' && strings.Count(u[:end], "(") < strings.Count(u[:end], ")")) ||
			(c == ']' && strings.Count(u[:end], "[") < strings.Count(u[:end], "]")) {
			end--
			continue
		}
		break
	}
	return u[:end], u[end:]
}
