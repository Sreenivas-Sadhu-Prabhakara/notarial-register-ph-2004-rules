package register

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Date is a calendar day with no time and no zone. Every date in this tool is
// a date written in a register or printed on a commission — "valid until 31
// December 2027" — and a clock or a zone has no business near it. Comparing
// two time.Time values parsed in different zones is the classic way to be a
// day out on a deadline, so the type carries only the three numbers.
type Date struct {
	Year  int        `json:"year"`
	Month time.Month `json:"month"`
	Day   int        `json:"day"`
}

// ISO is the only date format read or written: YYYY-MM-DD, which is what an
// <input type="date"> sends and what a spreadsheet sorts correctly.
const ISO = "2006-01-02"

// stampLayout is the format for a date with a time of day. Rule VI, Section
// 2(a)(2) of the 2004 Rules on Notarial Practice requires the date AND the
// time of day of the notarial act, so the two travel together.
const stampLayout = "2006-01-02 15:04"

// NewDate normalises as it builds, so NewDate(2026, 13, 1) is January 2027.
// Callers that need the stricter behaviour use ParseDate, which rejects a day
// that is not in its month.
func NewDate(year int, month time.Month, day int) Date {
	return dateFromTime(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

func dateFromTime(t time.Time) Date {
	return Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}
}

// Time is the midnight UTC instant of the day, used only as the engine for
// date arithmetic. It never escapes this package as a time.
func (d Date) Time() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
}

// Zero reports whether the date was never set. A zero date means "not
// recorded", which is a meaningful state in a register: a commission with no
// expiry typed in is not a commission anyone can rely on.
func (d Date) Zero() bool { return d.Year == 0 && d.Month == 0 && d.Day == 0 }

// String renders YYYY-MM-DD, or an empty string for a date never set.
func (d Date) String() string {
	if d.Zero() {
		return ""
	}
	return d.Time().Format(ISO)
}

// Before, After and Equal compare calendar days.
func (d Date) Before(o Date) bool { return d.Time().Before(o.Time()) }
func (d Date) After(o Date) bool  { return d.Time().After(o.Time()) }
func (d Date) Equal(o Date) bool  { return d == o }

// ParseDate reads YYYY-MM-DD and rejects a day that does not exist in its
// month, so 2026-02-30 is an error rather than quietly becoming March. An
// empty string parses to the zero date without complaint, because "not
// recorded" is a legitimate answer from a form.
func ParseDate(raw string) (Date, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Date{}, nil
	}
	t, err := time.ParseInLocation(ISO, raw, time.UTC)
	if err != nil {
		return Date{}, fmt.Errorf("%q is not a date in YYYY-MM-DD form", raw)
	}
	// time.Parse normalises an impossible day instead of refusing it, so the
	// only reliable check is to format it back and compare.
	if t.Format(ISO) != raw {
		return Date{}, fmt.Errorf("%q is not a real date", raw)
	}
	return dateFromTime(t), nil
}

// MustParseDate is for tests and literals in this repository, where a bad date
// is a bug rather than bad input.
func MustParseDate(raw string) Date {
	d, err := ParseDate(raw)
	if err != nil {
		panic(err)
	}
	return d
}

// MarshalJSON writes the ISO string, and the zero date as "" rather than a
// 0000-00-00 that no date input will accept.
func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

// UnmarshalJSON accepts the ISO string, and also the year/month/day object a
// data file written by an older build of the tool may hold.
func (d *Date) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		parsed, err := ParseDate(s)
		if err != nil {
			return err
		}
		*d = parsed
		return nil
	}
	var shape struct {
		Year  int        `json:"year"`
		Month time.Month `json:"month"`
		Day   int        `json:"day"`
	}
	if err := json.Unmarshal(raw, &shape); err != nil {
		return fmt.Errorf("could not read a date from %s", string(raw))
	}
	if shape.Year == 0 && shape.Month == 0 && shape.Day == 0 {
		*d = Date{}
		return nil
	}
	*d = NewDate(shape.Year, shape.Month, shape.Day)
	return nil
}

// Today is the day on this machine, in this machine's own zone. The notary's
// local day is the one the register and the Clerk of Court go by.
func Today() Date {
	now := time.Now()
	return NewDate(now.Year(), now.Month(), now.Day())
}

// DaysBetween counts whole days from a to b, negative when b is earlier. It is
// exact across February in a leap year because it works in days of UTC
// midnight, where every day is the same length.
func DaysBetween(a, b Date) int {
	if a.Zero() || b.Zero() {
		return 0
	}
	return int(b.Time().Sub(a.Time()).Hours() / 24)
}

// AddDays moves a date by whole days.
func AddDays(d Date, days int) Date {
	if d.Zero() {
		return d
	}
	return dateFromTime(d.Time().AddDate(0, 0, days))
}

// AddMonths moves a date by whole months and clamps to the end of the target
// month instead of overflowing into the next one. Go's own AddDate turns 31
// January plus one month into 3 March, which is the wrong answer for a term
// that runs in months.
func AddMonths(d Date, months int) Date {
	if d.Zero() {
		return d
	}
	year := d.Year
	month := int(d.Month) + months
	// Normalise the month into 1..12, carrying into the year. Go's integer
	// division truncates towards zero, so a negative month needs the floor.
	year += (month - 1) / 12
	month = (month - 1) % 12
	if month < 0 {
		month += 12
		year--
	}
	month++

	day := d.Day
	if last := DaysInMonth(year, time.Month(month)); day > last {
		day = last
	}
	return Date{Year: year, Month: time.Month(month), Day: day}
}

// DaysInMonth is the length of one month, 29 for February in a leap year.
func DaysInMonth(year int, month time.Month) int {
	// The zeroth day of the next month is the last day of this one.
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// FirstOfMonth and EndOfMonth bracket the month a date falls in. The monthly
// report under Rule VI, Section 2(h) is drawn for exactly this window.
func FirstOfMonth(d Date) Date {
	if d.Zero() {
		return d
	}
	return Date{Year: d.Year, Month: d.Month, Day: 1}
}

// EndOfMonth is the last day of the month the date falls in.
func EndOfMonth(d Date) Date {
	if d.Zero() {
		return d
	}
	return Date{Year: d.Year, Month: d.Month, Day: DaysInMonth(d.Year, d.Month)}
}

// MonthLabel is the month in the form a covering letter uses: "January 2027".
func MonthLabel(d Date) string {
	if d.Zero() {
		return ""
	}
	return fmt.Sprintf("%s %d", d.Month.String(), d.Year)
}

// ---------- the week, for the weekly certification ----------

// WeekStart is the Monday of the week a date falls in. Rule VI, Section 2(g)
// requires a certification "at the end of each week" and does not say which
// day the week starts on, so the tool picks the ISO week — Monday to Sunday —
// and says so. A notary who certifies on a different day still gets a correct
// count by asking for the week containing the date they are certifying.
func WeekStart(d Date) Date {
	if d.Zero() {
		return d
	}
	// time.Weekday has Sunday as 0; shift so Monday is 0.
	offset := (int(d.Time().Weekday()) + 6) % 7
	return AddDays(d, -offset)
}

// WeekEnd is the Sunday of the week a date falls in.
func WeekEnd(d Date) Date {
	if d.Zero() {
		return d
	}
	return AddDays(WeekStart(d), 6)
}

// ---------- a date with a time of day ----------

// Stamp is a calendar day plus a time of day in whole minutes, kept as the
// local wall-clock reading with no zone attached. The register records the
// time the notarial act happened in front of the notary; it is not an instant
// to be converted between zones, it is what the notary wrote down.
type Stamp struct {
	Date   Date `json:"date"`
	Minute int  `json:"minute"` // minutes since midnight, 0..1439
}

// NewStamp builds a stamp from a day and a wall-clock time.
func NewStamp(d Date, hour, minute int) Stamp {
	return Stamp{Date: d, Minute: hour*60 + minute}
}

// Zero reports whether the stamp was never set.
func (s Stamp) Zero() bool { return s.Date.Zero() }

// String renders "YYYY-MM-DD HH:MM", or an empty string if never set.
func (s Stamp) String() string {
	if s.Zero() {
		return ""
	}
	return fmt.Sprintf("%s %02d:%02d", s.Date, s.Minute/60, s.Minute%60)
}

// Clock renders only the time of day, "14:05", for a register column that
// already carries the date.
func (s Stamp) Clock() string {
	if s.Zero() {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", s.Minute/60, s.Minute%60)
}

// Before orders two stamps chronologically.
func (s Stamp) Before(o Stamp) bool {
	if s.Date.Equal(o.Date) {
		return s.Minute < o.Minute
	}
	return s.Date.Before(o.Date)
}

// After orders two stamps chronologically.
func (s Stamp) After(o Stamp) bool { return o.Before(s) }

// ParseStamp reads "YYYY-MM-DD HH:MM", and also accepts the "T" separator a
// datetime-local input sends. An empty string is the zero stamp.
func ParseStamp(raw string) (Stamp, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Stamp{}, nil
	}
	normalised := strings.Replace(raw, "T", " ", 1)
	// A datetime-local input may include seconds; the register keeps minutes.
	if len(normalised) == len(stampLayout)+3 {
		normalised = normalised[:len(stampLayout)]
	}
	t, err := time.ParseInLocation(stampLayout, normalised, time.UTC)
	if err != nil {
		return Stamp{}, fmt.Errorf("%q is not a date and time in YYYY-MM-DD HH:MM form", raw)
	}
	if t.Format(stampLayout) != normalised {
		return Stamp{}, fmt.Errorf("%q is not a real date and time", raw)
	}
	return Stamp{Date: dateFromTime(t), Minute: t.Hour()*60 + t.Minute()}, nil
}

// MarshalJSON writes the stamp as the string the UI sends and reads.
func (s Stamp) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

// UnmarshalJSON accepts that string, and the {date, minute} object an older
// build of the tool may have written.
func (s *Stamp) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		parsed, err := ParseStamp(text)
		if err != nil {
			return err
		}
		*s = parsed
		return nil
	}
	var shape struct {
		Date   Date `json:"date"`
		Minute int  `json:"minute"`
	}
	if err := json.Unmarshal(raw, &shape); err != nil {
		return fmt.Errorf("could not read a date and time from %s", string(raw))
	}
	if shape.Minute < 0 || shape.Minute > 1439 {
		return fmt.Errorf("%d is not a time of day", shape.Minute)
	}
	*s = Stamp{Date: shape.Date, Minute: shape.Minute}
	return nil
}

// Now is the current local date and time, to the minute.
func Now() Stamp {
	n := time.Now()
	return Stamp{Date: NewDate(n.Year(), n.Month(), n.Day()), Minute: n.Hour()*60 + n.Minute()}
}
