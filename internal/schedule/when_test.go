package schedule

import (
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	const layout = "2006-01-02 15:04"
	// 24 December 2026 is a Thursday.
	for _, c := range []struct{ when, after, want string }{
		{"hourly", "2026-12-24 09:00", "2026-12-24 10:00"},
		{"daily 09:00", "2026-12-24 08:59", "2026-12-24 09:00"},
		{"daily 09:00", "2026-12-24 09:00", "2026-12-25 09:00"},
		{"weekdays 09:00", "2026-12-25 10:00", "2026-12-28 09:00"},
		{"sun,thu 18:30", "2026-12-24 19:00", "2026-12-27 18:30"},
		{"*/15 9-17 * * mon-fri", "2026-12-24 17:50", "2026-12-25 09:00"},
		{"5/20 * * * *", "2026-12-24 09:06", "2026-12-24 09:25"},
		{"0 9 1 * *", "2026-12-24 09:00", "2027-01-01 09:00"},
		{"0 9 * * 7", "2026-12-24 09:00", "2026-12-27 09:00"},
		{"0 9 1 * mon", "2026-12-24 09:00", "2026-12-28 09:00"},
		{"0 0 29 2 *", "2096-03-01 00:00", "2104-02-29 00:00"},
	} {
		rule, err := parseWhen(c.when)
		if err != nil {
			t.Errorf("%s: %v", c.when, err)
			continue
		}
		after, _ := time.ParseInLocation(layout, c.after, time.Local)
		if got := rule.next(after).Format(layout); got != c.want {
			t.Errorf("%s after %s: got %s, want %s", c.when, c.after, got, c.want)
		}
	}
}

func TestNextWhenTheClocksChange(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	rule, _ := parseWhen("daily 02:30")
	// 02:30 does not exist on 8 March 2026. The run still happens once that day.
	at := time.Date(2026, 3, 7, 12, 0, 0, 0, zone)
	var days []int
	for range 3 {
		at = rule.next(at)
		days = append(days, at.Day())
	}
	if days[0] != 8 || days[1] != 9 || days[2] != 10 {
		t.Errorf("ran on %v", days)
	}
}

func TestMistakesInWhen(t *testing.T) {
	for _, when := range []string{"", "soon", "daily", "daily 25:00", "someday 09:00", "60 * * * *", "* * 0 * *", "*/0 * * * *", "9-5 * * * *", "* * * *", "0 9 * * mon-"} {
		if _, err := parseWhen(when); err == nil {
			t.Errorf("%q was accepted", when)
		}
	}
	if err := (&Schedule{Plan: Plan{When: "0 0 31 2 *"}}).plan(time.Now()); err == nil {
		t.Error("31 February was accepted")
	}
}
