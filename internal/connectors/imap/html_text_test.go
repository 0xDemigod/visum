package imap

import (
	"testing"
	"time"
)

func TestHTMLMailText(t *testing.T) {
	const source = "<head><title>Hidden</title></head><!-- a > b --><!--[if mso]>Hidden<![endif]--><table><tr><td>Total</td><td>42 EUR</td></tr></table><p>A wrapped\nsentence.</p><img alt=\"Chart\">"
	const want = "Total 42 EUR\nA wrapped sentence.\nChart"
	raw := []byte("From: sender@example.test\r\nTo: recipient@example.test\r\nSubject: Example\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" + source)
	msg, err := ParseMessage("INBOX:1", raw, nil, []string{"recipient@example.test"}, "", time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if msg.Body != want {
		t.Errorf("message body = %q, want %q", msg.Body, want)
	}
	if got := HTMLToText("<p>Hello,<br>see you.</p>"); got != "Hello,\nsee you." {
		t.Errorf("outgoing plain body = %q", got)
	}
}
