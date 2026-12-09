package compose

import (
	"reflect"
	"testing"

	"github.com/dkouvdis/dk-email/internal/mail"
)

func TestMailto(t *testing.T) {
	me := mail.Address{Email: "me@example.com"}

	d, err := Mailto(me, "mailto:a@example.com,%22Bo%20B%22%20%3Cb@example.com%3E?to=c@example.com&cc=d@example.com&bcc=x@example.com&subject=Hi%20there&body=Line%201%0D%0ALine%202")

	if err != nil {
		t.Fatal(err)
	}
	want := mail.Draft{
		From:    me,
		To:      []mail.Address{{Email: "a@example.com"}, {Name: "Bo B", Email: "b@example.com"}, {Email: "c@example.com"}},
		Cc:      []mail.Address{{Email: "d@example.com"}},
		Subject: "Hi there",
		Body:    "Line 1\nLine 2",
	}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("draft = %+v\nwant %+v", d, want)
	}
}

func TestMailto_NoRecipientIsAnEmptyDraft(t *testing.T) {
	d, err := Mailto(mail.Address{Email: "me@example.com"}, "mailto:?subject=x")

	if err != nil || len(d.To) != 0 || d.Subject != "x" {
		t.Errorf("draft = %+v, err %v", d, err)
	}
}

func TestMailto_Errors(t *testing.T) {
	for _, link := range []string{"https://a.example", "mailto:not an address@@", "mailto:%zz"} {
		if _, err := Mailto(mail.Address{}, link); err == nil {
			t.Errorf("Mailto(%q) = nil error", link)
		}
	}
}
