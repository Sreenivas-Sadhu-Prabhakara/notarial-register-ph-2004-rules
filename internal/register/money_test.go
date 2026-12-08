package register

import (
	"encoding/json"
	"testing"
)

func TestParseCentavosReadsWhatANotaryTypes(t *testing.T) {
	cases := []struct {
		raw  string
		want Centavos
	}{
		{"", 0},
		{"0", 0},
		{"200", 20000},
		{"200.00", 20000},
		{"200.5", 20050},
		{"200.05", 20005},
		{"1,250.50", 125050},
		{"₱1,250.50", 125050},
		{"PHP 500", 50000},
		{"P500", 50000},
		{".75", 75},
		{"-100", -10000},
	}
	for _, c := range cases {
		got, err := ParseCentavos(c.raw)
		if err != nil {
			t.Errorf("ParseCentavos(%q): %v", c.raw, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseCentavos(%q) = %d centavos, want %d", c.raw, got, c.want)
		}
	}
}

func TestParseCentavosRefusesWhatItCannotRecordExactly(t *testing.T) {
	// Three decimal places are a typing mistake, and rounding one away would
	// change what the register says was charged.
	for _, bad := range []string{"200.005", "1.2345", "two hundred", "200 pesos", "1e3", "200-", "--5"} {
		if got, err := ParseCentavos(bad); err == nil {
			t.Errorf("ParseCentavos(%q) = %d, want an error", bad, got)
		}
	}
	if _, err := ParseCentavos("99999999999"); err == nil {
		t.Error("an amount far above any notarial fee should be refused rather than overflow a monthly total")
	}
}

func TestCentavosFormatting(t *testing.T) {
	cases := []struct {
		amount Centavos
		plain  string
		peso   string
	}{
		{0, "0.00", "₱0.00"},
		{5, "0.05", "₱0.05"},
		{20000, "200.00", "₱200.00"},
		{125050, "1250.50", "₱1,250.50"},
		{123456789, "1234567.89", "₱1,234,567.89"},
		{-20000, "-200.00", "-₱200.00"},
	}
	for _, c := range cases {
		if got := c.amount.String(); got != c.plain {
			t.Errorf("%d centavos String() = %q, want %q", c.amount, got, c.plain)
		}
		if got := c.amount.Peso(); got != c.peso {
			t.Errorf("%d centavos Peso() = %q, want %q", c.amount, got, c.peso)
		}
	}
}

func TestFeesAddUpExactlyWhereFloatsWouldNot(t *testing.T) {
	// A tenth of a peso cannot be held in binary floating point. Ten of them
	// are a peso here, exactly, which is the whole reason the type exists.
	var total Centavos
	for i := 0; i < 10; i++ {
		total += 10
	}
	if total != 100 || total.String() != "1.00" {
		t.Fatalf("ten lots of ₱0.10 came to %d centavos (%s)", total, total)
	}
	// And a month of odd fees stays exact.
	total = 0
	for i := 0; i < 333; i++ {
		total += 33333 // ₱333.33
	}
	if total != 11099889 {
		t.Fatalf("333 fees of ₱333.33 came to %d centavos, want 11099889", total)
	}
	if total.Peso() != "₱110,998.89" {
		t.Fatalf("formatted as %s", total.Peso())
	}
}

func TestCentavosJSONIsTheMinorUnit(t *testing.T) {
	raw, err := json.Marshal(Centavos(125050))
	if err != nil || string(raw) != "125050" {
		t.Fatalf("marshalled to %s, %v; the wire format must be whole centavos", raw, err)
	}
	var back Centavos
	if err := json.Unmarshal([]byte("125050"), &back); err != nil || back != 125050 {
		t.Fatalf("round trip gave %d, %v", back, err)
	}
	// A form may send pesos as a string.
	if err := json.Unmarshal([]byte(`"1,250.50"`), &back); err != nil || back != 125050 {
		t.Fatalf("string form gave %d, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`"200.005"`), &back); err == nil {
		t.Fatal("a string with three decimals should be refused")
	}
}
