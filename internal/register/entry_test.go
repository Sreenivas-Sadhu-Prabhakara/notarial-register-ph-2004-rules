package register

import (
	"strings"
	"testing"
)

// testCommission is a live commission covering 2026 and 2027, so that an act
// in 2026 raises no commission caution and the entry checks can be read on
// their own.
func testCommission() Commission {
	return Commission{
		NotaryName:   "Atty. A. Reyes",
		RollNumber:   "00000",
		Court:        "Regional Trial Court of Quezon City",
		Territory:    "Quezon City",
		RegularPlace: "Unit 3, 12 Kalayaan Avenue, Quezon City",
		IssuedOn:     MustParseDate("2026-01-05"),
		Book:         "I",
	}
}

// goodAct is a complete acknowledgment: everything Rule VI, Sec. 2(a) asks for.
func goodAct() Entry {
	return Entry{
		Kind:  KindAct,
		ActAt: NewStamp(MustParseDate("2026-05-04"), 9, 0),
		Act:   Acknowledgment,
		Title: "Deed of Absolute Sale of a motor vehicle",
		Parties: []Party{{
			Role:        Principal,
			Name:        "Maria Dela Cruz",
			Address:     "19 Mabini Street, Barangay Holy Spirit, Quezon City",
			Evidence:    IDDocument,
			IDType:      "Philippine passport",
			IDNumber:    "P1234567A",
			IDIssuedBy:  "Department of Foreign Affairs",
			IDExpiresOn: MustParseDate("2030-01-01"),
			Mark:        Signed,
		}},
		Fee: Pesos(500),
	}
}

func messages(problems []Problem) string {
	parts := []string{}
	for _, p := range problems {
		parts = append(parts, string(p.Severity)+": "+p.Message+" ["+p.Basis+"]")
	}
	return strings.Join(parts, "\n")
}

func hasBlocker(problems []Problem, substring string) bool {
	for _, p := range problems {
		if p.Severity == Blocking && strings.Contains(p.Message, substring) {
			return true
		}
	}
	return false
}

func hasCaution(problems []Problem, substring string) bool {
	for _, p := range problems {
		if p.Severity == Caution && strings.Contains(p.Message, substring) {
			return true
		}
	}
	return false
}

func TestACompleteActPassesEveryCheck(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 10, 35)
	problems := goodAct().Check(DefaultParams(), testCommission(), now)
	if len(Blockers(problems)) != 0 {
		t.Fatalf("a complete acknowledgment was blocked:\n%s", messages(problems))
	}
	if len(Cautions(problems)) != 0 {
		t.Fatalf("a complete acknowledgment raised cautions:\n%s", messages(problems))
	}
}

func TestEveryFieldRuleVISection2Requires(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	params, commission := DefaultParams(), testCommission()

	cases := []struct {
		name   string
		break_ func(e *Entry)
		want   string
	}{
		{"no date or time", func(e *Entry) { e.ActAt = Stamp{} }, "date and time of day are required"},
		{"no act type", func(e *Entry) { e.Act = "" }, "is not a notarial act"},
		{"no title", func(e *Entry) { e.Title = "" }, "title or description"},
		{"no principal", func(e *Entry) { e.Parties = nil }, "name and address of each principal"},
		{"principal with no address", func(e *Entry) { e.Parties[0].Address = "" }, "has no address"},
		{"principal with no name", func(e *Entry) { e.Parties[0].Name = "" }, "has no name"},
		{"no identity basis", func(e *Entry) { e.Parties[0].Evidence = "" }, "how Maria Dela Cruz was identified"},
		{"ID basis with no document", func(e *Entry) { e.Parties[0].IDNumber = "" }, "record the identification document"},
		{"negative fee", func(e *Entry) { e.Fee = -1 }, "fee cannot be negative"},
		{"away from the office with no address", func(e *Entry) { e.OutsideRegularPlace = true; e.PerformedAt = "" }, "address where it was performed"},
		{"a protest with no record of the proceedings", func(e *Entry) { e.Act = Protest; e.Remarks = "" }, "full and true record of the proceedings"},
	}
	for _, c := range cases {
		entry := goodAct()
		c.break_(&entry)
		entry.Normalise()
		problems := entry.Check(params, commission, now)
		if !hasBlocker(problems, c.want) {
			t.Errorf("%s: expected a blocker mentioning %q, got:\n%s", c.name, c.want, messages(problems))
		}
	}
}

func TestAnActCannotBeDatedInTheFuture(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	entry := goodAct()
	entry.ActAt = NewStamp(MustParseDate("2026-05-05"), 9, 0)
	if !hasBlocker(entry.Check(DefaultParams(), testCommission(), now), "in the future") {
		t.Error("a register records what has happened; a future-dated act must be refused")
	}
	// Later the same day is fine.
	entry.ActAt = NewStamp(MustParseDate("2026-05-04"), 9, 59)
	if problems := entry.Check(DefaultParams(), testCommission(), now); len(Blockers(problems)) != 0 {
		t.Errorf("an act earlier the same day was blocked:\n%s", messages(problems))
	}
}

func TestIdentityByCredibleWitnessesNeedsThoseWitnessesNamedAndAddressed(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	params, commission := DefaultParams(), testCommission()

	// One credible witness, none named: Rule II, Sec. 12(b) read with
	// Rule VI, Sec. 2(a)(7).
	entry := goodAct()
	entry.Parties[0].Evidence = OneCredibleWitness
	entry.Parties[0].IDType, entry.Parties[0].IDNumber = "", ""
	if !hasBlocker(entry.Check(params, commission, now), "only 0 are named") {
		t.Errorf("a witness-based identity with no witness on the entry should be blocked:\n%s",
			messages(entry.Check(params, commission, now)))
	}

	// Named but with no address: still incomplete.
	entry.Parties = append(entry.Parties, Party{Role: CredibleWitness, Name: "Jose Santos", Mark: Signed})
	if !hasBlocker(entry.Check(params, commission, now), "name AND address of each credible witness") {
		t.Errorf("a credible witness with no address should be blocked:\n%s",
			messages(entry.Check(params, commission, now)))
	}

	// Named and addressed: complete.
	entry.Parties[1].Address = "7 Rizal Street, Quezon City"
	if problems := entry.Check(params, commission, now); len(Blockers(problems)) != 0 {
		t.Errorf("a named and addressed credible witness should satisfy the rule:\n%s", messages(problems))
	}

	// Two witnesses required, one given.
	entry.Parties[0].Evidence = TwoCredibleWitnesses
	if !hasBlocker(entry.Check(params, commission, now), "only 1 are named") {
		t.Errorf("two credible witnesses are required and only one is named:\n%s",
			messages(entry.Check(params, commission, now)))
	}
	// Two given, but neither shows documentary identification: a caution, not
	// a blocker, because the rule asks the notary to have seen it, not the
	// register to repeat it.
	entry.Parties = append(entry.Parties,
		Party{Role: CredibleWitness, Name: "Ana Lim", Address: "9 Bonifacio Street, Quezon City", Mark: Signed})
	problems := entry.Check(params, commission, now)
	if len(Blockers(problems)) != 0 {
		t.Errorf("two named and addressed witnesses should not be blocked:\n%s", messages(problems))
	}
	if !hasCaution(problems, "documentary identification") {
		t.Errorf("two-witness identity should ask for each witness's documentary identification:\n%s", messages(problems))
	}
}

func TestPersonallyKnownNeedsNoDocument(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	entry := goodAct()
	entry.Parties[0].Evidence = PersonallyKnown
	entry.Parties[0].IDType, entry.Parties[0].IDNumber, entry.Parties[0].IDIssuedBy = "", "", ""
	entry.Parties[0].IDExpiresOn = Date{}
	problems := entry.Check(DefaultParams(), testCommission(), now)
	if len(Blockers(problems)) != 0 || len(Cautions(problems)) != 0 {
		t.Errorf("Rule IV, Sec. 2(b)(2) allows a principal personally known to the notary:\n%s", messages(problems))
	}
}

func TestAnExpiredIdentityDocumentIsFlaggedNotRefused(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	entry := goodAct()
	entry.Parties[0].IDExpiresOn = MustParseDate("2026-01-31")
	problems := entry.Check(DefaultParams(), testCommission(), now)
	if len(Blockers(problems)) != 0 {
		t.Errorf("the register must still record an act that was performed:\n%s", messages(problems))
	}
	if !hasCaution(problems, "expired on 2026-01-31") {
		t.Errorf("Rule II, Sec. 12(a) calls for a CURRENT document; expected a caution:\n%s", messages(problems))
	}
	// An ID with no expiry printed on it is not a problem at all.
	entry.Parties[0].IDExpiresOn = Date{}
	if problems := entry.Check(DefaultParams(), testCommission(), now); len(Cautions(problems)) != 0 {
		t.Errorf("an absent expiry date is not an error:\n%s", messages(problems))
	}
}

func TestAnUnrecordedRegisterSignatureIsFlagged(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	entry := goodAct()
	entry.Parties[0].Mark = NotRecorded
	problems := entry.Check(DefaultParams(), testCommission(), now)
	if len(Blockers(problems)) != 0 {
		t.Errorf("Rule VI, Sec. 3 is about the paper register, so this is a caution:\n%s", messages(problems))
	}
	if !hasCaution(problems, "signed it or affixed a thumb") {
		t.Errorf("expected a Rule VI, Sec. 3 caution:\n%s", messages(problems))
	}
}

func TestAFeeAboveTheNotarysOwnCeilingIsRecordedAndFlagged(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	params := DefaultParams()
	// The Rules prescribe no amounts, so nothing is flagged until the notary
	// enters their own schedule.
	entry := goodAct()
	entry.Fee = Pesos(5000)
	if problems := entry.Check(params, testCommission(), now); len(problems) != 0 {
		t.Errorf("with no ceiling entered the tool should say nothing about the amount:\n%s", messages(problems))
	}

	params.FeeCeilings[Acknowledgment] = Pesos(200)
	problems := entry.Check(params, testCommission(), now)
	if len(Blockers(problems)) != 0 {
		t.Errorf("the register records what was charged; this is a caution:\n%s", messages(problems))
	}
	if !hasCaution(problems, "above the ₱200.00 you entered") {
		t.Errorf("expected a Rule V, Sec. 1 caution:\n%s", messages(problems))
	}
	// At the ceiling exactly: nothing to say.
	entry.Fee = Pesos(200)
	if problems := entry.Check(params, testCommission(), now); len(problems) != 0 {
		t.Errorf("a fee at the ceiling is within it:\n%s", messages(problems))
	}
}

func TestAWaivedFeeIsARealAnswer(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	entry := goodAct()
	entry.Fee = 0
	if problems := entry.Check(DefaultParams(), testCommission(), now); len(problems) != 0 {
		t.Errorf("Rule V, Sec. 1 allows the fee to be waived in whole or in part:\n%s", messages(problems))
	}
}

func TestActAwayFromTheRegularPlaceCarriesTheRuleIVWarning(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	entry := goodAct()
	entry.OutsideRegularPlace = true
	entry.PerformedAt = "Ward 4, St. Luke's Medical Center, Quezon City"
	problems := entry.Check(DefaultParams(), testCommission(), now)
	if len(Blockers(problems)) != 0 {
		t.Errorf("with the address recorded, Sec. 2(a)(9) is satisfied:\n%s", messages(problems))
	}
	if !hasCaution(problems, "outside the regular place of work") {
		t.Errorf("expected the Rule IV, Sec. 2(a) caution:\n%s", messages(problems))
	}
}

func TestARefusalHasToRecordItsReasons(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 12, 0)
	entry := Entry{Kind: KindRefusal, ActAt: now, Title: "Affidavit of loss"}
	if !hasBlocker(entry.Check(DefaultParams(), testCommission(), now), "reasons and circumstances") {
		t.Error("Rule VI, Sec. 2(b) requires the reasons and circumstances to be recorded")
	}
	entry.Reasons = "The affiant could not produce competent evidence of identity and is not personally known to me."
	if problems := entry.Check(DefaultParams(), testCommission(), now); len(Blockers(problems)) != 0 {
		t.Errorf("a refusal with reasons is a complete entry:\n%s", messages(problems))
	}
}

func TestAnInspectionEntryFollowsRuleVISection4(t *testing.T) {
	now := NewStamp(MustParseDate("2026-05-04"), 15, 0)
	params, commission := DefaultParams(), testCommission()

	// Granted, but the person has not signed the separate dated entry.
	entry := Entry{
		Kind:    KindInspection,
		ActAt:   now,
		Granted: true,
		Sought:  "March 2026 · Acknowledgment · principal: Maria Dela Cruz",
		Parties: []Party{{Role: Principal, Name: "Pedro Bautista", Address: "4 Luna Street, Quezon City"}},
	}
	if !hasBlocker(entry.Check(params, commission, now), "affixes a signature and a thumb") {
		t.Errorf("Rule VI, Sec. 4(a)(2) requires a signature and mark in the register:\n%s",
			messages(entry.Check(params, commission, now)))
	}
	entry.Parties[0].Mark = Signed
	problems := entry.Check(params, commission, now)
	if len(Blockers(problems)) != 0 {
		t.Errorf("a signed inspection entry is complete:\n%s", messages(problems))
	}
	if !hasCaution(problems, "personally known to the notary or proven through competent evidence") {
		t.Errorf("Rule VI, Sec. 4(a)(1) should be raised:\n%s", messages(problems))
	}

	// Granted with nothing specified: Sec. 4(a)(3) and (4) are the whole point
	// — the person is shown only what they asked for.
	entry.Sought = ""
	if !hasBlocker(entry.Check(params, commission, now), "month, the year, the type of instrument") {
		t.Error("Rule VI, Sec. 4(a)(3) requires the request to be specified and recorded")
	}

	// Denied with no reasons: Sec. 4(c).
	denied := Entry{Kind: KindInspection, ActAt: now, Granted: false,
		Parties: []Party{{Role: Principal, Name: "Pedro Bautista"}}}
	if !hasBlocker(denied.Check(params, commission, now), "why the inspection was refused") {
		t.Error("Rule VI, Sec. 4(c) requires the ground for refusing access to be recorded")
	}
}

func TestReferenceIsTheBlockThatGoesOnTheInstrument(t *testing.T) {
	entry := Entry{Kind: KindAct, DocNumber: 143, Page: 29, Book: "III", Series: 2026}
	want := "Doc. No. 143; Page No. 29; Book No. III; Series of 2026."
	if got := entry.Reference(); got != want {
		t.Errorf("Reference() = %q, want %q", got, want)
	}
	// Only a notarial act takes a document number: Rule VI, Sec. 2(e).
	entry.Kind = KindInspection
	entry.DocNumber = 0
	if got := entry.Reference(); got != "" {
		t.Errorf("a non-act entry should carry no document reference, got %q", got)
	}
}

func TestNormaliseDropsEmptyPartyRowsAndClipsLongText(t *testing.T) {
	entry := goodAct()
	entry.Parties = append(entry.Parties, Party{Role: Principal}, Party{Role: CredibleWitness, Name: "  Ana  "})
	entry.Title = strings.Repeat("x", MaxTextLen+200)
	entry.Normalise()

	if len(entry.Parties) != 2 {
		t.Fatalf("an empty party row should be dropped, got %d parties", len(entry.Parties))
	}
	if entry.Parties[1].Name != "Ana" {
		t.Errorf("names should be trimmed, got %q", entry.Parties[1].Name)
	}
	if len(entry.Title) > MaxTextLen {
		t.Errorf("the title should be clipped to %d, got %d", MaxTextLen, len(entry.Title))
	}
}

func TestFirstBlockerNamesOneAndCountsTheRest(t *testing.T) {
	if err := FirstBlocker(nil); err != nil {
		t.Errorf("no problems should be no error, got %v", err)
	}
	one := []Problem{{Severity: Blocking, Message: "no title", Basis: "Rule VI, Sec. 2(a)(4)"}}
	if err := FirstBlocker(one); err == nil || !strings.Contains(err.Error(), "Rule VI, Sec. 2(a)(4)") {
		t.Errorf("the error should name the rule, got %v", err)
	}
	two := append(one, Problem{Severity: Blocking, Message: "no principal", Basis: "Rule VI, Sec. 2(a)(5)"},
		Problem{Severity: Caution, Message: "ignored", Basis: "x"})
	err := FirstBlocker(two)
	if err == nil || !strings.Contains(err.Error(), "and 1 more") {
		t.Errorf("the error should count the remaining blockers and ignore cautions, got %v", err)
	}
}

func TestParseHelpersRefuseWhatIsNotInTheRules(t *testing.T) {
	if _, err := ParseAct("notarial-something"); err == nil {
		t.Error("an act not in Rule IV, Sec. 1(a) should be refused")
	}
	if act, err := ParseAct("Acknowledgement"); err != nil || act != Acknowledgment {
		t.Errorf("the common spelling should be accepted: %v, %v", act, err)
	}
	if act, err := ParseAct("signature witnessing"); err != nil || act != SignatureWitnessing {
		t.Errorf("the label form should be accepted: %v, %v", act, err)
	}
	if _, err := ParseEvidence("i-know-him"); err == nil {
		t.Error("an identity basis not in Rule II, Sec. 12 should be refused")
	}
	if evidence, err := ParseEvidence("ID"); err != nil || evidence != IDDocument {
		t.Errorf("ParseEvidence(ID) = %v, %v", evidence, err)
	}
	if mark, err := ParseMark("thumb"); err != nil || mark != Thumbmark {
		t.Errorf("ParseMark(thumb) = %v, %v", mark, err)
	}
	if _, err := ParseMark("scrawl"); err == nil {
		t.Error("ParseMark should refuse something that is not a signature or a mark")
	}
	if role, err := ParseRole(""); err != nil || role != Principal {
		t.Errorf("an unstated role defaults to principal: %v, %v", role, err)
	}
}
