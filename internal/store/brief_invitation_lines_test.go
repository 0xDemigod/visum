package store

import (
	"strings"
	"testing"
	"time"

	"github.com/human-in-command/visum/internal/core"
)

func TestBriefInvitationLines(t *testing.T) {
	events := make([]core.AgendaEvent, core.ViewShortList+2)
	for i := range events {
		events[i].StartISO = "2027-01-01T23:30:00Z"
	}
	loc := time.FixedZone("UTC+1", 3600)
	for _, tc := range []struct{ lang, day, more string }{
		{core.LangEnglish, "Saturday 02/01 00:30", "and 2 more invitations without an answer"},
		{core.LangFrench, "Samedi 02/01 00:30", "et 2 autres invitations sans réponse"},
	} {
		tr, err := core.NewTranslator(tc.lang)
		if err != nil {
			t.Fatal(err)
		}
		lines := briefInvitationLines(events, loc, tr)
		if len(lines) != core.ViewShortList+1 || !strings.Contains(lines[0], tc.day) || lines[core.ViewShortList] != tc.more {
			t.Errorf("%s: unexpected invitation lines: %q", tc.lang, lines)
		}
		if got := briefInvitationLines(events[:core.ViewShortList], loc, tr); len(got) != core.ViewShortList {
			t.Errorf("%s: unexpected count at cutoff: %q", tc.lang, got)
		}
	}
}
