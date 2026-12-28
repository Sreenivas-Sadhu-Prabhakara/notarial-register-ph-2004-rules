package register

import "time"

// Every period, fee and threshold this tool uses lives in this file. Each one
// is a named constant that is only a STARTING VALUE: it is copied into the
// register's own Params the first time the tool runs, shown in the interface
// labelled "check current rules", and edited there. All of the tool's
// arithmetic reads the register's Params and never these constants, so the
// notary's own figure always wins.
//
// Two different kinds of number live here and they are not interchangeable:
//
//   - Periods and deadlines taken from the text of the 2004 Rules on Notarial
//     Practice (A.M. No. 02-8-13-SC). These are quoted with the rule and
//     section they come from. They are still editable, because the Rules have
//     been amended before and will be again, and because an Executive Judge
//     may impose a different administrative practice in a given judicial
//     region.
//
//   - Fees. There is NO fee amount in this file and there is not going to be
//     one. Rule V, Section 1 provides that a notary public may charge the
//     maximum fee PRESCRIBED BY THE SUPREME COURT for a notarial act, unless
//     the fee is waived in whole or in part. The Rules themselves set out no
//     schedule of amounts, and the schedule that binds a particular notary is
//     the one in force for their commissioning court. Shipping a peso figure
//     here would be inventing one. Every fee ceiling therefore starts at zero,
//     meaning "no ceiling entered", and the notary types in the schedule that
//     applies to them.
//
// Confirm every figure against the current Rules and against your own
// Executive Judge's standing orders before you rely on it.

// ---------- the monthly report to the Clerk of Court ----------

// MonthlyReportDueDay is the tenth of the month. Rule VI, Section 2(h): a
// certified copy of each month's entries and a duplicate original copy of any
// instrument acknowledged before the notary public shall, WITHIN THE FIRST TEN
// (10) DAYS of the month following, be forwarded to the Clerk of Court. If
// there is no entry to certify for the month, a statement to that effect is
// forwarded in place of the copies.
const MonthlyReportDueDay = 10

// DigitalTransmittalFrom is 21 June 2025, the day the Supreme Court en banc
// resolution of 4 March 2025 amending A.M. No. 02-8-13-SC took effect
// (published 6 June 2025; circulated by OCA Circular No. 197-2025). From then:
//   - Rule VI, Sec. 2(h): the duplicate originals are sent to the Clerk of Court
//     by e-mail, only from the notary's e-mail address of record, as direct PDF
//     attachments (no cloud links, ZIP or RAR), subject "Notary Report of [Name
//     of Notary Public] for [Month and Year]", batches marked "(batch 1 of 3)",
//     and a body stating the notary, the compliance period, the date and mode
//     by which the certified copy of entries was sent, the number of documents
//     and a numbered inventory. The deadline (first ten days) is unchanged.
//   - Rule VI, Sec. 2(d): one complete, legible PDF per document, never split,
//     named with the short title, the date of the notarial act and, where
//     needed to tell files apart, short names of the parties.
//   - Rule III, Sec. 15: the e-mail address of record is notified to the
//     Executive Judge before or with the first digital submission; not a
//     personal, nonprofessional account; failure is a ground to deny renewal.
//   - Rule VI, Sec. 7: an electronic copy to each signatory, free, within five
//     days, unless the signatory waives it.
//
// Sources: https://lawschooljournal.blogspot.com/2025/09/amendment-to-2004-rules-on-notarial.html
// (text of OCA Circular 197-2025, read 29 Dec 2026);
// https://www.aureadalaw.com/post/amendments-to-2004-rules-on-notarial-practicesupreme-court-en-banc-resolution-march-4-2025-a-m-no ;
// https://newsbytes.ph/2025/06/12/sc-amends-notarial-rules-to-require-digital-reporting/ .
// A return sent before this date follows the paper wording it was drawn on.
var DigitalTransmittalFrom = NewDate(2025, time.June, 21)

// EmailPackFrom is the day this tool started drafting the e-mail return
// (29 December 2026). A month recorded as forwarded from DigitalTransmittalFrom
// up to the day before was drawn, by any earlier version of this tool, with the
// paper wording: duplicate originals in the envelope. The report says so.
var EmailPackFrom = NewDate(2026, time.December, 29)

// SignatoryCopyDays is the five days of Rule VI, Sec. 7 as amended. The rule
// counts them from completing the notarial act or from the deadline for the
// Clerk of Court's copy; the tool shows the earlier, from the act.
const SignatoryCopyDays = 5

// MonthlyReportNoticeDays and MonthlyReportWarnDays are when this tool starts
// nagging about a report that is not yet filed: at the turn of the month and
// then in the last three days. They are this tool's own convention and no part
// of the Rules — the only date the Rules fix is the tenth.
const (
	MonthlyReportNoticeDays = 10
	MonthlyReportWarnDays   = 3
)

// ---------- the commission ----------

// CommissionTermYears is two years. Rule III, Section 11: a person
// commissioned as notary public may perform notarial acts in any place within
// the territorial jurisdiction of the commissioning court for a period of TWO
// (2) YEARS commencing the first day of January of the year in which the
// commissioning is made, unless earlier revoked or the notary public has
// resigned under these Rules and the Rules of Court.
//
// The term therefore runs to 31 December of the following year whatever month
// the commission was issued in, which is why this tool computes the expiry
// from the commissioning YEAR and not from the date on the paper.
const CommissionTermYears = 2

// CommissionRenewalWindowDays is forty-five days. Rule III, Section 13: a
// notary public may file a written application with the Executive Judge for
// the renewal of his commission WITHIN FORTY-FIVE (45) DAYS before the
// expiration thereof.
const CommissionRenewalWindowDays = 45

// ---------- loss of the register, and surrender ----------

// RegisterLossNoticeDays is ten days. Rule VI, Section 5(a): where the
// notarial register is stolen, lost, destroyed, damaged or otherwise rendered
// unusable or illegible as a record of notarial acts, the notary public shall,
// WITHIN TEN (10) DAYS after informing the appropriate law enforcement agency,
// notify the Executive Judge by any means providing a proper receipt or
// acknowledgment, and provide a copy or the number of any pertinent police
// report.
const RegisterLossNoticeDays = 10

// RegisterSurrenderDays is ten days. Rule VI, Section 5(b): upon revocation or
// expiration of a notarial commission, the notary public shall deliver the
// notarial register and notarial seal to the Executive Judge WITHIN TEN (10)
// DAYS.
const RegisterSurrenderDays = 10

// ---------- the bound book ----------

// DefaultEntriesPerPage is how many entries this tool assumes fit on one page
// of the bound register, used to work out the page number that goes in the
// "Page No." of the notarial certificate on the document itself.
//
// This is NOT a figure from the Rules. Rule VI, Section 1(b) requires a
// permanently bound book with numbered pages; it does not say how many ruled
// lines a page has, and the printed books in circulation differ. Count the
// lines on a page of your own book and set this before you record anything,
// because every page number the tool prints afterwards depends on it.
const DefaultEntriesPerPage = 20

// MaxEntriesPerPage and MinEntriesPerPage bracket that setting so a typo
// cannot put every entry on page one or on a page of its own.
const (
	MinEntriesPerPage = 1
	MaxEntriesPerPage = 200
)

// ---------- sanity caps ----------

const (
	// MaxTextLen caps every free-text field, so a pasted document cannot
	// bloat the data file. A document title and an address both fit easily.
	MaxTextLen = 500
	// MaxLongTextLen caps the longer narrative fields: the reasons for
	// refusing a notarial act, the circumstances of a correction, the record
	// of a protest.
	MaxLongTextLen = 4000
	// MaxPrincipals caps the parties on one entry. Rule VI, Section 2(a)(5)
	// requires the name and address of EACH principal, and a deed of sale
	// with a dozen heirs is ordinary; a hundred is a broken import.
	MaxPrincipals = 100
	// MaxEntries caps the register. A busy notary records a few thousand acts
	// in a two-year commission; the cap exists so a broken import cannot fill
	// the disk.
	MaxEntries = 200000
	// MaxYear and MinYear bracket every year the tool will accept, so a
	// mistyped date cannot land an act in the year 202 or 20260.
	MinYear = 1900
	MaxYear = 2200
)

// Params is every editable figure, stored with the register so that a report
// reprinted next year is reprinted on the figures that were in force when it
// was drawn. Each field is shown in the interface under a "check current
// rules" heading.
type Params struct {
	// EntriesPerPage is the number of ruled lines on one page of the bound
	// book. Count your own book.
	EntriesPerPage int `json:"entriesPerPage"`
	// MonthlyReportDueDay is the day of the following month by which the
	// certified copies go to the Clerk of Court. Rule VI, Section 2(h) says
	// the tenth.
	MonthlyReportDueDay int `json:"monthlyReportDueDay"`
	// CommissionTermYears is the length of a commission. Rule III, Section 11
	// says two years from 1 January of the commissioning year.
	CommissionTermYears int `json:"commissionTermYears"`
	// RenewalWindowDays is how long before expiry a renewal application may
	// be filed. Rule III, Section 13 says forty-five days.
	RenewalWindowDays int `json:"renewalWindowDays"`
	// FeeCeilings is the schedule of maximum fees that applies to this notary,
	// per notarial act, in centavos. It starts EMPTY: the Rules prescribe no
	// amounts, and the tool will not invent any. Where an act has no ceiling
	// entered the tool records the fee charged and says nothing about whether
	// it is within the schedule.
	FeeCeilings map[Act]Centavos `json:"feeCeilings"`
	// TravelFeeCeiling is a ceiling on the travel fee, in centavos, if the
	// notary's own schedule sets one. Rule V, Section 2 lets a notary charge
	// travel fees and expenses separate from the notarial fee, in an amount
	// AGREED UPON by the notary and the principal, so in the ordinary case
	// there is no ceiling to enter and this stays at zero.
	TravelFeeCeiling Centavos `json:"travelFeeCeiling"`
}

// DefaultParams are the starting values, taken from the Rules where the Rules
// state a figure and left at zero where they do not.
func DefaultParams() Params {
	return Params{
		EntriesPerPage:      DefaultEntriesPerPage,
		MonthlyReportDueDay: MonthlyReportDueDay,
		CommissionTermYears: CommissionTermYears,
		RenewalWindowDays:   CommissionRenewalWindowDays,
		FeeCeilings:         map[Act]Centavos{},
		TravelFeeCeiling:    0,
	}
}

// Normalise fills in anything missing or out of range, so a hand-edited data
// file cannot leave the tool dividing by zero or paging every entry onto page
// one.
func (p *Params) Normalise() {
	if p.EntriesPerPage < MinEntriesPerPage || p.EntriesPerPage > MaxEntriesPerPage {
		p.EntriesPerPage = DefaultEntriesPerPage
	}
	if p.MonthlyReportDueDay < 1 || p.MonthlyReportDueDay > 28 {
		p.MonthlyReportDueDay = MonthlyReportDueDay
	}
	if p.CommissionTermYears < 1 || p.CommissionTermYears > 20 {
		p.CommissionTermYears = CommissionTermYears
	}
	if p.RenewalWindowDays < 0 || p.RenewalWindowDays > 730 {
		p.RenewalWindowDays = CommissionRenewalWindowDays
	}
	if p.FeeCeilings == nil {
		p.FeeCeilings = map[Act]Centavos{}
	}
	for act, ceiling := range p.FeeCeilings {
		if !act.Known() || ceiling < 0 || ceiling > MaxFee {
			delete(p.FeeCeilings, act)
		}
	}
	if p.TravelFeeCeiling < 0 || p.TravelFeeCeiling > MaxFee {
		p.TravelFeeCeiling = 0
	}
}
