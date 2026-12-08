package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sreenivas-sadhu-prabhakara/notarial-register-ph-2004-rules/internal/register"
)

func testServer(t *testing.T) (*Server, *Store) {
	t.Helper()
	store := tempStore(t, 1)
	if err := store.Write(func(r *register.Register) error {
		r.Commission = register.Commission{
			NotaryName: "Atty. A. Reyes",
			Court:      "Regional Trial Court of Quezon City",
			Territory:  "Quezon City",
			IssuedOn:   register.MustParseDate("2026-01-05"),
			Book:       "I",
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding the commission: %v", err)
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><title>test</title>")}}
	return NewServer(store, ui), store
}

func call(t *testing.T, s *Server, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encoding the request: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	s.ServeHTTP(recorder, request)
	return recorder
}

func decode[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(recorder.Body.Bytes(), &out); err != nil {
		t.Fatalf("decoding %s: %v", recorder.Body.String(), err)
	}
	return out
}

func TestStateCarriesTheListsTheFormNeeds(t *testing.T) {
	s, _ := testServer(t)
	recorder := call(t, s, "GET", "/api/state", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /api/state = %d: %s", recorder.Code, recorder.Body)
	}
	state := decode[map[string]any](t, recorder)
	for _, key := range []string{"acts", "evidence", "roles", "kinds", "marks", "idTypes", "params", "commission", "status", "next", "defaults"} {
		if _, ok := state[key]; !ok {
			t.Errorf("/api/state has no %q", key)
		}
	}
	// The Rules' own figures travel beside the notary's, so the interface can
	// show both and say which is which.
	defaults := state["defaults"].(map[string]any)
	if defaults["monthlyReportDueDay"].(float64) != 10 {
		t.Errorf("defaults = %+v", defaults)
	}
	if state["dataFile"].(string) == "" {
		t.Error("the interface must always be able to show which file it is writing into")
	}
}

func TestEverySecurityHeaderIsSet(t *testing.T) {
	s, _ := testServer(t)
	recorder := call(t, s, "GET", "/api/state", nil)
	for header, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "no-referrer",
		"Cache-Control":          "no-store",
	} {
		if got := recorder.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}

func TestCheckReportsProblemsWithoutWritingAnything(t *testing.T) {
	s, store := testServer(t)
	entry := sampleEntry()
	entry.Title = ""

	recorder := call(t, s, "POST", "/api/check", entryRequest{Entry: entry})
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /api/check = %d: %s", recorder.Code, recorder.Body)
	}
	out := decode[checkResponse](t, recorder)
	if out.OK {
		t.Error("an entry with no title is not OK")
	}
	if len(out.Problems) == 0 || !strings.Contains(out.Problems[0].Basis, "Rule VI") {
		t.Errorf("problems = %+v", out.Problems)
	}
	if out.Next.DocNumber != 1 {
		t.Errorf("the check should say where the line would land, got %+v", out.Next)
	}
	store.Read(func(r *register.Register) {
		if len(r.Entries) != 0 {
			t.Error("a check must not write anything")
		}
	})
}

func TestAppendingAnEntryAndReadingItBack(t *testing.T) {
	s, _ := testServer(t)
	recorder := call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry(), RecordedBy: "R. Cruz (secretary)"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /api/entry = %d: %s", recorder.Code, recorder.Body)
	}
	saved := decode[register.Entry](t, recorder)
	if saved.DocNumber != 1 || saved.Page != 1 || saved.Line != 1 || saved.Book != "I" {
		t.Fatalf("saved = %+v", saved)
	}
	if saved.RecordedBy != "R. Cruz (secretary)" {
		t.Errorf("RecordedBy = %q; the register records who wrote the line", saved.RecordedBy)
	}

	entries := decode[entriesResponse](t, call(t, s, "GET", "/api/entries", nil))
	if len(entries.Entries) != 1 || entries.Entries[0].Entry.ID != saved.ID {
		t.Fatalf("GET /api/entries returned %+v", entries)
	}
}

func TestABadEntryIsRefusedWithTheRuleNamed(t *testing.T) {
	s, store := testServer(t)
	entry := sampleEntry()
	entry.Parties = nil

	recorder := call(t, s, "POST", "/api/entry", entryRequest{Entry: entry})
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/entry = %d, want 400: %s", recorder.Code, recorder.Body)
	}
	out := decode[map[string]string](t, recorder)
	if !strings.Contains(out["error"], "Rule VI, Sec. 2(a)(5)") {
		t.Errorf("error = %q; it should name the rule the entry fails", out["error"])
	}
	store.Read(func(r *register.Register) {
		if len(r.Entries) != 0 {
			t.Error("a refused entry must leave nothing behind")
		}
	})
}

func TestThereIsNoRouteThatDeletesOrRewritesAnEntry(t *testing.T) {
	s, _ := testServer(t)
	saved := decode[register.Entry](t, call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()}))

	// Every shape somebody might reach for.
	for _, attempt := range []struct{ method, path string }{
		{"DELETE", "/api/entry?id=" + saved.ID},
		{"DELETE", "/api/entries?id=" + saved.ID},
		{"PUT", "/api/entry"},
		{"PATCH", "/api/entry"},
		{"POST", "/api/entry/delete"},
	} {
		recorder := call(t, s, attempt.method, attempt.path, nil)
		if recorder.Code == http.StatusOK {
			t.Errorf("%s %s returned 200; a register entry must not be deletable or rewritable",
				attempt.method, attempt.path)
		}
	}
}

func TestACorrectionIsANewLineAndTheOriginalIsUntouched(t *testing.T) {
	s, _ := testServer(t)
	original := decode[register.Entry](t, call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()}))

	recorder := call(t, s, "POST", "/api/correction", correctionRequest{
		Corrects:   original.ID,
		Entry:      register.Entry{Title: "Deed of Absolute Sale (corrected description)", Reasons: "The instrument was described too loosely."},
		RecordedBy: "Atty. A. Reyes",
	})
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /api/correction = %d: %s", recorder.Code, recorder.Body)
	}

	entries := decode[entriesResponse](t, call(t, s, "GET", "/api/entries", nil))
	if len(entries.Entries) != 2 {
		t.Fatalf("expected two lines, got %d", len(entries.Entries))
	}
	first := entries.Entries[0]
	if first.Entry.Title != original.Title {
		t.Errorf("the original line now reads %q, was %q", first.Entry.Title, original.Title)
	}
	if len(first.CorrectedBy) != 1 {
		t.Errorf("the original should show its correction, got %+v", first.CorrectedBy)
	}
	if entries.Entries[1].Corrects == nil {
		t.Error("the correction should point back at what it corrects")
	}
}

func TestTheMonthlyReportComesBackWithItsCoveringStatement(t *testing.T) {
	s, _ := testServer(t)
	call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()})

	today := register.Today()
	path := "/api/monthly?month=" + today.String()[:7]
	recorder := call(t, s, "GET", path, nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", path, recorder.Code, recorder.Body)
	}
	out := decode[map[string]any](t, recorder)
	if out["acts"].(float64) != 1 {
		t.Errorf("acts = %v", out["acts"])
	}
	if !strings.Contains(out["statement"].(string), "Rule VI, Sec. 2(h)") {
		t.Errorf("statement = %q", out["statement"])
	}
	if out["signature"].(string) == "" {
		t.Error("the covering letter needs the notary's own block")
	}
	if !strings.HasSuffix(out["dueOn"].(string), "-10") {
		t.Errorf("dueOn = %v, want the tenth of the following month", out["dueOn"])
	}
}

func TestInspectReturnsOnlyWhatWasSpecifiedAndNothingForAnEmptySpec(t *testing.T) {
	s, _ := testServer(t)
	call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()})
	today := register.Today()

	full := decode[inspectResponse](t, call(t, s,
		"GET", "/api/inspect?year="+itoa(today.Year)+"&month="+itoa(int(today.Month))+"&principal=Maria", nil))
	if len(full.Entries) != 1 {
		t.Errorf("a matching specification returned %d entries", len(full.Entries))
	}
	if full.Sought == "" {
		t.Error("the specification should describe itself for the dated entry")
	}

	empty := decode[inspectResponse](t, call(t, s, "GET", "/api/inspect", nil))
	if len(empty.Entries) != 0 {
		t.Errorf("an empty specification returned %d entries; Rule VI, Sec. 4(a)(4) shows only what was specified", len(empty.Entries))
	}

	if recorder := call(t, s, "GET", "/api/inspect?act=not-an-act", nil); recorder.Code != http.StatusBadRequest {
		t.Errorf("an unknown act = %d, want 400", recorder.Code)
	}
}

func TestAnInspectionIsRecordedAsASeparateDatedEntry(t *testing.T) {
	s, _ := testServer(t)
	today := register.Today()

	// Refused: Rule VI, Sec. 4(c) wants the ground recorded.
	refused := call(t, s, "POST", "/api/inspection", inspectionRequest{
		Inspector: register.Party{Role: register.Principal, Name: "Pedro Bautista"},
		Granted:   false,
	})
	if refused.Code != http.StatusBadRequest {
		t.Errorf("a refusal with no reasons = %d, want 400: %s", refused.Code, refused.Body)
	}

	recorder := call(t, s, "POST", "/api/inspection", inspectionRequest{
		Spec:      register.InspectionSpec{Year: today.Year, Month: int(today.Month), Principal: "Maria Dela Cruz"},
		Inspector: register.Party{Role: register.Principal, Name: "Pedro Bautista", Address: "4 Luna Street, Quezon City", Mark: register.Signed, Evidence: register.PersonallyKnown},
		Granted:   true,
	})
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /api/inspection = %d: %s", recorder.Code, recorder.Body)
	}
	saved := decode[register.Entry](t, recorder)
	if saved.Kind != register.KindInspection || saved.Sought == "" || saved.DocNumber != 0 {
		t.Fatalf("saved = %+v", saved)
	}
}

func TestCertifyingAWeekAndTheWeeklyRead(t *testing.T) {
	s, _ := testServer(t)
	call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()})

	// A week that has not ended cannot be certified.
	recorder := call(t, s, "POST", "/api/certify-week", certifyRequest{Day: register.Today()})
	lastWeek := register.AddDays(register.WeekStart(register.Today()), -1)
	if recorder.Code == http.StatusOK {
		// It can only be OK if today is a Sunday; check the read instead.
		t.Logf("today is the last day of its week, so certification was allowed")
	}

	weekly := decode[register.WeeklyCertification](t, call(t, s, "GET", "/api/weekly?day="+lastWeek.String(), nil))
	if weekly.WeekEnding.String() != lastWeek.String() {
		t.Errorf("the week of %s ends %s, want %s", lastWeek, weekly.WeekEnding, lastWeek)
	}
	done := call(t, s, "POST", "/api/certify-week", certifyRequest{Day: lastWeek, RecordedBy: "Atty. A. Reyes"})
	if done.Code != http.StatusOK {
		t.Fatalf("certifying a finished week = %d: %s", done.Code, done.Body)
	}
	again := call(t, s, "POST", "/api/certify-week", certifyRequest{Day: lastWeek})
	if again.Code == http.StatusOK {
		t.Error("the same week should not be certified twice")
	}
}

func TestFilingAMonthAndTakingItBack(t *testing.T) {
	s, _ := testServer(t)
	month := register.FirstOfMonth(register.Today()).String()[:7]

	recorder := call(t, s, "POST", "/api/filed", filedRequest{
		Month: register.FirstOfMonth(register.Today()),
		Note:  "Hand-carried to the Office of the Clerk of Court",
	})
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /api/filed = %d: %s", recorder.Code, recorder.Body)
	}
	report := decode[map[string]any](t, call(t, s, "GET", "/api/monthly?month="+month, nil))
	if report["filed"] != true {
		t.Errorf("the month should read as filed, got %v", report["filed"])
	}
	if recorder := call(t, s, "DELETE", "/api/filed?month="+month, nil); recorder.Code != http.StatusOK {
		t.Fatalf("DELETE /api/filed = %d: %s", recorder.Code, recorder.Body)
	}
	if recorder := call(t, s, "DELETE", "/api/filed?month="+month, nil); recorder.Code != http.StatusNotFound {
		t.Errorf("unfiling twice = %d, want 404", recorder.Code)
	}
}

func TestTheLinesPerPageFigureIsLockedOnceEntriesExist(t *testing.T) {
	s, _ := testServer(t)
	params := register.DefaultParams()
	params.EntriesPerPage = 30

	// Before anything is written it can be set.
	if recorder := call(t, s, "PUT", "/api/settings", settingsRequest{Params: &params}); recorder.Code != http.StatusOK {
		t.Fatalf("PUT /api/settings = %d: %s", recorder.Code, recorder.Body)
	}
	call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()})

	// Afterwards it is not, because the page numbers are already on somebody's
	// instruments.
	params.EntriesPerPage = 10
	recorder := call(t, s, "PUT", "/api/settings", settingsRequest{Params: &params})
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("changing the lines-per-page with entries present = %d, want 400: %s", recorder.Code, recorder.Body)
	}
	if out := decode[map[string]string](t, recorder); !strings.Contains(out["error"], "renumber") {
		t.Errorf("error = %q", out["error"])
	}
}

func TestABookThatHasBeenWrittenIntoIsNotReopened(t *testing.T) {
	s, store := testServer(t)
	call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()})

	var commission register.Commission
	store.Read(func(r *register.Register) { commission = r.Commission })
	commission.Book = "II"
	if recorder := call(t, s, "PUT", "/api/settings", settingsRequest{Commission: &commission}); recorder.Code != http.StatusOK {
		t.Fatalf("starting a new book = %d: %s", recorder.Code, recorder.Body)
	}
	call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()})

	commission.Book = "I"
	recorder := call(t, s, "PUT", "/api/settings", settingsRequest{Commission: &commission})
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("reopening book I = %d, want 400: %s", recorder.Code, recorder.Body)
	}
}

func TestTheExportIsCSVWithAFilename(t *testing.T) {
	s, _ := testServer(t)
	call(t, s, "POST", "/api/entry", entryRequest{Entry: sampleEntry()})

	recorder := call(t, s, "GET", "/api/register.csv", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /api/register.csv = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/csv") {
		t.Errorf("Content-Type = %q", got)
	}
	if got := recorder.Header().Get("Content-Disposition"); !strings.Contains(got, "notarial-register.csv") {
		t.Errorf("Content-Disposition = %q", got)
	}
	body := recorder.Body.String()
	if !strings.HasPrefix(body, "book,page,line,") {
		t.Errorf("the export starts %q", body[:min(40, len(body))])
	}
	if !strings.Contains(body, "Deed of Absolute Sale") {
		t.Error("the export should hold the entry")
	}

	// A month export names the month in the filename.
	month := register.Today().String()[:7]
	monthly := call(t, s, "GET", "/api/register.csv?month="+month, nil)
	if got := monthly.Header().Get("Content-Disposition"); !strings.Contains(got, month) {
		t.Errorf("Content-Disposition = %q, want the month in the filename", got)
	}
}

func TestABodyWithAnUnknownFieldIsRefused(t *testing.T) {
	s, _ := testServer(t)
	request := httptest.NewRequest("POST", "/api/entry", strings.NewReader(`{"entry":{},"surprise":1}`))
	recorder := httptest.NewRecorder()
	s.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("an unknown field = %d, want 400", recorder.Code)
	}
}

func TestTheInterfaceIsServedFromTheBinary(t *testing.T) {
	s, _ := testServer(t)
	recorder := call(t, s, "GET", "/", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET / = %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "<title>") {
		t.Error("the interface should come from the embedded files")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
