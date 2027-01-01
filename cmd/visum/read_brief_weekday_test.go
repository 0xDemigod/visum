package main

import (
	"strings"
	"testing"

	"github.com/human-in-command/visum/internal/core"
	"github.com/human-in-command/visum/internal/store"
)

func TestBriefMeetingWeekday(t *testing.T) {
	start := "2027-01-02T00:30:00+01:00"
	for _, tc := range []struct{ lang, want string }{
		{core.LangEnglish, "Saturday 02/01 00:30"},
		{core.LangFrench, "Samedi 02/01 00:30"},
	} {
		tr := mustCmdTranslator(t, tc.lang)
		result := store.BriefMeetingResult{Event: store.BriefMeetingEventLine{StartLocal: &start}}
		native := nativeRead{rt: runtimeConfig{tr: tr}}
		if line := briefMeetingScreen(result, native)[0]; !strings.Contains(line, tc.want) {
			t.Errorf("meeting: got %q, want %q", line, tc.want)
		}
		about := store.AboutResult{Meetings: []store.AboutMeeting{{StartLocal: &start}}}
		if lines := briefAboutScreenRest(nil, about, tr); !strings.Contains(strings.Join(lines, "\n"), tc.want) {
			t.Errorf("about: got %q, want %q", lines, tc.want)
		}
	}
}
