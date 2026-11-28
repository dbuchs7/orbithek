package extcal

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestACalendarOfManyOldRepeatingEntriesIsReadWithinItsWork: one entry
// that repeats every day since 1970 is walked from its start to the
// window, about twenty thousand days. A calendar may hold twenty thousand
// such entries, and walking each would be hundreds of millions of steps
// for one reading. A reading has a budget in all (maxWork): the entries
// it reaches are expanded, the others are shown at their start only, and
// the reading ends in a time that does not grow with what the calendar
// asks for.
func TestACalendarOfManyOldRepeatingEntriesIsReadWithinItsWork(t *testing.T) {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\n")
	const entries = 5000
	for i := range entries {
		fmt.Fprintf(&b, "BEGIN:VEVENT\r\nUID:e%d\r\nSUMMARY:Daily %d\r\nDTSTART:19700101T080000Z\r\nDTEND:19700101T081500Z\r\nRRULE:FREQ=DAILY\r\nEND:VEVENT\r\n", i, i)
	}
	b.WriteString("END:VCALENDAR\r\n")
	cal, err := Parse([]byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 7)
	began := time.Now()
	events := cal.Events(from, to, time.UTC)
	took := time.Since(began)

	// Each expanded entry costs about 2 × 20 800 steps to reach the
	// window, so the budget reaches some seventy entries, each with seven
	// days in the window; the rest are not in it at all, their start being
	// in 1970.
	walked := maxWork / (2 * 20800)
	if len(events) < 7*(walked-2) || len(events) > 7*(walked+2) {
		t.Errorf("%d occurrences in the window, want those of about %d entries", len(events), walked)
	}
	// Well under a second as built; the race detector makes it several
	// times slower. Without the budget it is minutes.
	if took > 30*time.Second {
		t.Errorf("reading took %s", took)
	}

	// A calendar within its work is read whole.
	small, err := Parse([]byte("BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:one\r\nSUMMARY:Standup\r\nDTSTART:20200101T080000Z\r\nRRULE:FREQ=DAILY\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := len(small.Events(from, to, time.UTC)); got != 7 {
		t.Errorf("an ordinary repeating entry shows %d of 7 days", got)
	}
}
