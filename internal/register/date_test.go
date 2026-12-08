package register

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseDateRejectsADayThatDoesNotExist(t *testing.T) {
	for _, raw := range []string{"2026-02-30", "2027-02-29", "2026-13-01", "2026-00-10", "26-01-01", "01/01/2026"} {
		if _, err := ParseDate(raw); err == nil {
			t.Errorf("ParseDate(%q) was accepted; a register must not hold a date that does not exist", raw)
		}
	}
	if date, err := ParseDate("2028-02-29"); err != nil || date.Day != 29 {
		t.Errorf("ParseDate(2028-02-29) = %v, %v; 2028 is a leap year", date, err)
	}
	if date, err := ParseDate("  "); err != nil || !date.Zero() {
		t.Errorf("an empty date should parse to the zero date, got %v, %v", date, err)
	}
}

func TestDateJSONRoundTripsAndWritesTheZeroDateAsEmpty(t *testing.T) {
	raw, err := json.Marshal(Date{})
	if err != nil || string(raw) != `""` {
		t.Fatalf("zero Date marshalled to %s, %v; want an empty string so a date input accepts it", raw, err)
	}
	var back Date
	if err := json.Unmarshal([]byte(`"2026-07-04"`), &back); err != nil || back.String() != "2026-07-04" {
		t.Fatalf("round trip gave %v, %v", back, err)
	}
	// A data file written by an older build held the object form.
	if err := json.Unmarshal([]byte(`{"year":2026,"month":7,"day":4}`), &back); err != nil || back.String() != "2026-07-04" {
		t.Fatalf("object form gave %v, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`"2026-02-31"`), &back); err == nil {
		t.Fatal("an impossible date in a data file should be refused, not normalised")
	}
}

func TestAddMonthsClampsToTheEndOfAShorterMonth(t *testing.T) {
	cases := []struct {
		from   string
		months int
		want   string
	}{
		{"2026-01-31", 1, "2026-02-28"},
		{"2028-01-31", 1, "2028-02-29"},
		{"2026-12-31", 2, "2027-02-28"},
		{"2026-03-15", -2, "2026-01-15"},
		{"2026-01-15", -1, "2025-12-15"},
		{"2026-01-01", 24, "2028-01-01"},
	}
	for _, c := range cases {
		got := AddMonths(MustParseDate(c.from), c.months)
		if got.String() != c.want {
			t.Errorf("AddMonths(%s, %d) = %s, want %s", c.from, c.months, got, c.want)
		}
	}
}

func TestDaysBetweenIsExactAcrossALeapFebruary(t *testing.T) {
	if got := DaysBetween(MustParseDate("2028-02-01"), MustParseDate("2028-03-01")); got != 29 {
		t.Errorf("February 2028 is 29 days, DaysBetween gave %d", got)
	}
	if got := DaysBetween(MustParseDate("2027-03-01"), MustParseDate("2027-02-01")); got != -28 {
		t.Errorf("backwards across February 2027 should be -28, got %d", got)
	}
	if got := DaysBetween(Date{}, MustParseDate("2026-01-01")); got != 0 {
		t.Errorf("a window with an unrecorded end is no window; got %d", got)
	}
}

func TestMonthBoundaries(t *testing.T) {
	day := MustParseDate("2026-02-17")
	if got := FirstOfMonth(day).String(); got != "2026-02-01" {
		t.Errorf("FirstOfMonth = %s", got)
	}
	if got := EndOfMonth(day).String(); got != "2026-02-28" {
		t.Errorf("EndOfMonth = %s", got)
	}
	if got := EndOfMonth(MustParseDate("2028-02-17")).String(); got != "2028-02-29" {
		t.Errorf("EndOfMonth in a leap year = %s", got)
	}
	if got := MonthLabel(day); got != "February 2026" {
		t.Errorf("MonthLabel = %q", got)
	}
}

func TestWeekRunsMondayToSunday(t *testing.T) {
	// 2026-12-08 is a Tuesday.
	day := MustParseDate("2026-12-08")
	if day.Time().Weekday() != time.Tuesday {
		t.Fatalf("the fixture date is a %s, the test assumes a Tuesday", day.Time().Weekday())
	}
	if got := WeekStart(day).String(); got != "2026-12-07" {
		t.Errorf("WeekStart = %s, want the Monday 2026-12-07", got)
	}
	if got := WeekEnd(day).String(); got != "2026-12-13" {
		t.Errorf("WeekEnd = %s, want the Sunday 2026-12-13", got)
	}
	// A Monday is its own week start, and a Sunday belongs to the week before.
	monday := MustParseDate("2026-12-07")
	if WeekStart(monday) != monday {
		t.Error("a Monday should be its own week start")
	}
	if got := WeekStart(MustParseDate("2026-12-13")).String(); got != "2026-12-07" {
		t.Errorf("a Sunday belongs to the week that began on the Monday; got %s", got)
	}
}

func TestParseStamp(t *testing.T) {
	stamp, err := ParseStamp("2026-05-02 14:05")
	if err != nil {
		t.Fatalf("ParseStamp: %v", err)
	}
	if stamp.String() != "2026-05-02 14:05" || stamp.Clock() != "14:05" {
		t.Fatalf("stamp = %q / %q", stamp.String(), stamp.Clock())
	}
	// A datetime-local input sends a T, and may send seconds.
	if got, err := ParseStamp("2026-05-02T09:00"); err != nil || got.String() != "2026-05-02 09:00" {
		t.Errorf("T separator: %v, %v", got, err)
	}
	if got, err := ParseStamp("2026-05-02T09:00:30"); err != nil || got.String() != "2026-05-02 09:00" {
		t.Errorf("seconds should be dropped to the minute: %v, %v", got, err)
	}
	if got, err := ParseStamp(""); err != nil || !got.Zero() {
		t.Errorf("an empty stamp is the zero stamp: %v, %v", got, err)
	}
	for _, bad := range []string{"2026-05-02 25:00", "2026-02-30 09:00", "2026-05-02", "yesterday"} {
		if _, err := ParseStamp(bad); err == nil {
			t.Errorf("ParseStamp(%q) was accepted", bad)
		}
	}
}

func TestStampOrdering(t *testing.T) {
	morning := NewStamp(MustParseDate("2026-05-02"), 9, 0)
	afternoon := NewStamp(MustParseDate("2026-05-02"), 14, 30)
	nextDay := NewStamp(MustParseDate("2026-05-03"), 8, 0)

	if !morning.Before(afternoon) || afternoon.Before(morning) {
		t.Error("the same day should order by the time of day")
	}
	if !afternoon.Before(nextDay) || !nextDay.After(afternoon) {
		t.Error("a later day should order after an earlier one whatever the clock says")
	}
	if morning.Before(morning) {
		t.Error("a stamp is not before itself")
	}
}

func TestStampJSONRoundTrip(t *testing.T) {
	stamp := NewStamp(MustParseDate("2026-05-02"), 14, 5)
	raw, err := json.Marshal(stamp)
	if err != nil || string(raw) != `"2026-05-02 14:05"` {
		t.Fatalf("marshalled to %s, %v", raw, err)
	}
	var back Stamp
	if err := json.Unmarshal(raw, &back); err != nil || back != stamp {
		t.Fatalf("round trip gave %v, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`{"date":"2026-05-02","minute":845}`), &back); err != nil || back.Clock() != "14:05" {
		t.Fatalf("object form gave %v, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`{"date":"2026-05-02","minute":2000}`), &back); err == nil {
		t.Fatal("2000 minutes is not a time of day and should be refused")
	}
}
