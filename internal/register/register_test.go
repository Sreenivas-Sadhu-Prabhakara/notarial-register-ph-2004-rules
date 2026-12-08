package register

import (
	"strings"
	"testing"
)

func newTestRegister(t *testing.T) *Register {
	t.Helper()
	r := New()
	r.Commission = testCommission()
	r.Normalise()
	return r
}

func mustAppend(t *testing.T, r *Register, entry Entry, by string, now Stamp) Entry {
	t.Helper()
	saved, err := r.Append(entry, by, now)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	return saved
}

func TestAppendAssignsThePageLineAndDocumentNumber(t *testing.T) {
	r := newTestRegister(t)
	r.Params.EntriesPerPage = 3
	now := NewStamp(MustParseDate("2026-05-04"), 10, 35)

	first := mustAppend(t, r, goodAct(), "Atty. A. Reyes", now)
	if first.Sequence != 1 || first.Page != 1 || first.Line != 1 || first.DocNumber != 1 {
		t.Fatalf("first entry landed at sequence %d, page %d, line %d, doc %d",
			first.Sequence, first.Page, first.Line, first.DocNumber)
	}
	if first.Book != "I" || first.Series != 2026 {
		t.Errorf("book = %q, series = %d; both come from the commission and the act date", first.Book, first.Series)
	}
	if first.Reference() != "Doc. No. 1; Page No. 1; Book No. I; Series of 2026." {
		t.Errorf("reference = %q", first.Reference())
	}
	if first.RecordedBy != "Atty. A. Reyes" || first.RecordedAt != now {
		t.Errorf("the register stamps who wrote the line and when: %q at %s", first.RecordedBy, first.RecordedAt)
	}

	// Three to a page, so the fourth entry turns the page.
	for i := 0; i < 3; i++ {
		mustAppend(t, r, goodAct(), "", now)
	}
	fourth := r.Entries[3]
	if fourth.Page != 2 || fourth.Line != 1 || fourth.DocNumber != 4 {
		t.Fatalf("the fourth of three-to-a-page landed at page %d, line %d, doc %d", fourth.Page, fourth.Line, fourth.DocNumber)
	}
	third := r.Entries[2]
	if third.Page != 1 || third.Line != 3 {
		t.Fatalf("the third should fill page 1: page %d, line %d", third.Page, third.Line)
	}
}

func TestOnlyANotarialActTakesADocumentNumberButEveryEntryTakesALine(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)

	mustAppend(t, r, goodAct(), "", now)
	refusal := mustAppend(t, r, Entry{
		Kind:    KindRefusal,
		ActAt:   now,
		Title:   "Affidavit of loss",
		Reasons: "The affiant produced no competent evidence of identity and is not personally known to me.",
	}, "", now)
	second := mustAppend(t, r, goodAct(), "", now)

	if refusal.DocNumber != 0 {
		t.Errorf("a refusal is not an instrument and takes no Doc. No., got %d", refusal.DocNumber)
	}
	if refusal.Sequence != 2 {
		t.Errorf("a refusal still occupies a ruled line, got sequence %d", refusal.Sequence)
	}
	if second.DocNumber != 2 {
		t.Errorf("the next act takes Doc. No. 2, got %d", second.DocNumber)
	}
	if second.Sequence != 3 {
		t.Errorf("but it is the third line in the book, got sequence %d", second.Sequence)
	}
}

func TestAppendRefusesAnEntryThatWouldNotComplyWithRuleVISection2(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)

	broken := goodAct()
	broken.Title = ""
	if _, err := r.Append(broken, "", now); err == nil {
		t.Fatal("an entry with no title should be refused")
	} else if !strings.Contains(err.Error(), "Rule VI, Sec. 2(a)(4)") {
		t.Errorf("the refusal should name the rule, got %v", err)
	}
	if len(r.Entries) != 0 {
		t.Fatalf("a refused entry must leave nothing behind, found %d entries", len(r.Entries))
	}
}

func TestCautionsAreStoredOnTheEntry(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	entry := goodAct()
	entry.Parties[0].Mark = NotRecorded

	saved := mustAppend(t, r, entry, "", now)
	if len(saved.Flags) == 0 {
		t.Fatal("a caution should be recorded with the entry so it is still visible next year")
	}
	if !strings.Contains(saved.Flags[0], "Rule VI, Sec. 3(a)(1)") {
		t.Errorf("the stored flag should carry its basis, got %q", saved.Flags[0])
	}
}

func TestTheRegisterHasNoWayToDeleteOrRewriteAnEntry(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	original := mustAppend(t, r, goodAct(), "Atty. A. Reyes", now)

	// The only way to change what the register says is a correction, which is
	// a new line. The original stays exactly as it was written.
	later := NewStamp(MustParseDate("2026-05-06"), 9, 15)
	correction := Entry{
		ActAt:   later,
		Title:   "Deed of Absolute Sale of a motor vehicle (corrected: Chevrolet, not Chevron)",
		Reasons: "The make of the vehicle was mistyped in the description at page 1, line 1.",
	}
	saved, err := r.Correct(original.ID, correction, "Atty. A. Reyes", later)
	if err != nil {
		t.Fatalf("Correct: %v", err)
	}
	if saved.Kind != KindCorrection || saved.Corrects != original.ID {
		t.Fatalf("the correction should name what it corrects: %+v", saved)
	}
	if saved.DocNumber != 0 {
		t.Errorf("a correction is not a new notarial act and takes no Doc. No., got %d", saved.DocNumber)
	}
	if saved.Sequence != 2 {
		t.Errorf("the correction is the next line, got sequence %d", saved.Sequence)
	}
	if len(r.Entries) != 2 {
		t.Fatalf("a correction adds a line, it does not replace one; found %d", len(r.Entries))
	}

	kept := r.Entries[0]
	if kept.Title != original.Title || kept.RecordedAt != original.RecordedAt || kept.ID != original.ID {
		t.Fatalf("the original line changed:\nwas  %+v\nnow  %+v", original, kept)
	}

	// And the view says what happened to it, without changing it.
	views := r.Views()
	if len(views[0].CorrectedBy) != 1 || views[0].Cancelled {
		t.Fatalf("view of the original = %+v", views[0])
	}
	if views[1].Corrects == nil || views[1].Corrects.DocNumber != 1 {
		t.Fatalf("the correction should point back at Doc. No. 1, got %+v", views[1].Corrects)
	}
}

func TestARestatingCorrectionInheritsWhatWasNotResent(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	original := mustAppend(t, r, goodAct(), "", now)

	later := NewStamp(MustParseDate("2026-05-06"), 9, 0)
	saved, err := r.Correct(original.ID, Entry{
		ActAt:   later,
		Title:   "Deed of Absolute Sale of a parcel of land",
		Reasons: "The instrument was described as a vehicle sale; it is a land sale.",
	}, "", later)
	if err != nil {
		t.Fatalf("Correct: %v", err)
	}
	// Correcting the title must not blank the parties.
	if len(saved.Parties) != 1 || saved.Parties[0].Name != "Maria Dela Cruz" {
		t.Fatalf("the parties should be carried over, got %+v", saved.Parties)
	}
	if saved.Act != Acknowledgment {
		t.Errorf("the act type should be carried over, got %q", saved.Act)
	}
}

func TestACorrectionHasToSayWhatWasWrong(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	original := mustAppend(t, r, goodAct(), "", now)

	if _, err := r.Correct(original.ID, Entry{ActAt: now, Title: "x"}, "", now); err == nil {
		t.Fatal("a correction with no reason should be refused")
	}
	if _, err := r.Correct("nope", Entry{ActAt: now, Reasons: "x", Void: true}, "", now); err == nil {
		t.Fatal("a correction naming an entry that does not exist should be refused")
	}
}

func TestACancelledEntryIsNotCancelledTwiceAndStaysReadable(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	original := mustAppend(t, r, goodAct(), "", now)

	later := NewStamp(MustParseDate("2026-05-07"), 11, 0)
	if _, err := r.Correct(original.ID, Entry{
		ActAt:   later,
		Void:    true,
		Reasons: "The instrument was never released to the parties and the notarization did not take effect.",
	}, "", later); err != nil {
		t.Fatalf("Correct: %v", err)
	}

	views := r.Views()
	if !views[0].Cancelled {
		t.Error("the view should show the act as cancelled")
	}
	if views[0].Entry.Title != original.Title {
		t.Error("cancelling must not erase the original particulars")
	}
	if _, err := r.Correct(original.ID, Entry{ActAt: later, Void: true, Reasons: "again"}, "", later); err == nil {
		t.Error("a cancelled entry should not be cancelled a second time")
	}
	// Nor should a correction name a correction.
	if _, err := r.Correct(r.Entries[1].ID, Entry{ActAt: later, Reasons: "x"}, "", later); err == nil {
		t.Error("a correction of a correction should be refused with an explanation")
	}
}

func TestAClockThatWentBackwardsCannotMakeTheRegisterGoBackwards(t *testing.T) {
	r := newTestRegister(t)
	first := mustAppend(t, r, goodAct(), "", NewStamp(MustParseDate("2026-05-04"), 14, 0))

	// The machine's clock is corrected and now reads an hour earlier.
	entry := goodAct()
	entry.ActAt = NewStamp(MustParseDate("2026-05-04"), 12, 0)
	second := mustAppend(t, r, entry, "", NewStamp(MustParseDate("2026-05-04"), 13, 0))

	if second.RecordedAt.Before(first.RecordedAt) {
		t.Fatalf("the second line is recorded at %s, before the first at %s; Rule VI, Sec. 1(a) requires a chronological register",
			second.RecordedAt, first.RecordedAt)
	}
	found := false
	for _, flag := range second.Flags {
		if strings.Contains(flag, "clock read") {
			found = true
		}
	}
	if !found {
		t.Errorf("the discrepancy should be flagged rather than silently accepted, flags = %v", second.Flags)
	}
}

func TestNormaliseRecomputesNumberingAfterAHandEdit(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	for i := 0; i < 5; i++ {
		mustAppend(t, r, goodAct(), "", now)
	}

	// Somebody edited the data file and wrecked the numbering, and gave two
	// entries the same ID.
	r.Entries[2].Page, r.Entries[2].Line, r.Entries[2].DocNumber = 99, 99, 99
	r.Entries[4].ID = r.Entries[0].ID
	r.Params.EntriesPerPage = 2
	r.Normalise()

	wantPages := []int{1, 1, 2, 2, 3}
	for i, want := range wantPages {
		if r.Entries[i].Page != want {
			t.Errorf("entry %d is on page %d, want %d", i, r.Entries[i].Page, want)
		}
		if r.Entries[i].DocNumber != i+1 {
			t.Errorf("entry %d has Doc. No. %d, want %d", i, r.Entries[i].DocNumber, i+1)
		}
	}
	seen := map[string]bool{}
	for _, e := range r.Entries {
		if seen[e.ID] {
			t.Fatalf("duplicate ID %q survived Normalise", e.ID)
		}
		seen[e.ID] = true
	}
}

func TestPagesGroupsTheBookAndCountsTheRuledLinesLeft(t *testing.T) {
	r := newTestRegister(t)
	r.Params.EntriesPerPage = 4
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	for i := 0; i < 6; i++ {
		mustAppend(t, r, goodAct(), "", now)
	}

	pages := r.Pages("I")
	if len(pages) != 2 {
		t.Fatalf("six entries at four to a page is two pages, got %d", len(pages))
	}
	if len(pages[0].Lines) != 4 || pages[0].Blank != 0 {
		t.Errorf("page 1 holds %d lines with %d blank", len(pages[0].Lines), pages[0].Blank)
	}
	if len(pages[1].Lines) != 2 || pages[1].Blank != 2 {
		t.Errorf("page 2 holds %d lines with %d blank", len(pages[1].Lines), pages[1].Blank)
	}
	// Rule VI, Sec. 2(e) forbids a blank line BETWEEN entries, so the unused
	// lines are always at the end.
	for i, line := range pages[0].Lines {
		if line.Entry.Line != i+1 {
			t.Errorf("page 1 line %d sits at line %d; entries run without a gap", i, line.Entry.Line)
		}
	}
}

func TestStartingANewBookRestartsThePagesAndTheDocumentNumbers(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	for i := 0; i < 3; i++ {
		mustAppend(t, r, goodAct(), "", now)
	}

	r.Commission.Book = "II"
	fresh := mustAppend(t, r, goodAct(), "", now)
	if fresh.Book != "II" || fresh.Page != 1 || fresh.Line != 1 || fresh.DocNumber != 1 {
		t.Fatalf("the first entry of a new book landed at book %q page %d line %d doc %d",
			fresh.Book, fresh.Page, fresh.Line, fresh.DocNumber)
	}
	if books := r.Books(); len(books) != 2 || books[0] != "I" || books[1] != "II" {
		t.Errorf("Books() = %v", books)
	}
	// The old book is untouched.
	if r.ActsRecorded("I") != 3 || r.LinesUsed("I") != 3 {
		t.Errorf("book I now reports %d acts over %d lines", r.ActsRecorded("I"), r.LinesUsed("I"))
	}
	if got, ok := r.FindAct("I", 2); !ok || got.Book != "I" {
		t.Errorf("FindAct(I, 2) = %+v, %v", got, ok)
	}
}

func TestNextEntryShowsWhereTheLineWillLandBeforeItIsWritten(t *testing.T) {
	r := newTestRegister(t)
	r.Params.EntriesPerPage = 2
	now := NewStamp(MustParseDate("2026-05-04"), 10, 0)
	mustAppend(t, r, goodAct(), "", now)
	mustAppend(t, r, goodAct(), "", now)

	next := r.NextEntry(2026)
	if next.Page != 2 || next.Line != 1 || next.DocNumber != 3 {
		t.Fatalf("NextEntry = %+v", next)
	}
	if !strings.Contains(next.Reference, "Doc. No. 3; Page No. 2") {
		t.Errorf("the preview reference should be the one that goes on the instrument, got %q", next.Reference)
	}
	// Writing the entry lands it exactly where the preview said.
	saved := mustAppend(t, r, goodAct(), "", now)
	if saved.Page != next.Page || saved.Line != next.Line || saved.DocNumber != next.DocNumber {
		t.Errorf("the entry landed at page %d line %d doc %d, the preview said page %d line %d doc %d",
			saved.Page, saved.Line, saved.DocNumber, next.Page, next.Line, next.DocNumber)
	}
}

func TestInspectShowsOnlyWhatWasAskedFor(t *testing.T) {
	r := newTestRegister(t)
	march := NewStamp(MustParseDate("2026-03-10"), 9, 0)
	may := NewStamp(MustParseDate("2026-05-04"), 9, 0)

	marchDeed := goodAct()
	marchDeed.ActAt = march
	marchDeed.Title = "Deed of sale, March"
	mustAppend(t, r, marchDeed, "", march)

	marchJurat := goodAct()
	marchJurat.ActAt = march
	marchJurat.Act = Jurat
	marchJurat.Title = "Affidavit of loss, March"
	marchJurat.Parties[0].Name = "Pedro Bautista"
	mustAppend(t, r, marchJurat, "", march)

	mayDeed := goodAct()
	mayDeed.ActAt = may
	mayDeed.Title = "Deed of sale, May"
	mustAppend(t, r, mayDeed, "", may)

	// Rule VI, Sec. 4(a)(3) and (4): the person specifies the month, year,
	// type and principal, and is shown only what they specified.
	found := r.Inspect(InspectionSpec{Year: 2026, Month: 3, Act: Acknowledgment, Principal: "Maria"})
	if len(found) != 1 || found[0].Title != "Deed of sale, March" {
		t.Fatalf("a full specification returned %d entries: %+v", len(found), found)
	}
	// A month on its own returns that month only.
	if got := r.Inspect(InspectionSpec{Year: 2026, Month: 3}); len(got) != 2 {
		t.Errorf("March 2026 holds two acts, Inspect returned %d", len(got))
	}
	// The wrong year returns nothing.
	if got := r.Inspect(InspectionSpec{Year: 2025, Month: 3}); len(got) != 0 {
		t.Errorf("Inspect returned %d entries for a year with none", len(got))
	}
	// An empty specification is not a request to read the whole register.
	if got := r.Inspect(InspectionSpec{}); len(got) != 0 {
		t.Errorf("an empty specification returned %d entries; it must return none", len(got))
	}
	// Principal search is case-insensitive and matches part of a name.
	if got := r.Inspect(InspectionSpec{Principal: "bautista"}); len(got) != 1 {
		t.Errorf("Inspect by principal returned %d entries", len(got))
	}
}

func TestInspectionSpecDescribesItselfForTheDatedEntry(t *testing.T) {
	spec := InspectionSpec{Year: 2026, Month: 3, Act: Acknowledgment, Principal: "Maria Dela Cruz"}
	got := spec.Describe()
	for _, want := range []string{"March 2026", "Acknowledgment", "principal: Maria Dela Cruz"} {
		if !strings.Contains(got, want) {
			t.Errorf("Describe() = %q, missing %q", got, want)
		}
	}
}

func TestFilingNotesAreTheOneThingThatCanBeTakenBack(t *testing.T) {
	r := newTestRegister(t)
	month := MustParseDate("2026-05-01")
	if err := r.MarkFiled(month, Today(), "Hand-carried to the Office of the Clerk of Court", false); err != nil {
		t.Fatalf("MarkFiled: %v", err)
	}
	if filing, ok := r.Filed["2026-05"]; !ok || filing.Note == "" {
		t.Fatalf("Filed = %+v", r.Filed)
	}
	if err := r.MarkFiled(month, AddDays(Today(), 1), "", false); err == nil {
		t.Error("a filing cannot be dated in the future")
	}
	if err := r.MarkFiled(month, Date{}, "", false); err == nil {
		t.Error("a filing needs the date it was actually forwarded")
	}
	if !r.Unfile(month) {
		t.Error("Unfile should report that it removed the note")
	}
	if r.Unfile(month) {
		t.Error("Unfile should report nothing to remove the second time")
	}
}
