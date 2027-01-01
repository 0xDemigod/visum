package wire

import "testing"

func TestHTMLToText(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{"reported invoice", `<html><head><title>Invoice</title><xml><o:PixelsPerInch>96</o:PixelsPerInch></xml></head><body>
<!-- a > b -->
<!--[if mso]><p>Only for Outlook</p><![endif]-->
<table><tr><td>Total</td><td>42</td><td>EUR</td></tr></table><p>A sentence that the
sender wrapped.</p></body></html>`, "Total 42 EUR\nA sentence that the sender wrapped."},
		{"rows and cells", `<TABLE><TR><TH>Item</TH><TH>Amount</TH></TR>
<TR><TD>Total</TD><TD>42 EUR</TD></TR></TABLE>`, "Item Amount\nTotal 42 EUR"},
		{"hidden blocks", `<head><title>Heading</title><xml>Settings</xml></head><title>Title</title><style>body{color:red}</style><script>hidden()</script><p>Visible</p>`, "Visible"},
		{"comments", `<p>One<!-- a > b --> two<!--[if mso]><p>Hidden</p><![endif]--> three</p>`, "One two three"},
		{"source whitespace", "<p>A sentence that the\r\n\tsender wrapped.</p>", "A sentence that the sender wrapped."},
		{"inline tag", `<p>un<b>brok</b>en &lt;literal&gt; &amp; visible</p>`, "unbroken <literal> & visible"},
		{"preformatted", "<pre>first\n  second\tcolumn\n\nlast &lt;tag&gt;</pre>", "first\n  second\tcolumn\n\nlast <tag>"},
		{"alternative text", `<p>Before<img alt='Sales &amp; cost' src="logo.png">after</p>`, "Before Sales & cost after"},
		{"quoted greater than", `<p><img alt="42 > 21" src="chart.png"></p>`, "42 > 21"},
		{"outgoing plain body", `<p>Hello,<br>see you.</p>`, "Hello,\nsee you."},
		{"nested cell blocks", `<table><tr><td><p>Total</p></td><td><div>42<br>EUR</div></td></tr><tr><td>Other</td><td>17 EUR</td></tr></table>`, "Total 42 EUR\nOther 17 EUR"},
		{"implicit head close", `<html><head><title>Invoice</title><body><p>Actual body</p></body></html>`, "Actual body"},
		{"one entity decode", `<p>x&amp;lt;y &#1; z</p>`, "x&lt;y z"},
		{"adjacent paragraphs", `<p>First</p><p>Second</p>`, "First\nSecond"},
		{"break and source newline", "<p>Hello,<br>\nsee you.</p>", "Hello,\nsee you."},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := HTMLToText(tc.source); got != tc.want {
				t.Errorf("HTMLToText = %q, want %q", got, tc.want)
			}
		})
	}
}
