package core

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func stepsFixture(t *testing.T, fields map[string]string) []byte {
	t.Helper()
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(e5FixtureTokenizerJSON), &raw); err != nil {
		t.Fatal(err)
	}
	for field, value := range fields {
		if value == "" {
			delete(raw, field)
		} else {
			raw[field] = json.RawMessage(value)
		}
	}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestTokenizerRejectsUnsupportedSteps(t *testing.T) {
	cases := []struct{ name, field, step, unknown string }{
		{"bert-normalizer", "normalizer", `{"type":"BertNormalizer"}`, "BertNormalizer"},
		{"nfkc", "normalizer", `{"type":"NFKC"}`, "NFKC"},
		{"normalizer", "normalizer", `{"type":"Nonsense"}`, "Nonsense"},
		{"nested-normalizer", "normalizer", `{"type":"Sequence","normalizers":[{"type":"Lowercase"},{"type":"Sequence","normalizers":[{"type":"Nonsense"}]}]}`, "Nonsense"},
		{"pretokenizer", "pre_tokenizer", `{"type":"Whitespace"}`, "Whitespace"},
		{"nested-pretokenizer", "pre_tokenizer", `{"type":"Sequence","pretokenizers":[{"type":"WhitespaceSplit"},{"type":"Sequence","pretokenizers":[{"type":"Nonsense"}]}]}`, "Nonsense"},
		{"postprocessor", "post_processor", `{"type":"Nonsense"}`, "Nonsense"},
		{"postprocessor-sequence", "post_processor", `{"type":"Sequence","processors":[]}`, "Sequence"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := stepsFixture(t, map[string]string{tc.field: tc.step})
			_, err := ParseTokenizerJSON(data)
			if !errors.Is(err, ErrInvalidTokenizer) || !strings.Contains(err.Error(), tc.unknown) {
				t.Errorf("error = %v, want ErrInvalidTokenizer naming %s", err, tc.unknown)
			}
		})
	}
}

func TestTokenizerOptionalSteps(t *testing.T) {
	for _, step := range []string{"", "null"} {
		data := stepsFixture(t, map[string]string{
			"normalizer": step, "pre_tokenizer": step, "post_processor": step,
		})
		if _, err := ParseTokenizerJSON(data); err != nil {
			t.Errorf("optional step %q: %v", step, err)
		}
	}
}

func TestTokenizerStepPieces(t *testing.T) {
	cases := []struct {
		name, norm, pre, text string
		want                  []string
	}{
		{"replace-text", `{"type":"Replace","pattern":{"String":"a"},"content":"b"}`, "null", "a a", []string{"b b"}},
		{"replace-regex", `{"type":"Replace","pattern":{"Regex":" {2,}"},"content":" "}`, "null", "hello   world", []string{"hello world"}},
		{"nested-sequence", `{"type":"Sequence","normalizers":[{"type":"Lowercase"},{"type":"Sequence","normalizers":[{"type":"Replace","pattern":{"String":"_"},"content":" "}]}]}`, `{"type":"Sequence","pretokenizers":[{"type":"WhitespaceSplit"},{"type":"Sequence","pretokenizers":[{"type":"Metaspace"}]}]}`, "HELLO__WORLD", []string{"▁hello", "▁world"}},
		{"spaces", "null", `{"type":"Metaspace"}`, "hello  world", []string{"▁hello", "▁", "▁world"}},
		{"prefix-false", "null", `{"type":"Metaspace","add_prefix_space":false}`, "a b", []string{"a", "▁b"}},
		{"prepend-never", "null", `{"type":"Metaspace","prepend_scheme":"never"}`, "é b", []string{"é", "▁b"}},
		{"leading-marker", "null", `{"type":"Metaspace"}`, "▁a b", []string{"▁a", "▁b"}},
		{"punctuation", "null", `{"type":"BertPreTokenizer"}`, "!é,a?", []string{"!", "é", ",", "a", "?"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := stepsFixture(t, map[string]string{"normalizer": tc.norm, "pre_tokenizer": tc.pre})
			tok, err := ParseTokenizerJSON(data)
			if err != nil {
				t.Fatal(err)
			}
			normalized := tc.text
			for _, step := range tok.normalizers {
				normalized = step.apply(normalized)
			}
			pieces := []string{normalized}
			for _, step := range tok.preToks {
				pieces = step.split(pieces)
			}
			if !reflect.DeepEqual(pieces, tc.want) {
				t.Errorf("pieces = %v, want %v", pieces, tc.want)
			}
		})
	}
}

func TestTokenizerInstalledModelSteps(t *testing.T) {
	trie := make([]uint32, 66)
	trie[0] = 1 << 10
	trie[64] = uint32('A') | (1 << 8) | (1 << 10)
	buf := make([]byte, 4+len(trie)*4+2)
	binary.LittleEndian.PutUint32(buf[:4], uint32(len(trie)*4))
	for i, u := range trie {
		binary.LittleEndian.PutUint32(buf[4+4*i:8+4*i], u)
	}
	buf[4+len(trie)*4] = 'a'
	precompiled := base64.StdEncoding.EncodeToString(buf)
	cases := []struct {
		name   string
		fields map[string]string
		text   string
		want   []int64
	}{
		{"e5", map[string]string{"normalizer": `{"type":"Sequence","normalizers":[{"type":"Precompiled","precompiled_charsmap":"` + precompiled + `"},{"type":"Replace","pattern":{"Regex":" {2,}"},"content":" "}]}`}, "passAge   hello", []int64{0, 6, 8, 2}},
		{"minilm", map[string]string{"normalizer": "null", "pre_tokenizer": `{"type":"Sequence","pretokenizers":[{"type":"WhitespaceSplit"},{"type":"Metaspace","replacement":"▁","add_prefix_space":true}]}`}, "hello\tworld", []int64{0, 8, 11, 2}},
		{"no-prefix", map[string]string{"pre_tokenizer": `{"type":"Metaspace","add_prefix_space":false}`, "model": `{"type":"WordPiece","unk_token":"<unk>","vocab":{"<unk>":3,"a":8,"▁b":11}}`}, "a b", []int64{0, 8, 11, 2}},
		{"added-only-special", map[string]string{"post_processor": `{"type":"TemplateProcessing","single":[{"SpecialToken":{"id":"<s>"}},{"Sequence":{"id":"A"}},{"SpecialToken":{"id":"</s>"}}]}`}, "hello", []int64{0, 8, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tok, err := ParseTokenizerJSON(stepsFixture(t, tc.fields))
			if err != nil {
				t.Fatal(err)
			}
			if got := tok.Encode(tc.text, DefaultMaxTokens); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ids = %v, want %v", got, tc.want)
			}
		})
	}
}
