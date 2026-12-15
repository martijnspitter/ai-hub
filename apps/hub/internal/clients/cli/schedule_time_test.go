package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A fixed clock and zone: Wednesday 16 December 2026, 14:00 in Amsterdam (UTC+1).
var (
	amsterdam = time.FixedZone("CET", 3600)
	clockNow  = time.Date(2026, time.December, 16, 14, 0, 0, 0, amsterdam)
)

func TestParseAtReadsTimesInTheLocalZone(t *testing.T) {
	t.Parallel()
	at := func(y int, m time.Month, d, h, min int) time.Time { return time.Date(y, m, d, h, min, 0, 0, amsterdam) }
	for _, tc := range []struct {
		in   string
		want time.Time
		note string
	}{
		{"15:02", at(2026, 12, 16, 15, 2), ""},
		{"9:30", at(2026, 12, 17, 9, 30), "tomorrow, because 9:30 has passed today"},
		{"14:00", at(2026, 12, 17, 14, 0), "tomorrow, because 14:00 has passed today"}, // now is not ahead
		{"  15:02  ", at(2026, 12, 16, 15, 2), ""},
		{"today 15:02", at(2026, 12, 16, 15, 2), ""},
		{"tomorrow 09:00", at(2026, 12, 17, 9, 0), ""},
		{"2026-12-16 09:00", at(2026, 12, 16, 9, 0), ""},
		{"2027-01-04  09:00", at(2027, 1, 4, 9, 0), ""},
		{"2026-12-24T18:30", at(2026, 12, 24, 18, 30), ""},
		{"Mon 09:00", at(2026, 12, 21, 9, 0), ""},
		{"tuesday 15:00", at(2026, 12, 22, 15, 0), ""},
		{"wednesday 15:00", at(2026, 12, 16, 15, 0), ""}, // later today
		{"WED 13:00", at(2026, 12, 23, 13, 0), ""},       // passed today: next week
		{"thu 08:15", at(2026, 12, 17, 8, 15), ""},
		{"sun 00:00", at(2026, 12, 20, 0, 0), ""},
		{"2026-12-16T09:00:00Z", time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC), ""},
		{"2026-12-16T09:00:00+05:30", time.Date(2026, 12, 16, 3, 30, 0, 0, time.UTC), ""},
	} {
		got, err := parseAt(tc.in, clockNow)
		if err != nil || !got.at.Equal(tc.want) || got.note != tc.note {
			t.Errorf("parseAt(%q) = %v, %q, %v; want %v, %q", tc.in, got.at, got.note, err, tc.want, tc.note)
		}
	}
}

func TestParseAtAcrossAZoneChange(t *testing.T) {
	t.Parallel()
	zone, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		t.Skip("no tz database")
	}
	now := time.Date(2026, time.October, 24, 12, 0, 0, 0, zone) // Saturday; clocks go back on Sunday the 25th
	got, err := parseAt("Mon 09:00", now)
	if want := time.Date(2026, time.October, 26, 9, 0, 0, 0, zone); err != nil || !got.at.Equal(want) {
		t.Fatalf("Mon 09:00 over the change = %v, %v; want %v", got.at, err, want)
	}
}

func TestParseAtRefusesWhatItCannotRead(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "soon", "25:00", "15", "15:61", "2026-13-01 09:00", "2026-12-16", "mo 09:00", "fri", "next friday 09:00", "today 13:00", "1 2 3"} {
		_, err := parseAt(in, clockNow)
		code, hint := exitCodeAndHint(err)
		if err == nil || code != ExitUsage || hint == "" {
			t.Errorf("parseAt(%q) = %v (exit %d, hint %q); want a usage error with a hint", in, err, code, hint)
		}
	}
	if _, err := parseAt("today 13:00", clockNow); err == nil || !strings.Contains(err.Error(), "has passed today") {
		t.Errorf("a passed time today: %v", err)
	}
}

func TestParseInTakesDurationsAndDays(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]time.Duration{
		"2h":     2 * time.Hour,
		"90m":    90 * time.Minute,
		"1d":     24 * time.Hour,
		"1d12h":  36 * time.Hour,
		"1.5d":   36 * time.Hour,
		"2D":     48 * time.Hour,
		"1h30m":  90 * time.Minute,
		"3600s":  time.Hour,
		"30d":    30 * 24 * time.Hour,
		"1d2h5m": 26*time.Hour + 5*time.Minute,
	} {
		if got, err := parseIn(in); err != nil || got != want {
			t.Errorf("parseIn(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if got, err := parseIn(" 45m "); err != nil || got != 45*time.Minute {
		t.Errorf("parseIn with spaces = %v, %v", got, err)
	}
	for _, in := range []string{"", "0", "0m", "-2h", "2", "soon", "d", "1w", "1dd", "1d-2h"} {
		_, err := parseIn(in)
		if code, hint := exitCodeAndHint(err); err == nil || code != ExitUsage || hint == "" {
			t.Errorf("parseIn(%q) = %v; want a usage error with a hint", in, err)
		}
	}
}

func TestSendTimesAreShownInTheLocalZone(t *testing.T) {
	t.Parallel()
	soon := clockNow.Add(2 * time.Hour).UTC() // 16:00 in Amsterdam, given as UTC
	for _, tc := range []struct {
		at         time.Time
		when, left string
	}{
		{soon, "Wed 16 Dec 16:00", "in 2 h"},
		{clockNow.Add(30 * time.Second), "Wed 16 Dec 14:00", "in 1 min"},
		{clockNow.Add(10 * time.Second), "Wed 16 Dec 14:00", "due"},
		{clockNow.Add(-time.Minute), "Wed 16 Dec 13:59", "due"},
		{clockNow.Add(45 * time.Minute), "Wed 16 Dec 14:45", "in 45 min"},
		{clockNow.Add(2*time.Hour + 30*time.Minute), "Wed 16 Dec 16:30", "in 2 h 30 min"},
		{clockNow.Add(26 * time.Hour), "Thu 17 Dec 16:00", "in 1 d 2 h"},
		{clockNow.Add(48 * time.Hour), "Fri 18 Dec 14:00", "in 2 d"},
		{clockNow.Add(20 * 24 * time.Hour), "Tue 5 Jan 2027 14:00", "in 20 d"},
	} {
		if got := sendWhen(tc.at, clockNow); got != tc.when {
			t.Errorf("sendWhen(%v) = %q; want %q", tc.at, got, tc.when)
		}
		if got := inDelay(tc.at, clockNow); got != tc.left {
			t.Errorf("inDelay(%v) = %q; want %q", tc.at, got, tc.left)
		}
	}
}

func TestAMessagePostedLateSaysWhenItWasScheduledFor(t *testing.T) {
	t.Parallel()
	created := time.Now().Add(-time.Hour)
	scheduled := created.Add(-3 * time.Minute)
	m := client.Message{CreatedAt: created, ScheduledFor: &scheduled}
	want := "scheduled for " + scheduled.Local().Format("15:04")
	if got := postedAt(m); !strings.Contains(got, want) || !strings.HasPrefix(got, created.Local().Format("15:04")) {
		t.Errorf("postedAt = %q; want it to say %q", got, want)
	}
	m.ScheduledFor = nil
	if got := postedAt(m); strings.Contains(got, "scheduled") {
		t.Errorf("postedAt of a message posted on time = %q", got)
	}
}
