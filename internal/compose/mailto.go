package compose

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/dkouvdis/dk-email/internal/mail"
)

// Mailto returns a new draft from the account identity, addressed as a
// mailto: link says (RFC 6068): the recipients in its path and "to", plus
// its "cc", "subject" and "body". Other fields, such as "bcc" or headers, are
// ignored. The errors are written to be shown to the user as they are.
func Mailto(from mail.Address, link string) (mail.Draft, error) {
	u, err := url.Parse(link)
	if err != nil || !strings.EqualFold(u.Scheme, "mailto") {
		return mail.Draft{}, fmt.Errorf("not a mailto link: %q", link)
	}
	to, err := url.PathUnescape(u.Opaque)
	if err != nil {
		return mail.Draft{}, fmt.Errorf("invalid mailto link %q: %w", link, err)
	}
	q := u.Query()
	f := Fields{
		To:      joinNonEmpty(append([]string{to}, q["to"]...)),
		Cc:      joinNonEmpty(q["cc"]),
		Subject: q.Get("subject"),
		Body:    q.Get("body"),
	}
	return f.DraftForSave(New(from))
}

func joinNonEmpty(parts []string) string {
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}
