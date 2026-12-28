package register

import (
	"fmt"
	"strings"
)

// Kind is what a line in the register records. Rule VI of the 2004 Rules on
// Notarial Practice puts more than notarial acts in the register: the reasons
// for refusing to perform one, the circumstances of a request to inspect it,
// and the weekly certification of how many acts were performed all belong on
// its pages. Keeping them as kinds of entry rather than as separate lists is
// what makes the tool's pagination match the bound book, where every one of
// them takes up a ruled line.
type Kind string

const (
	// KindAct is a notarial act. Only this kind takes a document number.
	// Rule VI, Section 2(e): the notary gives each instrument a number
	// corresponding to the one in the register, and states on the instrument
	// the page of the register on which it is recorded.
	KindAct Kind = "act"
	// KindRefusal records a refusal to perform a notarial act. Rule VI,
	// Section 2(b): a notary public shall record in the notarial register the
	// reasons and circumstances for not administering an oath or affirmation.
	KindRefusal Kind = "refusal"
	// KindInspection records a request to inspect or copy an entry.
	// Rule VI, Section 4(a) requires the person inspecting to affix a
	// signature and thumb or other mark in the register in a separate, dated
	// entry specifying what they are shown; Section 4(c) requires a refusal
	// where the notary has reasonable ground to believe the request is made
	// with criminal intent or wrongful motive.
	KindInspection Kind = "inspection"
	// KindCorrection corrects or cancels an earlier entry. The 2004 Rules do
	// not prescribe a correction procedure, so the shape here is this tool's:
	// a NEW entry, with its own date, its own author and its own reason,
	// which leaves the original line exactly as it was written. Nothing in
	// this tool erases or rewrites a line that has been recorded.
	KindCorrection Kind = "correction"
	// KindCertification is the weekly certification. Rule VI, Section 2(g):
	// at the end of each week the notary public shall certify in the notarial
	// register the number of instruments or documents executed, sworn to,
	// acknowledged or protested before him; or if none, the certificate shall
	// show this fact.
	KindCertification Kind = "weekly-certification"
	// KindNote is any other circumstance the notary deems of significance or
	// relevance — Rule VI, Section 2(a)(10) — including the notice to the
	// Executive Judge after a register is lost or damaged under Section 5(a).
	KindNote Kind = "note"
)

var kindLabels = map[Kind]string{
	KindAct:           "Notarial act",
	KindRefusal:       "Refusal to perform a notarial act",
	KindInspection:    "Inspection of the register",
	KindCorrection:    "Correction of an earlier entry",
	KindCertification: "Weekly certification",
	KindNote:          "Note",
}

var kindBasis = map[Kind]string{
	KindAct:           "Rule VI, Sec. 2(a)",
	KindRefusal:       "Rule VI, Sec. 2(b)",
	KindInspection:    "Rule VI, Sec. 4",
	KindCorrection:    "no prescribed procedure — this tool's own, append-only",
	KindCertification: "Rule VI, Sec. 2(g)",
	KindNote:          "Rule VI, Sec. 2(a)(10)",
}

// AllKinds lists the kinds in the order the interface offers them.
func AllKinds() []Kind {
	return []Kind{KindAct, KindRefusal, KindInspection, KindCorrection, KindCertification, KindNote}
}

// Known reports whether the kind is one of the six above.
func (k Kind) Known() bool { _, ok := kindLabels[k]; return ok }

// Label is the kind in words.
func (k Kind) Label() string {
	if label, ok := kindLabels[k]; ok {
		return label
	}
	return string(k)
}

// Basis is the provision the kind comes from.
func (k Kind) Basis() string { return kindBasis[k] }

// Party is a person named on an entry: a principal, a credible witness to a
// principal's identity, a witness to the act, or a person who asked to inspect
// the register.
type Party struct {
	Role    Role   `json:"role"`
	Name    string `json:"name"`
	Address string `json:"address"`

	// Evidence is how this person's identity was established. It is required
	// for a principal — Rule VI, Section 2(a)(6) — and left empty for a
	// witness, whose own name and address are what the register needs.
	Evidence Evidence `json:"evidence,omitempty"`
	// IDType, IDNumber and IDIssuedBy describe the identification document
	// where the basis is one. Rule II, Section 12(a): at least one CURRENT
	// identification document issued by an official agency bearing the
	// photograph AND signature of the individual.
	IDType      string `json:"idType,omitempty"`
	IDNumber    string `json:"idNumber,omitempty"`
	IDIssuedBy  string `json:"idIssuedBy,omitempty"`
	IDExpiresOn Date   `json:"idExpiresOn,omitempty"`

	// Mark is how the person signed the register itself — Rule VI, Section 3.
	Mark SignatureMark `json:"mark,omitempty"`
}

// Entry is one line of the notarial register.
//
// An entry is written once. Sequence, Page, Line, DocNumber, RecordedAt and
// RecordedBy are set by the register when the line is appended and are never
// changed afterwards; nothing in this package offers a way to rewrite the
// particulars of an entry that has been recorded, and the only way to change
// what the register says is to append a correction that names the original.
type Entry struct {
	// ID is this tool's own handle on the line, used by a correction to name
	// what it corrects. It is not the document number and never appears on an
	// instrument.
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`

	// Sequence is the line's position in the register, counted across every
	// kind of entry, because every one of them takes a ruled line in the
	// bound book. Page and Line are derived from it and from the number of
	// ruled lines on a page.
	Sequence int `json:"sequence"`
	Page     int `json:"page"`
	Line     int `json:"line"`

	// DocNumber is the "Doc. No." that goes on the instrument itself under
	// Rule VI, Section 2(e). Only a notarial act takes one; it is zero on
	// every other kind of entry.
	DocNumber int `json:"docNumber"`
	// Book is the "Book No." and Series the "Series of ____" that complete
	// the reference on the instrument. The book number is the notary's own;
	// the series is the year of the act.
	Book   string `json:"book"`
	Series int    `json:"series"`

	// RecordedAt is when this line was written, and RecordedBy is who wrote
	// it — the notary, or the secretary writing under the notary's direction.
	// Both are stamped by the register, never supplied by the caller, so an
	// entry cannot be back-dated by typing an earlier time into a form.
	RecordedAt Stamp  `json:"recordedAt"`
	RecordedBy string `json:"recordedBy"`

	// ---- the notarial act: Rule VI, Section 2(a) ----

	// ActAt is the date AND time of day of the notarial act: Section 2(a)(2).
	// It is supplied by the notary and may be earlier than RecordedAt — the
	// Rules require the entry at the time of notarization, and where it was
	// written later the register shows both times rather than hiding the gap.
	ActAt Stamp `json:"actAt"`
	// Act is the type of notarial act: Section 2(a)(3).
	Act Act `json:"act"`
	// Title is the title or description of the instrument, document or
	// proceeding: Section 2(a)(4).
	Title string `json:"title"`
	// Parties are the principals, the credible witnesses to their identity
	// and the witnesses to the act: Sections 2(a)(5), 2(a)(7) and 3.
	Parties []Party `json:"parties"`
	// Fee is the fee charged for the notarial act: Section 2(a)(8). Zero is a
	// real answer — Rule V, Section 1 lets the notary waive it in whole or in
	// part — so a zero fee is recorded and not treated as unfilled.
	Fee Centavos `json:"fee"`
	// TravelFee is the travel fee and expenses charged separately under
	// Rule V, Section 2, in an amount agreed with the principal.
	TravelFee Centavos `json:"travelFee"`
	// PerformedAt is the address where the notarization was performed, which
	// Section 2(a)(9) requires if it was not the notary's regular place of
	// work or business.
	PerformedAt         string `json:"performedAt"`
	OutsideRegularPlace bool   `json:"outsideRegularPlace"`
	// Remarks is any other circumstance the notary deems of significance or
	// relevance: Section 2(a)(10). It also carries the full record of the
	// proceedings on a protest, which Rule VI, Section 2 requires.
	Remarks string `json:"remarks"`

	// ---- the other kinds ----

	// Corrects is the ID of the entry a correction names, and Void says the
	// correction cancels that act rather than restating it.
	Corrects string `json:"corrects,omitempty"`
	Void     bool   `json:"void,omitempty"`
	// Reasons is the reasons and circumstances: for refusing to perform the
	// act (Rule VI, Section 2(b)), for denying an inspection (Section 4(c)),
	// or for a correction.
	Reasons string `json:"reasons,omitempty"`
	// Granted records whether an inspection was allowed. Sought is what the
	// person specified: the month, year, type of instrument and name of the
	// principal, which Section 4(a)(3) requires them to give.
	Granted bool   `json:"granted,omitempty"`
	Sought  string `json:"sought,omitempty"`
	// WeekStarting and Certified are the week covered by a weekly
	// certification and the number of acts certified for it.
	WeekStarting Date `json:"weekStarting,omitempty"`
	Certified    int  `json:"certified,omitempty"`

	// Flags are the cautions raised when the entry was recorded: things the
	// tool noticed that do not stop the line being written but that the
	// notary should know about. They are stored with the entry so that the
	// register still shows them when it is reopened next year.
	Flags []string `json:"flags,omitempty"`
}

// Severity separates a problem that stops an entry being written from one that
// is recorded alongside it.
type Severity string

const (
	// Blocking means the register entry would not comply with Rule VI,
	// Section 2 and the tool will not write it. The notary fixes it and
	// records it; the Rules require the entry at the time of notarization,
	// complete, so there is nothing to be gained by storing half of one.
	Blocking Severity = "blocking"
	// Caution means the line is written and the problem is recorded with it.
	// These are the ones where the tool is not entitled to overrule the
	// notary: a fee above a schedule the notary typed in may be right and the
	// schedule out of date, and the register's job is to say what was
	// actually charged.
	Caution Severity = "caution"
)

// Problem is one thing wrong with an entry, with the provision it comes from
// so that the notary can check the tool rather than trust it.
type Problem struct {
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Basis    string   `json:"basis"`
}

func blocking(basis, format string, args ...any) Problem {
	return Problem{Severity: Blocking, Message: fmt.Sprintf(format, args...), Basis: basis}
}

func caution(basis, format string, args ...any) Problem {
	return Problem{Severity: Caution, Message: fmt.Sprintf(format, args...), Basis: basis}
}

// Blockers returns only the problems that stop an entry being written.
func Blockers(problems []Problem) []Problem {
	out := []Problem{}
	for _, p := range problems {
		if p.Severity == Blocking {
			out = append(out, p)
		}
	}
	return out
}

// Cautions returns the messages of the non-blocking problems, in the form
// stored on the entry.
func Cautions(problems []Problem) []string {
	out := []string{}
	for _, p := range problems {
		if p.Severity == Caution {
			out = append(out, p.Message+" ("+p.Basis+")")
		}
	}
	return out
}

// FirstBlocker turns the blocking problems into one error for an API caller,
// naming the first and counting the rest.
func FirstBlocker(problems []Problem) error {
	blockers := Blockers(problems)
	if len(blockers) == 0 {
		return nil
	}
	if len(blockers) == 1 {
		return fmt.Errorf("%s — %s", blockers[0].Message, blockers[0].Basis)
	}
	return fmt.Errorf("%s — %s (and %d more)", blockers[0].Message, blockers[0].Basis, len(blockers)-1)
}

// ---------- tidying input ----------

func clip(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) > max {
		return strings.TrimSpace(s[:max])
	}
	return s
}

// Normalise trims and clamps everything the notary typed, so that a stray
// newline or a pasted page cannot reach the data file. It changes nothing a
// check depends on beyond whitespace.
func (e *Entry) Normalise() {
	if !e.Kind.Known() {
		e.Kind = KindAct
	}
	e.Title = clip(e.Title, MaxTextLen)
	e.PerformedAt = clip(e.PerformedAt, MaxTextLen)
	e.Remarks = clip(e.Remarks, MaxLongTextLen)
	e.Reasons = clip(e.Reasons, MaxLongTextLen)
	e.Sought = clip(e.Sought, MaxTextLen)
	e.Book = clip(e.Book, 40)
	e.RecordedBy = clip(e.RecordedBy, MaxTextLen)
	e.Corrects = clip(e.Corrects, 64)

	if len(e.Parties) > MaxPrincipals {
		e.Parties = e.Parties[:MaxPrincipals]
	}
	kept := make([]Party, 0, len(e.Parties))
	for _, party := range e.Parties {
		party.Name = clip(party.Name, MaxTextLen)
		party.Address = clip(party.Address, MaxTextLen)
		party.IDType = clip(party.IDType, MaxTextLen)
		party.IDNumber = clip(party.IDNumber, MaxTextLen)
		party.IDIssuedBy = clip(party.IDIssuedBy, MaxTextLen)
		if !party.Role.Known() {
			party.Role = Principal
		}
		if party.Name == "" && party.Address == "" && party.IDNumber == "" {
			continue // an empty row from the form
		}
		kept = append(kept, party)
	}
	e.Parties = kept
	if e.Flags == nil {
		e.Flags = []string{}
	}
}

// Principals are the parties appearing in that role.
func (e Entry) Principals() []Party { return e.partiesIn(Principal) }

// CredibleWitnesses are the witnesses who swore to a principal's identity.
func (e Entry) CredibleWitnesses() []Party { return e.partiesIn(CredibleWitness) }

func (e Entry) partiesIn(role Role) []Party {
	out := []Party{}
	for _, party := range e.Parties {
		if party.Role == role {
			out = append(out, party)
		}
	}
	return out
}

// Total is the fee plus the travel fee, which is what was collected on the
// entry even though Rule V keeps the two apart.
func (e Entry) Total() Centavos { return e.Fee + e.TravelFee }

// Reference is the "Doc. No. __, Page No. __, Book No. __, Series of ____"
// block that Rule VI, Section 2(e) requires to be stated on the instrument
// itself. It is empty for an entry that is not a notarial act.
func (e Entry) Reference() string {
	if e.Kind != KindAct || e.DocNumber == 0 {
		return ""
	}
	book := e.Book
	if book == "" {
		book = "___"
	}
	return fmt.Sprintf("Doc. No. %d; Page No. %d; Book No. %s; Series of %d.",
		e.DocNumber, e.Page, book, e.Series)
}

// ---------- the checks ----------

// Check returns everything wrong with the entry, measured against Rule VI,
// Section 2 of the 2004 Rules on Notarial Practice, the notary's commission
// and the notary's own parameters. It is a pure function of its arguments:
// the same entry checked twice gives the same answer, which is what makes it
// testable without a register behind it.
//
// now is the moment the line is being written, used to catch an act dated in
// the future. Pass the register's clock, not the entry's own.
func (e Entry) Check(p Params, c Commission, now Stamp) []Problem {
	problems := []Problem{}
	add := func(list ...Problem) { problems = append(problems, list...) }

	if !e.Kind.Known() {
		return []Problem{blocking("Rule VI, Sec. 2", "%q is not a kind of register entry", string(e.Kind))}
	}

	// Every kind of entry is dated, and no kind may be dated in the future:
	// a register is a record of what has happened.
	switch e.Kind {
	case KindCertification:
		if e.WeekStarting.Zero() {
			add(blocking("Rule VI, Sec. 2(g)", "a weekly certification has to say which week it certifies"))
		}
	default:
		if e.ActAt.Zero() {
			add(blocking("Rule VI, Sec. 2(a)(2)", "the date and time of day are required"))
		} else {
			if e.ActAt.Date.Year < MinYear || e.ActAt.Date.Year > MaxYear {
				add(blocking("Rule VI, Sec. 2(a)(2)", "%d is not a year this register will record", e.ActAt.Date.Year))
			}
			if !now.Zero() && e.ActAt.After(now) {
				add(blocking("Rule VI, Sec. 2(a)(2)",
					"the entry is dated %s, which is in the future; a register records what has happened", e.ActAt))
			}
		}
	}

	switch e.Kind {
	case KindAct:
		add(e.checkAct(p, c, now)...)
	case KindRefusal:
		if e.Reasons == "" {
			add(blocking("Rule VI, Sec. 2(b)",
				"a refusal has to record the reasons and circumstances for not performing the act"))
		}
		if e.Title == "" {
			add(caution("Rule VI, Sec. 2(b)", "say what was asked for, so the refusal can be read on its own"))
		}
	case KindInspection:
		add(e.checkInspection()...)
	case KindCorrection:
		if e.Corrects == "" {
			add(blocking("append-only register", "a correction has to name the entry it corrects"))
		}
		if e.Reasons == "" {
			add(blocking("append-only register", "a correction has to say what was wrong and why it is being corrected"))
		}
		if !e.Void {
			// A restating correction carries the corrected particulars, so it
			// is checked as an act would be.
			add(e.checkAct(p, c, now)...)
		}
	case KindCertification:
		if e.Certified < 0 {
			add(blocking("Rule VI, Sec. 2(g)", "the number certified cannot be negative"))
		}
	case KindNote:
		if e.Remarks == "" && e.Title == "" {
			add(blocking("Rule VI, Sec. 2(a)(10)", "a note with nothing in it is not a register entry"))
		}
	}

	return problems
}

func (e Entry) checkAct(p Params, c Commission, now Stamp) []Problem {
	problems := []Problem{}
	add := func(list ...Problem) { problems = append(problems, list...) }

	if !e.Act.Known() {
		add(blocking("Rule IV, Sec. 1(a)", "%q is not a notarial act a notary public is empowered to perform", string(e.Act)))
	}
	if e.Title == "" {
		add(blocking("Rule VI, Sec. 2(a)(4)",
			"the title or description of the instrument, document or proceeding is required"))
	}

	principals := e.Principals()
	if len(principals) == 0 {
		add(blocking("Rule VI, Sec. 2(a)(5)", "the name and address of each principal are required"))
	}
	for i, party := range principals {
		where := fmt.Sprintf("principal %d", i+1)
		if party.Name != "" {
			where = party.Name
		}
		if party.Name == "" {
			add(blocking("Rule VI, Sec. 2(a)(5)", "principal %d has no name", i+1))
		}
		if party.Address == "" {
			add(blocking("Rule VI, Sec. 2(a)(5)", "%s has no address", where))
		}
		add(e.checkIdentity(party, where)...)
		if party.Mark == NotRecorded {
			add(caution("Rule VI, Sec. 3(a)(1)",
				"the register does not say whether %s signed it or affixed a thumb or other mark", where))
		}
	}

	for i, party := range e.partiesIn(CredibleWitness) {
		where := fmt.Sprintf("credible witness %d", i+1)
		if party.Name != "" {
			where = party.Name
		}
		if party.Name == "" || party.Address == "" {
			add(blocking("Rule VI, Sec. 2(a)(7)",
				"the name AND address of each credible witness are required; %s is incomplete", where))
		}
		if party.Mark == NotRecorded {
			add(caution("Rule VI, Sec. 3(a)(2)",
				"the register does not say whether %s signed it or affixed a thumb or other mark", where))
		}
	}
	for i, party := range e.partiesIn(InstrumentalWitness) {
		if party.Mark == NotRecorded {
			name := party.Name
			if name == "" {
				name = fmt.Sprintf("witness %d", i+1)
			}
			add(caution("Rule VI, Sec. 3(a)(3)",
				"the register does not say whether %s signed it or affixed a thumb or other mark", name))
		}
	}

	// Rule VI, Sec. 2(a)(9): the address where the notarization was performed
	// if it was not the notary's regular place of work or business.
	if e.OutsideRegularPlace {
		if e.PerformedAt == "" {
			add(blocking("Rule VI, Sec. 2(a)(9)",
				"an act performed away from the regular place of work or business has to record the address where it was performed"))
		}
		add(caution("Rule IV, Sec. 2(a)",
			"a notary public shall not perform a notarial act outside the regular place of work or business except in the cases the Rules allow; record which one applies in the remarks"))
	}

	// Rule VI, Sec. 2: a protest calls for a full and true record of the
	// proceedings in the register itself.
	if e.Act == Protest && e.Remarks == "" {
		add(blocking("Rule VI, Sec. 2",
			"a protest has to carry a full and true record of the proceedings: whether demand was made, by whom, when and where, and the answer given"))
	}

	// Rule VI, Sec. 2(a)(8): the fee charged. Zero is a real answer — Rule V,
	// Sec. 1 allows the fee to be waived in whole or in part — so there is no
	// complaint about a nil fee, only about a negative one.
	if e.Fee < 0 || e.TravelFee < 0 {
		add(blocking("Rule VI, Sec. 2(a)(8)", "a fee cannot be negative"))
	}
	if ceiling, ok := p.FeeCeilings[e.Act]; ok && ceiling > 0 && e.Fee > ceiling {
		add(caution("Rule V, Sec. 1",
			"the fee of %s is above the %s you entered as the maximum for %s; the register records what was charged either way, but check your schedule",
			e.Fee.Peso(), ceiling.Peso(), e.Act.Label()))
	}
	if p.TravelFeeCeiling > 0 && e.TravelFee > p.TravelFeeCeiling {
		add(caution("Rule V, Sec. 2",
			"the travel fee of %s is above the %s you entered as the maximum", e.TravelFee.Peso(), p.TravelFeeCeiling.Peso()))
	}

	// The commission. An act performed outside the term of the commission is
	// the one error in this whole tool that cannot be fixed afterwards, so it
	// is raised loudly — but it is a caution and not a blocker, because the
	// register still has to record an act that was in fact performed.
	add(c.CheckAct(e.ActAt.Date, p)...)

	_ = now
	return problems
}

func (e Entry) checkIdentity(party Party, where string) []Problem {
	problems := []Problem{}
	add := func(list ...Problem) { problems = append(problems, list...) }

	if party.Evidence == "" {
		add(blocking("Rule VI, Sec. 2(a)(6) · Rule IV, Sec. 2(b)(2)",
			"say how %s was identified: personally known to you, or by competent evidence of identity", where))
		return problems
	}
	if !party.Evidence.Known() {
		add(blocking("Rule II, Sec. 12", "%q is not a basis of identity under the Rules", string(party.Evidence)))
		return problems
	}

	if party.Evidence.NeedsDocument() {
		if party.IDType == "" || party.IDNumber == "" {
			add(blocking("Rule VI, Sec. 2(a)(6) · Rule II, Sec. 12(a)",
				"record the identification document for %s: what it is and its number", where))
		}
		if party.IDIssuedBy == "" {
			add(caution("Rule II, Sec. 12(a)",
				"record which official agency issued %s's identification document", where))
		}
		// Rule II, Sec. 12(a) requires a CURRENT document. An expiry date is
		// not always printed, so an absent one is not an error; one that has
		// gone by before the act is.
		if !party.IDExpiresOn.Zero() && !e.ActAt.Date.Zero() && party.IDExpiresOn.Before(e.ActAt.Date) {
			add(caution("Rule II, Sec. 12(a)",
				"%s's identification document expired on %s, before the act on %s; Rule II, Sec. 12(a) calls for a CURRENT document",
				where, party.IDExpiresOn, e.ActAt.Date))
		}
	}

	if needed := party.Evidence.WitnessesNeeded(); needed > 0 {
		have := len(e.partiesIn(CredibleWitness))
		if have < needed {
			add(blocking("Rule II, Sec. 12(b) · Rule VI, Sec. 2(a)(7)",
				"%s was identified by %d credible witness(es) but only %d are named on the entry with a name and address",
				where, needed, have))
		}
		if needed == 2 {
			for _, witness := range e.partiesIn(CredibleWitness) {
				if witness.IDType == "" || witness.IDNumber == "" {
					name := witness.Name
					if name == "" {
						name = "a credible witness"
					}
					add(caution("Rule II, Sec. 12(b)",
						"where identity rests on two credible witnesses, each shows the notary documentary identification; none is recorded for %s", name))
				}
			}
		}
	}

	return problems
}

func (e Entry) checkInspection() []Problem {
	problems := []Problem{}
	add := func(list ...Problem) { problems = append(problems, list...) }

	inspectors := e.Parties
	if len(inspectors) == 0 || inspectors[0].Name == "" {
		add(blocking("Rule VI, Sec. 4(a)", "name the person who asked to inspect the register"))
	}
	if e.Granted {
		if e.Sought == "" {
			add(blocking("Rule VI, Sec. 4(a)(3)",
				"the person inspecting specifies the month, the year, the type of instrument and the name of the principal; record what they specified"))
		}
		for _, inspector := range inspectors {
			if inspector.Mark == NotRecorded {
				name := inspector.Name
				if name == "" {
					name = "the person inspecting"
				}
				add(blocking("Rule VI, Sec. 4(a)(2)",
					"%s affixes a signature and a thumb or other mark in the register in this separate, dated entry", name))
			}
			if inspector.Evidence == "" {
				add(caution("Rule VI, Sec. 4(a)(1)",
					"an inspection is allowed where the person is personally known to the notary or proven through competent evidence of identity; record which"))
			}
		}
	} else if e.Reasons == "" {
		add(blocking("Rule VI, Sec. 4(c)",
			"record why the inspection was refused"))
	}
	return problems
}
