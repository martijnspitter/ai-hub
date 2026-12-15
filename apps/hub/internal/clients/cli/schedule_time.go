package cli

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Send later (#309): the times `hub post|reply|dm --at` and `--in` take, and how the CLI shows one. Parsing is pure
// (the clock and the zone come in as now), so tests fix both.

const atFormats = `a time of day ("15:02": today, or tomorrow when it has passed), a date and time ("2026-12-16 09:00"), ` +
	`a weekday and time ("Mon 09:00", the next one), "today 15:02", "tomorrow 09:00", or a full RFC 3339 time ("2026-12-16T09:00:00+01:00"); ` +
	`the zone is yours unless the time names one`

// sendTime is when a message is to be sent. note says how an ambiguous --at was read ("tomorrow: 15:02 has passed
// today"); empty when there was nothing to say.
type sendTime struct {
	at   time.Time
	note string
}

var errAtUsage = &exitError{code: ExitUsage, msg: "can't read that time", hint: "--at takes " + atFormats + "; or use --in 2h"}

// parseAt reads --at in now's time zone.
func parseAt(s string, now time.Time) (sendTime, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return sendTime{at: t}, nil
		}
	}
	fields := strings.Fields(strings.ToLower(s))
	loc := now.Location()
	switch len(fields) {
	case 1:
		if clock, ok := parseClock(fields[0]); ok {
			t := onDay(now, 0, clock)
			if t.After(now) {
				return sendTime{at: t}, nil
			}
			return sendTime{at: onDay(now, 1, clock), note: "tomorrow, because " + fields[0] + " has passed today"}, nil
		}
		for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05"} {
			if t, err := time.ParseInLocation(layout, s, loc); err == nil {
				return sendTime{at: t}, nil
			}
		}
	case 2:
		return parseDayAndClock(fields[0], fields[1], now)
	}
	return sendTime{}, errAtUsage
}

// parseDayAndClock reads "today 15:02", "tomorrow 09:00", "mon 09:00" and "2026-12-16 09:00".
func parseDayAndClock(day, at string, now time.Time) (sendTime, error) {
	clock, ok := parseClock(at)
	if !ok {
		return sendTime{}, errAtUsage
	}
	switch day {
	case "today":
		t := onDay(now, 0, clock)
		if !t.After(now) {
			return sendTime{}, &exitError{code: ExitUsage, msg: at + " has passed today", hint: "pick a later time, or \"tomorrow " + at + "\", or --in 2h"}
		}
		return sendTime{at: t}, nil
	case "tomorrow":
		return sendTime{at: onDay(now, 1, clock)}, nil
	}
	if wd, ok := parseWeekday(day); ok {
		days := (int(wd) - int(now.Weekday()) + 7) % 7
		t := onDay(now, days, clock)
		if !t.After(now) {
			t = onDay(now, days+7, clock)
		}
		return sendTime{at: t}, nil
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, day+" "+at, now.Location()); err == nil {
			return sendTime{at: t}, nil
		}
	}
	return sendTime{}, errAtUsage
}

// clockTime is an hour, minute and second of a day.
type clockTime struct{ h, m, s int }

func parseClock(s string) (clockTime, bool) {
	for _, layout := range []string{"15:04", "15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return clockTime{t.Hour(), t.Minute(), t.Second()}, true
		}
	}
	return clockTime{}, false
}

// onDay is the clock time on the day that is days after now's, in now's zone.
func onDay(now time.Time, days int, c clockTime) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day()+days, c.h, c.m, c.s, 0, now.Location())
}

// parseWeekday takes a weekday's name or an abbreviation of at least three letters, in any case: mon, tues, Thursday.
func parseWeekday(s string) (time.Weekday, bool) {
	if len(s) < 3 {
		return 0, false
	}
	for d := time.Sunday; d <= time.Saturday; d++ {
		if strings.HasPrefix(strings.ToLower(d.String()), s) {
			return d, true
		}
	}
	return 0, false
}

var daysUnit = regexp.MustCompile(`(\d+(?:\.\d+)?)d`)

var errInUsage = &exitError{code: ExitUsage, msg: "can't read that delay", hint: "--in takes a duration such as 90m, 2h, 1d or 1d12h"}

// parseIn reads --in: Go durations, plus d for days (a day is 24 hours, as the hub counts it).
func parseIn(s string) (time.Duration, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	var bad bool
	converted := daysUnit.ReplaceAllStringFunc(s, func(m string) string {
		days, err := strconv.ParseFloat(strings.TrimSuffix(m, "d"), 64)
		if err != nil {
			bad = true
			return m
		}
		return strconv.FormatFloat(days*24, 'f', -1, 64) + "h"
	})
	d, err := time.ParseDuration(converted)
	if bad || err != nil || d <= 0 {
		return 0, errInUsage
	}
	return d, nil
}

// sendWhen is "Tue 16 Dec 15:02", in now's zone, with the year when it isn't this one.
func sendWhen(t, now time.Time) string {
	local := t.In(now.Location())
	if local.Year() != now.Year() {
		return local.Format("Mon 2 Jan 2006 15:04")
	}
	return local.Format("Mon 2 Jan 15:04")
}

// inDelay is how far ahead t is: "in 2 h", "in 1 d 4 h", "in 45 min"; "due" when it has come.
func inDelay(t, now time.Time) string {
	mins := int(t.Sub(now).Round(time.Minute) / time.Minute)
	if mins <= 0 {
		return "due"
	}
	days, hours, rest := mins/1440, mins%1440/60, mins%60
	var parts []string
	switch {
	case days > 0:
		parts = append(parts, fmt.Sprintf("%d d", days))
		if hours > 0 {
			parts = append(parts, fmt.Sprintf("%d h", hours))
		}
	case hours > 0:
		parts = append(parts, fmt.Sprintf("%d h", hours))
		if rest > 0 {
			parts = append(parts, fmt.Sprintf("%d min", rest))
		}
	default:
		parts = append(parts, fmt.Sprintf("%d min", rest))
	}
	return "in " + strings.Join(parts, " ")
}
