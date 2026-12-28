package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/notarial-register-ph-2004-rules/internal/register"
)

// maxBodyBytes caps every request body. One register entry with a dozen
// parties is a few kilobytes.
const maxBodyBytes = 1 << 20 // 1 MiB

// Server wires the local web interface and the JSON API over one Store.
//
// Everything is same-origin: the interface is served from the binary and talks
// to /api on the same loopback address. There is no other origin involved and
// no outbound request of any kind.
//
// There is deliberately NO route that deletes or rewrites a register entry.
// The write side of this API is: append an entry, append a correction, append
// a weekly certification, append an inspection record, and change the notary's
// own settings. That is the whole of it.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// A local tool still sets the headers that stop a stray page in another
	// tab from reading a register of somebody's clients.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/board", s.handleBoard)
	s.mux.HandleFunc("GET /api/entries", s.handleEntries)
	s.mux.HandleFunc("GET /api/pages", s.handlePages)
	s.mux.HandleFunc("GET /api/monthly", s.handleMonthly)
	s.mux.HandleFunc("GET /api/weekly", s.handleWeekly)
	s.mux.HandleFunc("GET /api/inspect", s.handleInspect)
	s.mux.HandleFunc("GET /api/register.csv", s.handleExport)

	s.mux.HandleFunc("POST /api/check", s.handleCheck)
	s.mux.HandleFunc("POST /api/entry", s.handleAppendEntry)
	s.mux.HandleFunc("POST /api/correction", s.handleCorrection)
	s.mux.HandleFunc("POST /api/certify-week", s.handleCertifyWeek)
	s.mux.HandleFunc("POST /api/inspection", s.handleInspection)
	s.mux.HandleFunc("POST /api/filed", s.handleFiled)
	s.mux.HandleFunc("DELETE /api/filed", s.handleUnfile)
	s.mux.HandleFunc("POST /api/signatory-copy", s.handleSignatoryCopy)
	s.mux.HandleFunc("DELETE /api/signatory-copy", s.handleClearSignatoryCopy)
	s.mux.HandleFunc("PUT /api/settings", s.handleSettings)
}

// ---------- reads ----------

type labelled struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Basis string `json:"basis"`
}

type stateResponse struct {
	Today      register.Date             `json:"today"`
	Now        register.Stamp            `json:"now"`
	DataFile   string                    `json:"dataFile"`
	Commission register.Commission       `json:"commission"`
	Params     register.Params           `json:"params"`
	Status     register.CommissionStatus `json:"status"`
	Next       register.Next             `json:"next"`
	Books      []string                  `json:"books"`
	Months     []register.Date           `json:"months"`
	Entries    int                       `json:"entries"`
	Acts       []labelled                `json:"acts"`
	Evidence   []labelled                `json:"evidence"`
	Roles      []labelled                `json:"roles"`
	Kinds      []labelled                `json:"kinds"`
	Marks      []labelled                `json:"marks"`
	IDTypes    []string                  `json:"idTypes"`
	Defaults   defaultsInfo              `json:"defaults"`
}

// defaultsInfo is the figures the Rules themselves state, sent alongside the
// notary's own so the interface can show both and say which is which.
type defaultsInfo struct {
	MonthlyReportDueDay  int `json:"monthlyReportDueDay"`
	CommissionTermYears  int `json:"commissionTermYears"`
	RenewalWindowDays    int `json:"renewalWindowDays"`
	EntriesPerPage       int `json:"entriesPerPage"`
	RegisterLossDays     int `json:"registerLossNoticeDays"`
	RegisterSurrenderDay int `json:"registerSurrenderDays"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	out := stateResponse{
		Today:    register.Today(),
		Now:      register.Now(),
		DataFile: s.store.Path(),
		IDTypes:  register.SuggestedIDTypes(),
		Defaults: defaultsInfo{
			MonthlyReportDueDay:  register.MonthlyReportDueDay,
			CommissionTermYears:  register.CommissionTermYears,
			RenewalWindowDays:    register.CommissionRenewalWindowDays,
			EntriesPerPage:       register.DefaultEntriesPerPage,
			RegisterLossDays:     register.RegisterLossNoticeDays,
			RegisterSurrenderDay: register.RegisterSurrenderDays,
		},
	}
	for _, act := range register.AllActs() {
		out.Acts = append(out.Acts, labelled{string(act), act.Label(), act.Basis()})
	}
	for _, evidence := range register.AllEvidence() {
		out.Evidence = append(out.Evidence, labelled{string(evidence), evidence.Label(), evidence.Basis()})
	}
	for _, role := range register.AllRoles() {
		out.Roles = append(out.Roles, labelled{string(role), role.Label(), role.Basis()})
	}
	for _, kind := range register.AllKinds() {
		out.Kinds = append(out.Kinds, labelled{string(kind), kind.Label(), kind.Basis()})
	}
	for _, mark := range register.AllMarks() {
		out.Marks = append(out.Marks, labelled{string(mark), mark.Label(), "Rule VI, Sec. 3"})
	}

	asOf := register.Today()
	s.store.Read(func(reg *register.Register) {
		out.Commission = reg.Commission
		out.Params = reg.Params
		out.Status = reg.Commission.Status(asOf, reg.Params)
		out.Next = reg.NextEntry(asOf.Year)
		out.Books = reg.Books()
		out.Months = reg.MonthsWithEntries()
		out.Entries = len(reg.Entries)
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleBoard(w http.ResponseWriter, r *http.Request) {
	asOf, err := dateParam(r, "asOf")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	weeks := intParam(r, "weeks", 8)
	var out register.Outstanding
	s.store.Read(func(reg *register.Register) { out = reg.Board(asOf, weeks) })
	writeJSON(w, http.StatusOK, out)
}

type entriesResponse struct {
	Book    string               `json:"book"`
	Entries []register.EntryView `json:"entries"`
}

func (s *Server) handleEntries(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	out := entriesResponse{Entries: []register.EntryView{}}
	wantBook, filterBook := query["book"]
	if filterBook {
		out.Book = strings.TrimSpace(wantBook[0])
	}
	s.store.Read(func(reg *register.Register) {
		for _, view := range reg.Views() {
			if filterBook && view.Entry.Book != out.Book {
				continue
			}
			out.Entries = append(out.Entries, view)
		}
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePages(w http.ResponseWriter, r *http.Request) {
	book := strings.TrimSpace(r.URL.Query().Get("book"))
	out := []register.BookPage{}
	s.store.Read(func(reg *register.Register) {
		if !r.URL.Query().Has("book") {
			book = reg.CurrentBook()
		}
		out = reg.Pages(book)
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleMonthly(w http.ResponseWriter, r *http.Request) {
	month, err := monthParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	asOf, err := dateParam(r, "asOf")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out register.MonthlyReport
	var signature string
	s.store.Read(func(reg *register.Register) {
		out = reg.Monthly(month, asOf)
		signature = reg.Commission.Signature(reg.Params)
	})
	writeJSON(w, http.StatusOK, struct {
		register.MonthlyReport
		Signature string `json:"signature"`
	}{out, signature})
}

func (s *Server) handleWeekly(w http.ResponseWriter, r *http.Request) {
	day, err := dateParam(r, "day")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out register.WeeklyCertification
	s.store.Read(func(reg *register.Register) { out = reg.Weekly(day) })
	writeJSON(w, http.StatusOK, out)
}

type inspectResponse struct {
	Spec    register.InspectionSpec `json:"spec"`
	Sought  string                  `json:"sought"`
	Entries []register.Entry        `json:"entries"`
	Note    string                  `json:"note"`
}

// handleInspect is the Rule VI, Section 4 lookup: it returns ONLY the entries
// the specification names, so that what is put in front of the person asking
// is what they asked for and nothing else.
func (s *Server) handleInspect(w http.ResponseWriter, r *http.Request) {
	spec, err := specFromQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out := inspectResponse{
		Spec:    spec,
		Sought:  spec.Describe(),
		Entries: []register.Entry{},
		Note:    "Rule VI, Sec. 4(a)(4): the person is shown only the entry or entries specified. An empty specification returns nothing, which is not the same as returning everything.",
	}
	s.store.Read(func(reg *register.Register) { out.Entries = reg.Inspect(spec) })
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filename := "notarial-register.csv"
	views := []register.EntryView{}

	var month register.Date
	if query.Has("month") {
		parsed, err := register.ParseMonth(query.Get("month"))
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		month = parsed
		filename = fmt.Sprintf("notarial-register-%04d-%02d.csv", month.Year, int(month.Month))
	}
	book := strings.TrimSpace(query.Get("book"))

	s.store.Read(func(reg *register.Register) {
		if !month.Zero() {
			report := reg.Monthly(month, register.Today())
			views = report.Entries
			return
		}
		for _, view := range reg.Views() {
			if query.Has("book") && view.Entry.Book != book {
				continue
			}
			views = append(views, view)
		}
	})

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	// The status line goes out with the first byte, so a write that fails
	// part-way can only stop. Nothing is lost: an export does not touch the
	// register and the notary downloads it again.
	_ = register.WriteRegisterCSV(w, views)
}

// ---------- writes ----------

type entryRequest struct {
	Entry      register.Entry `json:"entry"`
	RecordedBy string         `json:"recordedBy"`
}

type checkResponse struct {
	Problems []register.Problem `json:"problems"`
	OK       bool               `json:"ok"`
	Next     register.Next      `json:"next"`
}

// handleCheck runs the Rule VI, Section 2 checks WITHOUT writing anything, so
// the form can show what is missing before a line is committed to a register
// that has no way of taking it back.
func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	var in entryRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	in.Entry.Normalise()
	out := checkResponse{Problems: []register.Problem{}}
	now := register.Now()
	s.store.Read(func(reg *register.Register) {
		out.Problems = append(out.Problems, in.Entry.Check(reg.Params, reg.Commission, now)...)
		out.Next = reg.NextEntry(in.Entry.ActAt.Date.Year)
	})
	out.OK = len(register.Blockers(out.Problems)) == 0
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAppendEntry(w http.ResponseWriter, r *http.Request) {
	var in entryRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved register.Entry
	if err := s.store.Write(func(reg *register.Register) error {
		var err error
		saved, err = reg.Append(in.Entry, in.RecordedBy, register.Now())
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type correctionRequest struct {
	Corrects   string         `json:"corrects"`
	Entry      register.Entry `json:"entry"`
	RecordedBy string         `json:"recordedBy"`
}

func (s *Server) handleCorrection(w http.ResponseWriter, r *http.Request) {
	var in correctionRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved register.Entry
	if err := s.store.Write(func(reg *register.Register) error {
		var err error
		saved, err = reg.Correct(in.Corrects, in.Entry, in.RecordedBy, register.Now())
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type certifyRequest struct {
	Day        register.Date `json:"day"`
	RecordedBy string        `json:"recordedBy"`
}

func (s *Server) handleCertifyWeek(w http.ResponseWriter, r *http.Request) {
	var in certifyRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if in.Day.Zero() {
		in.Day = register.Today()
	}
	var saved register.Entry
	if err := s.store.Write(func(reg *register.Register) error {
		var err error
		saved, err = reg.CertifyWeek(in.Day, in.RecordedBy, register.Now())
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type inspectionRequest struct {
	Spec       register.InspectionSpec `json:"spec"`
	Inspector  register.Party          `json:"inspector"`
	Granted    bool                    `json:"granted"`
	Reasons    string                  `json:"reasons"`
	Remarks    string                  `json:"remarks"`
	RecordedBy string                  `json:"recordedBy"`
}

// handleInspection writes the separate, dated entry that Rule VI, Section 4
// requires for a request to inspect or copy the register — whether it was
// allowed or refused.
func (s *Server) handleInspection(w http.ResponseWriter, r *http.Request) {
	var in inspectionRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	now := register.Now()
	in.Inspector.Role = register.Inspector
	entry := register.Entry{
		Kind:    register.KindInspection,
		ActAt:   now,
		Granted: in.Granted,
		Reasons: in.Reasons,
		Remarks: in.Remarks,
		Sought:  in.Spec.Describe(),
		Title:   "Request to inspect the notarial register",
		Parties: []register.Party{in.Inspector},
	}
	var saved register.Entry
	if err := s.store.Write(func(reg *register.Register) error {
		var err error
		saved, err = reg.Append(entry, in.RecordedBy, now)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type filedRequest struct {
	Month   register.Date `json:"month"`
	FiledOn register.Date `json:"filedOn"`
	Note    string        `json:"note"`
	Nil     bool          `json:"nil"`
}

func (s *Server) handleFiled(w http.ResponseWriter, r *http.Request) {
	var in filedRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if in.FiledOn.Zero() {
		in.FiledOn = register.Today()
	}
	if err := s.store.Write(func(reg *register.Register) error {
		return reg.MarkFiled(in.Month, in.FiledOn, in.Note, in.Nil)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handleUnfile(w http.ResponseWriter, r *http.Request) {
	month, err := monthParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(reg *register.Register) error {
		if !reg.Unfile(month) {
			return fmt.Errorf("no filing is recorded for %s", register.MonthLabel(month))
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"unfiled": register.MonthLabel(month)})
}

type signatoryCopyRequest struct {
	EntryID string        `json:"entryId"`
	SentOn  register.Date `json:"sentOn"`
	Waived  bool          `json:"waived"`
	Note    string        `json:"note"`
}

// handleSignatoryCopy records the Rule VI, Sec. 7 copy for one acknowledgment.
func (s *Server) handleSignatoryCopy(w http.ResponseWriter, r *http.Request) {
	var in signatoryCopyRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(reg *register.Register) error {
		return reg.MarkSignatoryCopy(strings.TrimSpace(in.EntryID), in.SentOn, in.Waived, in.Note)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"recorded": in.EntryID})
}

func (s *Server) handleClearSignatoryCopy(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("entry"))
	if err := s.store.Write(func(reg *register.Register) error {
		if !reg.ClearSignatoryCopy(id) {
			return fmt.Errorf("no copy to signatories is recorded for entry %q", id)
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"cleared": id})
}

type settingsRequest struct {
	Commission *register.Commission `json:"commission"`
	Params     *register.Params     `json:"params"`
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	var in settingsRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(reg *register.Register) error {
		if in.Commission != nil {
			commission := *in.Commission
			commission.Normalise()
			// Changing the book number starts a new book: pages and document
			// numbers restart. Changing it back would renumber the entries
			// already written into the book, so it is refused.
			if commission.Book != reg.Commission.Book && reg.LinesUsed(commission.Book) > 0 {
				return fmt.Errorf("book %q already holds %d entries; a book that has been written into is not reopened, because its pages and document numbers would be renumbered",
					commission.Book, reg.LinesUsed(commission.Book))
			}
			reg.Commission = commission
		}
		if in.Params != nil {
			params := *in.Params
			params.Normalise()
			// The lines-per-page figure decides every page number the tool
			// has already printed on somebody's instruments. Changing it once
			// entries exist would make those references wrong.
			if params.EntriesPerPage != reg.Params.EntriesPerPage && len(reg.Entries) > 0 {
				return fmt.Errorf("the register already holds %d entries numbered at %d lines to a page; changing that figure now would renumber pages that are already written on instruments. Set it before you record anything, or start a new book",
					len(reg.Entries), reg.Params.EntriesPerPage)
			}
			reg.Params = params
		}
		reg.Normalise()
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

// ---------- plumbing ----------

func dateParam(r *http.Request, name string) (register.Date, error) {
	raw := r.URL.Query().Get(name)
	if strings.TrimSpace(raw) == "" {
		return register.Date{}, nil
	}
	return register.ParseDate(raw)
}

func monthParam(r *http.Request) (register.Date, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("month"))
	if raw == "" {
		return register.FirstOfMonth(register.Today()), nil
	}
	return register.ParseMonth(raw)
}

func intParam(r *http.Request, name string, fallback int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func specFromQuery(r *http.Request) (register.InspectionSpec, error) {
	query := r.URL.Query()
	spec := register.InspectionSpec{
		Year:      intParam(r, "year", 0),
		Month:     intParam(r, "month", 0),
		Principal: strings.TrimSpace(query.Get("principal")),
	}
	if raw := strings.TrimSpace(query.Get("act")); raw != "" {
		act, err := register.ParseAct(raw)
		if err != nil {
			return spec, err
		}
		spec.Act = act
	}
	if spec.Month < 0 || spec.Month > 12 {
		return spec, fmt.Errorf("%d is not a month", spec.Month)
	}
	if spec.Year != 0 && (spec.Year < register.MinYear || spec.Year > register.MaxYear) {
		return spec, fmt.Errorf("%d is not a year this register holds", spec.Year)
	}
	return spec, nil
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
