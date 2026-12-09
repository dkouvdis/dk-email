package reader

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dkouvdis/dk-email/internal/mail"
	"github.com/dkouvdis/dk-email/internal/thread"
)

var (
	tab      = tea.KeyPressMsg{Code: tea.KeyTab}
	shiftTab = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
)

func pressAll(m Model, ks ...tea.KeyPressMsg) Model {
	for _, k := range ks {
		m, _ = m.Update(k)
	}
	return m
}

// linked opens one message whose plain-text body has the given lines.
func linked(lines ...string) Model {
	s := summary(1, "Alice", 1, true)
	m := open(thread.Thread{Messages: []mail.Summary{s}}, 1)
	return m.SetMessage(1, mail.Message{Summary: s, Body: strings.Join(lines, "\n")}, nil)
}

func TestLinks_TabCyclesPlainTextURLsAndWraps(t *testing.T) {
	m := linked("first https://a.example/1 then https://b.example/2.", "last http://c.example")

	var got []string
	for range 4 {
		m = pressAll(m, tab)
		got = append(got, m.Link())
	}

	want := []string{"https://a.example/1", "https://b.example/2", "http://c.example", "https://a.example/1"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("tab order = %q, want %q", got, want)
	}
	if m = pressAll(m, shiftTab); m.Link() != "http://c.example" {
		t.Errorf("shift+tab from the first = %q, want the last link", m.Link())
	}
}

func TestLinks_ShiftTabWithNoneFocusedStartsAtTheLast(t *testing.T) {
	m := linked("https://a.example", "https://b.example")

	if m = pressAll(m, shiftTab); m.Link() != "https://b.example" {
		t.Errorf("link = %q, want the last one", m.Link())
	}
}

func TestLinks_NoLinksFocusesNothing(t *testing.T) {
	m := pressAll(linked("nothing to see"), tab)

	if m.Link() != "" {
		t.Errorf("link = %q, want none", m.Link())
	}
}

func TestLinks_FocusedLinkIsHighlightedAndStaysAHyperlink(t *testing.T) {
	m := pressAll(linked("go to https://a.example now"), tab)

	raw := m.View(60, 20)
	cursor := m.st.link.Render("https://a.example")

	if !strings.Contains(raw, ansi.SetHyperlink("https://a.example")+cursor+ansi.ResetHyperlink()) {
		t.Errorf("view lacks the highlighted hyperlink:\n%q", raw)
	}
	if !strings.Contains(ansi.Strip(raw), "go to https://a.example now") {
		t.Errorf("text changed:\n%s", ansi.Strip(raw))
	}
	if m = m.ClearLink(); strings.Contains(m.View(60, 20), cursor) {
		t.Error("highlight kept after ClearLink")
	}
}

func TestLinks_TabScrollsTheLinkIntoView(t *testing.T) {
	body := make([]string, 0, 60)
	for range 50 {
		body = append(body, "filler")
	}
	body = append(body, "https://far.example")
	m := linked(body...).SetSize(60, 10)

	m = pressAll(m, tab)

	if m.Link() != "https://far.example" || !strings.Contains(ansi.Strip(m.View(60, 10)), "https://far.example") {
		t.Errorf("link %q not scrolled into view:\n%s", m.Link(), ansi.Strip(m.View(60, 10)))
	}
}

func TestLinks_TabStartsFromTheScreen(t *testing.T) {
	body := []string{"https://top.example"}
	for range 50 {
		body = append(body, "filler")
	}
	body = append(body, "https://below.example")
	m := linked(body...).SetSize(60, 10)
	m = pressAll(m, press("G"))

	if m = pressAll(m, tab); m.Link() != "https://below.example" {
		t.Errorf("link = %q, want the one on screen, not the top one", m.Link())
	}
}

func TestLinks_ChangingTheLinesClearsTheFocus(t *testing.T) {
	m := pressAll(linked("https://a.example"), tab)

	if pressAll(m, press("space")).Link() != "" {
		t.Error("expanding all kept the focus")
	}
	if m.SetSize(40, 200).Link() != "" {
		t.Error("resizing kept the focus")
	}
}

func TestLinks_HTMLBodyLinkText(t *testing.T) {
	s := summary(1, "Alice", 1, true)
	m := open(thread.Thread{Messages: []mail.Summary{s}}, 1)
	m = m.SetMessage(1, mail.Message{Summary: s, Body: "Read [the report](https://r.example/x) today.", BodyFromHTML: true}, nil)

	if m = pressAll(m, tab); m.Link() != "https://r.example/x" {
		t.Errorf("link = %q", m.Link())
	}
	if !strings.Contains(m.View(60, 20), m.st.link.Render("the report")) {
		t.Errorf("link text not highlighted:\n%q", m.View(60, 20))
	}
}
