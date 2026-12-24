package schedule

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"urca/internal/session"
)

// searchedDays covers the longest wait of a rule: from one 29 February to the
// next around a year such as 2100, which has none.
const searchedDays = 9 * 366

const errWhen = session.Refusal(`Say when as "hourly", "daily 09:00", "weekdays 09:00", "mon,thu 18:30", or five cron fields such as "0 9 1 * *".`)

var dayNames = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// set holds small numbers as bits.
type set uint64

func (s set) has(n int) bool { return s&(1<<n) != 0 }

// times is a rule that says at which minutes something runs, in the Mac's own time.
type times struct {
	minutes, hours, days, months, weekdays set
	// eitherDay is cron's rule that one match is enough when a rule limits both
	// the day of the month and the day of the week.
	eitherDay bool
}

// parseWhen reads a rule in words or as cron fields.
func parseWhen(when string) (times, error) {
	fields := strings.Fields(when)
	switch len(fields) {
	case 1:
		if fields[0] == "hourly" {
			return parseCron([]string{"0", "*", "*", "*", "*"})
		}
	case 2:
		at, err := time.Parse("15:04", fields[1])
		if err != nil {
			return times{}, errWhen
		}
		days := fields[0]
		switch days {
		case "daily":
			days = "*"
		case "weekdays":
			days = "mon-fri"
		}
		return parseCron([]string{strconv.Itoa(at.Minute()), strconv.Itoa(at.Hour()), "*", "*", days})
	case 5:
		return parseCron(fields)
	}
	return times{}, errWhen
}

func parseCron(fields []string) (times, error) {
	var t times
	for i, part := range []struct {
		target   *set
		min, max int
		names    []string
	}{
		{&t.minutes, 0, 59, nil}, {&t.hours, 0, 23, nil}, {&t.days, 1, 31, nil}, {&t.months, 1, 12, nil},
		{&t.weekdays, 0, 7, dayNames},
	} {
		values, err := parseField(fields[i], part.min, part.max, part.names)
		if err != nil {
			return times{}, err
		}
		*part.target = values
	}
	if t.weekdays.has(7) { // Cron's second number for Sunday.
		t.weekdays |= 1
	}
	t.eitherDay = !strings.HasPrefix(fields[2], "*") && !strings.HasPrefix(fields[4], "*")
	return t, nil
}

// parseField reads a list such as "1,5-10,*/15".
func parseField(text string, low, high int, names []string) (set, error) {
	wrong := session.Refusal(fmt.Sprintf("%q is not right. %s", text, errWhen))
	number := func(s string) (int, bool) {
		for i, name := range names {
			if s == name {
				return i, true
			}
		}
		n, err := strconv.Atoi(s)
		return n, err == nil && n >= low && n <= high
	}
	var found set
	for item := range strings.SplitSeq(text, ",") {
		span, stepText, stepped := strings.Cut(item, "/")
		step := 1
		if stepped {
			n, err := strconv.Atoi(stepText)
			if err != nil || n < 1 {
				return 0, wrong
			}
			step = n
		}
		from, to := low, high
		if span != "*" {
			first, last, isRange := strings.Cut(span, "-")
			var ok bool
			if from, ok = number(first); !ok {
				return 0, wrong
			}
			switch {
			case isRange:
				if to, ok = number(last); !ok || to < from {
					return 0, wrong
				}
			case !stepped:
				to = from
			}
		}
		for n := from; n <= to; n += step {
			found |= 1 << n
		}
	}
	return found, nil
}

func (t times) onDay(day time.Time) bool {
	inMonth, inWeek := t.days.has(day.Day()), t.weekdays.has(int(day.Weekday()))
	if !t.months.has(int(day.Month())) {
		return false
	}
	if t.eitherDay {
		return inMonth || inWeek
	}
	return inMonth && inWeek
}

// next returns the first time after the given one, or zero if there is none.
func (t times) next(after time.Time) time.Time {
	year, month, date := after.Date()
	for i := range searchedDays {
		// Noon exists on every day, also when the clocks change.
		day := time.Date(year, month, date+i, 12, 0, 0, 0, after.Location())
		if !t.onDay(day) {
			continue
		}
		for hour := range 24 {
			for minute := range 60 {
				if !t.hours.has(hour) || !t.minutes.has(minute) {
					continue
				}
				if at := time.Date(year, month, date+i, hour, minute, 0, 0, after.Location()); at.After(after) {
					return at
				}
			}
		}
	}
	return time.Time{}
}
