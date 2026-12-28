package register

import (
	"fmt"
	"sort"
	"strings"
)

// Act is the type of notarial act, which Rule VI, Section 2(a)(3) requires the
// register to record for every entry.
//
// The list is the one in Rule IV, Section 1(a): a notary public is empowered to
// perform acknowledgments, oaths and affirmations, jurats, signature
// witnessings, copy certifications, and any other act authorised by the Rules.
// The protest of a draft, bill of exchange or promissory note is carried as its
// own type because Rule VI, Section 2 requires a fuller record of a protest
// than of any other act.
type Act string

const (
	// Acknowledgment — Rule II, Section 1: the act in which an individual
	// appears in person before the notary, presents an instrument or document,
	// is personally known to the notary or identified through competent
	// evidence of identity, represents that the signature on the instrument is
	// his own, and declares that he has executed it as his free and voluntary
	// act and deed.
	Acknowledgment Act = "acknowledgment"
	// Jurat — Rule II, Section 6: the act in which an individual appears in
	// person, presents an instrument or document, signs it in the presence of
	// the notary, and takes an oath or affirmation as to the document.
	Jurat Act = "jurat"
	// OathOrAffirmation — Rule II, Section 2 and Rule IV, Section 1(a)(2).
	OathOrAffirmation Act = "oath-or-affirmation"
	// SignatureWitnessing — Rule II, Section 14: the act in which an
	// individual appears in person, is identified, and signs in the presence
	// of the notary.
	SignatureWitnessing Act = "signature-witnessing"
	// CopyCertification — Rule II, Section 4: the act in which the notary,
	// having compared a copy with its original, certifies that the copy is a
	// full, true and accurate transcription or reproduction.
	CopyCertification Act = "copy-certification"
	// Protest — the protest of a draft, bill of exchange or promissory note.
	// Rule VI, Section 2 requires a full and true record of all the
	// proceedings in relation to a protest in the register itself.
	Protest Act = "protest"
	// OtherAuthorisedAct — Rule IV, Section 1(a)(6), "any other act authorized
	// by these Rules". Describe it in the entry's own description field.
	OtherAuthorisedAct Act = "other-authorised-act"
)

// ActLabel is how the act reads on a register page.
var actLabels = map[Act]string{
	Acknowledgment:      "Acknowledgment",
	Jurat:               "Jurat",
	OathOrAffirmation:   "Oath or affirmation",
	SignatureWitnessing: "Signature witnessing",
	CopyCertification:   "Copy certification",
	Protest:             "Protest",
	OtherAuthorisedAct:  "Other act authorised by the Rules",
}

// actBasis is the provision each act type comes from, shown beside it so the
// notary can check the tool against the text.
var actBasis = map[Act]string{
	Acknowledgment:      "Rule II, Sec. 1 · Rule IV, Sec. 1(a)(1)",
	Jurat:               "Rule II, Sec. 6 · Rule IV, Sec. 1(a)(3)",
	OathOrAffirmation:   "Rule II, Sec. 2 · Rule IV, Sec. 1(a)(2)",
	SignatureWitnessing: "Rule II, Sec. 14 · Rule IV, Sec. 1(a)(4)",
	CopyCertification:   "Rule II, Sec. 4 · Rule IV, Sec. 1(a)(5)",
	Protest:             "Rule VI, Sec. 2 (full record of the proceedings)",
	OtherAuthorisedAct:  "Rule IV, Sec. 1(a)(6)",
}

// AllActs is the list in the order the interface shows it, commonest first.
func AllActs() []Act {
	return []Act{Acknowledgment, Jurat, OathOrAffirmation, SignatureWitnessing,
		CopyCertification, Protest, OtherAuthorisedAct}
}

// Known reports whether the act is one of the types above.
func (a Act) Known() bool { _, ok := actLabels[a]; return ok }

// Label is the act's name for a register page or a report column.
func (a Act) Label() string {
	if label, ok := actLabels[a]; ok {
		return label
	}
	return string(a)
}

// Basis is the rule and section the act type comes from.
func (a Act) Basis() string { return actBasis[a] }

// ParseAct reads an act from a form or a CSV, accepting the label as well as
// the code so a spreadsheet round-trip does not have to be exact.
func ParseAct(raw string) (Act, error) {
	text := strings.ToLower(strings.TrimSpace(raw))
	if text == "" {
		return "", fmt.Errorf("the type of notarial act is required: Rule VI, Sec. 2(a)(3)")
	}
	text = strings.ReplaceAll(text, " ", "-")
	text = strings.ReplaceAll(text, "_", "-")
	for act := range actLabels {
		if string(act) == text {
			return act, nil
		}
		if strings.ToLower(strings.ReplaceAll(act.Label(), " ", "-")) == text {
			return act, nil
		}
	}
	// A few forms a notary is likely to type.
	switch text {
	case "ack", "acknowledgement":
		return Acknowledgment, nil
	case "oath", "affirmation":
		return OathOrAffirmation, nil
	case "copy", "certified-copy":
		return CopyCertification, nil
	}
	return "", fmt.Errorf("%q is not a notarial act this register records", raw)
}

// ---------- competent evidence of identity ----------

// Evidence is how the principal's identity was established, which Rule VI,
// Section 2(a)(6) requires the register to record where the signatory is not
// personally known to the notary.
type Evidence string

const (
	// PersonallyKnown — the principal is personally known to the notary.
	// Rule IV, Section 2(b) permits a notarial act where the signatory is
	// personally known to the notary public OR otherwise identified through
	// competent evidence of identity, so no documentary evidence is recorded
	// in this case. The register still has to say that this was the basis.
	PersonallyKnown Evidence = "personally-known"
	// IDDocument — at least one current identification document issued by an
	// official agency bearing the photograph and signature of the individual:
	// Rule II, Section 12(a).
	IDDocument Evidence = "id-document"
	// OneCredibleWitness — the oath or affirmation of one credible witness not
	// privy to the instrument, document or transaction, who is personally
	// known to the notary and who personally knows the individual:
	// Rule II, Section 12(b).
	OneCredibleWitness Evidence = "one-credible-witness"
	// TwoCredibleWitnesses — the oath or affirmation of two credible
	// witnesses, neither privy to the instrument, document or transaction,
	// each of whom personally knows the individual and shows the notary
	// documentary identification: Rule II, Section 12(b).
	TwoCredibleWitnesses Evidence = "two-credible-witnesses"
)

var evidenceLabels = map[Evidence]string{
	PersonallyKnown:      "Personally known to the notary",
	IDDocument:           "Current photo-and-signature ID issued by an official agency",
	OneCredibleWitness:   "One credible witness, personally known to the notary",
	TwoCredibleWitnesses: "Two credible witnesses with documentary identification",
}

var evidenceBasis = map[Evidence]string{
	PersonallyKnown:      "Rule IV, Sec. 2(b)(2)",
	IDDocument:           "Rule II, Sec. 12(a)",
	OneCredibleWitness:   "Rule II, Sec. 12(b)",
	TwoCredibleWitnesses: "Rule II, Sec. 12(b)",
}

// AllEvidence lists the bases in the order the interface offers them.
func AllEvidence() []Evidence {
	return []Evidence{PersonallyKnown, IDDocument, OneCredibleWitness, TwoCredibleWitnesses}
}

// Known reports whether the basis is one of the four above.
func (e Evidence) Known() bool { _, ok := evidenceLabels[e]; return ok }

// Label is the basis in words.
func (e Evidence) Label() string {
	if label, ok := evidenceLabels[e]; ok {
		return label
	}
	return string(e)
}

// Basis is the rule and section the identity basis comes from.
func (e Evidence) Basis() string { return evidenceBasis[e] }

// NeedsDocument reports whether an ID document has to be described for this
// basis to be a complete register entry.
func (e Evidence) NeedsDocument() bool { return e == IDDocument }

// WitnessesNeeded is how many credible witnesses the basis requires, whose
// name and address Rule VI, Section 2(a)(7) then requires in the register.
func (e Evidence) WitnessesNeeded() int {
	switch e {
	case OneCredibleWitness:
		return 1
	case TwoCredibleWitnesses:
		return 2
	default:
		return 0
	}
}

// ParseEvidence reads an identity basis from a form or a CSV.
func ParseEvidence(raw string) (Evidence, error) {
	text := strings.ToLower(strings.TrimSpace(raw))
	if text == "" {
		return "", fmt.Errorf("say how the principal's identity was established: Rule VI, Sec. 2(a)(6)")
	}
	text = strings.ReplaceAll(text, " ", "-")
	text = strings.ReplaceAll(text, "_", "-")
	for evidence := range evidenceLabels {
		if string(evidence) == text {
			return evidence, nil
		}
	}
	switch text {
	case "known", "personally-known-to-me":
		return PersonallyKnown, nil
	case "id", "identification-document", "competent-evidence":
		return IDDocument, nil
	}
	return "", fmt.Errorf("%q is not a basis of identity this register records", raw)
}

// SuggestedIDTypes is a starting list of identification documents, offered in
// the form so that the commonest ones do not have to be typed out, and freely
// editable: the tool stores whatever text the notary enters.
//
// Rule II, Section 12(a) as amended by the resolution of 19 February 2008 in A.M. No. 02-8-13-SC
// (date per https://www.aureadalaw.com/post/amendments-to-2004-rules-on-notarial-practicesupreme-court-en-banc-resolution-march-4-2025-a-m-no )
// requires "at least one current identification document issued by an official
// agency bearing the photograph and signature of the individual" and then
// enumerates examples. THIS LIST IS NOT THAT ENUMERATION and is not offered as
// a complete or current one: the document types in circulation have changed
// since 2008 — the PhilSys national ID did not exist then and several of the
// cards named in the amendment no longer issue. The test the register has to
// satisfy is the one in the rule itself: current, official agency, photograph
// AND signature. Check the current text of Rule II, Section 12 before relying
// on any particular card.
func SuggestedIDTypes() []string {
	return []string{
		"Philippine passport",
		"Philippine Identification (PhilSys) card",
		"Driver's licence (LTO)",
		"Professional Regulation Commission (PRC) card",
		"Unified Multi-Purpose ID (UMID)",
		"Voter's identification card or certification (COMELEC)",
		"Postal identity card (PHLPost)",
		"Government office identification card",
		"Integrated Bar of the Philippines (IBP) card",
		"Other — type the document, the agency and the number",
	}
}

// ---------- the parties on an entry ----------

// Role is why a person's name is on an entry. Rule VI, Section 3 requires the
// register to be signed, or a thumb or other mark affixed, by each principal,
// each credible witness swearing or affirming to the identity of a principal,
// and each witness to the notarial act — so they are kept apart rather
// than lumped into one list of names.
type Role string

const (
	// Principal — Rule II, Section 10: a person appearing before the notary
	// whose act is the subject of the notarization. Name and address are
	// required for each: Rule VI, Section 2(a)(5).
	Principal Role = "principal"
	// CredibleWitness — a witness swearing or affirming to the identity of a
	// principal. Name and address required: Rule VI, Section 2(a)(7).
	CredibleWitness Role = "credible-witness"
	// InstrumentalWitness — a witness to the notarial act or to the
	// instrument itself. Rule VI, Section 3(a)(3) requires such a witness to
	// sign the register.
	InstrumentalWitness Role = "instrumental-witness"
	// Inspector — a person who asked to inspect or copy an entry. Rule VI,
	// Section 4(a)(2) requires them to affix a signature and a thumb or other
	// mark in the register in a separate, dated entry, so they are a named
	// party on that entry and not a principal of anything.
	Inspector Role = "inspector"
)

var roleLabels = map[Role]string{
	Principal:           "Principal",
	CredibleWitness:     "Credible witness (identity)",
	InstrumentalWitness: "Witness to the act",
	Inspector:           "Person inspecting the register",
}

var roleBasis = map[Role]string{
	Principal:           "Rule II, Sec. 10 · Rule VI, Sec. 2(a)(5)",
	CredibleWitness:     "Rule II, Sec. 12(b) · Rule VI, Sec. 2(a)(7)",
	InstrumentalWitness: "Rule VI, Sec. 3(a)(3)",
	Inspector:           "Rule VI, Sec. 4(a)",
}

// AllRoles lists the roles in register order.
func AllRoles() []Role { return []Role{Principal, CredibleWitness, InstrumentalWitness, Inspector} }

// Known reports whether the role is one of the four above.
func (r Role) Known() bool { _, ok := roleLabels[r]; return ok }

// Label is the role in words.
func (r Role) Label() string {
	if label, ok := roleLabels[r]; ok {
		return label
	}
	return string(r)
}

// Basis is the rule and section the role comes from.
func (r Role) Basis() string { return roleBasis[r] }

// ParseRole reads a role from a form or a CSV.
func ParseRole(raw string) (Role, error) {
	text := strings.ToLower(strings.TrimSpace(raw))
	text = strings.ReplaceAll(text, " ", "-")
	text = strings.ReplaceAll(text, "_", "-")
	if text == "" {
		return Principal, nil
	}
	for role := range roleLabels {
		if string(role) == text {
			return role, nil
		}
	}
	switch text {
	case "witness":
		return InstrumentalWitness, nil
	case "identity-witness":
		return CredibleWitness, nil
	}
	return "", fmt.Errorf("%q is not a role this register records", raw)
}

// SignatureMark is how the person signed the register itself. Rule VI,
// Section 3(a) requires a signature, or a thumb or other mark, from each
// principal and witness at the time of notarization.
type SignatureMark string

const (
	// NotRecorded means nobody has said yet whether the register was signed.
	// It is the state a half-finished entry is in, and the tool flags it.
	NotRecorded SignatureMark = ""
	// Signed — the person signed the register.
	Signed SignatureMark = "signed"
	// Thumbmark — a thumb or other mark was affixed in the register.
	Thumbmark SignatureMark = "thumbmark"
)

// AllMarks lists the recordable states of the register signature.
func AllMarks() []SignatureMark { return []SignatureMark{Signed, Thumbmark} }

// Label is the signature state in words.
func (m SignatureMark) Label() string {
	switch m {
	case Signed:
		return "Signed the register"
	case Thumbmark:
		return "Affixed a thumb or other mark"
	default:
		return "Not recorded"
	}
}

// ParseMark reads the signature state from a form or a CSV.
func ParseMark(raw string) (SignatureMark, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "not-recorded", "none":
		return NotRecorded, nil
	case "signed", "signature", "yes":
		return Signed, nil
	case "thumbmark", "thumb", "mark", "thumb-or-other-mark":
		return Thumbmark, nil
	}
	return NotRecorded, fmt.Errorf("%q is not how a person signs a notarial register", raw)
}

// sortedActs is used where a map over acts has to be printed in a stable
// order — a CSV column set, a fee schedule listing.
func sortedActs(m map[Act]Centavos) []Act {
	out := make([]Act, 0, len(m))
	for act := range m {
		out = append(out, act)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
