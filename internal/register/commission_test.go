package register

import (
	"strings"
	"testing"
)

func TestTheTermRunsFromTheFirstOfJanuaryOfTheCommissioningYear(t *testing.T) {
	params := DefaultParams()
	// Rule III, Sec. 11: two years commencing the first day of January of the
	// year in which the commissioning is made. A commission issued in
	// September 2026 therefore still runs out on 31 December 2027 — it does
	// not get two years from September.
	september := Commission{IssuedOn: MustParseDate("2026-09-14")}
	if got := september.TermStart().String(); got != "2026-01-01" {
		t.Errorf("TermStart = %s, want 2026-01-01", got)
	}
	if got := september.TermEnd(params).String(); got != "2027-12-31" {
		t.Errorf("TermEnd = %s, want 2027-12-31", got)
	}
	// And a commission issued on 2 January of the same year ends on the same
	// day, which is the point of the rule.
	january := Commission{IssuedOn: MustParseDate("2026-01-02")}
	if january.TermEnd(params) != september.TermEnd(params) {
		t.Error("two commissions made in the same year should expire on the same day")
	}
}

func TestTheDateOnThePaperOverridesTheArithmetic(t *testing.T) {
	commission := Commission{
		IssuedOn:  MustParseDate("2026-09-14"),
		ExpiresOn: MustParseDate("2028-06-30"),
	}
	if got := commission.TermEnd(DefaultParams()).String(); got != "2028-06-30" {
		t.Errorf("TermEnd = %s; a date typed off the commission must win over the computed one", got)
	}
}

func TestTheCommissionDoesNotReachBackBeforeItWasIssued(t *testing.T) {
	params := DefaultParams()
	commission := Commission{IssuedOn: MustParseDate("2026-09-14")}
	if got := commission.EffectiveStart().String(); got != "2026-09-14" {
		t.Errorf("EffectiveStart = %s; the term commences in January but the commission does not exist until it is issued", got)
	}
	if commission.Covers(MustParseDate("2026-03-01"), params) {
		t.Error("an act in March cannot be covered by a commission issued in September")
	}
	if !commission.Covers(MustParseDate("2027-12-31"), params) {
		t.Error("the last day of the term is inside the term")
	}
	if commission.Covers(MustParseDate("2028-01-01"), params) {
		t.Error("the day after the term is outside it")
	}
	// An early-January commission takes effect on the 1st.
	early := Commission{IssuedOn: MustParseDate("2026-01-01")}
	if got := early.EffectiveStart().String(); got != "2026-01-01" {
		t.Errorf("EffectiveStart = %s", got)
	}
}

func TestACommissionWithNoDatesCoversNothingAndSaysSo(t *testing.T) {
	var blank Commission
	if blank.Covers(MustParseDate("2026-05-04"), DefaultParams()) {
		t.Error("a commission whose dates were never typed in must not be reported as covering an act")
	}
	problems := blank.CheckAct(MustParseDate("2026-05-04"), DefaultParams())
	if !hasCaution(problems, "no commission dates are recorded") {
		t.Errorf("the notary should be told the tool cannot check:\n%s", messages(problems))
	}
	status := blank.Status(MustParseDate("2026-05-04"), DefaultParams())
	if status.Known {
		t.Error("Status.Known should be false with no dates")
	}
	if !strings.Contains(status.Message, "No commission dates recorded") {
		t.Errorf("Status.Message = %q", status.Message)
	}
}

func TestAnActOutsideTheTermIsFlaggedButStillRecordable(t *testing.T) {
	commission := Commission{IssuedOn: MustParseDate("2026-01-05")}

	before := commission.CheckAct(MustParseDate("2025-12-20"), DefaultParams())
	if !hasCaution(before, "before your commission took effect on 2026-01-05") {
		t.Errorf("an act before the commission should be flagged:\n%s", messages(before))
	}
	after := commission.CheckAct(MustParseDate("2028-01-02"), DefaultParams())
	if !hasCaution(after, "after your commission expired on 2027-12-31") {
		t.Errorf("an act after the commission should be flagged:\n%s", messages(after))
	}
	for _, problems := range [][]Problem{before, after} {
		if len(Blockers(problems)) != 0 {
			t.Errorf("the register must still record an act that was in fact performed:\n%s", messages(problems))
		}
	}
	if problems := commission.CheckAct(MustParseDate("2026-05-04"), DefaultParams()); len(problems) != 0 {
		t.Errorf("an act inside the term should raise nothing:\n%s", messages(problems))
	}
}

func TestTheRenewalWindowIsFortyFiveDaysBeforeExpiry(t *testing.T) {
	params := DefaultParams()
	commission := Commission{IssuedOn: MustParseDate("2026-01-05")}

	// Rule III, Sec. 13: within forty-five days before the expiration.
	// 31 December 2027 less 45 days is 16 November 2027.
	status := commission.Status(MustParseDate("2027-11-15"), params)
	if got := status.RenewalOpensOn.String(); got != "2027-11-16" {
		t.Fatalf("RenewalOpensOn = %s, want 2027-11-16", got)
	}
	if status.InRenewalWindow {
		t.Error("the day before the window opens is not inside it")
	}
	if !strings.Contains(status.Message, "renewal window opens on") {
		t.Errorf("Status.Message = %q", status.Message)
	}

	opened := commission.Status(MustParseDate("2027-11-16"), params)
	if !opened.InRenewalWindow || opened.Expired {
		t.Errorf("the first day of the window is inside it: %+v", opened)
	}
	if !strings.Contains(opened.Message, "Rule III, Sec. 13") {
		t.Errorf("the message should cite the rule, got %q", opened.Message)
	}
}

func TestTheLastDayOfTheTermReadsNoughtDaysAndIsNotYetExpired(t *testing.T) {
	params := DefaultParams()
	commission := Commission{IssuedOn: MustParseDate("2026-01-05")}

	last := commission.Status(MustParseDate("2027-12-31"), params)
	if last.DaysLeft != 0 || last.Expired {
		t.Errorf("on the last day: DaysLeft = %d, Expired = %v; want 0 and false", last.DaysLeft, last.Expired)
	}
	next := commission.Status(MustParseDate("2028-01-01"), params)
	if next.DaysLeft != -1 || !next.Expired {
		t.Errorf("the day after: DaysLeft = %d, Expired = %v; want -1 and true", next.DaysLeft, next.Expired)
	}
	// Rule VI, Sec. 5(b): the register and seal go to the Executive Judge
	// within ten days of expiry.
	if got := next.SurrenderDueOn.String(); got != "2028-01-10" {
		t.Errorf("SurrenderDueOn = %s, want 2028-01-10", got)
	}
	if !strings.Contains(next.Message, "Rule VI, Sec. 5(b)") {
		t.Errorf("an expired commission should point at the surrender duty, got %q", next.Message)
	}
	// Once surrendered, the message changes and stops nagging.
	commission.SurrenderedOn = MustParseDate("2028-01-05")
	done := commission.Status(MustParseDate("2028-01-20"), params)
	if !done.Surrendered || strings.Contains(done.Message, "within ten days") {
		t.Errorf("after surrender the message should record it, got %q", done.Message)
	}
}

func TestTheTermLengthIsEditable(t *testing.T) {
	params := DefaultParams()
	params.CommissionTermYears = 1
	commission := Commission{IssuedOn: MustParseDate("2026-03-01")}
	if got := commission.TermEnd(params).String(); got != "2026-12-31" {
		t.Errorf("with a one-year term, TermEnd = %s, want 2026-12-31", got)
	}
	// A nonsense value falls back to the rule's own figure rather than
	// producing a term that ends before it starts.
	params.CommissionTermYears = 0
	if got := commission.TermEnd(params).String(); got != "2027-12-31" {
		t.Errorf("with a broken term length, TermEnd = %s, want the two-year default", got)
	}
}

func TestSignatureLeavesOutWhatWasNotFilledIn(t *testing.T) {
	block := Commission{NotaryName: "Atty. A. Reyes", IssuedOn: MustParseDate("2026-01-05")}.Signature(DefaultParams())
	if !strings.Contains(block, "Atty. A. Reyes") || !strings.Contains(block, "Commission expires 2027-12-31") {
		t.Errorf("signature block = %q", block)
	}
	if strings.Contains(block, "Roll of Attorneys") {
		t.Errorf("an unfilled field should be left out entirely, got %q", block)
	}
}

// CheckAct reads the notary's own term length, not the default.
func TestCheckActUsesTheEditedTerm(t *testing.T) {
	commission := Commission{IssuedOn: MustParseDate("2026-01-05")}
	p := DefaultParams()
	p.CommissionTermYears = 3
	if problems := commission.CheckAct(MustParseDate("2028-06-01"), p); len(problems) != 0 {
		t.Errorf("an act inside an edited three-year term was flagged:\n%s", messages(problems))
	}
}
