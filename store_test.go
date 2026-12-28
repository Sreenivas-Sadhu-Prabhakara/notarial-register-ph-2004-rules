package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sreenivas-sadhu-prabhakara/notarial-register-ph-2004-rules/internal/register"
)

func tempStore(t *testing.T, backups int) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "register-data.json")
	store, err := OpenStore(path, backups)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	return store
}

func sampleEntry() register.Entry {
	return register.Entry{
		Kind:  register.KindAct,
		ActAt: register.NewStamp(register.Today(), 0, 0), // midnight: never in the future, whatever hour the tests run
		Act:   register.Acknowledgment,
		Title: "Deed of Absolute Sale",
		Parties: []register.Party{{
			Role: register.Principal, Name: "Maria Dela Cruz",
			Address:  "19 Mabini Street, Quezon City",
			Evidence: register.PersonallyKnown, Mark: register.Signed,
		}},
		Fee: register.Pesos(500),
	}
}

func TestOpeningAMissingFileLeavesNothingBehind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nothing-here.json")
	store, err := OpenStore(path, 3)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	store.Read(func(r *register.Register) {
		if len(r.Entries) != 0 {
			t.Errorf("a fresh register should be empty, got %d entries", len(r.Entries))
		}
	})
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("reading a register that does not exist should not create a file")
	}
}

func TestTheRegisterSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "register-data.json")
	store, err := OpenStore(path, 3)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if err := store.Write(func(r *register.Register) error {
		r.Commission.NotaryName = "Atty. A. Reyes"
		r.Commission.Book = "I"
		r.Commission.IssuedOn = register.MustParseDate("2026-01-05")
		_, err := r.Append(sampleEntry(), "Atty. A. Reyes", register.Now())
		return err
	}); err != nil {
		t.Fatalf("Write: %v", err)
	}

	reopened, err := OpenStore(path, 3)
	if err != nil {
		t.Fatalf("reopening: %v", err)
	}
	reopened.Read(func(r *register.Register) {
		if len(r.Entries) != 1 {
			t.Fatalf("after a restart the register holds %d entries", len(r.Entries))
		}
		if r.Entries[0].Title != "Deed of Absolute Sale" || r.Entries[0].DocNumber != 1 {
			t.Errorf("the entry came back as %+v", r.Entries[0])
		}
		if r.Entries[0].Fee != register.Pesos(500) {
			t.Errorf("the fee came back as %s; money must survive a round trip exactly", r.Entries[0].Fee.Peso())
		}
		if r.Commission.NotaryName != "Atty. A. Reyes" {
			t.Errorf("the commission came back as %+v", r.Commission)
		}
	})
}

func TestTheFileIsOwnerOnly(t *testing.T) {
	store := tempStore(t, 0)
	if err := store.Write(func(r *register.Register) error { return nil }); err != nil {
		t.Fatalf("Write: %v", err)
	}
	info, err := os.Stat(store.Path())
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("the register is mode %o; it holds other people's identity documents and should be 600", mode)
	}
}

func TestAFailedWriteSavesNothing(t *testing.T) {
	store := tempStore(t, 0)
	if err := store.Write(func(r *register.Register) error {
		r.Commission.NotaryName = "should not be saved"
		return os.ErrInvalid
	}); err == nil {
		t.Fatal("Write should have returned the error from fn")
	}
	if _, err := os.Stat(store.Path()); !os.IsNotExist(err) {
		t.Error("a failed write should not have created the file")
	}
}

func TestThePreviousFileIsKeptAsANumberedBackup(t *testing.T) {
	store := tempStore(t, 2)
	write := func(name string) {
		if err := store.Write(func(r *register.Register) error {
			r.Commission.NotaryName = name
			return nil
		}); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	write("first")
	write("second")
	write("third")

	// A statutory record should not be overwritten with no trace of what it
	// said before.
	first := store.Path() + ".1.bak"
	second := store.Path() + ".2.bak"
	for _, path := range []string{first, second} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected a backup at %s: %v", path, err)
		}
	}
	if name := notaryIn(t, first); name != "second" {
		t.Errorf("backup 1 holds %q, want the state before the last write", name)
	}
	if name := notaryIn(t, second); name != "first" {
		t.Errorf("backup 2 holds %q", name)
	}
	// And the rotation stops at the number asked for.
	if _, err := os.Stat(store.Path() + ".3.bak"); !os.IsNotExist(err) {
		t.Error("a third backup was kept when only two were asked for")
	}
}

func notaryIn(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	var shape struct {
		Commission struct {
			NotaryName string `json:"notaryName"`
		} `json:"commission"`
	}
	if err := json.Unmarshal(raw, &shape); err != nil {
		t.Fatalf("parsing %s: %v", path, err)
	}
	return shape.Commission.NotaryName
}

func TestTheToolRefusesToStartOnARegisterItCannotRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("{this is not json"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := OpenStore(path, 0); err == nil {
		t.Fatal("starting on an unreadable register would risk writing over it")
	}
	// An empty file is a different matter: that is where a register starts.
	empty := filepath.Join(t.TempDir(), "empty.json")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := OpenStore(empty, 0); err != nil {
		t.Errorf("an empty file should open as an empty register, got %v", err)
	}
}

func TestLoadingRepairsNumberingFromTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "register-data.json")
	// A hand-edited file with no page, line or document numbers at all.
	raw := `{
	  "commission": {"notaryName":"Atty. A. Reyes","book":"I","issuedOn":"2026-01-05"},
	  "params": {"entriesPerPage": 2},
	  "entries": [
	    {"kind":"act","actAt":"2026-05-04 09:00","act":"acknowledgment","title":"One","parties":[]},
	    {"kind":"act","actAt":"2026-05-04 10:00","act":"acknowledgment","title":"Two","parties":[]},
	    {"kind":"act","actAt":"2026-05-04 11:00","act":"acknowledgment","title":"Three","parties":[]}
	  ]
	}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	store, err := OpenStore(path, 0)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	store.Read(func(r *register.Register) {
		if len(r.Entries) != 3 {
			t.Fatalf("loaded %d entries", len(r.Entries))
		}
		wantPages := []int{1, 1, 2}
		for i, want := range wantPages {
			if r.Entries[i].Page != want {
				t.Errorf("entry %d is on page %d, want %d", i, r.Entries[i].Page, want)
			}
			if r.Entries[i].DocNumber != i+1 {
				t.Errorf("entry %d has Doc. No. %d, want %d", i, r.Entries[i].DocNumber, i+1)
			}
			if r.Entries[i].ID == "" {
				t.Errorf("entry %d has no ID", i)
			}
		}
	})
}
