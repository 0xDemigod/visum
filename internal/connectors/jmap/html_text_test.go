package jmap

import "testing"

func TestHTMLMailText(t *testing.T) {
	const source = "<head><title>Hidden</title></head><!-- a > b --><!--[if mso]>Hidden<![endif]--><table><tr><td>Total</td><td>42 EUR</td></tr></table><p>A wrapped\nsentence.</p><img alt=\"Chart\"><style><table><tr><td><p>Hello,</p><p>Your order has shipped.<br>See you.</p></td></tr></table>"
	const want = "Total 42 EUR\nA wrapped sentence.\nChart\nHello,\nYour order has shipped.\nSee you."
	msg := jmapEmail{
		HTMLBody:   []jmapBodyPart{{PartID: "html", Type: "text/html"}},
		BodyValues: map[string]jmapBodyValue{"html": {Value: source}},
	}
	if got := extractBody(msg); got != want {
		t.Errorf("message body = %q, want %q", got, want)
	}
	draft := buildDraftObject(draftSpec{htmlBody: "<p>Hello,<br>see you.</p>"}, nil)
	plain := draft["bodyValues"].(map[string]any)["text"].(map[string]any)["value"]
	if plain != "Hello,\nsee you." {
		t.Errorf("outgoing plain body = %q", plain)
	}
}
