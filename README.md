# Notarial Register — 2004 Rules on Notarial Practice (Philippines)

A free, single-binary tool that keeps the **chronological notarial register** a Philippine notary public is required to keep under **Rule VI of the 2004 Rules on Notarial Practice (A.M. No. 02-8-13-SC)**: every field the rule asks for, the `Doc. No. / Page No. / Book No. / Series of ____` reference for the instrument itself, the weekly certification, and the monthly return of certified copies to the Clerk of Court.

It runs on your own machine, serves a small web interface from the binary itself, and stores everything in one local JSON file. **It makes no outbound network connection of any kind.**

> **This is a record-keeping aid for your own register. It is not legal advice.**
> It files nothing, it is connected to no court, and it does not replace the permanently bound book with numbered pages that Rule VI, Sec. 1(b) requires. You remain responsible for keeping, maintaining, protecting and producing that register. Check every provision cited here against the current text of the Rules and your Executive Judge's own standing orders before you rely on it.

Part of **[Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/)** — free, open-source tools for micro and small businesses in India and the Philippines.

## What it does

A notarial register is not a list of jobs. It is a statutory record, kept chronologically, whose value rests on the order the lines were written in and on nobody having gone back into it. That is the thing this tool is built around.

- **Records every field Rule VI, Sec. 2(a) requires**, and refuses an entry that is missing one, naming the sub-paragraph it fails: the entry and page number, the date **and time of day**, the type of act, the title or description of the instrument, the name and address of each principal, the competent evidence of identity, the name and address of each credible witness, the fee charged, the address where it was performed if that was not your regular place of work, and anything else you deem significant.
- **Works out the reference that goes on the instrument.** `Doc. No. 143; Page No. 29; Book No. III; Series of 2026.` — computed from where the line actually lands in your book, shown before you write the line and again after, ready to copy onto the document. Rule VI, Sec. 2(e).
- **Is append-only, with no exceptions.** There is no route in the API and no button in the interface that deletes or rewrites an entry. A mistake is corrected by a **new** entry carrying its own date, its own author and its own reason, which names the original and leaves it readable exactly as it was written. A cancelled act stays in the register and in the monthly copies, struck through with its reason beside it.
- **Will not let a line be back-dated.** An act dated in the future is refused. If the machine's clock has gone backwards, the register holds the later time and flags the discrepancy on the entry rather than appearing to have been written out of order.
- **Knows the conditional identity rules.** Competent evidence of identity is only required where the signatory is not personally known to you; a document-based identity needs the document and its number recorded; a one- or two-credible-witness identity needs those witnesses named **and addressed** on the entry, and the tool says so if they are not. Rule II, Sec. 12 read with Rule VI, Secs. 2(a)(6) and 2(a)(7).
- **Certifies the week.** Counts the acts in the week from the register itself — never from a number you type — and writes the certification as its own entry, or a certificate showing there were none. If an act turns up later belonging to a week already certified, the tool says the certification is out of step and leaves you to append a correction; it does not quietly rewrite it. Rule VI, Sec. 2(g).
- **Draws the monthly return.** The month's entries as the certified copy will read, the covering certification in words ready to print and sign, the due date, and a list of the **acknowledgments** in the month, whose duplicate originals Sec. 2(h) requires. For a return sent **from 21 June 2025** those go by **e-mail as PDFs** from your e-mail address of record, and the tool drafts that e-mail: the prescribed subject line, the body with a numbered inventory, a suggested file name per PDF and a checklist. A return sent earlier keeps the paper wording (duplicates in the envelope). A month recorded as forwarded from 21 June 2025 to 28 December 2026, when this tool still printed the paper wording, carries a notice saying so. The tool also tracks the free electronic copy owed to each signatory within five days (or the waiver). A month with no entries gets the statement to that effect that the rule asks for in place of the copies.
- **Handles a request to inspect.** Rule VI, Sec. 4: the person specifies the month, the year, the type of instrument and the name of the principal, and the tool shows **only** those entries. An empty specification returns nothing, which is not the same as returning everything. The inspection itself — allowed or refused, and the ground for refusing — is written as a separate, dated entry.
- **Watches the commission.** The two-year term from 1 January of the commissioning year, the forty-five-day renewal window, the ten-day surrender deadline, and a caution on any act dated outside the term.
- **Prints the register pages**, laid out the way a page of the bound book reads, with the unused ruled lines shown at the end — because Sec. 2(e) forbids a blank line between entries, so the gaps are always at the bottom.
- **Exports to CSV**, and deliberately does **not** import. See *Scope and accuracy*.

## Who it's for

Notaries public in the Philippines and the secretaries who keep the register under their direction. Solo practitioners and small firms — the ones without a practice-management system, where the person who notarises is the person who writes the line, counts the week and sends the month's return to the Clerk of Court.

## The named rules it implements

Every provision cited is from the **2004 Rules on Notarial Practice (A.M. No. 02-8-13-SC)** unless stated otherwise.

| Provision | What it requires | What the tool does |
|---|---|---|
| **Rule VI, Sec. 1(a)** | A chronological official notarial register of notarial acts, kept, maintained, protected and available for lawful inspection | The register is append-only and chronological; the tool holds the recorded time at or after the previous line's and flags any discrepancy |
| **Rule VI, Sec. 1(b)** | A permanently bound book with numbered pages | Pages and lines are computed from the lines-per-page figure **you** set from your own book; this tool does not replace the book |
| **Rule VI, Sec. 2(a)(1)** | The entry number and page number | Both assigned on append, per book, and shown before the line is written |
| **Rule VI, Sec. 2(a)(2)** | The date **and time of day** of the notarial act | Required; an entry dated in the future is refused |
| **Rule VI, Sec. 2(a)(3)** | The type of notarial act | Chosen from the list in Rule IV, Sec. 1(a); required |
| **Rule VI, Sec. 2(a)(4)** | The title or description of the instrument, document or proceeding | Required |
| **Rule VI, Sec. 2(a)(5)** | The name **and address** of each principal | Both required, for every principal |
| **Rule VI, Sec. 2(a)(6)** | The competent evidence of identity, where the signatory is not personally known | Required; a document-based identity needs the document and number, and the tool cautions on an ID that expired before the act (Rule II, Sec. 12(a) calls for a *current* document) |
| **Rule VI, Sec. 2(a)(7)** | The name and address of each credible witness swearing to or affirming identity | Enforced against the identity basis: one witness for Sec. 12(b) first limb, two for the second |
| **Rule VI, Sec. 2(a)(8)** | The fee charged for the notarial act | Recorded in whole centavos; nought is a real answer (Rule V, Sec. 1 allows a waiver) |
| **Rule VI, Sec. 2(a)(9)** | The address where the notarization was performed, if not the regular place of work or business | Required when you tick that box, with a caution pointing at Rule IV, Sec. 2(a) |
| **Rule VI, Sec. 2(a)(10)** | Any other circumstance of significance or relevance | A free remarks field on every entry, and a `note` kind of entry |
| **Rule VI, Sec. 2(b)** | The reasons and circumstances for not performing the act | A `refusal` kind of entry; the reasons are required |
| **Rule VI, Sec. 2** (protest) | A full and true record of the proceedings on a protest | A protest will not record without the narrative |
| **Rule VI, Sec. 2(e)** | A number on the instrument corresponding to the register, and the page; no blank line between entries | The reference block is computed and shown; unused ruled lines only ever appear at the end of the last page |
| **Rule VI, Sec. 2(g)** | At the end of each week, certify the number of acts; or if none, show that fact | Counted from the register, written as its own entry, with a nil certificate where there were none |
| **Rule VI, Sec. 2(h)** | Within the first ten days of the following month, forward a certified copy of the month's entries and a duplicate original of any instrument acknowledged, to the Clerk of Court; a statement in lieu if no entry | Due date, overdue count, the covering certification in words, the month's entries, and a list of the acknowledgments owing a duplicate original |
| **Rule VI, Secs. 2(d), 2(h); Rule III, Sec. 15; Rule VI, Sec. 7, as amended** by the Supreme Court en banc resolution of 4 March 2025 in A.M. No. 02-8-13-SC, **in force 21 June 2025** (OCA Circular No. 197-2025) | Duplicate originals: one complete PDF per document, named with the short title and date of the act (and the parties' short names if needed), e-mailed only from the notary's e-mail address of record as direct attachments (no cloud links, ZIP or RAR), subject "Notary Report of [Name] for [Month and Year]", batches marked "(batch 1 of 3)", body with the notary, compliance period, date and mode of the certified copy, number of documents and a numbered inventory. The address is notified to the Executive Judge (not a personal account). Each signatory gets a free electronic copy within five days unless waived. No fee for digitising, sending or storing (Rule V, Sec. 3 as amended) | For a return forwarded (or drawn, if not yet forwarded) from 21 June 2025: the e-mail draft, PDF names, checklist, cautions if no address of record or notice date, and a per-acknowledgment record of the signatories' copy, due five days from the act. Sources: <https://lawschooljournal.blogspot.com/2025/09/amendment-to-2004-rules-on-notarial.html> (text of OCA Circular 197-2025, read 29 Dec 2026), <https://www.aureadalaw.com/post/amendments-to-2004-rules-on-notarial-practicesupreme-court-en-banc-resolution-march-4-2025-a-m-no>, <https://newsbytes.ph/2025/06/12/sc-amends-notarial-rules-to-require-digital-reporting/> |
| **Rule VI, Sec. 3** | The register signed, or a thumb or other mark affixed, by each principal, credible witness and witness | Recorded per party; a missing one is a caution on the entry |
| **Rule VI, Sec. 4(a)** | Inspection in your presence, by an identified person, who signs a separate dated entry, specifies what they want, and is shown only that | The whole flow, including the separate dated entry |
| **Rule VI, Sec. 4(c)** | Deny access where you have reasonable ground to believe there is criminal intent or a wrongful motive | A denial is recorded as an entry and will not record without the ground |
| **Rule VI, Sec. 5(a)** | After a lost, stolen, destroyed or damaged register: inform law enforcement, then notify the Executive Judge within ten days with the police report | Stated in the interface and here; the ten days is an editable parameter |
| **Rule VI, Sec. 5(b)** | On revocation or expiry, deliver the register and seal to the Executive Judge within ten days | The surrender date is computed and shown once the commission ends |
| **Rule II, Sec. 12** | What "competent evidence of identity" means: a current official photo-**and**-signature ID, or one/two credible witnesses | The four bases, each with the conditions the tool then enforces |
| **Rule III, Sec. 11** | A commission runs **two years from 1 January of the year it is made** | Computed from the commissioning year, not from the date on the paper; a date typed into *expires on* overrides it |
| **Rule III, Sec. 13** | Renewal may be applied for within **forty-five days** before expiry | The window is computed and announced |
| **Rule IV, Sec. 1(a)** | The acts a notary is empowered to perform | The list of act types |
| **Rule IV, Sec. 2(a)** | No notarial act outside the regular place of work or business, except in the cases the Rules allow | A caution, asking you to record which case applies |
| **Rule V, Secs. 1–2** | The maximum fee **as prescribed by the Supreme Court**, waivable; travel fees separate and as agreed | **No fee amount is shipped.** The Rules set out no schedule; you enter yours and the tool checks against it |

## Install and run

One binary, nothing outside the Go standard library. With Go 1.25 or later:

```sh
# build it once, then run the binary anywhere
go build -o notarial-register-ph-2004-rules .
./notarial-register-ph-2004-rules

# or run it straight from the source directory
go run .

# choose a different port, data file, or number of backups
./notarial-register-ph-2004-rules -addr 127.0.0.1:8137 -data ~/notarial-register.json -backups 10

# run the tests
go test ./...
```

Then open `http://127.0.0.1:8080/`. It binds to the loopback address, so it is not reachable from your network unless you deliberately change `-addr`.

**Set three things before you record anything**, under *Notary & settings*:

1. **Your commission** — the date on it, the commissioning court and your territorial jurisdiction. Without these the tool cannot tell you whether an act falls inside your term.
2. **Your current book number.** It goes into the `Book No.` on every instrument. Changing it starts a new book: pages and document numbers restart at 1.
3. **The ruled lines on one page of your book.** Count them. Every page number the tool prints afterwards depends on it, and it is locked once entries exist, because changing it would renumber pages that are already written on somebody's instruments.

## What it stores

One JSON file, at the path given by `-data`, printed when the tool starts and shown in the interface. It holds your commission details, your settings and every entry. It is written with owner-only permissions (`0600`) and written atomically — a temporary file in the same directory, then renamed into place — so an interrupted write cannot corrupt what you already had. The file it replaces is kept beside it as a numbered backup (five by default, `-backups` to change).

**Back that one file up somewhere you control.** Rule VI, Sec. 1(a) makes you responsible for keeping, maintaining and *protecting* the register, and Sec. 5(a) treats its loss, theft, destruction or damage as something to report to a law-enforcement agency and then to the Executive Judge within ten days. That duty is yours, and no tool discharges it.

Nothing else leaves your machine. The interface is embedded in the binary, the tool binds to loopback, and it makes **no outbound network call of any kind** — no account, no telemetry, no analytics, no update check, no third-party script or font, and no connection to any court system.

## Scope and accuracy

**What it does not do.**

- **It is not legal advice and not a practice-management system.** It records; it does not advise, and it does not decide whether a notarial act is proper.
- **It does not replace the bound book.** Rule VI, Sec. 1(b) requires a permanently bound book with numbered pages, and Rule VI, Sec. 3 requires the principals and witnesses to sign *the register* — on paper, in your presence. This tool keeps a parallel record that computes the numbering, checks the fields and draws the returns. It does not sign anything and nobody can affix a thumbmark to it.
- **It files nothing.** It is connected to no court, no Office of the Clerk of Court and no Office of the Court Administrator. The monthly return and the e-mail are drafted here and sent by you, from your own mailbox.
- **It holds no documents.** No instrument is ever uploaded or stored. For the duplicate originals that Sec. 2(h) requires, the tool tells you which acknowledgments they are owed for and suggests the PDF file names; scanning them, and checking each PDF is complete and legible, is yours.
- **The certified copy of the entries.** The amended text, as quoted in OCA Circular 197-2025, requires e-mail for the duplicate originals and asks the e-mail to state the date and mode by which the certified copy went; it does not fix that mode. Check what your Clerk of Court accepts.
- **It does not import.** There is no CSV import and there is not going to be one. An import is a bulk write of entries with dates somebody else chose, which is exactly what a chronological statutory register must not allow. Entries go out of this tool and never come in; a register that has to be moved is moved as its data file.
- **It cannot tell whether your commission is live.** It does arithmetic on the dates you typed in. A revoked commission looks exactly like a current one to this tool.
- **It knows only what you typed.** An act you did not record cannot appear in a weekly count or a monthly return, and a name typed wrongly stays wrong.

**Where we stopped short, deliberately.**

- **No fee amounts.** Rule V, Sec. 1 provides that a notary may charge the maximum fee *prescribed by the Supreme Court*; the Rules themselves set out no schedule of amounts, and the schedule that binds you is the one in force for your commissioning court. Putting a peso figure in this tool would mean inventing one. Every fee ceiling starts empty, labelled *check current rules*, and the tool says nothing about an amount until you enter the schedule that applies to you. Travel fees are a matter of agreement under Rule V, Sec. 2, so there is usually nothing to enter at all.
- **No list of acceptable identification documents is asserted.** Rule II, Sec. 12(a), as amended, requires *at least one current identification document issued by an official agency bearing the photograph and signature of the individual*, and then gives examples. The documents offered in the form are a convenience for typing, not that enumeration and not a complete or current one — the cards in circulation have changed since the amendment was made. The test is the one in the rule: current, official agency, photograph **and** signature. The form always lets you type a document the list does not name.
- **No lines-per-page figure from the Rules.** There is none. Rule VI, Sec. 1(b) requires numbered pages and says nothing about how many ruled lines a page holds, and the printed books differ. Count your own.
- **Two numbers, not one.** Rule VI, Sec. 2(a)(1) wants the entry number and the page number; Sec. 2(e) wants the instrument to carry a number corresponding to the register. This tool keeps the line's position in the book (which every kind of entry occupies, including an inspection record and a weekly certification) separately from the **document number**, which counts notarial acts only, because only an instrument carries one. Where a notary numbers every ruled line, the two coincide; the tool shows both so the difference is never hidden.
- **Monday-to-Sunday weeks.** Sec. 2(g) says "at the end of each week" and does not say which day a week starts on. The tool uses the ISO week and says so; ask it about any day and you get the week containing it.
- **The correction procedure is this tool's own.** The 2004 Rules prescribe none. What is shipped is the only one a bound book allows — a new, dated, attributed entry that leaves the original readable — and it is labelled as the tool's convention, not as a rule.
- **Everything the Rules state as a period is editable.** The ten days, the forty-five days, the two years and the tenth of the month are all parameters, each carrying the rule it comes from and the label *check current rules*. The Rules have been amended before, and an Executive Judge may require something different in a given judicial region.

**Where the figures live.** `internal/register/params.go` — one file, every period and threshold, each with the provision it comes from, and the explanation of why no fee amount appears anywhere in this repository.

## Licence

MIT. See [LICENSE](LICENSE).
