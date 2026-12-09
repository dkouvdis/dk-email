package ui

import (
	"fmt"
	"net/url"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/dkouvdis/dk-email/internal/compose"
)

// linkMsg is the result of handing a link to the system opener.
type linkMsg struct {
	url string
	err error
}

// openLink opens the link focused in the reader: a mailto: link in the
// composer, from the thread's account; an http or https link with the
// system's default app. Any other scheme is refused, whatever the message
// says.
func (m Model) openLink(link string) (Model, tea.Cmd) {
	u, err := url.Parse(link)
	scheme := ""
	if err == nil {
		scheme = strings.ToLower(u.Scheme)
	}
	switch scheme {
	case "mailto":
		account, ok := m.draftAccount(m.open.account)
		if !ok {
			return m, nil
		}
		d, err := compose.Mailto(m.identities(account)[0], link)
		if err != nil {
			m.setError(err)
			return m, nil
		}
		m.log.Debug("compose: mailto link")
		return m.startDraft(account, d, composeNew)
	case "http", "https":
		if m.files.open == nil || !m.files.canOpen() {
			m.setStatus("Can't open links here: " + link)
			return m, nil
		}
		open := m.files.open
		m.setStatus("Opening " + link + "…")
		return m, func() tea.Msg { return linkMsg{url: link, err: open(link)} }
	}
	m.setStatus("Won't open this kind of link: " + link)
	return m, nil
}

func (m Model) handleLink(msg linkMsg) (Model, tea.Cmd) {
	m.log.Debug("link opened", "failed", msg.err != nil)
	if msg.err != nil {
		m.setError(fmt.Errorf("Couldn't open %s: %w", msg.url, msg.err))
		return m, nil
	}
	m.setStatus("Opened " + msg.url)
	return m, nil
}
