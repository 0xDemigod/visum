package gmail

import "testing"

func TestHTMLMailText(t *testing.T) {
	const source = "<head><title>Hidden</title></head><!-- a > b --><!--[if mso]>Hidden<![endif]--><table><tr><td>Total</td><td>42 EUR</td></tr></table><p>A wrapped\nsentence.</p><img alt=\"Chart\">"
	const want = "Total 42 EUR\nA wrapped sentence.\nChart"
	part := textPart("html", "text/html", source)
	body, _, _, err := bodyAndFiles(&part, nil)
	if err != nil {
		t.Fatal(err)
	}
	if body != want {
		t.Errorf("message body = %q, want %q", body, want)
	}
	if got := htmlToPlainText("<p>Hello,<br>see you.</p>"); got != "Hello,\nsee you." {
		t.Errorf("outgoing plain body = %q", got)
	}
}
