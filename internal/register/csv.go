package register

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// The register exports and does not import, deliberately.
//
// A notarial register is a chronological record whose value rests on the order
// the lines were written in and on nobody having gone back into it. An import
// is a bulk write of entries with dates somebody else chose, and it is exactly
// the operation this tool must not offer: it would let a register be assembled
// after the fact, with any dates at all, in any order. So entries go out of
// this tool and never come in. A register that has to be carried somewhere is
// carried as its data file, byte for byte.

// registerColumns is the header row of the register export, in the order the
// fields appear in the bound book.
var registerColumns = []string{
	"book", "page", "line", "entry_no", "doc_no", "series", "kind",
	"act", "act_basis", "act_date", "act_time", "title",
	"principals", "principal_addresses", "identity_basis", "identity_documents",
	"credible_witnesses", "witnesses_to_act", "register_signatures",
	"fee_php", "travel_fee_php", "total_php",
	"performed_at", "outside_regular_place",
	"remarks", "reasons", "inspected_by", "inspection_granted", "inspection_sought",
	"week_starting", "certified_count",
	"corrects", "cancelled", "corrected_by",
	"recorded_at", "recorded_by", "flags",
}

// WriteRegisterCSV writes the entries given as the register export. Pass the
// whole register's views for a full book, or a month's for the certified copy
// that goes to the Clerk of Court under Rule VI, Section 2(h).
//
// Amounts are written as plain decimals with two places and no currency
// symbol, because that is what a spreadsheet reads as a number. They are held
// in the tool as whole centavos and converted only here.
func WriteRegisterCSV(w io.Writer, views []EntryView) error {
	out := csv.NewWriter(w)
	if err := out.Write(registerColumns); err != nil {
		return err
	}
	for _, view := range views {
		if err := out.Write(registerRow(view)); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

func registerRow(view EntryView) []string {
	e := view.Entry

	names := func(role Role) string {
		parts := []string{}
		for _, party := range e.Parties {
			if party.Role == role && party.Name != "" {
				parts = append(parts, party.Name)
			}
		}
		return strings.Join(parts, " | ")
	}
	addresses := func(role Role) string {
		parts := []string{}
		for _, party := range e.Parties {
			if party.Role == role {
				parts = append(parts, party.Address)
			}
		}
		return strings.Join(parts, " | ")
	}

	bases := []string{}
	documents := []string{}
	signatures := []string{}
	for _, party := range e.Parties {
		if (party.Role == Principal || party.Role == Inspector) && party.Evidence != "" {
			bases = append(bases, party.Name+": "+party.Evidence.Label())
		}
		if party.IDType != "" || party.IDNumber != "" {
			document := strings.TrimSpace(party.IDType + " " + party.IDNumber)
			if party.IDIssuedBy != "" {
				document += " (" + party.IDIssuedBy + ")"
			}
			if !party.IDExpiresOn.Zero() {
				document += " expires " + party.IDExpiresOn.String()
			}
			documents = append(documents, party.Name+": "+document)
		}
		if party.Mark != NotRecorded {
			signatures = append(signatures, party.Name+": "+party.Mark.Label())
		}
	}

	correctedBy := []string{}
	for _, correction := range view.CorrectedBy {
		label := fmt.Sprintf("page %d line %d", correction.Page, correction.Line)
		if correction.Void {
			label += " (cancels)"
		}
		correctedBy = append(correctedBy, label)
	}
	corrects := ""
	if view.Corrects != nil {
		corrects = fmt.Sprintf("page %d line %d", view.Corrects.Page, view.Corrects.Line)
		if view.Corrects.DocNumber > 0 {
			corrects += fmt.Sprintf(" (Doc. No. %d)", view.Corrects.DocNumber)
		}
	}

	docNumber := ""
	if e.DocNumber > 0 {
		docNumber = fmt.Sprintf("%d", e.DocNumber)
	}
	series := ""
	if e.Series > 0 {
		series = fmt.Sprintf("%d", e.Series)
	}
	certified := ""
	if e.Kind == KindCertification {
		certified = fmt.Sprintf("%d", e.Certified)
	}
	granted := ""
	if e.Kind == KindInspection {
		granted = yesNo(e.Granted)
	}

	return []string{
		e.Book,
		fmt.Sprintf("%d", e.Page),
		fmt.Sprintf("%d", e.Line),
		fmt.Sprintf("%d", e.Sequence),
		docNumber,
		series,
		e.Kind.Label(),
		e.Act.Label(),
		e.Act.Basis(),
		e.ActAt.Date.String(),
		e.ActAt.Clock(),
		e.Title,
		names(Principal),
		addresses(Principal),
		strings.Join(bases, " | "),
		strings.Join(documents, " | "),
		names(CredibleWitness),
		names(InstrumentalWitness),
		strings.Join(signatures, " | "),
		e.Fee.String(),
		e.TravelFee.String(),
		e.Total().String(),
		e.PerformedAt,
		yesNo(e.OutsideRegularPlace),
		e.Remarks,
		e.Reasons,
		names(Inspector),
		granted,
		e.Sought,
		e.WeekStarting.String(),
		certified,
		corrects,
		yesNo(view.Cancelled),
		strings.Join(correctedBy, " | "),
		e.RecordedAt.String(),
		e.RecordedBy,
		strings.Join(e.Flags, " | "),
	}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
