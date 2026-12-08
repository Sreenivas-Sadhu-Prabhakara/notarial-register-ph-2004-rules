package register

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Centavos is an amount of Philippine pesos held as a whole number of
// centavos. A notarial fee goes into a statutory register and is forwarded to
// the Clerk of Court; it is added up across a month and reconciled against
// what was collected. Binary floating point cannot hold ₱0.10 exactly, so no
// amount in this tool is ever a float: the arithmetic is integer throughout
// and the only conversion to a decimal happens when the number is printed.
type Centavos int64

// MaxFee caps a single amount at ₱10,000,000.00, which is far beyond any
// notarial or travel fee and low enough that a mistyped figure is caught
// rather than overflowing a monthly total.
const MaxFee Centavos = 1_000_000_000

// Pesos builds an amount from whole pesos.
func Pesos(p int64) Centavos { return Centavos(p * 100) }

// String renders the amount as a plain decimal with two places and no currency
// symbol or grouping, which is what a CSV cell and a spreadsheet both want.
func (c Centavos) String() string {
	negative := c < 0
	abs := c
	if negative {
		abs = -abs
	}
	out := fmt.Sprintf("%d.%02d", int64(abs)/100, int64(abs)%100)
	if negative {
		return "-" + out
	}
	return out
}

// Peso renders the amount for the screen, with a peso sign and thousands
// separated: "₱1,250.00".
func (c Centavos) Peso() string {
	negative := c < 0
	abs := c
	if negative {
		abs = -abs
	}
	whole := fmt.Sprintf("%d", int64(abs)/100)
	var grouped strings.Builder
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	out := fmt.Sprintf("₱%s.%02d", grouped.String(), int64(abs)%100)
	if negative {
		return "-" + out
	}
	return out
}

// ParseCentavos reads an amount typed by a person: "1250", "1,250", "1250.50",
// "₱1,250.50". It refuses more than two decimal places rather than rounding
// them away, because a fee with three decimals is a typing mistake and
// silently dropping the third digit would change what the register says was
// charged. An empty string is zero — a waived fee is a real answer, and Rule V,
// Section 1 of the 2004 Rules lets a notary waive the fee in whole or in part.
func ParseCentavos(raw string) (Centavos, error) {
	text := strings.TrimSpace(raw)
	text = strings.ReplaceAll(text, ",", "")
	text = strings.ReplaceAll(text, "₱", "")
	text = strings.ReplaceAll(text, "PHP", "")
	text = strings.ReplaceAll(text, "P", "")
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, nil
	}

	negative := false
	if strings.HasPrefix(text, "-") {
		negative, text = true, text[1:]
	}

	whole, fraction, hasFraction := strings.Cut(text, ".")
	if whole == "" {
		whole = "0"
	}
	if hasFraction {
		switch len(fraction) {
		case 0:
			fraction = "00"
		case 1:
			fraction += "0"
		case 2:
		default:
			return 0, fmt.Errorf("%q has more than two decimal places; a fee is pesos and centavos", raw)
		}
	} else {
		fraction = "00"
	}

	var amount Centavos
	for _, part := range []string{whole, fraction} {
		for _, digit := range part {
			if digit < '0' || digit > '9' {
				return 0, fmt.Errorf("%q is not an amount of pesos", raw)
			}
			amount = amount*10 + Centavos(digit-'0')
			if amount > MaxFee {
				return 0, fmt.Errorf("%q is larger than this tool will record as one amount", raw)
			}
		}
	}
	if negative {
		return -amount, nil
	}
	return amount, nil
}

// MarshalJSON writes the amount as an integer number of centavos. The wire
// format is deliberately the minor unit: a JSON number holding 1250.50 would
// come back through a float.
func (c Centavos) MarshalJSON() ([]byte, error) { return json.Marshal(int64(c)) }

// UnmarshalJSON accepts an integer of centavos, and a string the form may send
// in pesos ("1,250.50").
func (c *Centavos) UnmarshalJSON(raw []byte) error {
	var centavos int64
	if err := json.Unmarshal(raw, &centavos); err == nil {
		*c = Centavos(centavos)
		return nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return fmt.Errorf("could not read an amount from %s", string(raw))
	}
	parsed, err := ParseCentavos(text)
	if err != nil {
		return err
	}
	*c = parsed
	return nil
}
