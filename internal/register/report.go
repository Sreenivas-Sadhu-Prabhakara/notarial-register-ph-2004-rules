package register

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ActCount is how many acts of one type fall in a window, and what they came
// to in fees.
type ActCount struct {
	Act       Act      `json:"act"`
	Label     string   `json:"label"`
	Count     int      `json:"count"`
	Fees      Centavos `json:"fees"`
	TravelFee Centavos `json:"travelFee"`
}

// MonthlyReport is the return for one month: what Rule VI, Section 2(h)
// requires to be forwarded to the Clerk of Court, and where it stands.
//
// Section 2(h): a certified copy of each month's entries AND a duplicate
// original copy of any instrument acknowledged before the notary public shall,
// within the first ten days of the month following, be forwarded to the Clerk
// of Court, and shall be under the responsibility of such officer. If there is
// no entry to certify for the month, the notary shall forward a statement to
// this effect in lieu of the certified copies.
//
// From 21 June 2025 (DigitalTransmittalFrom) the duplicate originals go by
// e-mail as PDFs, not in the envelope; the tool picks the method by the date
// the return was, or is being, sent, and drafts the e-mail. It forwards
// nothing itself: it has no connection to any court and holds no instruments.
type MonthlyReport struct {
	Month      Date   `json:"month"`
	MonthLabel string `json:"monthLabel"`
	From       Date   `json:"from"`
	To         Date   `json:"to"`

	// DueOn is the last day of the first ten days of the following month.
	DueOn Date `json:"dueOn"`
	// DaysLeft is whole days from the date asked about to DueOn, so the due
	// day itself reads nought and is not yet late.
	DaysLeft int  `json:"daysLeft"`
	Overdue  bool `json:"overdue"`
	// Filed and FiledOn record that the copies went, if the notary has said
	// so in the tool.
	Filed   bool   `json:"filed"`
	FiledOn Date   `json:"filedOn"`
	Note    string `json:"note"`

	// Entries are the month's register entries, every kind of them: the
	// certified copy is a copy of the register's entries for the month, not
	// only of the notarial acts.
	Entries []EntryView `json:"entries"`
	// Acts is the count of notarial acts, which is the number the covering
	// certification states.
	Acts int `json:"acts"`
	// ByAct breaks the acts down by type, in register order of the types.
	ByAct []ActCount `json:"byAct"`
	// Fees and TravelFees are the month's totals in centavos.
	Fees       Centavos `json:"fees"`
	TravelFees Centavos `json:"travelFees"`
	// NeedDuplicateOriginal lists the acknowledgments in the month, because
	// Section 2(h) requires a duplicate original copy of any instrument
	// ACKNOWLEDGED before the notary to go with the certified copies. The
	// tool cannot produce those — it holds no documents — so it names them.
	NeedDuplicateOriginal []Entry `json:"needDuplicateOriginal"`
	// Nil says the month had no entries, in which case a statement to that
	// effect is forwarded in place of the copies.
	Nil bool `json:"nil"`
	// Weeks is the weekly certification position for every week touching the
	// month, because Section 2(g) wants one at the end of each week and an
	// unsigned week shows up at reporting time.
	Weeks []WeeklyCertification `json:"weeks"`
	// Cautions are the entries in the month carrying a flag, counted so the
	// notary looks at them before the copies are certified and sent.
	Flagged int `json:"flagged"`
	// Statement is the covering certification in words, the one the notary
	// signs; and Basis the provision it rests on.
	Statement string `json:"statement"`
	Basis     string `json:"basis"`

	// Transmittal is "paper" (duplicate originals in the envelope) for a
	// return sent before DigitalTransmittalFrom and "email" from then on.
	// TransmittalOn is the date it was judged by: the forwarded-on date when
	// one is recorded, otherwise the day the report is drawn.
	Transmittal   string `json:"transmittal"`
	TransmittalOn Date   `json:"transmittalOn"`
	// Email is the draft e-mail to the Clerk of Court, when duplicate
	// originals are owed and the method is e-mail.
	Email *EmailPack `json:"email,omitempty"`
	// EarlierPaper warns that a month forwarded in the e-mail period may have
	// gone on paper, because this tool said so until EmailPackFrom.
	EarlierPaper string `json:"earlierPaper,omitempty"`
	// Copies is where each acknowledgment dated from 21 June 2025 stands on
	// the electronic copy owed to its signatories (Rule VI, Sec. 7).
	Copies []CopyStatus `json:"copies"`
}

// EmailPack is the e-mail Rule VI, Sec. 2(h) as amended asks for, drafted for
// the notary to check and send from their own mailbox.
type EmailPack struct {
	From      string   `json:"from"`
	Subject   string   `json:"subject"`
	Body      string   `json:"body"`
	Files     []string `json:"files"` // suggested PDF names, one per NeedDuplicateOriginal, same order
	Checklist []string `json:"checklist"`
	Cautions  []string `json:"cautions"`
	Basis     string   `json:"basis"`
}

// CopyStatus is one acknowledgment's position on the signatories' copy.
type CopyStatus struct {
	EntryID   string `json:"entryId"`
	DocNumber int    `json:"docNumber"`
	DueOn     Date   `json:"dueOn"`
	SentOn    Date   `json:"sentOn"`
	Waived    bool   `json:"waived"`
	Overdue   bool   `json:"overdue"`
}

// Monthly draws the return for the month the date falls in, as it stands on
// asOf.
func (r *Register) Monthly(month Date, asOf Date) MonthlyReport {
	if month.Zero() {
		month = Today()
	}
	if asOf.Zero() {
		asOf = Today()
	}
	from, to := FirstOfMonth(month), EndOfMonth(month)

	dueDay := r.Params.MonthlyReportDueDay
	if dueDay < 1 || dueDay > 28 {
		dueDay = MonthlyReportDueDay
	}
	following := AddMonths(from, 1)

	out := MonthlyReport{
		Month:      from,
		MonthLabel: MonthLabel(from),
		From:       from,
		To:         to,
		DueOn:      NewDate(following.Year, following.Month, dueDay),
		Entries:    []EntryView{},
		ByAct:      []ActCount{},
		Basis:      "Rule VI, Sec. 2(h) · 2004 Rules on Notarial Practice",
	}
	out.DaysLeft = DaysBetween(asOf, out.DueOn)

	if filing, ok := r.Filed[monthKey(from)]; ok {
		out.Filed, out.FiledOn, out.Note = true, filing.FiledOn, filing.Note
	}
	out.Overdue = !out.Filed && out.DaysLeft < 0

	counts := map[Act]*ActCount{}
	for _, view := range r.Views() {
		day := view.Entry.ActAt.Date
		if view.Entry.Kind == KindCertification {
			day = view.Entry.WeekStarting
		}
		if day.Zero() || day.Before(from) || day.After(to) {
			continue
		}
		out.Entries = append(out.Entries, view)
		if len(view.Entry.Flags) > 0 {
			out.Flagged++
		}
		if view.Entry.Kind != KindAct {
			continue
		}
		out.Acts++
		out.Fees += view.Entry.Fee
		out.TravelFees += view.Entry.TravelFee
		if counts[view.Entry.Act] == nil {
			counts[view.Entry.Act] = &ActCount{Act: view.Entry.Act, Label: view.Entry.Act.Label()}
		}
		counts[view.Entry.Act].Count++
		counts[view.Entry.Act].Fees += view.Entry.Fee
		counts[view.Entry.Act].TravelFee += view.Entry.TravelFee
		// A cancelled act still appears in the copy of the register — the
		// line was written and stays written — but no duplicate original is
		// owed for an instrument that was cancelled.
		if view.Entry.Act == Acknowledgment && !view.Cancelled {
			out.NeedDuplicateOriginal = append(out.NeedDuplicateOriginal, view.Entry)
		}
	}
	if out.NeedDuplicateOriginal == nil {
		out.NeedDuplicateOriginal = []Entry{}
	}

	for _, act := range AllActs() {
		if counted, ok := counts[act]; ok {
			out.ByAct = append(out.ByAct, *counted)
		}
	}
	out.Nil = len(out.Entries) == 0

	for _, week := range weeksTouching(from, to) {
		out.Weeks = append(out.Weeks, r.Weekly(week))
	}

	out.TransmittalOn = asOf
	if out.Filed && !out.FiledOn.Zero() {
		out.TransmittalOn = out.FiledOn
	}
	out.Transmittal = "paper"
	if !out.TransmittalOn.Before(DigitalTransmittalFrom) {
		out.Transmittal = "email"
		if len(out.NeedDuplicateOriginal) > 0 {
			out.Email = r.emailPack(out)
			if out.Filed && out.TransmittalOn.Before(EmailPackFrom) {
				out.EarlierPaper = fmt.Sprintf("This month is recorded as forwarded on %s, after the e-mail rule took effect on %s. Until %s this tool told you to put the duplicate originals in the envelope with the certified copy, and its certification said they were forwarded with it. If that is how they went, they were not sent as Rule VI, Sec. 2(h) as amended requires: ask the Clerk of Court whether to send them now by e-mail from your address of record. The certification below is the amended wording, not the one drawn then.",
					out.TransmittalOn, DigitalTransmittalFrom, EmailPackFrom)
			}
		}
	}
	out.Copies = []CopyStatus{}
	for _, e := range out.NeedDuplicateOriginal {
		if e.ActAt.Date.Before(DigitalTransmittalFrom) {
			continue
		}
		c := CopyStatus{EntryID: e.ID, DocNumber: e.DocNumber, DueOn: AddDays(e.ActAt.Date, SignatoryCopyDays)}
		if rec, ok := r.SignatoryCopies[e.ID]; ok {
			c.SentOn, c.Waived = rec.SentOn, rec.Waived
		}
		c.Overdue = !c.Waived && c.SentOn.Zero() && asOf.After(c.DueOn)
		out.Copies = append(out.Copies, c)
	}

	out.Statement = r.monthlyStatement(out)
	return out
}

// emailPack drafts the Rule VI, Sec. 2(h) e-mail (as amended from 21 June
// 2025) for a month with duplicate originals to send.
func (r *Register) emailPack(report MonthlyReport) *EmailPack {
	name := r.Commission.NotaryName
	if name == "" {
		name = "[name of notary public]"
	}
	month := report.From.Time().Format("January 2006")
	pack := &EmailPack{
		From:    r.Commission.EmailOfRecord,
		Subject: fmt.Sprintf("Notary Report of %s for %s", name, month),
		Basis:   "Rule VI, Secs. 2(d) and 2(h) · Rule III, Sec. 15 · Rule VI, Sec. 7 · as amended, in force 21 June 2025",
	}
	sent := "[date and mode by which the certified copy of this month's entries was sent to the Clerk of Court]"
	if report.Filed {
		sent = report.FiledOn.String()
		if report.Note != "" {
			sent += ", " + report.Note
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Notary public: %s\n", name)
	fmt.Fprintf(&b, "Compliance period: %s\n", month)
	fmt.Fprintf(&b, "Submission of notarial report: %s\n", sent)
	fmt.Fprintf(&b, "Number of documents or instruments: %d\n", len(report.NeedDuplicateOriginal))
	b.WriteString("Inventory:\n")
	// File names: title and date; the parties' names where that is not
	// unique (Rule VI, Sec. 2(d)); the document number if still not unique.
	stems := make([]string, len(report.NeedDuplicateOriginal))
	for round := 0; round < 3; round++ {
		seen := map[string]int{}
		for i, e := range report.NeedDuplicateOriginal {
			if round == 0 {
				stems[i] = pdfStem(e)
			}
			seen[stems[i]]++
		}
		for i, e := range report.NeedDuplicateOriginal {
			if seen[stems[i]] > 1 && round == 0 {
				stems[i] += " " + partyNames(e)
			} else if seen[stems[i]] > 1 && round == 1 {
				stems[i] += fmt.Sprintf(" Doc %d", e.DocNumber)
			}
		}
	}
	for i, e := range report.NeedDuplicateOriginal {
		fmt.Fprintf(&b, "%d. %s\n", i+1, shortTitle(e))
		pack.Files = append(pack.Files, stems[i]+".pdf")
	}
	pack.Body = b.String()
	pack.Checklist = []string{
		"Send only from your e-mail address of record, the one notified to the Executive Judge; not a personal, nonprofessional account (Rule III, Sec. 15).",
		"One complete, legible PDF per document, reproducing the original as exactly as practicable; never split one document over several files (Rule VI, Sec. 2(d)).",
		"Attach each PDF directly to the e-mail: no cloud-storage links, no ZIP or RAR, nothing that needs extracting or converting (Rule VI, Sec. 2(h)).",
		"If the attachments are too large for one e-mail, send several, adding \"(batch 1 of 3)\", \"(batch 2 of 3)\" and so on to the subject.",
		"Send each signatory an electronic copy, free of charge, within five days, unless the signatory waives it (Rule VI, Sec. 7); record it below.",
		"Charge nothing for scanning, sending or storing the documents, or for the signatories' copies (Rule V, Sec. 3 and Rule VI, Sec. 7, as amended).",
		"The certified copy of the month's entries and the deadline (first ten days of the following month) are as before; the e-mail body states how and when the certified copy went. Check what your Clerk of Court accepts for it.",
	}
	if pack.From == "" {
		pack.Cautions = append(pack.Cautions, "No e-mail address of record is entered under the notary's details. Rule III, Sec. 15: it must be notified to the Executive Judge before or with the first digital submission, and failing to do so is a ground to deny renewal.")
	} else if r.Commission.EmailNotifiedOn.Zero() {
		pack.Cautions = append(pack.Cautions, "No date is recorded for notifying the Executive Judge of your e-mail address of record (Rule III, Sec. 15).")
	}
	return pack
}

// shortTitle is the instrument's title as the inventory lists it.
func shortTitle(e Entry) string {
	t := strings.Join(strings.Fields(e.Title), " ")
	if t == "" {
		t = fmt.Sprintf("Doc. No. %d", e.DocNumber)
	}
	return t
}

// pdfStem is "<short title> <date of the act>", made safe as a file name.
func pdfStem(e Entry) string {
	t := []rune(shortTitle(e))
	if len(t) > 60 {
		t = t[:60]
	}
	clean := strings.Map(func(c rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, c) || c < ' ' {
			return ' '
		}
		return c
	}, string(t))
	return strings.Join(strings.Fields(clean), " ") + " " + e.ActAt.Date.String()
}

// partyNames is the principals' surnames, added to a file name only where two
// documents would otherwise share one (Rule VI, Sec. 2(d)).
func partyNames(e Entry) string {
	names := []string{}
	for _, p := range e.Parties {
		if p.Role == Principal && len(names) < 2 {
			if f := strings.Fields(p.Name); len(f) > 0 {
				names = append(names, f[len(f)-1])
			}
		}
	}
	if len(names) == 0 {
		return fmt.Sprintf("Doc %d", e.DocNumber)
	}
	return strings.Join(names, "-")
}

func (r *Register) monthlyStatement(report MonthlyReport) string {
	name := r.Commission.NotaryName
	if name == "" {
		name = "the undersigned notary public"
	}
	if report.Nil {
		return fmt.Sprintf(
			"I, %s, notary public for %s, certify that there is NO ENTRY in my notarial register for the month of %s. This statement is forwarded to the Clerk of Court in lieu of the certified copies required by Rule VI, Sec. 2(h) of the 2004 Rules on Notarial Practice.",
			name, orDash(r.Commission.Territory), report.MonthLabel)
	}
	acknowledgments := len(report.NeedDuplicateOriginal)
	if report.Transmittal == "email" {
		return fmt.Sprintf(
			"I, %s, notary public for %s, certify that the attached is a true and correct copy of the entries in my notarial register for the month of %s, comprising %d notarial act(s) recorded on page(s) %s of Book No. %s, of which %d is/are acknowledgment(s) whose duplicate original copies are transmitted by electronic mail from my e-mail address of record, pursuant to Rule VI, Sec. 2(h) of the 2004 Rules on Notarial Practice, as amended.",
			name, orDash(r.Commission.Territory), report.MonthLabel, report.Acts,
			pageRange(report.Entries), orDash(r.Commission.Book), acknowledgments)
	}
	return fmt.Sprintf(
		"I, %s, notary public for %s, certify that the attached is a true and correct copy of the entries in my notarial register for the month of %s, comprising %d notarial act(s) recorded on page(s) %s of Book No. %s, of which %d is/are acknowledgment(s) for which a duplicate original copy of the instrument is forwarded with this copy, pursuant to Rule VI, Sec. 2(h) of the 2004 Rules on Notarial Practice.",
		name, orDash(r.Commission.Territory), report.MonthLabel, report.Acts,
		pageRange(report.Entries), orDash(r.Commission.Book), acknowledgments)
}

func orDash(s string) string {
	if s == "" {
		return "___"
	}
	return s
}

func pageRange(views []EntryView) string {
	if len(views) == 0 {
		return "___"
	}
	low, high := views[0].Entry.Page, views[0].Entry.Page
	for _, view := range views {
		if view.Entry.Page < low {
			low = view.Entry.Page
		}
		if view.Entry.Page > high {
			high = view.Entry.Page
		}
	}
	if low == high {
		return fmt.Sprintf("%d", low)
	}
	return fmt.Sprintf("%d to %d", low, high)
}

// weeksTouching lists the Monday of every ISO week that overlaps the window.
func weeksTouching(from, to Date) []Date {
	out := []Date{}
	if from.Zero() || to.Zero() {
		return out
	}
	for week := WeekStart(from); !week.After(to); week = AddDays(week, 7) {
		out = append(out, week)
	}
	return out
}

// WeeklyCertification is the position for one week under Rule VI, Section
// 2(g): at the end of each week the notary certifies in the register the
// number of instruments or documents executed, sworn to, acknowledged or
// protested before him; or if none, the certificate shows that fact.
type WeeklyCertification struct {
	WeekStarting Date `json:"weekStarting"`
	WeekEnding   Date `json:"weekEnding"`
	// Acts is the number the certification should state, counted from the
	// register itself.
	Acts int `json:"acts"`
	// Certified says a certification entry has already been written for this
	// week, with the number it stated and where it sits in the book.
	Certified      bool   `json:"certified"`
	CertifiedCount int    `json:"certifiedCount"`
	CertifiedAt    Stamp  `json:"certifiedAt"`
	EntryID        string `json:"entryId"`
	// Mismatch is set where a certification was written but the number it
	// states no longer matches the register — which happens when an act for
	// that week was recorded late, after the week had been certified. The
	// tool never edits the certification; it says so and leaves the notary to
	// append a correction.
	Mismatch bool `json:"mismatch"`
	// Nil says the week had no acts, so the certificate shows that fact
	// rather than a number.
	Nil     bool   `json:"nil"`
	Due     bool   `json:"due"`
	Message string `json:"message"`
	Basis   string `json:"basis"`
}

// Weekly is the certification position for the week the date falls in.
func (r *Register) Weekly(day Date) WeeklyCertification {
	if day.Zero() {
		day = Today()
	}
	start, end := WeekStart(day), WeekEnd(day)
	out := WeeklyCertification{
		WeekStarting: start,
		WeekEnding:   end,
		Acts:         len(r.ActsBetween(start, end)),
		Basis:        "Rule VI, Sec. 2(g) · 2004 Rules on Notarial Practice",
	}
	out.Nil = out.Acts == 0

	for _, e := range r.Entries {
		if e.Kind == KindCertification && e.WeekStarting.Equal(start) {
			out.Certified = true
			out.CertifiedCount = e.Certified
			out.CertifiedAt = e.RecordedAt
			out.EntryID = e.ID
		}
	}
	out.Mismatch = out.Certified && out.CertifiedCount != out.Acts
	// A week is due for certification once it has ended.
	out.Due = !out.Certified && !Today().Before(end)

	switch {
	case out.Mismatch:
		out.Message = fmt.Sprintf("The certification for the week of %s to %s states %d act(s); the register now holds %d for that week. An act recorded after the week was certified is the usual cause. Append a correction naming the certification — nothing here rewrites it.",
			start, end, out.CertifiedCount, out.Acts)
	case out.Certified && out.Nil:
		out.Message = fmt.Sprintf("Certified: no notarial act was performed in the week of %s to %s.", start, end)
	case out.Certified:
		out.Message = fmt.Sprintf("Certified: %d notarial act(s) in the week of %s to %s.", out.CertifiedCount, start, end)
	case out.Due && out.Nil:
		out.Message = fmt.Sprintf("The week of %s to %s has ended with no notarial act performed. Rule VI, Sec. 2(g) wants a certificate showing that fact.", start, end)
	case out.Due:
		out.Message = fmt.Sprintf("The week of %s to %s has ended and its %d act(s) are not yet certified in the register.", start, end, out.Acts)
	default:
		out.Message = fmt.Sprintf("The week of %s to %s is still running, with %d act(s) recorded so far.", start, end, out.Acts)
	}
	return out
}

// CertifyWeek appends the weekly certification for the week the date falls in,
// stating the number counted from the register itself rather than a number
// typed into a form — the count is a fact about the register and the tool will
// not record a different one.
func (r *Register) CertifyWeek(day Date, recordedBy string, now Stamp) (Entry, error) {
	if day.Zero() {
		return Entry{}, fmt.Errorf("say which week is being certified")
	}
	position := r.Weekly(day)
	if position.Certified {
		return Entry{}, fmt.Errorf("the week of %s to %s is already certified in the register, at entry %s; a certification is not written twice",
			position.WeekStarting, position.WeekEnding, position.EntryID)
	}
	if position.WeekEnding.After(now.Date) {
		return Entry{}, fmt.Errorf("the week of %s to %s has not ended yet; Rule VI, Sec. 2(g) asks for the certification at the END of each week",
			position.WeekStarting, position.WeekEnding)
	}
	title := fmt.Sprintf("Weekly certification, %s to %s: %d notarial act(s)",
		position.WeekStarting, position.WeekEnding, position.Acts)
	if position.Nil {
		title = fmt.Sprintf("Weekly certification, %s to %s: NO notarial act performed",
			position.WeekStarting, position.WeekEnding)
	}
	return r.Append(Entry{
		Kind:         KindCertification,
		WeekStarting: position.WeekStarting,
		Certified:    position.Acts,
		Title:        title,
		ActAt:        Stamp{Date: position.WeekEnding, Minute: now.Minute},
	}, recordedBy, now)
}

// ---------- the board of things outstanding ----------

// Outstanding is the one screen that answers "what have I not done": the
// months whose copies have not gone to the Clerk of Court, the weeks not
// certified, and where the commission stands.
type Outstanding struct {
	AsOf       Date                  `json:"asOf"`
	Commission CommissionStatus      `json:"commission"`
	Months     []MonthlyReport       `json:"months"`
	Weeks      []WeeklyCertification `json:"weeks"`
	// Flagged is the number of entries in the whole register carrying a
	// caution.
	Flagged int `json:"flagged"`
}

// Board lists every month with entries that is not marked filed, plus the
// current month, and every ended week that is not certified, looking back the
// number of weeks given.
func (r *Register) Board(asOf Date, weeksBack int) Outstanding {
	if asOf.Zero() {
		asOf = Today()
	}
	if weeksBack < 1 {
		weeksBack = 8
	}
	if weeksBack > 260 {
		weeksBack = 260
	}
	out := Outstanding{
		AsOf:       asOf,
		Commission: r.Commission.Status(asOf, r.Params),
		Months:     []MonthlyReport{},
		Weeks:      []WeeklyCertification{},
	}

	months := map[string]Date{}
	for _, e := range r.Entries {
		day := e.ActAt.Date
		if e.Kind == KindCertification {
			day = e.WeekStarting
		}
		if day.Zero() {
			continue
		}
		months[monthKey(day)] = FirstOfMonth(day)
		if len(e.Flags) > 0 {
			out.Flagged++
		}
	}
	// The month just gone always appears, even with no entries, because a
	// month with no entry still owes the Clerk of Court a statement saying so.
	previous := AddMonths(FirstOfMonth(asOf), -1)
	months[monthKey(previous)] = previous

	keys := make([]string, 0, len(months))
	for key := range months {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		report := r.Monthly(months[key], asOf)
		if report.Filed {
			continue
		}
		if report.Nil && report.Month.After(previous) {
			continue // the month we are in, with nothing in it yet
		}
		out.Months = append(out.Months, report)
	}

	for i := 0; i < weeksBack; i++ {
		week := r.Weekly(AddDays(WeekStart(asOf), -7*i))
		if week.Certified && !week.Mismatch {
			continue
		}
		if !week.Due && !week.Mismatch {
			continue
		}
		out.Weeks = append(out.Weeks, week)
	}
	return out
}

// MonthsWithEntries lists every month the register has an entry in, newest
// first, so the interface can offer them without guessing.
func (r *Register) MonthsWithEntries() []Date {
	seen := map[string]Date{}
	for _, e := range r.Entries {
		day := e.ActAt.Date
		if e.Kind == KindCertification {
			day = e.WeekStarting
		}
		if day.Zero() {
			continue
		}
		seen[monthKey(day)] = FirstOfMonth(day)
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	out := []Date{}
	for _, key := range keys {
		out = append(out, seen[key])
	}
	return out
}

// ParseMonth reads a "YYYY-MM" month, which is what an <input type="month">
// sends, and also accepts a full ISO date.
func ParseMonth(raw string) (Date, error) {
	if date, err := ParseDate(raw); err == nil && !date.Zero() {
		return FirstOfMonth(date), nil
	}
	parsed, err := time.Parse("2006-01", raw)
	if err != nil {
		return Date{}, fmt.Errorf("%q is not a month in YYYY-MM form", raw)
	}
	return NewDate(parsed.Year(), parsed.Month(), 1), nil
}
