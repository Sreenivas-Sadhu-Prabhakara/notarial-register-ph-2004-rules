package register

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

func exportColumns(t *testing.T, views []EntryView) ([]string, [][]string) {
	t.Helper()
	var buffer bytes.Buffer
	if err := WriteRegisterCSV(&buffer, views); err != nil {
		t.Fatalf("WriteRegisterCSV: %v", err)
	}
	rows, err := csv.NewReader(strings.NewReader(buffer.String())).ReadAll()
	if err != nil {
		t.Fatalf("the export is not valid CSV: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("the export has no header row")
	}
	return rows[0], rows[1:]
}

func column(header []string, row []string, name string) string {
	for i, column := range header {
		if column == name && i < len(row) {
			return row[i]
		}
	}
	return "<no such column>"
}

func TestTheExportCarriesEveryFieldRuleVISection2Requires(t *testing.T) {
	r := newTestRegister(t)
	entry := goodAct()
	entry.Parties = append(entry.Parties, Party{
		Role: InstrumentalWitness, Name: "Jose Santos",
		Address: "7 Rizal Street, Quezon City", Mark: Thumbmark,
	})
	entry.TravelFee = Pesos(250)
	entry.OutsideRegularPlace = true
	entry.PerformedAt = "Ward 4, St. Luke's Medical Center, Quezon City"
	entry.Remarks = "The principal is confined and signed in my presence at the bedside."
	mustAppend(t, r, entry, "Atty. A. Reyes", NewStamp(MustParseDate("2026-05-04"), 17, 0))

	header, rows := exportColumns(t, r.Views())
	if len(rows) != 1 {
		t.Fatalf("one entry should export as one row, got %d", len(rows))
	}
	row := rows[0]

	want := map[string]string{
		"book":                  "I",
		"page":                  "1",
		"line":                  "1",
		"doc_no":                "1",
		"series":                "2026",
		"act":                   "Acknowledgment",
		"act_date":              "2026-05-04",
		"act_time":              "09:00",
		"title":                 "Deed of Absolute Sale of a motor vehicle",
		"principals":            "Maria Dela Cruz",
		"witnesses_to_act":      "Jose Santos",
		"fee_php":               "500.00",
		"travel_fee_php":        "250.00",
		"total_php":             "750.00",
		"outside_regular_place": "yes",
		"recorded_by":           "Atty. A. Reyes",
		"recorded_at":           "2026-05-04 17:00",
	}
	for name, expected := range want {
		if got := column(header, row, name); got != expected {
			t.Errorf("column %s = %q, want %q", name, got, expected)
		}
	}
	for _, name := range []string{"principal_addresses", "identity_basis", "identity_documents", "performed_at"} {
		if got := column(header, row, name); got == "" {
			t.Errorf("column %s is empty and should not be", name)
		}
	}
	if got := column(header, row, "register_signatures"); !strings.Contains(got, "thumb") {
		t.Errorf("register_signatures = %q; Rule VI, Sec. 3 marks belong in the export", got)
	}
}

func TestMoneyLeavesTheToolAsAPlainDecimal(t *testing.T) {
	r := newTestRegister(t)
	entry := goodAct()
	entry.Fee = 50505 // ₱505.05
	mustAppend(t, r, entry, "", NewStamp(MustParseDate("2026-05-04"), 17, 0))

	header, rows := exportColumns(t, r.Views())
	if got := column(header, rows[0], "fee_php"); got != "505.05" {
		t.Errorf("fee_php = %q, want a plain decimal a spreadsheet reads as a number", got)
	}
}

func TestTheExportShowsACorrectionAndWhatItCorrects(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 17, 0)
	original := mustAppend(t, r, goodAct(), "", now)

	later := NewStamp(MustParseDate("2026-05-07"), 9, 0)
	if _, err := r.Correct(original.ID, Entry{
		ActAt:   later,
		Void:    true,
		Reasons: "The instrument was never released and the notarization did not take effect.",
	}, "", later); err != nil {
		t.Fatalf("Correct: %v", err)
	}

	header, rows := exportColumns(t, r.Views())
	if len(rows) != 2 {
		t.Fatalf("the original and the correction are two rows, got %d", len(rows))
	}
	if got := column(header, rows[0], "cancelled"); got != "yes" {
		t.Errorf("the original row's cancelled = %q", got)
	}
	if got := column(header, rows[0], "title"); got != "Deed of Absolute Sale of a motor vehicle" {
		t.Errorf("the cancelled original must still read as it was written, got %q", got)
	}
	if got := column(header, rows[0], "corrected_by"); !strings.Contains(got, "cancels") {
		t.Errorf("corrected_by = %q", got)
	}
	if got := column(header, rows[1], "corrects"); !strings.Contains(got, "Doc. No. 1") {
		t.Errorf("the correction row should point back at the original, got %q", got)
	}
	if got := column(header, rows[1], "doc_no"); got != "" {
		t.Errorf("a correction takes no Doc. No., got %q", got)
	}
}

func TestATitleWithACommaAndQuotesSurvivesTheExport(t *testing.T) {
	r := newTestRegister(t)
	entry := goodAct()
	entry.Title = `Deed of Sale, "Lot 4, Block 7", with newline
inside`
	mustAppend(t, r, entry, "", NewStamp(MustParseDate("2026-05-04"), 17, 0))

	header, rows := exportColumns(t, r.Views())
	if got := column(header, rows[0], "title"); got != entry.Title {
		t.Errorf("title came back as %q, want %q", got, entry.Title)
	}
}

func TestAMonthsEntriesExportAsTheCertifiedCopy(t *testing.T) {
	r := monthRegister(t)
	report := r.Monthly(MustParseDate("2026-05-01"), MustParseDate("2026-06-01"))

	_, rows := exportColumns(t, report.Entries)
	if len(rows) != 5 {
		t.Fatalf("May 2026 holds five entries, the copy exported %d", len(rows))
	}
}

func TestAnInspectionRecordNamesThePersonEvenWhenRefused(t *testing.T) {
	r := newTestRegister(t)
	now := NewStamp(MustParseDate("2026-05-04"), 15, 0)
	// Rule VI, Sec. 4(c): access denied, so there is no signature in the
	// register — and the export still has to say who asked.
	mustAppend(t, r, Entry{
		Kind:    KindInspection,
		ActAt:   now,
		Granted: false,
		Reasons: "I had reasonable ground to believe the request was made with a wrongful motive.",
		Parties: []Party{{Role: Inspector, Name: "Pedro Bautista", Address: "4 Luna Street, Quezon City"}},
	}, "Atty. A. Reyes", now)

	header, rows := exportColumns(t, r.Views())
	if got := column(header, rows[0], "inspected_by"); got != "Pedro Bautista" {
		t.Errorf("inspected_by = %q", got)
	}
	if got := column(header, rows[0], "inspection_granted"); got != "no" {
		t.Errorf("inspection_granted = %q", got)
	}
	if got := column(header, rows[0], "principals"); got != "" {
		t.Errorf("a person inspecting is not a principal of anything, got %q", got)
	}
}
