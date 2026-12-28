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

// The 4 March 2025 amendment, in force 21 June 2025: duplicate originals go to
// the Clerk of Court by e-mail as PDFs. A return sent before that keeps the
// paper wording; the method is judged by the date the return goes.
func TestTheDuplicateOriginalsGoByEmailFrom21June2025(t *testing.T) {
	r := newTestRegister(t)
	r.Commission.NotaryName = "Atty. A. Reyes"
	for _, entry := range []Entry{
		actOn("2025-05-06", 9, Acknowledgment, "Deed of Absolute Sale", Pesos(500)),
		actOn("2025-05-06", 10, Acknowledgment, "Deed of Absolute Sale", Pesos(500)),
		actOn("2025-05-07", 9, Jurat, "Affidavit of Loss", Pesos(200)),
	} {
		mustAppend(t, r, entry, "", NewStamp(entry.ActAt.Date, 17, 0))
	}
	may := MustParseDate("2025-05-01")

	paper := r.Monthly(may, MustParseDate("2025-06-20"))
	if paper.Transmittal != "paper" || paper.Email != nil || !strings.Contains(paper.Statement, "forwarded with this copy") {
		t.Errorf("drawn on 20 June 2025: %q, email %v, statement %q", paper.Transmittal, paper.Email != nil, paper.Statement)
	}

	email := r.Monthly(may, MustParseDate("2025-06-21"))
	if email.Transmittal != "email" || email.Email == nil {
		t.Fatalf("drawn on 21 June 2025: %q", email.Transmittal)
	}
	if strings.Contains(email.Statement, "forwarded with this copy") || !strings.Contains(email.Statement, "electronic mail") {
		t.Errorf("the e-mail-era statement reads %q", email.Statement)
	}
	pack := email.Email
	if pack.Subject != "Notary Report of Atty. A. Reyes for May 2025" {
		t.Errorf("subject = %q", pack.Subject)
	}
	for _, want := range []string{"Notary public: Atty. A. Reyes", "Compliance period: May 2025", "Submission of notarial report:",
		"Number of documents or instruments: 2", "Inventory:\n1. Deed of Absolute Sale\n2. Deed of Absolute Sale"} {
		if !strings.Contains(pack.Body, want) {
			t.Errorf("the body lacks %q:\n%s", want, pack.Body)
		}
	}
	// Two documents with the same title and date get the parties' names.
	// Here the same principal signed both, so the document number is added too.
	if len(pack.Files) != 2 || pack.Files[0] != "Deed of Absolute Sale 2025-05-06 Cruz Doc 1.pdf" || pack.Files[1] != "Deed of Absolute Sale 2025-05-06 Cruz Doc 2.pdf" {
		t.Errorf("files = %q", pack.Files)
	}
	if len(pack.Cautions) == 0 || !strings.Contains(pack.Cautions[0], "No e-mail address of record") {
		t.Errorf("a missing address of record is not called out: %q", pack.Cautions)
	}
	r.Commission.EmailOfRecord = "notary.reyes@lawoffice.example"
	r.Commission.EmailNotifiedOn = MustParseDate("2025-06-15")
	if again := r.Monthly(may, MustParseDate("2025-06-21")).Email; again.From != r.Commission.EmailOfRecord || len(again.Cautions) != 0 {
		t.Errorf("with the address recorded: from %q cautions %q", again.From, again.Cautions)
	}

	// A return recorded as sent on 20 June 2025 keeps the paper wording when
	// it is reopened later.
	if err := r.MarkFiled(may, MustParseDate("2025-06-20"), "Hand-carried to the Office of the Clerk of Court", false); err != nil {
		t.Fatal(err)
	}
	if later := r.Monthly(may, MustParseDate("2026-12-29")); later.Transmittal != "paper" || later.Email != nil {
		t.Errorf("a return sent on 20 June 2025 reopened later reads %q", later.Transmittal)
	}
	// Acts before 21 June 2025 owe no electronic copy to signatories.
	if len(paper.Copies) != 0 {
		t.Errorf("copies owed for May 2025 acts: %+v", paper.Copies)
	}
}

// Rule VI, Sec. 7 as amended: an electronic copy to each signatory within five
// days, unless waived, for acts from 21 June 2025.
func TestTheSignatoriesCopyIsTrackedPerAcknowledgment(t *testing.T) {
	r := newTestRegister(t)
	last := mustAppend(t, r, actOn("2025-06-20", 9, Acknowledgment, "Lease", Pesos(500)), "", NewStamp(MustParseDate("2025-06-20"), 17, 0))
	first := mustAppend(t, r, actOn("2025-06-21", 9, Acknowledgment, "Lease", Pesos(500)), "", NewStamp(MustParseDate("2025-06-21"), 17, 0))
	jurat := mustAppend(t, r, actOn("2025-06-23", 9, Jurat, "Affidavit", Pesos(200)), "", NewStamp(MustParseDate("2025-06-23"), 17, 0))

	report := r.Monthly(MustParseDate("2025-06-01"), MustParseDate("2025-06-27"))
	if len(report.Copies) != 1 || report.Copies[0].EntryID != first.ID {
		t.Fatalf("copies = %+v; only the 21 June acknowledgment owes one", report.Copies)
	}
	if c := report.Copies[0]; c.DueOn.String() != "2025-06-26" || !c.Overdue {
		t.Errorf("due %s overdue %v", c.DueOn, c.Overdue)
	}
	if err := r.MarkSignatoryCopy(last.ID, MustParseDate("2025-06-22"), false, ""); err == nil {
		t.Error("a copy was recorded for an act before 21 June 2025")
	}
	if err := r.MarkSignatoryCopy(jurat.ID, MustParseDate("2025-06-24"), false, ""); err == nil {
		t.Error("a copy was recorded against a jurat")
	}
	if err := r.MarkSignatoryCopy(first.ID, MustParseDate("2025-06-20"), false, ""); err == nil {
		t.Error("a copy dated before the act was accepted")
	}
	if err := r.MarkSignatoryCopy(first.ID, MustParseDate("2025-06-24"), false, "e-mailed"); err != nil {
		t.Fatal(err)
	}
	if c := r.Monthly(MustParseDate("2025-06-01"), MustParseDate("2025-06-27")).Copies[0]; c.Overdue || c.SentOn.String() != "2025-06-24" {
		t.Errorf("after recording: %+v", c)
	}
	if err := r.MarkSignatoryCopy(first.ID, Date{}, true, "waived in writing"); err != nil {
		t.Fatal(err)
	}
	if c := r.Monthly(MustParseDate("2025-06-01"), MustParseDate("2025-06-27")).Copies[0]; !c.Waived || !c.SentOn.Zero() {
		t.Errorf("after waiver: %+v", c)
	}
}

// A month forwarded in the e-mail period before this tool drafted the e-mail
// was drawn with the paper wording; reopened, it says so rather than showing
// the amended certification as if that had gone (review, 29 Dec 2026).
func TestAMonthForwardedOnPaperWordingInTheEmailPeriodIsFlagged(t *testing.T) {
	r := newTestRegister(t)
	mustAppend(t, r, actOn("2025-06-23", 14, Acknowledgment, "Deed of Donation", Pesos(500)), "", NewStamp(MustParseDate("2025-06-23"), 17, 0))
	june := MustParseDate("2025-06-01")
	cases := []struct {
		filedOn string
		flagged bool
	}{{"2025-07-08", true}, {"2026-12-28", true}, {"2026-12-29", false}}
	for _, c := range cases {
		if err := r.MarkFiled(june, MustParseDate(c.filedOn), "Hand-carried", false); err != nil {
			t.Fatal(err)
		}
		got := r.Monthly(june, MustParseDate("2026-12-29"))
		if (got.EarlierPaper != "") != c.flagged || (c.flagged && !strings.Contains(got.EarlierPaper, c.filedOn)) {
			t.Errorf("forwarded %s: notice %q", c.filedOn, got.EarlierPaper)
		}
	}
	if pack := r.Monthly(june, MustParseDate("2026-12-29")).Email; !strings.Contains(strings.Join(pack.Checklist, " "), "Rule V, Sec. 3") {
		t.Errorf("the checklist does not say scanning and sending are free: %q", pack.Checklist)
	}
	// Nothing owed on paper, nothing to flag: a month with no acknowledgment.
	r2 := newTestRegister(t)
	mustAppend(t, r2, actOn("2025-06-23", 14, Jurat, "Affidavit of Loss", Pesos(200)), "", NewStamp(MustParseDate("2025-06-23"), 17, 0))
	if err := r2.MarkFiled(june, MustParseDate("2025-07-08"), "", false); err != nil {
		t.Fatal(err)
	}
	if got := r2.Monthly(june, MustParseDate("2026-12-29")); got.EarlierPaper != "" {
		t.Errorf("a month with no duplicate originals was flagged: %q", got.EarlierPaper)
	}
}
