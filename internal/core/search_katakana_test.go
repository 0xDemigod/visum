package core

import (
	"strings"
	"testing"
)

func TestKatakanaWidthSearch(t *testing.T) {
	full := "プロジェクト"
	half := "ﾌﾟﾛｼﾞｪｸﾄ"
	decomposed := "フ\u309aロシ\u3099ェクト"
	const segmented = "プ ロ ジ ェ ク ト"
	const lexical = `"プ ロ" OR "ロ ジ" OR "ジ ェ" OR "ェ ク" OR "ク ト"`

	for _, query := range []string{full, half, decomposed} {
		if got := SegmentCJKForFTS(query); got != segmented {
			t.Errorf("SegmentCJKForFTS(%q) = %q, want %q", query, got, segmented)
		}
		if got, err := FTSQuery(query); err != nil || got != `"`+segmented+`"` {
			t.Errorf("FTSQuery(%q) = %q, %v", query, got, err)
		}
		if got := LexicalQuery(UsefulWords(query)); got != lexical {
			t.Errorf("LexicalQuery(UsefulWords(%q)) = %q, want %q", query, got, lexical)
		}
		weights := map[string]float64{}
		for _, word := range UsefulWords(query) {
			weights[word] = 1
		}
		weighted := NewWeightedWords(weights, false)
		for _, original := range []string{full, half, decomposed} {
			body := "今日 " + original + " の件"
			if got := weighted.Part(body); got != 1 {
				t.Errorf("query %q in %q: Part = %v, want 1", query, body, got)
			}
			if !MatchesAllFTSWords(body, "", query) || !MatchesAllFTSWords("", body, query) {
				t.Errorf("MatchesAllFTSWords(%q, %q) = false", body, query)
			}
			want := "今日 [" + original + "] の件"
			if got := MessageSearchExcerpt(body, query); got != want {
				t.Errorf("MessageSearchExcerpt(%q, %q) = %q, want %q", body, query, got, want)
			}
			if got := MessageSearchExcerpt(strings.Repeat("before ", 40)+body, query); !strings.Contains(got, "["+original+"]") || !strings.HasPrefix(got, "…") {
				t.Errorf("windowed excerpt (%q, %q) = %q", body, query, got)
			}
		}
	}
	if got := SegmentCJKForFTS("API ｶﾞｯﾂ ﾊﾟﾝ"); got != "API ガ ッ ツ パ ン" {
		t.Errorf("mixed text = %q", got)
	}
	if got := NewWeightedWords(map[string]float64{half: 1}, false).Part(full); got != 1 {
		t.Errorf("half-width weight against a full-width text = %v", got)
	}
	if got := MessageSearchExcerpt("ﾊﾟﾝ API", "API"); got != "ﾊﾟﾝ [API]" {
		t.Errorf("highlight after a voiced pair = %q", got)
	}
	if MatchesAllFTSWords("", "ハン", "ﾊﾟﾝ") || NewWeightedWords(map[string]float64{"ﾊﾟﾝ": 1}, false).Part("ハン") != 0 {
		t.Error("unvoiced Katakana matched a voiced query")
	}
}

func TestKatakanaWidthKeepsShortNote(t *testing.T) {
	spellings := []string{"ﾊﾟｰﾂ", "パーツ", "ハ\u309aーツ"}
	for _, text := range spellings {
		note, ok := NoteDocument(1, "", text)
		if !ok || note.Text != text {
			t.Fatalf("short note %q lost or changed: %q", text, note.Text)
		}
		for _, query := range spellings {
			words := NewWeightedWords(map[string]float64{query: 1}, false)
			if words.Part(note.Text) != 1 {
				t.Errorf("%q did not find %q", query, text)
			}
		}
	}
	for _, text := range []string{"ﾊﾟﾝ", "パン", "テスト", "合同", "abcde"} {
		if _, ok := NoteDocument(1, "", text); ok {
			t.Errorf("note %q below the useful text threshold was indexed", text)
		}
	}
}

func TestFoldKatakana(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"ｦｧｨｩｪｫｬｭｮｯｰｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ", "ヲァィゥェォャュョッーアイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワン"},
		{"ｳﾞ ｶﾞｷﾞｸﾞｹﾞｺﾞ ｻﾞｼﾞｽﾞｾﾞｿﾞ ﾀﾞﾁﾞﾂﾞﾃﾞﾄﾞ ﾊﾞﾋﾞﾌﾞﾍﾞﾎﾞ ﾊﾟﾋﾟﾌﾟﾍﾟﾎﾟ ﾜﾞｦﾞ", "ヴ ガギグゲゴ ザジズゼゾ ダヂヅデド バビブベボ パピプペポ ヷヺ"},
		{"カﾞ フ\u309a ヰ\u3099 ヱ\u3099 ヽ\u3099", "ガ プ ヸ ヹ ヾ"},
		{"ｱﾞ ﾞﾟ", "ア\u3099 \u3099\u309a"},
		{"Café Ａ① ひらがな 中文", "Café Ａ① ひらがな 中文"},
	} {
		if got := foldKatakana(c.text); got != c.want {
			t.Errorf("foldKatakana(%q) = %q, want %q", c.text, got, c.want)
		}
		if got := foldKatakana(c.want); got != c.want {
			t.Errorf("foldKatakana(%q) = %q, want unchanged", c.want, got)
		}
	}
}
