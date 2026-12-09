package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/dkouvdis/dk-email/internal/mail/mailtest"
)

// linkMail is a plain-text message, newer than the fixture's, so it opens
// first.
func linkMail(body string) []byte {
	return fmt.Appendf(nil, "From: Zed <zed@example.com>\r\nTo: me@example.com\r\nSubject: Links\r\nDate: %s\r\nMessage-ID: <links@example.com>\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		fixedNow.Add(-time.Minute).Format(time.RFC1123Z), body)
}

const linkBody = "See https://a.example/page and mailto:bo@example.com?subject=Hi or https://b.example."

func TestLinks_TabFocusesAndEnterOpens(t *testing.T) {
	m, _, op, _ := attachFixture(t, true, linkMail(linkBody))

	m = send(t, m, press("tab"))
	if m.status != "https://a.example/page" {
		t.Errorf("status = %q, want the focused URL", m.status)
	}
	m = pressSettled(t, m, "enter")

	if len(op.paths) != 1 || op.paths[0] != "https://a.example/page" {
		t.Errorf("opened %q", op.paths)
	}
	if !m.readerPopup || m.status != "Opened https://a.example/page" {
		t.Errorf("reader %v, status %q", m.readerPopup, m.status)
	}
}

func TestLinks_EnterWithoutAFocusedLinkDoesNothing(t *testing.T) {
	m, _, op, _ := attachFixture(t, true, linkMail(linkBody))

	m = pressSettled(t, m, "enter")

	if len(op.paths) != 0 || !m.readerPopup {
		t.Errorf("opened %q, reader %v", op.paths, m.readerPopup)
	}
}

func TestLinks_EscUnfocusesBeforeClosing(t *testing.T) {
	m, _, _, _ := attachFixture(t, true, linkMail(linkBody))
	m = send(t, m, press("tab"))

	m = send(t, m, press("esc"))
	if !m.readerPopup || m.read.Link() != "" {
		t.Fatalf("first esc: reader %v, link %q; want the link unfocused and the reader open", m.readerPopup, m.read.Link())
	}
	if m = send(t, m, press("esc")); m.readerPopup {
		t.Error("second esc kept the reader open")
	}
}

func TestLinks_CantOpenHereShowsTheURL(t *testing.T) {
	m, _, op, _ := attachFixture(t, false, linkMail(linkBody))

	m = pressSettled(t, send(t, m, press("tab")), "enter")

	if len(op.paths) != 0 || m.status != "Can't open links here: https://a.example/page" {
		t.Errorf("opened %q, status %q", op.paths, m.status)
	}
}

func TestLinks_OpenFailureIsAnError(t *testing.T) {
	m, _, op, _ := attachFixture(t, true, linkMail(linkBody))
	op.err = errors.New("boom")

	m = pressSettled(t, send(t, m, press("tab")), "enter")

	if !m.statusErr || !strings.Contains(m.status, "boom") {
		t.Errorf("status %q (error %v)", m.status, m.statusErr)
	}
}

func TestLinks_MailtoOpensTheComposer(t *testing.T) {
	body := `Write to <a href="mailto:bo@example.com?subject=Hi%20Bo">Bo</a> or <a href="javascript:x()">this</a>.`
	raw := fmt.Appendf(nil, "From: Zed <zed@example.com>\r\nTo: me@example.com\r\nSubject: Links\r\nDate: %s\r\nMessage-ID: <links@example.com>\r\nContent-Type: text/html; charset=utf-8\r\n\r\n%s\r\n",
		fixedNow.Add(-time.Minute).Format(time.RFC1123Z), body)
	m, _, op, _ := attachFixture(t, true, raw)
	m.senders[0] = &mailtest.DraftSender{}

	m = send(t, m, press("tab"))
	if m.read.Link() != "mailto:bo@example.com?subject=Hi%20Bo" {
		t.Fatalf("link = %q", m.read.Link())
	}
	if m = send(t, m, press("tab")); m.read.Link() != "mailto:bo@example.com?subject=Hi%20Bo" {
		t.Errorf("tab moved to %q; the javascript: link must not be a link", m.read.Link())
	}
	m = pressSettled(t, m, "enter")

	if !m.composing() || len(op.paths) != 0 {
		t.Fatalf("composing %v, opened %q", m.composing(), op.paths)
	}
	if v := m.draft.pop.Values(); v.To != "bo@example.com" || v.Subject != "Hi Bo" {
		t.Errorf("composer = %+v", v)
	}
}

func TestLinks_ReaderHintsListTab(t *testing.T) {
	m, _, _, _ := attachFixture(t, true, linkMail(linkBody))
	m = send(t, m, size(240, 30))

	if h := ansi.Strip(m.renderHints()); !strings.Contains(h, "Next link: tab") {
		t.Errorf("reader hints = %q", h)
	}
}
