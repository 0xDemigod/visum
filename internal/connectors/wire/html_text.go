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

type htmlTextCell struct {
	table int
	start int
}

type htmlPlainText struct {
	out        strings.Builder
	space      bool
	lines      int
	pre        bool
	tableDepth int
	cells      []htmlTextCell
}

type htmlTextReader struct {
	text       htmlPlainText
	inHead     bool
	missingEnd map[string]bool
}

func HTMLToText(source string) string {
	reader := htmlTextReader{missingEnd: map[string]bool{}}
	for source != "" {
		source = reader.consume(source)
	}
	return strings.TrimSpace(reader.text.out.String())
}

func (r *htmlTextReader) write(source string) {
	if !r.inHead {
		r.text.write(source)
	}
}

func (r *htmlTextReader) consume(source string) string {
	i := strings.IndexByte(source, '<')
	if i < 0 {
		r.write(source)
		return ""
	}
	r.write(source[:i])
	source = source[i:]
	if strings.HasPrefix(source, "<!--") {
		return r.skipComment(source)
	}
	tag, n := readHTMLTextTag(source)
	if n == 0 {
		r.write("<")
		return source[1:]
	}
	return r.consumeTag(source[n:], tag)
}

func (r *htmlTextReader) skipComment(source string) string {
	if !r.missingEnd["comment"] {
		if end := strings.Index(source[4:], "-->"); end >= 0 {
			return source[end+7:]
		}
		r.missingEnd["comment"] = true
	}
	source = source[4:]
	if end := strings.IndexAny(source, "<>"); end >= 0 {
		if source[end] == '>' {
			end++
		}
		return source[end:]
	}
	return source
}

func (r *htmlTextReader) skipBlock(source, name string) string {
	if !r.missingEnd[name] {
		if rest, ok := skipHTMLTextBlock(source, name); ok {
			return rest
		}
		r.missingEnd[name] = true
	}
	return source
}

func (r *htmlTextReader) consumeTag(source string, tag htmlTextTag) string {
	switch {
	case tag.name == "head":
		r.inHead = !tag.closing
	case tag.name == "body" && !tag.closing:
		r.inHead = false
	case !tag.closing && (tag.name == "script" || tag.name == "style" || tag.name == "title"):
		return r.skipBlock(source, tag.name)
	case r.inHead && !tag.closing && (tag.name == "p" || tag.name == "div" || tag.name == "table"):
		r.inHead = false
		r.text.tag(tag)
	case !r.inHead:
		r.text.tag(tag)
	}
	return source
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
	valueStart, unquoted := false, false
	for i := start; i < len(source); i++ {
		c := source[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch {
		case c == '>':
			return i
		case c == '<':
			return -1
		case htmlTextSpace(c):
			unquoted = false
		case unquoted:
			continue
		case valueStart:
			valueStart = false
			if c == '\'' || c == '"' {
				quote = c
			} else {
				unquoted = true
			}
		case c == '=':
			valueStart = true
		}
	}
	return -1
}

func skipHTMLTextBlock(source, name string) (string, bool) {
	for source != "" {
		i := strings.Index(source, "</")
		if i < 0 {
			break
		}
		tag, n := readHTMLTextTag(source[i:])
		if n > 0 && tag.closing && tag.name == name {
			return source[i+n:], true
		}
		source = source[i+2:]
	}
	return "", false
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
		t.line(min(2, t.lines+1))
	case "td", "th":
		t.finishCell()
		if !tag.closing {
			t.cells = append(t.cells, htmlTextCell{t.tableDepth, t.out.Len()})
			t.space = true
		}
	case "tr":
		t.finishCell()
		t.line(1)
	case "table":
		if tag.closing {
			t.finishCell()
			t.tableDepth = max(0, t.tableDepth-1)
		}
		t.line(1)
		if !tag.closing {
			t.tableDepth++
		}
	case "p", "li", "ul", "ol", "div", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6", "hr":
		t.line(1)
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

func (t *htmlPlainText) finishCell() {
	n := len(t.cells)
	if n == 0 || t.cells[n-1].table != t.tableDepth {
		return
	}
	if t.out.Len() > t.cells[n-1].start {
		t.lines = 0
		t.space = true
	}
	t.cells = t.cells[:n-1]
}

func (t *htmlPlainText) line(n int) {
	if n := len(t.cells); n > 0 && t.out.Len() == t.cells[n-1].start {
		return
	}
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
