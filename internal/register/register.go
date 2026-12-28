package register

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Register is the whole notarial register: the notary's commission, the
// editable parameters, and the entries in the order they were written.
//
// The register is APPEND-ONLY and that is the point of the type. There is no
// method on it that deletes an entry, and none that changes the particulars of
// an entry already written. Rule VI, Section 1(a) of the 2004 Rules on
// Notarial Practice requires a CHRONOLOGICAL official register in a
// permanently bound book with numbered pages, and Rule VI, Section 2(e)
// forbids a blank line between entries. A bound book cannot be unbound, a line
// cannot be unwritten, and a tool standing in for one has no business
// pretending otherwise.
//
// Where something was recorded wrongly, the correction is a NEW entry that
// names the original, carries its own date, its own author and its own reason,
// and leaves the original line readable exactly as it was written. The
// register shows the original struck through with the correction beside it;
// neither disappears.
type Register struct {
	Commission Commission `json:"commission"`
	Params     Params     `json:"params"`
	Entries    []Entry    `json:"entries"`
	// NextID only ever increases, so an ID is never reused even after a data
	// file has been hand-edited.
	NextID int `json:"nextId"`
	// Filed records the months whose certified copies have been forwarded to
	// the Clerk of Court under Rule VI, Section 2(h), keyed "YYYY-MM", with
	// the date they went and a note of how.
	Filed map[string]Filing `json:"filed"`
	// SignatoryCopies records, per acknowledgment entry ID, that the
	// electronic copy owed to the signatories under Rule VI, Sec. 7 (as
	// amended, from 21 June 2025) was sent or waived. Like Filed it is the
	// tool's bookkeeping about something done outside it, not a register line.
	SignatoryCopies map[string]SignatoryCopy `json:"signatoryCopies,omitempty"`
}

// SignatoryCopy is the record that the signatories' electronic copy went, or
// that every signatory waived it.
type SignatoryCopy struct {
	SentOn Date   `json:"sentOn"`
	Waived bool   `json:"waived"`
	Note   string `json:"note"`
}

// Filing is the record that a month's copies went to the Clerk of Court.
type Filing struct {
	FiledOn Date   `json:"filedOn"`
	Note    string `json:"note"`
	// Nil records that the month had no entries to certify and a statement to
	// that effect was forwarded in place of the copies, which is what
	// Rule VI, Section 2(h) requires in that case.
	Nil bool `json:"nil"`
}

// New starts an empty register on the default parameters.
func New() *Register {
	return &Register{
		Params:  DefaultParams(),
		Entries: []Entry{},
		NextID:  1,
		Filed:   map[string]Filing{},
	}
}

// Normalise repairs anything a hand-edited data file could have broken, and
// recomputes every page, line and document number from the order the entries
// are in. Recomputing is safe because the numbering is a pure function of the
// sequence of entries, and it means a data file that was edited by hand gets
// consistent numbering back rather than carrying a contradiction.
func (r *Register) Normalise() {
	r.Params.Normalise()
	r.Commission.Normalise()
	if r.Filed == nil {
		r.Filed = map[string]Filing{}
	}
	if r.Entries == nil {
		r.Entries = []Entry{}
	}
	if len(r.Entries) > MaxEntries {
		r.Entries = r.Entries[:MaxEntries]
	}

	seen := map[string]bool{}
	lines := map[string]int{}
	docs := map[string]int{}
	for i := range r.Entries {
		e := &r.Entries[i]
		e.Normalise()
		if e.ID == "" || seen[e.ID] {
			e.ID = fmt.Sprintf("e%d", r.NextID)
			r.NextID++
		}
		seen[e.ID] = true
		if n := idNumber(e.ID); n >= r.NextID {
			r.NextID = n + 1
		}

		lines[e.Book]++
		e.Sequence = lines[e.Book]
		e.Page, e.Line = pageAndLine(e.Sequence, r.Params.EntriesPerPage)
		if e.Kind == KindAct {
			docs[e.Book]++
			e.DocNumber = docs[e.Book]
		} else {
			e.DocNumber = 0
		}
	}
	if r.NextID < 1 {
		r.NextID = 1
	}
}

func idNumber(id string) int {
	if !strings.HasPrefix(id, "e") {
		return 0
	}
	n := 0
	for _, digit := range id[1:] {
		if digit < '0' || digit > '9' {
			return 0
		}
		n = n*10 + int(digit-'0')
	}
	return n
}

// pageAndLine turns a line's position in the book into the page it falls on
// and the line it occupies there. Rule VI, Section 1(b) requires a
// permanently bound book with NUMBERED PAGES and Section 2(a)(1) requires the
// register to record the entry number and the page number, which is what this
// computes — but how many ruled lines a page holds is a property of the
// printed book and not of the Rules, so it comes from the notary's own
// parameter. Count the lines on a page of your book before you record
// anything.
func pageAndLine(sequence, perPage int) (page, line int) {
	if perPage < MinEntriesPerPage {
		perPage = DefaultEntriesPerPage
	}
	if sequence < 1 {
		return 0, 0
	}
	return (sequence-1)/perPage + 1, (sequence-1)%perPage + 1
}

// PageAndLine is pageAndLine for a caller outside the package, used to show
// where the next entry will land before it is written.
func (r *Register) PageAndLine(sequence int) (page, line int) {
	return pageAndLine(sequence, r.Params.EntriesPerPage)
}

// CurrentBook is the book number entries are being written into, taken from
// the commission settings.
func (r *Register) CurrentBook() string { return r.Commission.Book }

// LinesUsed is how many ruled lines of a book have been written on.
func (r *Register) LinesUsed(book string) int {
	used := 0
	for _, e := range r.Entries {
		if e.Book == book {
			used++
		}
	}
	return used
}

// ActsRecorded is how many notarial acts are in a book, which is the document
// number the next act will take.
func (r *Register) ActsRecorded(book string) int {
	count := 0
	for _, e := range r.Entries {
		if e.Book == book && e.Kind == KindAct {
			count++
		}
	}
	return count
}

// Next describes where the next entry will land, so the notary can see the
// page and the document number before they write the line — which is what they
// need in order to put the reference on the instrument itself.
type Next struct {
	Book      string `json:"book"`
	Sequence  int    `json:"sequence"`
	Page      int    `json:"page"`
	Line      int    `json:"line"`
	DocNumber int    `json:"docNumber"`
	Series    int    `json:"series"`
	Reference string `json:"reference"`
}

// NextEntry is where the next notarial act will land on the register.
func (r *Register) NextEntry(series int) Next {
	book := r.CurrentBook()
	sequence := r.LinesUsed(book) + 1
	page, line := pageAndLine(sequence, r.Params.EntriesPerPage)
	doc := r.ActsRecorded(book) + 1
	if series == 0 {
		series = Today().Year
	}
	preview := Entry{Kind: KindAct, DocNumber: doc, Page: page, Book: book, Series: series}
	return Next{Book: book, Sequence: sequence, Page: page, Line: line,
		DocNumber: doc, Series: series, Reference: preview.Reference()}
}

// ---------- writing ----------

// Append writes one entry. It is the only way an entry enters the register.
//
// The caller supplies the particulars and nothing else. The register sets the
// ID, the position in the book, the page and line, the document number, the
// book number, the series and the time the line was written, and refuses the
// entry outright if it would not comply with Rule VI, Section 2. Non-blocking
// cautions are stored on the entry so they are still visible when the register
// is reopened.
//
// now is the clock. A clock that has gone backwards cannot make the register
// go backwards: the recorded time is held at or after the last line's, and the
// discrepancy is flagged on the entry rather than silently accepted, because
// the one thing a register must not do is appear to have been written out of
// order.
func (r *Register) Append(in Entry, recordedBy string, now Stamp) (Entry, error) {
	if len(r.Entries) >= MaxEntries {
		return Entry{}, fmt.Errorf("this register already holds %d entries, which is as many as the tool will keep in one file; start a new book and a new data file", MaxEntries)
	}

	in.Normalise()
	if problems := in.Check(r.Params, r.Commission, now); FirstBlocker(problems) != nil {
		return Entry{}, FirstBlocker(problems)
	}

	entry := in
	entry.Flags = Cautions(in.Check(r.Params, r.Commission, now))

	entry.Book = r.CurrentBook()
	entry.Series = entry.ActAt.Date.Year
	if entry.Series == 0 {
		entry.Series = entry.WeekStarting.Year
	}
	if entry.Series == 0 {
		entry.Series = now.Date.Year
	}

	entry.Sequence = r.LinesUsed(entry.Book) + 1
	entry.Page, entry.Line = pageAndLine(entry.Sequence, r.Params.EntriesPerPage)
	if entry.Kind == KindAct {
		entry.DocNumber = r.ActsRecorded(entry.Book) + 1
	} else {
		entry.DocNumber = 0
	}

	entry.RecordedAt = now
	if len(r.Entries) > 0 {
		last := r.Entries[len(r.Entries)-1].RecordedAt
		if entry.RecordedAt.Before(last) {
			entry.Flags = append(entry.Flags,
				fmt.Sprintf("this machine's clock read %s when the line was written, earlier than the previous line at %s; the register holds the later time so the entries stay in order (Rule VI, Sec. 1(a): the register is chronological)",
					entry.RecordedAt, last))
			entry.RecordedAt = last
		}
	}

	entry.RecordedBy = clip(recordedBy, MaxTextLen)
	if entry.RecordedBy == "" {
		entry.RecordedBy = r.Commission.NotaryName
	}
	if entry.RecordedBy == "" {
		entry.RecordedBy = "not recorded"
	}

	entry.ID = fmt.Sprintf("e%d", r.NextID)
	r.NextID++

	r.Entries = append(r.Entries, entry)
	return entry, nil
}

// Correct appends a correction naming an earlier entry. The original is not
// touched. Where void is true the correction cancels the act recorded by the
// original — a document that was never released, an act recorded on the wrong
// line — and where it is false the correction restates the particulars as they
// should have read, and is checked as a notarial act would be.
func (r *Register) Correct(targetID string, in Entry, recordedBy string, now Stamp) (Entry, error) {
	target, ok := r.Find(targetID)
	if !ok {
		return Entry{}, fmt.Errorf("there is no entry %q in this register to correct", targetID)
	}
	if target.Kind == KindCorrection {
		return Entry{}, fmt.Errorf("entry %q is itself a correction; correct the entry it names, or append a further correction naming it by its own document number in the reasons", targetID)
	}
	if voided, by := r.voidedBy(targetID); voided {
		return Entry{}, fmt.Errorf("entry %q was already cancelled by the correction at page %d, line %d; a cancelled entry is not corrected again", targetID, by.Page, by.Line)
	}

	in.Kind = KindCorrection
	in.Corrects = targetID
	if in.ActAt.Zero() {
		in.ActAt = now
	}
	if in.Void {
		if in.Title == "" {
			where := fmt.Sprintf("page %d, line %d", target.Page, target.Line)
			if target.DocNumber > 0 {
				where += fmt.Sprintf(" (Doc. No. %d)", target.DocNumber)
			}
			in.Title = "Cancellation of the entry at " + where
		}
	} else {
		// A restating correction inherits whatever the caller did not resend,
		// so that correcting one field does not quietly blank the rest.
		if in.Act == "" {
			in.Act = target.Act
		}
		if in.Title == "" {
			in.Title = target.Title
		}
		if len(in.Parties) == 0 {
			in.Parties = append([]Party{}, target.Parties...)
		}
		if in.PerformedAt == "" {
			in.PerformedAt = target.PerformedAt
		}
	}
	return r.Append(in, recordedBy, now)
}

// MarkFiled records that a month's certified copies have gone to the Clerk of
// Court under Rule VI, Section 2(h). It is a note that something was done
// outside the tool, so it takes the date it was actually done.
func (r *Register) MarkFiled(month Date, filedOn Date, note string, nilReturn bool) error {
	if month.Zero() {
		return fmt.Errorf("say which month was filed")
	}
	if filedOn.Zero() {
		return fmt.Errorf("say when the copies were forwarded to the Clerk of Court")
	}
	if filedOn.After(Today()) {
		return fmt.Errorf("the filing is dated %s, which is in the future", filedOn)
	}
	if r.Filed == nil {
		r.Filed = map[string]Filing{}
	}
	r.Filed[monthKey(month)] = Filing{FiledOn: filedOn, Note: clip(note, MaxTextLen), Nil: nilReturn}
	return nil
}

// MarkSignatoryCopy records the Rule VI, Sec. 7 copy for one acknowledgment:
// sent on a date, or waived. Only an acknowledgment dated on or after
// DigitalTransmittalFrom owes one.
func (r *Register) MarkSignatoryCopy(entryID string, sentOn Date, waived bool, note string) error {
	e, ok := r.Find(entryID)
	if !ok {
		return fmt.Errorf("there is no entry %q", entryID)
	}
	if e.Kind != KindAct || e.Act != Acknowledgment {
		return fmt.Errorf("entry %s is not an acknowledgment; the copy to signatories is recorded against acknowledgments", entryID)
	}
	if e.ActAt.Date.Before(DigitalTransmittalFrom) {
		return fmt.Errorf("the act is dated %s, before the electronic-copy rule took effect on %s", e.ActAt.Date, DigitalTransmittalFrom)
	}
	if !waived {
		if sentOn.Zero() {
			return fmt.Errorf("say when the copy was sent, or record that it was waived")
		}
		if sentOn.Before(e.ActAt.Date) || sentOn.After(Today()) {
			return fmt.Errorf("the copy is dated %s, which is before the act or in the future", sentOn)
		}
	} else {
		sentOn = Date{}
	}
	if r.SignatoryCopies == nil {
		r.SignatoryCopies = map[string]SignatoryCopy{}
	}
	r.SignatoryCopies[entryID] = SignatoryCopy{SentOn: sentOn, Waived: waived, Note: clip(note, MaxTextLen)}
	return nil
}

// ClearSignatoryCopy takes back a copy record made by mistake.
func (r *Register) ClearSignatoryCopy(entryID string) bool {
	if _, ok := r.SignatoryCopies[entryID]; !ok {
		return false
	}
	delete(r.SignatoryCopies, entryID)
	return true
}

// Unfile removes a filing note that was recorded by mistake. It touches no
// entry: a filing note is the tool's own bookkeeping about a covering letter,
// not part of the statutory register, so it is the one thing here that can be
// taken back.
func (r *Register) Unfile(month Date) bool {
	key := monthKey(month)
	if _, ok := r.Filed[key]; !ok {
		return false
	}
	delete(r.Filed, key)
	return true
}

func monthKey(d Date) string { return fmt.Sprintf("%04d-%02d", d.Year, int(d.Month)) }

// ---------- reading ----------

// Find returns an entry by ID.
func (r *Register) Find(id string) (Entry, bool) {
	for _, e := range r.Entries {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// FindAct returns a notarial act by its document number within a book, which
// is how anybody outside the tool refers to an entry.
func (r *Register) FindAct(book string, docNumber int) (Entry, bool) {
	for _, e := range r.Entries {
		if e.Book == book && e.Kind == KindAct && e.DocNumber == docNumber {
			return e, true
		}
	}
	return Entry{}, false
}

func (r *Register) voidedBy(id string) (bool, Entry) {
	for _, e := range r.Entries {
		if e.Kind == KindCorrection && e.Corrects == id && e.Void {
			return true, e
		}
	}
	return false, Entry{}
}

// EntryView is an entry as it reads on the page, with what later entries did
// to it worked out. The entry itself is unchanged; the view is derived every
// time it is asked for, so there is no second copy of the relationship to go
// out of step with the entries.
type EntryView struct {
	Entry Entry `json:"entry"`
	// CorrectedBy holds the document references of the corrections naming this
	// entry, in the order they were written.
	CorrectedBy []Correction `json:"correctedBy"`
	// Cancelled says one of those corrections cancelled the act.
	Cancelled bool `json:"cancelled"`
	// Corrects, on a correction, is a reference back to what it corrects.
	Corrects *Correction `json:"corrects,omitempty"`
}

// Correction is how one entry points at another on the page: enough to find
// the other line in the bound book.
type Correction struct {
	ID         string `json:"id"`
	Page       int    `json:"page"`
	Line       int    `json:"line"`
	DocNumber  int    `json:"docNumber"`
	Kind       Kind   `json:"kind"`
	RecordedAt Stamp  `json:"recordedAt"`
	RecordedBy string `json:"recordedBy"`
	Reasons    string `json:"reasons"`
	Void       bool   `json:"void"`
}

func reference(e Entry) Correction {
	return Correction{ID: e.ID, Page: e.Page, Line: e.Line, DocNumber: e.DocNumber,
		Kind: e.Kind, RecordedAt: e.RecordedAt, RecordedBy: e.RecordedBy,
		Reasons: e.Reasons, Void: e.Void}
}

// Views is every entry in register order with its corrections attached.
func (r *Register) Views() []EntryView {
	byID := map[string]Entry{}
	for _, e := range r.Entries {
		byID[e.ID] = e
	}
	out := make([]EntryView, 0, len(r.Entries))
	for _, e := range r.Entries {
		view := EntryView{Entry: e, CorrectedBy: []Correction{}}
		for _, other := range r.Entries {
			if other.Kind == KindCorrection && other.Corrects == e.ID {
				view.CorrectedBy = append(view.CorrectedBy, reference(other))
				if other.Void {
					view.Cancelled = true
				}
			}
		}
		if e.Corrects != "" {
			if target, ok := byID[e.Corrects]; ok {
				ref := reference(target)
				view.Corrects = &ref
			}
		}
		out = append(out, view)
	}
	return out
}

// BookPage is one page of the bound book as it reads, for printing.
type BookPage struct {
	Book    string      `json:"book"`
	Page    int         `json:"page"`
	Lines   []EntryView `json:"lines"`
	PerPage int         `json:"perPage"`
	// Blank is how many ruled lines of the page are still unused. Rule VI,
	// Section 2(e): no blank line shall be left between entries — so the
	// unused lines are always at the end of the last page, and this is how
	// many are left before the page turns.
	Blank int `json:"blank"`
}

// Pages groups a book's entries into its pages.
func (r *Register) Pages(book string) []BookPage {
	perPage := r.Params.EntriesPerPage
	if perPage < MinEntriesPerPage {
		perPage = DefaultEntriesPerPage
	}
	byPage := map[int][]EntryView{}
	highest := 0
	for _, view := range r.Views() {
		if view.Entry.Book != book {
			continue
		}
		byPage[view.Entry.Page] = append(byPage[view.Entry.Page], view)
		if view.Entry.Page > highest {
			highest = view.Entry.Page
		}
	}
	out := []BookPage{}
	for page := 1; page <= highest; page++ {
		lines := byPage[page]
		sort.Slice(lines, func(i, j int) bool { return lines[i].Entry.Line < lines[j].Entry.Line })
		out = append(out, BookPage{Book: book, Page: page, Lines: lines,
			PerPage: perPage, Blank: perPage - len(lines)})
	}
	return out
}

// Books lists the book numbers that appear in the register, with the current
// one included even if nothing has been written into it yet.
func (r *Register) Books() []string {
	seen := map[string]bool{r.CurrentBook(): true}
	for _, e := range r.Entries {
		seen[e.Book] = true
	}
	out := make([]string, 0, len(seen))
	for book := range seen {
		out = append(out, book)
	}
	sort.Strings(out)
	return out
}

// Between returns the entries whose act date falls in the window, inclusive at
// both ends, in register order.
func (r *Register) Between(from, to Date) []Entry {
	out := []Entry{}
	for _, e := range r.Entries {
		day := e.ActAt.Date
		if e.Kind == KindCertification {
			day = e.WeekStarting
		}
		if day.Zero() || day.Before(from) || day.After(to) {
			continue
		}
		out = append(out, e)
	}
	return out
}

// ActsBetween returns only the notarial acts in the window, which is what the
// weekly certification counts and the monthly report lists.
func (r *Register) ActsBetween(from, to Date) []Entry {
	out := []Entry{}
	for _, e := range r.Between(from, to) {
		if e.Kind == KindAct {
			out = append(out, e)
		}
	}
	return out
}

// ---------- inspection, Rule VI, Section 4 ----------

// InspectionSpec is what a person asking to inspect the register has to
// specify under Rule VI, Section 4(a)(3): the month, the year, the type of
// instrument and the name of the principal in the notarial act or acts sought.
type InspectionSpec struct {
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Act       Act    `json:"act"`
	Principal string `json:"principal"`
}

// Describe renders the specification in one line, for the dated entry the
// inspection itself has to be recorded as.
func (s InspectionSpec) Describe() string {
	parts := []string{}
	if s.Month > 0 && s.Month <= 12 {
		parts = append(parts, MonthLabel(NewDate(s.Year, time.Month(s.Month), 1)))
	} else if s.Year > 0 {
		parts = append(parts, fmt.Sprintf("%d", s.Year))
	}
	if s.Act != "" {
		parts = append(parts, s.Act.Label())
	}
	if s.Principal != "" {
		parts = append(parts, "principal: "+s.Principal)
	}
	return strings.Join(parts, " · ")
}

// Inspect returns ONLY the acts the specification names. Rule VI, Section
// 4(a)(4): the person is shown only the entry or entries specified by him. A
// specification that names nothing returns nothing, rather than the whole
// register — an empty form is not a request to read everything.
func (r *Register) Inspect(spec InspectionSpec) []Entry {
	if spec.Year == 0 && spec.Act == "" && strings.TrimSpace(spec.Principal) == "" {
		return []Entry{}
	}
	wanted := strings.ToLower(strings.TrimSpace(spec.Principal))
	out := []Entry{}
	for _, e := range r.Entries {
		if e.Kind != KindAct {
			continue
		}
		if spec.Year > 0 && e.ActAt.Date.Year != spec.Year {
			continue
		}
		if spec.Month > 0 && int(e.ActAt.Date.Month) != spec.Month {
			continue
		}
		if spec.Act != "" && e.Act != spec.Act {
			continue
		}
		if wanted != "" && !namesPrincipal(e, wanted) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func namesPrincipal(e Entry, wanted string) bool {
	for _, party := range e.Parties {
		if strings.Contains(strings.ToLower(party.Name), wanted) {
			return true
		}
	}
	return false
}
