package register

import "testing"

func TestDefaultParamsShipNoFeeAmount(t *testing.T) {
	// The 2004 Rules set out no schedule of amounts — Rule V, Sec. 1 refers to
	// the maximum fee prescribed by the Supreme Court — so the tool must ship
	// none. A fee figure appearing here would be an invented one.
	params := DefaultParams()
	if len(params.FeeCeilings) != 0 {
		t.Errorf("DefaultParams ships %d fee ceilings: %v", len(params.FeeCeilings), params.FeeCeilings)
	}
	if params.TravelFeeCeiling != 0 {
		t.Errorf("TravelFeeCeiling = %s, want nothing asserted", params.TravelFeeCeiling.Peso())
	}
	// And the figures that ARE in the Rules are the shipped defaults.
	if params.MonthlyReportDueDay != 10 {
		t.Errorf("MonthlyReportDueDay = %d, want the tenth: Rule VI, Sec. 2(h)", params.MonthlyReportDueDay)
	}
	if params.CommissionTermYears != 2 {
		t.Errorf("CommissionTermYears = %d, want two: Rule III, Sec. 11", params.CommissionTermYears)
	}
	if params.RenewalWindowDays != 45 {
		t.Errorf("RenewalWindowDays = %d, want forty-five: Rule III, Sec. 13", params.RenewalWindowDays)
	}
}

func TestParamsNormaliseRepairsAHandEditedFile(t *testing.T) {
	params := Params{
		EntriesPerPage:      0,
		MonthlyReportDueDay: 99,
		CommissionTermYears: -3,
		RenewalWindowDays:   5000,
		TravelFeeCeiling:    -1,
		FeeCeilings: map[Act]Centavos{
			Acknowledgment: Pesos(200),
			"nonsense":     Pesos(100),
			Jurat:          -5,
		},
	}
	params.Normalise()

	if params.EntriesPerPage != DefaultEntriesPerPage {
		t.Errorf("EntriesPerPage = %d; zero lines to a page would put every entry on page one", params.EntriesPerPage)
	}
	if params.MonthlyReportDueDay != MonthlyReportDueDay ||
		params.CommissionTermYears != CommissionTermYears ||
		params.RenewalWindowDays != CommissionRenewalWindowDays {
		t.Errorf("out-of-range figures were not reset: %+v", params)
	}
	if params.TravelFeeCeiling != 0 {
		t.Errorf("a negative ceiling should be dropped, got %s", params.TravelFeeCeiling.Peso())
	}
	if _, ok := params.FeeCeilings["nonsense"]; ok {
		t.Error("a ceiling against an act that is not in the Rules should be dropped")
	}
	if _, ok := params.FeeCeilings[Jurat]; ok {
		t.Error("a negative ceiling should be dropped")
	}
	if params.FeeCeilings[Acknowledgment] != Pesos(200) {
		t.Errorf("a good ceiling should survive, got %s", params.FeeCeilings[Acknowledgment].Peso())
	}

	// A nil map must not be left nil: the checks index it.
	var nilMap Params
	nilMap.Normalise()
	if nilMap.FeeCeilings == nil {
		t.Error("FeeCeilings should never be left nil")
	}
}

func TestSuggestedIDTypesAreOfferedNotAsserted(t *testing.T) {
	// The list is a convenience for the form. It must end with an escape so
	// the notary can record a document the list does not name, because the
	// test in Rule II, Sec. 12(a) is about the document's qualities, not about
	// appearing on any list.
	types := SuggestedIDTypes()
	if len(types) < 3 {
		t.Fatalf("SuggestedIDTypes = %v", types)
	}
	last := types[len(types)-1]
	if last[:5] != "Other" {
		t.Errorf("the list should end with an Other option, got %q", last)
	}
}
