package wire

import (
	"strings"

	"github.com/human-in-command/visum/internal/core"
)

type htmlTextTag struct {
	name    string
	attrs   string
	closing bool
}

type htmlPlainText struct {
	out    strings.Builder
	space  bool
	lines  int
	pre    bool
	inCell bool
}

func HTMLToText(source string) string {
	var text htmlPlainText
	inHead := false
	for source != "" {
		i := strings.IndexByte(source, '<')
		if i < 0 {
			if !inHead {
				text.write(source)
			}
			break
		}
		if !inHead {
			text.write(source[:i])
		}
		source = source[i:]
		if strings.HasPrefix(source, "<!--") {
			end := strings.Index(source[4:], "-->")
			if end < 0 {
				break
			}
			source = source[end+7:]
			continue
		}
		tag, n := readHTMLTextTag(source)
		if n == 0 {
			if !inHead {
				text.write("<")
			}
			source = source[1:]
			continue
		}
		source = source[n:]
		switch {
		case tag.name == "head":
			inHead = !tag.closing
		case tag.name == "body" && !tag.closing:
			inHead = false
		case !tag.closing && (tag.name == "script" || tag.name == "style" || tag.name == "title"):
			source = skipHTMLTextBlock(source, tag.name)
		case !inHead:
			text.tag(tag)
		}
	}
	return text.out.String()
}

func htmlTextSpace(c byte) bool {
	return strings.ContainsRune(" \t\r\n\f", rune(c))
}

func htmlTextLetter(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func htmlTextNameChar(c byte) bool {
	return htmlTextLetter(c) || c >= '0' && c <= '9' || c == ':' || c == '-' || c == '_'
}

func readHTMLTextTag(source string) (htmlTextTag, int) {
	var tag htmlTextTag
	if len(source) < 2 || source[0] != '<' {
		return tag, 0
	}
	start := 1
	if source[start] == '/' {
		tag.closing = true
		start++
	}
	if start >= len(source) {
		return tag, 0
	}
	i := start
	if source[i] == '!' || source[i] == '?' {
		end := htmlTextTagEnd(source, i+1)
		if end < 0 {
			return tag, 0
		}
		return tag, end + 1
	}
	if !htmlTextLetter(source[i]) {
		return tag, 0
	}
	for i < len(source) && !htmlTextSpace(source[i]) && source[i] != '/' && source[i] != '>' {
		c := source[i]
		if !htmlTextNameChar(c) {
			return tag, 0
		}
		i++
	}
	end := htmlTextTagEnd(source, i)
	if end < 0 {
		return tag, 0
	}
	tag.name = strings.ToLower(source[start:i])
	tag.attrs = source[i:end]
	return tag, end + 1
}

func htmlTextTagEnd(source string, start int) int {
	var quote byte
	for i := start; i < len(source); i++ {
		c := source[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '>':
			return i
		case '<':
			return -1
		}
	}
	return -1
}

func skipHTMLTextBlock(source, name string) string {
	for source != "" {
		i := strings.Index(source, "</")
		if i < 0 {
			break
		}
		tag, n := readHTMLTextTag(source[i:])
		if n > 0 && tag.closing && tag.name == name {
			return source[i+n:]
		}
		source = source[i+2:]
	}
	return ""
}

func htmlTextImageAlt(attrs string) string {
	for attrs != "" {
		attrs = strings.TrimLeft(attrs, " \t\r\n\f/")
		if attrs == "" {
			break
		}
		end := strings.IndexAny(attrs, " \t\r\n\f=")
		if end < 0 {
			break
		}
		name := attrs[:end]
		attrs = strings.TrimLeft(attrs[end:], " \t\r\n\f")
		if attrs == "" || attrs[0] != '=' {
			continue
		}
		attrs = strings.TrimLeft(attrs[1:], " \t\r\n\f")
		value, rest := htmlTextAttributeValue(attrs)
		if strings.EqualFold(name, "alt") {
			return value
		}
		attrs = rest
	}
	return ""
}

func htmlTextAttributeValue(attrs string) (string, string) {
	if attrs == "" {
		return "", ""
	}
	if attrs[0] == '\'' || attrs[0] == '"' {
		end := strings.IndexByte(attrs[1:], attrs[0])
		if end < 0 {
			return attrs[1:], ""
		}
		return attrs[1 : end+1], attrs[end+2:]
	}
	end := strings.IndexAny(attrs, " \t\r\n\f")
	if end < 0 {
		return attrs, ""
	}
	return attrs[:end], attrs[end:]
}

func (t *htmlPlainText) tag(tag htmlTextTag) {
	switch tag.name {
	case "br":
		if t.inCell {
			t.space = true
		} else {
			t.line(min(2, t.lines+1))
		}
	case "td", "th":
		t.inCell = !tag.closing
		t.space = true
	case "tr", "table":
		t.inCell = false
		t.line(1)
	case "p", "li", "ul", "ol", "div", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6", "hr":
		if t.inCell {
			t.space = true
		} else {
			t.line(1)
		}
	case "pre":
		t.line(1)
		t.pre = !tag.closing
	case "img":
		if alt := htmlTextImageAlt(tag.attrs); !tag.closing && strings.TrimSpace(alt) != "" {
			t.space = true
			t.write(alt)
			t.space = true
		}
	}
}

func (t *htmlPlainText) line(n int) {
	t.lines = max(n, t.lines)
	t.space = false
}

func (t *htmlPlainText) flush() {
	if t.lines == 0 && !t.space {
		return
	}
	if t.out.Len() > 0 {
		s := t.out.String()
		if t.lines > 0 {
			existing := 0
			for i := len(s) - 1; i >= 0 && s[i] == '\n' && existing < t.lines; i-- {
				existing++
			}
			for i := existing; i < t.lines; i++ {
				t.out.WriteByte('\n')
			}
		} else if t.space && !htmlTextSpace(s[len(s)-1]) {
			t.out.WriteByte(' ')
		}
	}
	t.lines = 0
	t.space = false
}

func (t *htmlPlainText) write(source string) {
	source = core.UnescapeHTML(source)
	if source == "" {
		return
	}
	if t.pre {
		t.flush()
		t.out.WriteString(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(source))
		return
	}
	for _, r := range source {
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == '\f' || r == '\u00a0' {
			t.space = true
			continue
		}
		t.flush()
		t.out.WriteRune(r)
	}
}
