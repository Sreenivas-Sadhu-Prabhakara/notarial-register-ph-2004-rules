package register

import (
	"strings"
	"testing"
)

// actOn is a complete acknowledgment on a given day, with a fee, so a month
// can be built out of a few lines.
func actOn(day string, hour int, act Act, title string, fee Centavos) Entry {
	entry := goodAct()
	entry.ActAt = NewStamp(MustParseDate(day), hour, 0)
	entry.Act = act
	entry.Title = title
	entry.Fee = fee
	if act == Protest {
		entry.Remarks = "Demand for payment was made on the drawee at its office on the same day and was refused."
	}
	return entry
}

func monthRegister(t *testing.T) *Register {
	t.Helper()
	r := newTestRegister(t)
	// May 2026: three acknowledgments, one jurat, one refusal.
	for _, entry := range []Entry{
		actOn("2026-05-04", 9, Acknowledgment, "Deed of Absolute Sale", Pesos(500)),
		actOn("2026-05-04", 14, Jurat, "Affidavit of Loss", Pesos(200)),
		actOn("2026-05-12", 10, Acknowledgment, "Special Power of Attorney", Pesos(300)),
		actOn("2026-05-28", 11, Acknowledgment, "Real Estate Mortgage", Pesos(1000)),
	} {
		mustAppend(t, r, entry, "", NewStamp(entry.ActAt.Date, 17, 0))
	}
	mustAppend(t, r, Entry{
		Kind:    KindRefusal,
		ActAt:   NewStamp(MustParseDate("2026-05-20"), 15, 0),
		Title:   "Affidavit of Undertaking",
		Reasons: "The affiant produced no competent evidence of identity and is not personally known to me.",
	}, "", NewStamp(MustParseDate("2026-05-20"), 15, 5))
	return r
}

func TestTheMonthlyReportIsDueOnTheTenthOfTheFollowingMonth(t *testing.T) {
	r := monthRegister(t)
	// Rule VI, Sec. 2(h): within the first ten days of the month following.
	report := r.Monthly(MustParseDate("2026-05-15"), MustParseDate("2026-06-01"))
	if got := report.DueOn.String(); got != "2026-06-10" {
		t.Fatalf("DueOn = %s, want 2026-06-10", got)
	}
	if report.From.String() != "2026-05-01" || report.To.String() != "2026-05-31" {
		t.Fatalf("the window is %s to %s", report.From, report.To)
	}
	if report.DaysLeft != 9 || report.Overdue {
		t.Errorf("on 1 June: DaysLeft = %d, Overdue = %v", report.DaysLeft, report.Overdue)
	}
	// The tenth itself reads nought days and is not yet late.
	onTheDay := r.Monthly(MustParseDate("2026-05-15"), MustParseDate("2026-06-10"))
	if onTheDay.DaysLeft != 0 || onTheDay.Overdue {
		t.Errorf("on the tenth: DaysLeft = %d, Overdue = %v", onTheDay.DaysLeft, onTheDay.Overdue)
	}
	late := r.Monthly(MustParseDate("2026-05-15"), MustParseDate("2026-06-11"))
	if late.DaysLeft != -1 || !late.Overdue {
		t.Errorf("on the eleventh: DaysLeft = %d, Overdue = %v", late.DaysLeft, late.Overdue)
	}
	// December rolls into January of the next year.
	december := r.Monthly(MustParseDate("2026-12-20"), MustParseDate("2026-12-31"))
	if got := december.DueOn.String(); got != "2027-01-10" {
		t.Errorf("December's report is due %s, want 2027-01-10", got)
	}
}

func TestTheMonthlyReportCountsTheActsAndTheFees(t *testing.T) {
	r := monthRegister(t)
	report := r.Monthly(MustParseDate("2026-05-01"), MustParseDate("2026-06-01"))

	if report.Acts != 4 {
		t.Errorf("Acts = %d, want 4 notarial acts", report.Acts)
	}
	if len(report.Entries) != 5 {
		t.Errorf("the certified copy is of the ENTRIES, refusal included: got %d, want 5", len(report.Entries))
	}
	if report.Fees != Pesos(2000) {
		t.Errorf("Fees = %s, want ₱2,000.00", report.Fees.Peso())
	}
	if len(report.ByAct) != 2 {
		t.Fatalf("ByAct = %+v", report.ByAct)
	}
	if report.ByAct[0].Act != Acknowledgment || report.ByAct[0].Count != 3 || report.ByAct[0].Fees != Pesos(1800) {
		t.Errorf("acknowledgments: %+v", report.ByAct[0])
	}
	if report.ByAct[1].Act != Jurat || report.ByAct[1].Count != 1 {
		t.Errorf("jurats: %+v", report.ByAct[1])
	}
	// Rule VI, Sec. 2(h) also wants a duplicate original of every instrument
	// ACKNOWLEDGED, which the tool cannot produce, so it names them.
	if len(report.NeedDuplicateOriginal) != 3 {
		t.Errorf("NeedDuplicateOriginal = %d, want the 3 acknowledgments", len(report.NeedDuplicateOriginal))
	}
	if report.Nil {
		t.Error("a month with entries is not a nil return")
	}
	if !strings.Contains(report.Statement, "4 notarial act(s)") ||
		!strings.Contains(report.Statement, "Rule VI, Sec. 2(h)") ||
		!strings.Contains(report.Statement, "3 is/are acknowledgment(s)") {
		t.Errorf("the covering certification reads:\n%s", report.Statement)
	}
}

func TestACancelledActOwesNoDuplicateOriginalButStaysInTheCopy(t *testing.T) {
	r := monthRegister(t)
	target := r.Entries[0]
	later := NewStamp(MustParseDate("2026-05-29"), 9, 0)
	if _, err := r.Correct(target.ID, Entry{
		ActAt:   later,
		Void:    true,
		Reasons: "The instrument was never released and the notarization did not take effect.",
	}, "", later); err != nil {
		t.Fatalf("Correct: %v", err)
	}

	report := r.Monthly(MustParseDate("2026-05-01"), MustParseDate("2026-06-01"))
	if len(report.NeedDuplicateOriginal) != 2 {
		t.Errorf("NeedDuplicateOriginal = %d, want 2 after one acknowledgment was cancelled", len(report.NeedDuplicateOriginal))
	}
	if report.Acts != 4 {
		t.Errorf("Acts = %d; a cancelled line is still a line in the register", report.Acts)
	}
	if len(report.Entries) != 6 {
		t.Errorf("the correction is itself an entry in the month: got %d, want 6", len(report.Entries))
	}
}

func TestAMonthWithNoEntriesOwesAStatementSayingSo(t *testing.T) {
	r := monthRegister(t)
	report := r.Monthly(MustParseDate("2026-04-01"), MustParseDate("2026-05-05"))

	if !report.Nil || report.Acts != 0 || len(report.Entries) != 0 {
		t.Fatalf("April should be a nil return: %+v", report)
	}
	// Rule VI, Sec. 2(h): a statement to that effect is forwarded in lieu of
	// the certified copies.
	if !strings.Contains(report.Statement, "NO ENTRY") || !strings.Contains(report.Statement, "in lieu of") {
		t.Errorf("the nil statement reads:\n%s", report.Statement)
	}
	if !strings.Contains(report.Statement, "April 2026") {
		t.Errorf("the statement should name the month:\n%s", report.Statement)
	}
}

func TestAFiledMonthStopsBeingOverdue(t *testing.T) {
	r := monthRegister(t)
	if err := r.MarkFiled(MustParseDate("2026-05-01"), MustParseDate("2026-06-08"),
		"Hand-carried to the Office of the Clerk of Court", false); err != nil {
		t.Fatalf("MarkFiled: %v", err)
	}
	report := r.Monthly(MustParseDate("2026-05-01"), MustParseDate("2026-07-01"))
	if !report.Filed || report.Overdue {
		t.Errorf("Filed = %v, Overdue = %v", report.Filed, report.Overdue)
	}
	if report.FiledOn.String() != "2026-06-08" || report.Note == "" {
		t.Errorf("FiledOn = %s, Note = %q", report.FiledOn, report.Note)
	}
}

func TestTheWeeklyCertificationCountsTheActsInTheWeek(t *testing.T) {
	r := monthRegister(t)
	// 2026-05-04 is a Monday, so its week is 4 to 10 May and holds two acts.
	week := r.Weekly(MustParseDate("2026-05-06"))
	if week.WeekStarting.String() != "2026-05-04" || week.WeekEnding.String() != "2026-05-10" {
		t.Fatalf("the week ran %s to %s", week.WeekStarting, week.WeekEnding)
	}
	if week.Acts != 2 {
		t.Errorf("Acts = %d, want the 2 acts of 4 May", week.Acts)
	}
	if week.Certified || week.Nil {
		t.Errorf("not yet certified and not empty: %+v", week)
	}
	// The refusal on 20 May is not an act, so that week certifies as nil —
	// Rule VI, Sec. 2(g) counts instruments executed, sworn to, acknowledged
	// or protested.
	refusalWeek := r.Weekly(MustParseDate("2026-05-20"))
	if refusalWeek.Acts != 0 || !refusalWeek.Nil {
		t.Errorf("the week of the refusal holds %d acts", refusalWeek.Acts)
	}
}

func TestCertifyWeekWritesTheCountFromTheRegisterItself(t *testing.T) {
	r := monthRegister(t)
	now := NewStamp(MustParseDate("2026-05-11"), 18, 0)

	entry, err := r.CertifyWeek(MustParseDate("2026-05-06"), "Atty. A. Reyes", now)
	if err != nil {
		t.Fatalf("CertifyWeek: %v", err)
	}
	if entry.Kind != KindCertification || entry.Certified != 2 {
		t.Fatalf("the certification entry = %+v", entry)
	}
	if entry.DocNumber != 0 {
		t.Errorf("a certification is not an instrument, got Doc. No. %d", entry.DocNumber)
	}
	if !strings.Contains(entry.Title, "2 notarial act(s)") {
		t.Errorf("Title = %q", entry.Title)
	}

	after := r.Weekly(MustParseDate("2026-05-06"))
	if !after.Certified || after.CertifiedCount != 2 || after.Mismatch {
		t.Errorf("after certifying: %+v", after)
	}
	// It is not written twice.
	if _, err := r.CertifyWeek(MustParseDate("2026-05-06"), "", now); err == nil {
		t.Error("the same week should not be certified a second time")
	}
	// And not before the week has ended.
	if _, err := r.CertifyWeek(MustParseDate("2026-05-27"), "",
		NewStamp(MustParseDate("2026-05-27"), 12, 0)); err == nil {
		t.Error("Rule VI, Sec. 2(g) asks for the certification at the END of each week")
	}
}

func TestAnActRecordedAfterTheWeekWasCertifiedShowsAsAMismatch(t *testing.T) {
	r := monthRegister(t)
	now := NewStamp(MustParseDate("2026-05-11"), 18, 0)
	if _, err := r.CertifyWeek(MustParseDate("2026-05-06"), "", now); err != nil {
		t.Fatalf("CertifyWeek: %v", err)
	}

	// A fifth act turns up, belonging to the week already certified.
	late := actOn("2026-05-08", 16, Jurat, "Affidavit of Service", Pesos(200))
	mustAppend(t, r, late, "", NewStamp(MustParseDate("2026-05-13"), 9, 0))

	week := r.Weekly(MustParseDate("2026-05-06"))
	if !week.Mismatch || week.CertifiedCount != 2 || week.Acts != 3 {
		t.Fatalf("expected a mismatch of 2 against 3: %+v", week)
	}
	if !strings.Contains(week.Message, "Append a correction") {
		t.Errorf("the tool must not rewrite the certification; message = %q", week.Message)
	}
	// And the stored certification entry is untouched.
	stored, ok := r.Find(week.EntryID)
	if !ok || stored.Certified != 2 {
		t.Errorf("the certification entry now reads %+v", stored)
	}
}

func TestTheBoardListsWhatIsOutstanding(t *testing.T) {
	r := monthRegister(t)
	board := r.Board(MustParseDate("2026-06-15"), 12)

	if !board.Commission.Known || board.Commission.Expired {
		t.Errorf("the commission should be live on 15 June 2026: %+v", board.Commission)
	}
	months := map[string]bool{}
	for _, month := range board.Months {
		months[month.MonthLabel] = true
	}
	if !months["May 2026"] {
		t.Errorf("May 2026 has entries and is not filed, so it belongs on the board: %v", months)
	}
	// The month just gone always appears, even with nothing in it: Rule VI,
	// Sec. 2(h) still owes the Clerk of Court a statement saying there was no
	// entry.
	if !months["May 2026"] {
		t.Errorf("the month before the as-of month should always be listed: %v", months)
	}
	if len(board.Weeks) == 0 {
		t.Error("ended weeks with uncertified acts should be listed")
	}

	// Filing May takes it off the board.
	if err := r.MarkFiled(MustParseDate("2026-05-01"), MustParseDate("2026-06-05"), "", false); err != nil {
		t.Fatalf("MarkFiled: %v", err)
	}
	after := r.Board(MustParseDate("2026-06-15"), 12)
	for _, month := range after.Months {
		if month.MonthLabel == "May 2026" {
			t.Error("a filed month should come off the board")
		}
	}
}

func TestTheBoardCountsFlaggedEntries(t *testing.T) {
	r := newTestRegister(t)
	flagged := goodAct()
	flagged.Parties[0].Mark = NotRecorded
	mustAppend(t, r, flagged, "", NewStamp(MustParseDate("2026-05-04"), 17, 0))
	mustAppend(t, r, goodAct(), "", NewStamp(MustParseDate("2026-05-04"), 17, 5))

	board := r.Board(MustParseDate("2026-06-01"), 8)
	if board.Flagged != 1 {
		t.Errorf("Flagged = %d, want 1", board.Flagged)
	}
}

func TestMonthsWithEntriesIsNewestFirst(t *testing.T) {
	r := monthRegister(t)
	mustAppend(t, r, actOn("2026-07-02", 9, Jurat, "Affidavit", Pesos(200)), "",
		NewStamp(MustParseDate("2026-07-02"), 10, 0))

	months := r.MonthsWithEntries()
	if len(months) != 2 {
		t.Fatalf("MonthsWithEntries = %v", months)
	}
	if months[0].String() != "2026-07-01" || months[1].String() != "2026-05-01" {
		t.Errorf("MonthsWithEntries = %v, want July then May", months)
	}
}

func TestParseMonth(t *testing.T) {
	if got, err := ParseMonth("2026-05"); err != nil || got.String() != "2026-05-01" {
		t.Errorf("ParseMonth(2026-05) = %v, %v", got, err)
	}
	if got, err := ParseMonth("2026-05-17"); err != nil || got.String() != "2026-05-01" {
		t.Errorf("a full date should fall back to its month: %v, %v", got, err)
	}
	for _, bad := range []string{"", "May 2026", "2026-13", "2026"} {
		if _, err := ParseMonth(bad); err == nil {
			t.Errorf("ParseMonth(%q) was accepted", bad)
		}
	}
}

func TestWeeksTouchingCoversTheWholeMonth(t *testing.T) {
	// May 2026 begins on a Friday, so the first week starts 27 April.
	weeks := weeksTouching(MustParseDate("2026-05-01"), MustParseDate("2026-05-31"))
	if len(weeks) == 0 {
		t.Fatal("no weeks returned")
	}
	if weeks[0].String() != "2026-04-27" {
		t.Errorf("the first week starts %s, want 2026-04-27", weeks[0])
	}
	last := weeks[len(weeks)-1]
	if last.After(MustParseDate("2026-05-31")) {
		t.Errorf("the last week starts %s, after the month", last)
	}
	if !WeekEnd(last).After(MustParseDate("2026-05-30")) {
		t.Errorf("the weeks should reach the end of the month, last ends %s", WeekEnd(last))
	}
}
