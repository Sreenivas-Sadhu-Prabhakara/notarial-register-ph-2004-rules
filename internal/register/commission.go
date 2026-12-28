package register

import (
	"fmt"
	"strings"
	"time"
)

// Commission is the notary's own particulars and the term of the commission
// the register belongs to. It is the header page of the bound book, and the
// block at the foot of the monthly covering letter.
//
// Nothing here is verified against anything: the tool has no connection to the
// commissioning court or to the Office of the Court Administrator, and it
// cannot tell whether a commission is live. It records what the notary typed
// off their own commission and does the arithmetic the Rules describe.
type Commission struct {
	NotaryName string `json:"notaryName"`
	// RollNumber is the notary's number in the Roll of Attorneys. Only a
	// member of the Philippine Bar in good standing may be commissioned —
	// Rule III, Section 1 — so the register carries it.
	RollNumber string `json:"rollNumber"`
	IBPChapter string `json:"ibpChapter"`
	// CommissionNumber is whatever the commissioning court put on the
	// commission.
	CommissionNumber string `json:"commissionNumber"`
	// Court is the Regional Trial Court whose Executive Judge issued the
	// commission, and Territory is the territorial jurisdiction within which
	// the notary may act — Rule III, Section 11.
	Court     string `json:"court"`
	Territory string `json:"territory"`
	// ClerkOfCourt is the office the monthly copies are forwarded to under
	// Rule VI, Section 2(h). It is free text because the address differs by
	// court and the Rules name the officer, not an address.
	ClerkOfCourt string `json:"clerkOfCourt"`
	// EmailOfRecord is the address the duplicate originals are e-mailed from
	// (Rule III, Sec. 15 as amended, from 21 June 2025), and EmailNotifiedOn
	// the day it was notified to the Executive Judge.
	EmailOfRecord   string `json:"emailOfRecord"`
	EmailNotifiedOn Date   `json:"emailNotifiedOn"`
	// RegularPlace is the notary's regular place of work or business —
	// Rule II, Section 11. An act performed anywhere else has to record the
	// address where it was performed: Rule VI, Section 2(a)(9).
	RegularPlace string `json:"regularPlace"`
	// IssuedOn is the date on the commission.
	IssuedOn Date `json:"issuedOn"`
	// ExpiresOn, if set, overrides the computed expiry. The Rules fix the
	// term, but an Executive Judge's commission is the document that governs
	// and the date printed on it always wins over this tool's arithmetic.
	ExpiresOn Date `json:"expiresOn"`
	// Book is the number of the bound book currently in use, which goes into
	// the "Book No." on every instrument.
	Book string `json:"book"`
	// Surrendered records that the register and seal have been delivered to
	// the Executive Judge under Rule VI, Section 5(b), with the date.
	SurrenderedOn Date `json:"surrenderedOn"`
}

// Normalise trims the text fields and fills in the book number so an
// instrument never carries a blank one silently.
func (c *Commission) Normalise() {
	c.NotaryName = clip(c.NotaryName, MaxTextLen)
	c.RollNumber = clip(c.RollNumber, 60)
	c.IBPChapter = clip(c.IBPChapter, MaxTextLen)
	c.CommissionNumber = clip(c.CommissionNumber, 60)
	c.Court = clip(c.Court, MaxTextLen)
	c.Territory = clip(c.Territory, MaxTextLen)
	c.ClerkOfCourt = clip(c.ClerkOfCourt, MaxTextLen)
	c.EmailOfRecord = clip(strings.TrimSpace(c.EmailOfRecord), 254)
	c.RegularPlace = clip(c.RegularPlace, MaxTextLen)
	c.Book = clip(c.Book, 40)
}

// TermStart is the first day of January of the year in which the commissioning
// was made — Rule III, Section 11 — which is the date the two-year term runs
// from however late in the year the commission was actually issued.
func (c Commission) TermStart() Date {
	if c.IssuedOn.Zero() {
		return Date{}
	}
	return NewDate(c.IssuedOn.Year, time.January, 1)
}

// TermEnd is the last day the commission runs to. Rule III, Section 11 gives a
// period of two years commencing the first day of January of the commissioning
// year, so a commission issued at any point in 2026 runs through 31 December
// 2027. A date typed into ExpiresOn overrides this: the paper governs.
func (c Commission) TermEnd(p Params) Date {
	if !c.ExpiresOn.Zero() {
		return c.ExpiresOn
	}
	start := c.TermStart()
	if start.Zero() {
		return Date{}
	}
	years := p.CommissionTermYears
	if years < 1 {
		years = CommissionTermYears
	}
	return NewDate(start.Year+years-1, time.December, 31)
}

// EffectiveStart is the first day on which this notary could in fact perform a
// notarial act: the later of the start of the term and the day the commission
// was issued. The term commences in January by operation of Rule III, Section
// 11, but a commission issued in March does not reach back and authorise an
// act performed in February.
func (c Commission) EffectiveStart() Date {
	start := c.TermStart()
	if start.Zero() {
		return Date{}
	}
	if c.IssuedOn.After(start) {
		return c.IssuedOn
	}
	return start
}

// Covers reports whether an act on that day falls inside the commission.
// A commission whose dates have not been typed in covers nothing, and the
// caller is told so rather than being given a false yes.
func (c Commission) Covers(d Date, p Params) bool {
	start, end := c.EffectiveStart(), c.TermEnd(p)
	if start.Zero() || end.Zero() || d.Zero() {
		return false
	}
	return !d.Before(start) && !d.After(end)
}

// CheckAct raises what is wrong with performing a notarial act on that date,
// given this commission.
//
// Both findings are cautions and not blockers. If an act was performed outside
// the term of a commission then the register still has to record it: a notary
// who has done this needs the entry to exist, needs to know, and needs to take
// advice. Refusing to write the line would only hide it.
func (c Commission) CheckAct(d Date, p Params) []Problem {
	problems := []Problem{}
	if d.Zero() {
		return problems
	}
	start, end := c.EffectiveStart(), c.TermEnd(p) // the notary's own term length, not the default
	if start.Zero() || end.Zero() {
		problems = append(problems, caution("Rule III, Sec. 11",
			"no commission dates are recorded, so the tool cannot tell whether this act falls inside your commission; fill them in under the notary's details"))
		return problems
	}
	if d.Before(start) {
		problems = append(problems, caution("Rule III, Sec. 11",
			"the act is dated %s, before your commission took effect on %s", d, start))
	}
	if d.After(end) {
		problems = append(problems, caution("Rule III, Sec. 11",
			"the act is dated %s, after your commission expired on %s", d, end))
	}
	return problems
}

// CommissionStatus is the answer to "where does my commission stand today".
type CommissionStatus struct {
	Known bool `json:"known"`
	// Start is the day the notary could first act, End the last day of the
	// term.
	Start Date `json:"start"`
	End   Date `json:"end"`
	// TermStart is the statutory 1 January the term runs from, shown beside
	// Start so that the difference between the two is visible when a
	// commission was issued mid-year.
	TermStart Date `json:"termStart"`
	// DaysLeft is whole days from the date asked about to the last day of the
	// term, so the last day itself reads nought and is not yet expired.
	DaysLeft int  `json:"daysLeft"`
	Expired  bool `json:"expired"`
	// RenewalOpensOn is the first day a renewal application may be filed, and
	// InRenewalWindow says the date asked about is inside it.
	RenewalOpensOn  Date `json:"renewalOpensOn"`
	InRenewalWindow bool `json:"inRenewalWindow"`
	// SurrenderDueOn is when the register and seal have to be with the
	// Executive Judge after the commission ends — Rule VI, Section 5(b) —
	// and Surrendered says it has been done.
	SurrenderDueOn Date `json:"surrenderDueOn"`
	Surrendered    bool `json:"surrendered"`
	// Message is the status in one sentence, and Basis the provision behind
	// it.
	Message string `json:"message"`
	Basis   string `json:"basis"`
}

// Status works out where the commission stands on the day asked about.
func (c Commission) Status(asOf Date, p Params) CommissionStatus {
	out := CommissionStatus{
		TermStart: c.TermStart(),
		Start:     c.EffectiveStart(),
		End:       c.TermEnd(p),
		Basis:     "Rule III, Secs. 11 and 13 · Rule VI, Sec. 5(b)",
	}
	if out.Start.Zero() || out.End.Zero() {
		out.Message = "No commission dates recorded. Fill in the date on your commission so the tool can check acts against the term."
		return out
	}
	out.Known = true

	window := p.RenewalWindowDays
	if window < 0 {
		window = CommissionRenewalWindowDays
	}
	out.RenewalOpensOn = AddDays(out.End, -window)
	out.SurrenderDueOn = AddDays(out.End, RegisterSurrenderDays)
	out.Surrendered = !c.SurrenderedOn.Zero()

	if asOf.Zero() {
		asOf = Today()
	}
	out.DaysLeft = DaysBetween(asOf, out.End)
	out.Expired = out.DaysLeft < 0
	out.InRenewalWindow = !out.Expired && !asOf.Before(out.RenewalOpensOn)

	switch {
	case out.Expired && out.Surrendered:
		out.Message = fmt.Sprintf("The commission expired on %s. The register and seal were delivered to the Executive Judge on %s.",
			out.End, c.SurrenderedOn)
	case out.Expired:
		out.Message = fmt.Sprintf("The commission expired on %s, %d days ago. Rule VI, Sec. 5(b): the notarial register and seal are delivered to the Executive Judge within ten days of expiry — by %s.",
			out.End, -out.DaysLeft, out.SurrenderDueOn)
	case out.InRenewalWindow:
		out.Message = fmt.Sprintf("The commission runs to %s, %d days away. The renewal window opened on %s: Rule III, Sec. 13 allows a written application to the Executive Judge within forty-five days before expiry.",
			out.End, out.DaysLeft, out.RenewalOpensOn)
	default:
		out.Message = fmt.Sprintf("The commission runs to %s, %d days away. The renewal window opens on %s.",
			out.End, out.DaysLeft, out.RenewalOpensOn)
	}
	return out
}

// Signature is the block a covering letter or a register header page carries,
// built from whatever has been filled in and leaving out what has not.
func (c Commission) Signature(p Params) string {
	lines := []string{}
	if c.NotaryName != "" {
		lines = append(lines, c.NotaryName)
	}
	if c.RollNumber != "" {
		lines = append(lines, "Roll of Attorneys No. "+c.RollNumber)
	}
	if c.IBPChapter != "" {
		lines = append(lines, "IBP "+c.IBPChapter)
	}
	if c.CommissionNumber != "" {
		lines = append(lines, "Notarial Commission No. "+c.CommissionNumber)
	}
	if end := c.TermEnd(p); !end.Zero() {
		lines = append(lines, "Commission expires "+end.String())
	}
	if c.Territory != "" {
		lines = append(lines, "For "+c.Territory)
	}
	if c.RegularPlace != "" {
		lines = append(lines, c.RegularPlace)
	}
	return strings.Join(lines, "\n")
}
