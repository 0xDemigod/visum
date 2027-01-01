package wire

import (
	"strings"
	"testing"
)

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
		{"extra quote in table cell", `<table><tr><td style="a"">Hello</td><td style="b">World</td></tr></table>`, "Hello World"},
		{"apostrophe in unquoted attribute", `<a title=it's>Visible</a>`, "Visible"},
		{"equals in unquoted attribute", `<a title=one='two>Visible</a>`, "Visible"},
		{"spaces before quoted value", "<p><img alt = \t\n'42 > 21' src=chart.png></p>", "42 > 21"},
		{"trailing preformatted newline", "<pre>text\n</pre>", "text"},
		{"preformatted outer whitespace", "<pre>\n  first\n  second \n</pre>", "first\n  second"},
		{"outgoing plain body", `<p>Hello,<br>see you.</p>`, "Hello,\nsee you."},
		{"nested cell blocks", `<table><tr><td><p>Total</p></td><td><div>42<br>EUR</div></td></tr><tr><td>Other</td><td>17 EUR</td></tr></table>`, "Total 42\nEUR\nOther 17 EUR"},
		{"layout cell", `<table><tr><td><p>Hello,</p><p>Your order has shipped.<br>See you.</p></td></tr></table>`, "Hello,\nYour order has shipped.\nSee you."},
		{"cell edges", `<table><tr><td><p>Total</p></td><td><div>42</div></td></tr></table>`, "Total 42"},
		{"cell row edges", `<table><tr><td>First</td></tr><tr><td></td><td><div>Second</div></td></tr></table>`, "First\nSecond"},
		{"nested table", `<table><tr><td><p>Header</p><table><tr><td>A</td><td>B</td></tr><tr><td>C</td><td>D</td></tr></table><p>Footer</p><p>More</p></td><td>42</td></tr><tr><td>Next</td><td>17</td></tr></table>`, "Header\nA B\nC D\nFooter\nMore 42\nNext 17"},
		{"nested table at cell edges", `<table><tr><td>First</td><td><table><tr><td>A</td><td>B</td></tr><tr><td>C</td><td>D</td></tr></table></td><td>Last</td></tr></table>`, "First A B\nC D Last"},
		{"implicit cell close", `<table><tr><td><p>Total</p><td><p>42</p><tr><td>Next</td><td>17</td></tr></table>`, "Total 42\nNext 17"},
		{"unclosed style", `<p>Before</p><STYLE><p>After</p>`, "Before\nAfter"},
		{"unclosed title", `<p>Before</p><title><p>After</p>`, "Before\nAfter"},
		{"unclosed script", `<p>Before</p><script><p>After</p>`, "Before\nAfter"},
		{"unclosed comment", `<p>Before</p><!-- unclosed ><p>After</p>`, "Before\nAfter"},
		{"unclosed comment without angle", `<p>Before</p><!-- unclosed <p>After</p>`, "Before\nAfter"},
		{"unclosed style text", `<style>Visible`, "Visible"},
		{"unclosed title text", `<title>Visible`, "Visible"},
		{"unclosed comment text", `<!--Visible`, "Visible"},
		{"closed then unclosed", `<style>Hidden</style><!--Hidden--><title>Hidden</title><style><title><!--><p>Visible</p>`, "Visible"},
		{"unclosed head paragraph", `<head><title>Invoice</title><p>Actual body</p>`, "Actual body"},
		{"unclosed head div", `<head><title>Invoice</title><div>Actual body</div>`, "Actual body"},
		{"unclosed head table", `<head><title>Invoice</title><table><tr><td>Actual</td><td>body</td></tr></table>`, "Actual body"},
		{"unclosed head and title", `<head><title>Invoice<p>Actual body</p>`, "Actual body"},
		{"many unclosed blocks", strings.Repeat("<style><title><script><!--", 4096) + "<p>Visible</p>", "Visible"},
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

func BenchmarkHTMLToTextUnclosedBlocks(b *testing.B) {
	for _, tc := range []struct {
		name string
		n    int
	}{
		{"1024", 1024},
		{"4096", 4096},
		{"16384", 16384},
	} {
		b.Run(tc.name, func(b *testing.B) {
			source := strings.Repeat("<style><title><script><!--", tc.n) + "<p>Visible</p>"
			b.SetBytes(int64(len(source)))
			for i := 0; i < b.N; i++ {
				HTMLToText(source)
			}
		})
	}
}
