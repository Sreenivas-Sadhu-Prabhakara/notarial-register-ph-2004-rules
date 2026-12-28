/* Notarial Register — the local interface.
 *
 * Every rule lives in the Go package behind /api. This file reads the answers
 * and draws them; it works nothing out for itself, so there is no second copy
 * of the Rule VI checks, the pagination or the deadline arithmetic to drift out
 * of step with the one that is tested.
 *
 * Everything is built with createElement and textContent rather than innerHTML:
 * a party's name, an address and an identity document are whatever was typed
 * in, and they go into the page as text and never as markup.
 *
 * There is no code here that deletes or rewrites an entry, because there is no
 * API route that would accept it. */
(function () {
  "use strict";

  /* ---------- small helpers ---------- */

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }

  function clear(node) {
    while (node && node.firstChild) node.removeChild(node.firstChild);
  }

  function byId(id) { return document.getElementById(id); }

  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message;
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
    if (message) window.scrollTo({ top: 0, behavior: "smooth" });
  }

  function query(params) {
    var parts = [];
    Object.keys(params).forEach(function (key) {
      var value = params[key];
      if (value === undefined || value === null || value === "") return;
      parts.push(encodeURIComponent(key) + "=" + encodeURIComponent(value));
    });
    return parts.length ? "?" + parts.join("&") : "";
  }

  function api(method, path, body) {
    var options = { method: method, headers: {} };
    if (body !== undefined) {
      options.headers["Content-Type"] = "application/json";
      options.body = JSON.stringify(body);
    }
    return fetch(path, options).then(function (response) {
      var type = response.headers.get("Content-Type") || "";
      if (type.indexOf("application/json") < 0) {
        if (!response.ok) throw new Error("the tool returned " + response.status);
        return response.text();
      }
      return response.json().then(function (payload) {
        if (!response.ok) throw new Error((payload && payload.error) || ("the tool returned " + response.status));
        return payload;
      });
    });
  }

  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  // Money arrives as whole centavos and is only ever divided for display.
  function peso(centavos) {
    var n = Number(centavos || 0);
    var negative = n < 0;
    if (negative) n = -n;
    var whole = String(Math.floor(n / 100));
    var grouped = "";
    for (var i = 0; i < whole.length; i++) {
      if (i > 0 && (whole.length - i) % 3 === 0) grouped += ",";
      grouped += whole[i];
    }
    var cents = String(n % 100);
    if (cents.length < 2) cents = "0" + cents;
    return (negative ? "-" : "") + "₱" + grouped + "." + cents;
  }

  function plural(n, one, many) { return n === 1 ? one : many; }

  /* ---------- state the page keeps ---------- */

  var state = null;        // the last /api/state payload
  var parties = [];        // the party rows in the record form
  var lastMonthly = null;

  var MONTHS = ["January", "February", "March", "April", "May", "June",
    "July", "August", "September", "October", "November", "December"];

  function options(select, items, value, label) {
    clear(select);
    items.forEach(function (item) {
      var option = el("option", null, label(item));
      option.value = value(item);
      select.appendChild(option);
    });
  }

  function labelFor(list, code) {
    for (var i = 0; i < list.length; i++) if (list[i].code === code) return list[i].label;
    return code || "";
  }

  /* ---------- tabs ---------- */

  function showTab(name) {
    var buttons = document.querySelectorAll("[data-tab]");
    for (var i = 0; i < buttons.length; i++) {
      var on = buttons[i].getAttribute("data-tab") === name;
      buttons[i].setAttribute("aria-pressed", on ? "true" : "false");
      var panel = byId("panel-" + buttons[i].getAttribute("data-tab"));
      if (panel) panel.hidden = !on;
    }
    flash("");
    if (name === "register") loadRegister();
    if (name === "pages") loadPages();
    if (name === "returns") { loadWeekly(); loadMonthly(); }
    if (name === "correct") loadCorrectTargets();
  }

  /* ---------- the status strip ---------- */

  function statusCard(className, label, value, detail) {
    var card = el("div", "s " + (className || ""));
    card.appendChild(el("div", "l", label));
    card.appendChild(el("div", "n", value));
    if (detail) card.appendChild(el("div", "d", detail));
    return card;
  }

  function drawStatus(board) {
    var bar = byId("statusbar");
    clear(bar);
    if (!state) return;

    var commission = board ? board.commission : state.status;
    var tone = "green", value = "—", detail = commission.message || "";
    if (!commission.known) { tone = "amber"; value = "not recorded"; }
    else if (commission.expired) { tone = "red"; value = "expired"; }
    else if (commission.inRenewalWindow) { tone = "amber"; value = commission.daysLeft + " " + plural(commission.daysLeft, "day", "days") + " left"; }
    else { value = commission.daysLeft + " " + plural(commission.daysLeft, "day", "days") + " left"; }
    bar.appendChild(statusCard(tone, "Commission", value, detail));

    bar.appendChild(statusCard("", "Next entry",
      state.next.docNumber ? ("Doc. No. " + state.next.docNumber) : "—",
      "Book " + (state.next.book || "—") + " · page " + state.next.page + ", line " + state.next.line));

    if (board) {
      var owing = board.months ? board.months.length : 0;
      bar.appendChild(statusCard(owing ? "red" : "green", "Monthly copies",
        owing ? owing + " " + plural(owing, "month", "months") : "up to date",
        owing ? "not yet forwarded to the Clerk of Court · Rule VI, Sec. 2(h)" : "Rule VI, Sec. 2(h)"));

      var weeks = board.weeks ? board.weeks.length : 0;
      bar.appendChild(statusCard(weeks ? "amber" : "green", "Weekly certification",
        weeks ? weeks + " " + plural(weeks, "week", "weeks") : "up to date",
        weeks ? "ended and not certified · Rule VI, Sec. 2(g)" : "Rule VI, Sec. 2(g)"));

      if (board.flagged) {
        bar.appendChild(statusCard("amber", "Entries with a caution", board.flagged,
          "recorded, and worth looking at before the copies are certified"));
      }
    }
  }

  /* ---------- the record form ---------- */

  function partyRow(index) {
    var party = parties[index];
    var row = el("div", "party");

    var head = el("div", "head");
    var role = state.roles.filter(function (r) { return r.code === party.role; })[0] || {};
    head.appendChild(el("span", "role", role.label || party.role));
    head.appendChild(el("span", "basis", role.basis || ""));
    head.appendChild(el("span", "sp"));
    var drop = el("button", "drop", "Remove");
    drop.type = "button";
    drop.addEventListener("click", function () { parties.splice(index, 1); drawParties(); });
    head.appendChild(drop);
    row.appendChild(head);

    var pair = el("div", "row2");
    pair.appendChild(textField("Name", party.name, function (value) { party.name = value; }));
    pair.appendChild(textField("Address", party.address, function (value) { party.address = value; }));
    row.appendChild(pair);

    var second = el("div", "row2");
    if (party.role === "principal") {
      second.appendChild(selectField("How identified · Sec. 2(a)(6)",
        [{ code: "", label: "— not recorded —" }].concat(state.evidence), party.evidence,
        function (value) { party.evidence = value; drawParties(); }));
    } else {
      second.appendChild(el("div"));
    }
    second.appendChild(selectField("Signed the register · Sec. 3",
      [{ code: "", label: "— not recorded —" }].concat(state.marks), party.mark,
      function (value) { party.mark = value; }));
    row.appendChild(second);

    // The identity document block appears where it is relevant: for a
    // principal identified by a document, and for a credible witness, who
    // shows the notary documentary identification under Rule II, Sec. 12(b).
    var wantsDocument = party.evidence === "id-document" || party.role === "credible-witness";
    if (wantsDocument) {
      var block = el("div", "idblock");
      var docs = el("div", "row2");
      docs.appendChild(datalistField("Identification document", party.idType,
        state.idTypes, function (value) { party.idType = value; }));
      docs.appendChild(textField("Number", party.idNumber, function (value) { party.idNumber = value; }));
      block.appendChild(docs);
      var more = el("div", "row2");
      more.appendChild(textField("Issued by which official agency", party.idIssuedBy,
        function (value) { party.idIssuedBy = value; }));
      more.appendChild(dateField("Expires on (if printed on it)", party.idExpiresOn,
        function (value) { party.idExpiresOn = value; }));
      block.appendChild(more);
      row.appendChild(block);
    }

    return row;
  }

  function fieldShell(labelText, hint) {
    var field = el("div", "field");
    var label = el("label", null, labelText);
    if (hint) {
      var span = el("span", "hint", " " + hint);
      label.appendChild(span);
    }
    field.appendChild(label);
    return field;
  }

  // labelled ties a generated field's label to its control, so screen readers name it.
  var fieldSeq = 0;
  function labelled(field) {
    var control = field.querySelector("input, select, textarea");
    if (control) {
      control.id = control.id || "gf-" + (++fieldSeq);
      field.querySelector("label").htmlFor = control.id;
    }
    return field;
  }

  function textField(labelText, value, onChange) {
    var field = fieldShell(labelText);
    var wrap = el("div", "inp");
    var input = el("input");
    input.type = "text";
    input.autocomplete = "off";
    input.value = value || "";
    input.addEventListener("input", function () { onChange(input.value); });
    wrap.appendChild(input);
    field.appendChild(wrap);
    return labelled(field);
  }

  function dateField(labelText, value, onChange) {
    var field = fieldShell(labelText);
    var wrap = el("div", "inp");
    var input = el("input");
    input.type = "date";
    input.value = value || "";
    input.addEventListener("input", function () { onChange(input.value); });
    wrap.appendChild(input);
    field.appendChild(wrap);
    return labelled(field);
  }

  function selectField(labelText, items, value, onChange) {
    var field = fieldShell(labelText);
    var select = el("select");
    options(select, items, function (i) { return i.code; }, function (i) { return i.label; });
    select.value = value || "";
    select.addEventListener("change", function () { onChange(select.value); });
    field.appendChild(select);
    return labelled(field);
  }

  var datalistCount = 0;

  function datalistField(labelText, value, suggestions, onChange) {
    var field = fieldShell(labelText);
    var wrap = el("div", "inp");
    var input = el("input");
    var id = "dl" + (++datalistCount);
    input.type = "text";
    input.autocomplete = "off";
    input.setAttribute("list", id);
    input.value = value || "";
    input.addEventListener("input", function () { onChange(input.value); });
    var list = el("datalist");
    list.id = id;
    (suggestions || []).forEach(function (suggestion) {
      var option = el("option");
      option.value = suggestion;
      list.appendChild(option);
    });
    wrap.appendChild(input);
    wrap.appendChild(list);
    field.appendChild(wrap);
    return labelled(field);
  }

  function drawParties() {
    var host = byId("parties");
    clear(host);
    if (!parties.length) {
      host.appendChild(el("p", "empty", "No party on this entry yet. Rule VI, Sec. 2(a)(5) requires the name and address of each principal."));
      return;
    }
    parties.forEach(function (_, index) { host.appendChild(partyRow(index)); });
  }

  function addParty(role) {
    parties.push({ role: role, name: "", address: "", evidence: role === "principal" ? "id-document" : "", idType: "", idNumber: "", idIssuedBy: "", idExpiresOn: "", mark: "signed" });
    drawParties();
  }

  function formEntry() {
    var kind = byId("kind").value;
    return {
      kind: kind,
      act: byId("act").value,
      actAt: byId("act-at").value,
      title: byId("title").value,
      parties: parties.map(function (party) {
        return {
          role: party.role, name: party.name, address: party.address,
          evidence: party.evidence, idType: party.idType, idNumber: party.idNumber,
          idIssuedBy: party.idIssuedBy, idExpiresOn: party.idExpiresOn || "",
          mark: party.mark
        };
      }),
      fee: byId("fee").value,
      travelFee: byId("travel-fee").value,
      performedAt: byId("performed-at").value,
      outsideRegularPlace: byId("outside").checked,
      remarks: byId("remarks").value,
      reasons: byId("reasons").value
    };
  }

  function drawProblems(host, problems, okMessage) {
    clear(host);
    var box = el("div", "problems");
    var blockers = problems.filter(function (p) { return p.severity === "blocking"; });
    if (!problems.length) {
      box.appendChild(el("div", "ok", okMessage));
    } else if (!blockers.length) {
      box.appendChild(el("div", "ok", okMessage + " There " +
        plural(problems.length, "is 1 caution", "are " + problems.length + " cautions") +
        ", which will be recorded with the entry."));
    }
    problems.forEach(function (problem) {
      var row = el("div", "p " + problem.severity);
      row.appendChild(el("span", "m", problem.message));
      row.appendChild(el("span", "b", problem.basis));
      box.appendChild(row);
    });
    host.appendChild(box);
  }

  function runCheck() {
    return api("POST", "/api/check", { entry: formEntry(), recordedBy: byId("recorded-by").value })
      .then(function (out) {
        drawProblems(byId("check-out"), out.problems,
          "This entry satisfies every field Rule VI, Sec. 2 asks for.");
        byId("landing-ref").textContent = out.next.reference || "—";
        byId("landing-sub").textContent = "Book " + (out.next.book || "—") +
          " · page " + out.next.page + ", line " + out.next.line +
          " · this is the reference to write on the instrument itself (Rule VI, Sec. 2(e))";
        return out;
      }).catch(fail);
  }

  function recordEntry() {
    api("POST", "/api/entry", { entry: formEntry(), recordedBy: byId("recorded-by").value })
      .then(function (saved) {
        var note = "Recorded. " + (saved.reference || (saved.kind + " at page " + saved.page + ", line " + saved.line));
        if (saved.docNumber) {
          note = "Recorded. Write this on the instrument: Doc. No. " + saved.docNumber +
            "; Page No. " + saved.page + "; Book No. " + (saved.book || "___") + "; Series of " + saved.series + ".";
        }
        if (saved.flags && saved.flags.length) {
          note += " " + saved.flags.length + " " + plural(saved.flags.length, "caution was", "cautions were") + " recorded with it.";
        }
        flash(note, "ok");
        resetForm();
        return refreshState();
      })
      .catch(fail);
  }

  function resetForm() {
    parties = [];
    byId("title").value = "";
    byId("fee").value = "0.00";
    byId("travel-fee").value = "0.00";
    byId("performed-at").value = "";
    byId("outside").checked = false;
    byId("performed-field").hidden = true;
    byId("remarks").value = "";
    byId("reasons").value = "";
    clear(byId("check-out"));
    setNow();
    addParty("principal");
    syncKind();
  }

  function setNow() {
    if (!state) return;
    // The form opens at the current minute: Rule VI, Sec. 2(a) wants the
    // entry made at the time of notarization, so now is almost always right.
    byId("act-at").value = state.now.replace(" ", "T");
  }

  function syncKind() {
    var kind = byId("kind").value;
    var isAct = kind === "act";
    byId("act").disabled = !isAct;
    byId("reasons-field").hidden = kind !== "refusal";
    var basis = (state.acts.filter(function (a) { return a.code === byId("act").value; })[0] || {}).basis || "";
    byId("act-basis").textContent = isAct ? basis : (state.kinds.filter(function (k) { return k.code === kind; })[0] || {}).basis || "";
  }

  /* ---------- the register list ---------- */

  function entryLine(view) {
    var entry = view.entry;
    var klass = entry.kind === "act" ? "act" : (entry.kind === "correction" ? "correction" : "other");
    if (view.cancelled) klass += " cancelled";
    var row = el("div", "line " + klass);

    var top = el("div", "top");
    top.appendChild(el("span", null, "page " + entry.page + ", line " + entry.line));
    if (entry.docNumber) top.appendChild(el("span", "ref", "Doc. No. " + entry.docNumber));
    top.appendChild(el("span", null, entry.kind === "act" ? labelFor(state.acts, entry.act) : labelFor(state.kinds, entry.kind)));
    top.appendChild(el("span", "sp"));
    top.appendChild(el("span", null, (entry.kind === "weekly-certification" ? entry.weekStarting : entry.actAt) || ""));
    row.appendChild(top);

    row.appendChild(el("div", "t", entry.title || "(no title)"));

    var meta = el("div", "meta");
    var principals = (entry.parties || []).filter(function (p) { return p.role === "principal"; });
    if (principals.length) {
      meta.appendChild(labelled("Principal" + (principals.length > 1 ? "s" : ""),
        principals.map(function (p) { return p.name + (p.address ? " of " + p.address : ""); }).join("; ")));
    }
    var witnesses = (entry.parties || []).filter(function (p) { return p.role === "credible-witness"; });
    if (witnesses.length) {
      meta.appendChild(labelled("Credible witness" + (witnesses.length > 1 ? "es" : ""),
        witnesses.map(function (p) { return p.name; }).join("; ")));
    }
    principals.forEach(function (p) {
      if (!p.evidence) return;
      var text = labelFor(state.evidence, p.evidence);
      if (p.idType || p.idNumber) text += " — " + [p.idType, p.idNumber, p.idIssuedBy].filter(Boolean).join(", ");
      meta.appendChild(labelled("Identity of " + (p.name || "the principal"), text));
    });
    if (entry.kind === "act") {
      meta.appendChild(labelled("Fee", peso(entry.fee) +
        (entry.travelFee ? " plus " + peso(entry.travelFee) + " travel" : "")));
    }
    if (entry.outsideRegularPlace) {
      meta.appendChild(labelled("Performed at", entry.performedAt + " (away from the regular place of work)"));
    }
    if (entry.sought) meta.appendChild(labelled("Inspection specified", entry.sought));
    if (entry.kind === "inspection") meta.appendChild(labelled("Access", entry.granted ? "allowed" : "denied"));
    if (entry.kind === "weekly-certification") {
      meta.appendChild(labelled("Certified", entry.certified + " " + plural(entry.certified, "act", "acts")));
    }
    if (entry.reasons) meta.appendChild(labelled("Reasons", entry.reasons));
    if (entry.remarks) meta.appendChild(labelled("Remarks", entry.remarks));
    meta.appendChild(labelled("Written", entry.recordedAt + " by " + entry.recordedBy));
    row.appendChild(meta);

    if (view.corrects) {
      row.appendChild(el("div", "link", "Corrects the entry at page " + view.corrects.page +
        ", line " + view.corrects.line + (view.corrects.docNumber ? " (Doc. No. " + view.corrects.docNumber + ")" : "") +
        (entry.void ? " — cancelling it" : "")));
    }
    (view.correctedBy || []).forEach(function (correction) {
      row.appendChild(el("div", correction.void ? "struck" : "link",
        (correction.void ? "Cancelled by" : "Corrected by") + " the entry at page " + correction.page +
        ", line " + correction.line + ": " + correction.reasons));
    });

    if (entry.flags && entry.flags.length) {
      var tags = el("div", "tagrow");
      entry.flags.forEach(function (flag) { tags.appendChild(el("div", "flag", flag)); });
      row.appendChild(tags);
    }
    return row;
  }

  function labelled(name, value) {
    var line = el("div");
    line.appendChild(el("b", null, name + ": "));
    line.appendChild(document.createTextNode(value));
    return line;
  }

  function loadRegister() {
    var book = byId("register-book").value;
    byId("export-book").href = "/api/register.csv" + query({ book: book });
    api("GET", "/api/entries" + query({ book: book })).then(function (out) {
      var host = byId("register-list");
      clear(host);
      if (!out.entries.length) {
        host.appendChild(el("p", "empty", "Nothing written into this book yet."));
        return;
      }
      out.entries.slice().reverse().forEach(function (view) { host.appendChild(entryLine(view)); });
    }).catch(fail);
  }

  /* ---------- register pages ---------- */

  function loadPages() {
    var book = byId("pages-book").value;
    api("GET", "/api/pages" + query({ book: book })).then(function (pages) {
      var host = byId("pages-out");
      clear(host);
      if (!pages.length) {
        host.appendChild(el("p", "empty", "Nothing written into this book yet."));
        return;
      }
      pages.forEach(function (page) { host.appendChild(bookPage(page)); });
    }).catch(fail);
  }

  function bookPage(page) {
    var card = el("div", "bookpage");
    var head = el("div", "ph");
    head.appendChild(el("span", "pn", "Page " + page.page));
    head.appendChild(el("span", null, "Book No. " + (page.book || "___")));
    head.appendChild(el("span", "sp"));
    head.appendChild(el("span", null, page.lines.length + " of " + page.perPage + " lines used"));
    card.appendChild(head);

    var table = el("table");
    var thead = el("thead");
    var headRow = el("tr");
    ["Line", "Doc. No.", "Date and time", "Act", "Instrument, parties and identity", "Fee", "Where"].forEach(function (name) {
      headRow.appendChild(el("th", null, name));
    });
    thead.appendChild(headRow);
    table.appendChild(thead);

    var body = el("tbody");
    page.lines.forEach(function (view) {
      var entry = view.entry;
      var row = el("tr", view.cancelled ? "struck" : null);
      row.appendChild(el("td", "num", entry.line));
      row.appendChild(el("td", "num", entry.docNumber || "—"));
      row.appendChild(el("td", "num", (entry.kind === "weekly-certification" ? entry.weekStarting : entry.actAt) || ""));
      row.appendChild(el("td", null, entry.kind === "act" ? labelFor(state.acts, entry.act) : labelFor(state.kinds, entry.kind)));

      var description = el("td", "desc");
      description.appendChild(el("div", null, entry.title || ""));
      (entry.parties || []).forEach(function (party) {
        var bits = [party.name];
        if (party.address) bits.push("of " + party.address);
        if (party.role !== "principal") bits.push("(" + labelFor(state.roles, party.role) + ")");
        if (party.evidence) bits.push("— " + labelFor(state.evidence, party.evidence));
        if (party.idType || party.idNumber) bits.push("[" + [party.idType, party.idNumber].filter(Boolean).join(" ") + "]");
        if (party.mark) bits.push("· " + labelFor(state.marks, party.mark));
        description.appendChild(el("div", null, bits.filter(Boolean).join(" ")));
      });
      if (entry.reasons) description.appendChild(el("div", null, "Reasons: " + entry.reasons));
      if (entry.remarks) description.appendChild(el("div", null, "Remarks: " + entry.remarks));
      if (view.corrects) {
        description.appendChild(el("div", null, (entry.void ? "Cancels" : "Corrects") +
          " page " + view.corrects.page + ", line " + view.corrects.line));
      }
      row.appendChild(description);

      row.appendChild(el("td", "num", entry.kind === "act" ? peso(entry.fee + entry.travelFee) : "—"));
      row.appendChild(el("td", null, entry.outsideRegularPlace ? entry.performedAt : "regular place of work"));
      body.appendChild(row);
    });
    for (var i = 0; i < page.blank; i++) {
      var blank = el("tr", "blank");
      var cell = el("td", null, "— unused ruled line —");
      cell.colSpan = 7;
      blank.appendChild(cell);
      body.appendChild(blank);
    }
    table.appendChild(body);
    card.appendChild(table);
    return card;
  }

  /* ---------- weekly and monthly ---------- */

  function loadWeekly() {
    api("GET", "/api/weekly" + query({ day: byId("week-day").value })).then(function (week) {
      var host = byId("weekly-out");
      clear(host);
      var tone = week.mismatch ? "red" : (week.certified ? "green" : (week.due ? "amber" : ""));
      var box = el("div", "verdict " + tone);
      var strong = el("strong", null, week.certified ? (week.mismatch ? "Certified, and now out of step" : "Certified")
        : (week.due ? "Not yet certified" : "The week is still running"));
      box.appendChild(strong);
      box.appendChild(document.createTextNode(" — " + week.message));
      box.appendChild(el("span", "b", week.basis));
      host.appendChild(box);
      byId("certify").disabled = week.certified || !week.due;
    }).catch(fail);
  }

  function certifyWeek() {
    api("POST", "/api/certify-week", { day: byId("week-day").value, recordedBy: byId("recorded-by").value })
      .then(function (saved) {
        flash("Certified in the register at page " + saved.page + ", line " + saved.line + ": " + saved.title, "ok");
        loadWeekly();
        return refreshState();
      }).catch(fail);
  }

  function loadMonthly() {
    var month = byId("report-month").value;
    byId("export-month").href = "/api/register.csv" + query({ month: month });
    api("GET", "/api/monthly" + query({ month: month })).then(function (report) {
      lastMonthly = report;
      drawMonthly(report);
    }).catch(fail);
  }

  function drawMonthly(report) {
    var host = byId("monthly-out");
    clear(host);

    var tone = report.filed ? "green" : (report.overdue ? "red" : (report.daysLeft <= 3 ? "amber" : ""));
    var verdict = el("div", "verdict " + tone);
    var headline;
    if (report.filed) headline = "Forwarded on " + report.filedOn;
    else if (report.overdue) headline = "Overdue by " + (-report.daysLeft) + " " + plural(-report.daysLeft, "day", "days");
    else headline = "Due on " + report.dueOn + ", " + report.daysLeft + " " + plural(report.daysLeft, "day", "days") + " away";
    verdict.appendChild(el("strong", null, headline));
    verdict.appendChild(document.createTextNode(" — " + report.monthLabel + ": " +
      report.acts + " " + plural(report.acts, "notarial act", "notarial acts") + " over " +
      report.entries.length + " " + plural(report.entries.length, "register entry", "register entries") + "."));
    if (report.note) verdict.appendChild(document.createTextNode(" " + report.note));
    verdict.appendChild(el("span", "b", report.basis));
    host.appendChild(verdict);
    if (report.earlierPaper) host.appendChild(el("p", "verdict amber", report.earlierPaper));

    var statement = el("div", "statement");
    statement.appendChild(el("div", null, report.statement));
    if (report.signature) statement.appendChild(el("div", "sig", report.signature));
    host.appendChild(statement);

    if (report.needDuplicateOriginal && report.needDuplicateOriginal.length) {
      var byEmail = report.transmittal === "email";
      host.appendChild(el("h3", "sub", byEmail
        ? "By e-mail: a PDF duplicate original of each instrument acknowledged"
        : "Also in the envelope: a duplicate original of each instrument acknowledged"));
      host.appendChild(el("p", "hint", byEmail
        ? "Rule VI, Sec. 2(h) as amended (in force 21 June 2025): the duplicate originals go to the Clerk of Court by e-mail, as PDF attachments, from your e-mail address of record. Judged by " + report.transmittalOn + ", the date this return " + (report.filed ? "was forwarded" : "is drawn") + ". This tool holds no documents and sends nothing: it drafts the e-mail for you to check and send."
        : "Rule VI, Sec. 2(h) requires a duplicate original copy of any instrument ACKNOWLEDGED before you to go with the certified copies. Before 21 June 2025 they went on paper. This tool holds no documents, so it names them."));
      if (report.email) drawEmail(host, report.email);
      var copies = {};
      (report.copies || []).forEach(function (c) { copies[c.entryId] = c; });
      var list = el("table", "grid stack");
      var thead = el("thead"), headRow = el("tr");
      var cols = ["Doc. No.", "Page", "Date", "Instrument", "Principal"];
      if (report.email) cols.push("PDF file name");
      if ((report.copies || []).length) cols.push("Copy to signatories (Rule VI, Sec. 7)");
      cols.forEach(function (name) { headRow.appendChild(el("th", null, name)); });
      thead.appendChild(headRow); list.appendChild(thead);
      var body = el("tbody");
      report.needDuplicateOriginal.forEach(function (entry, i) {
        var row = el("tr");
        row.appendChild(el("td", "num", entry.docNumber));
        row.appendChild(el("td", "num", entry.page));
        row.appendChild(el("td", "num", entry.actAt));
        row.appendChild(el("td", null, entry.title));
        row.appendChild(el("td", null, (entry.parties || []).filter(function (p) { return p.role === "principal"; })
          .map(function (p) { return p.name; }).join("; ")));
        if (report.email) row.appendChild(el("td", "mono", report.email.files[i]));
        if ((report.copies || []).length) row.appendChild(copyCell(copies[entry.id]));
        // On a phone each row stacks, so every cell carries its column name.
        Array.prototype.forEach.call(row.children, function (c, j) { c.setAttribute("data-label", cols[j]); });
        body.appendChild(row);
      });
      list.appendChild(body);
      var wrap = el("div", "tablewrap");
      wrap.tabIndex = 0;
      wrap.appendChild(list);
      host.appendChild(wrap);
    }

    if (report.byAct && report.byAct.length) {
      host.appendChild(el("h3", "sub", "The month by type of act"));
      var table = el("table", "grid");
      var head = el("thead"), hr = el("tr");
      ["Act", "Count", "Fees", "Travel"].forEach(function (name, i) { hr.appendChild(el("th", i ? "num" : null, name)); });
      head.appendChild(hr); table.appendChild(head);
      var tbody = el("tbody");
      report.byAct.forEach(function (count) {
        var row = el("tr");
        row.appendChild(el("td", null, count.label));
        row.appendChild(el("td", "num", count.count));
        row.appendChild(el("td", "num", peso(count.fees)));
        row.appendChild(el("td", "num", peso(count.travelFee)));
        tbody.appendChild(row);
      });
      var total = el("tr", "total");
      total.appendChild(el("td", null, "Total"));
      total.appendChild(el("td", "num", report.acts));
      total.appendChild(el("td", "num", peso(report.fees)));
      total.appendChild(el("td", "num", peso(report.travelFees)));
      tbody.appendChild(total);
      table.appendChild(tbody);
      var tableWrap = el("div", "tablewrap");
      tableWrap.appendChild(table);
      host.appendChild(tableWrap);
    }

    if (report.flagged) {
      host.appendChild(el("p", "hint", report.flagged + " " +
        plural(report.flagged, "entry in this month carries a caution", "entries in this month carry a caution") +
        ". Look at them under The register before you certify the copies."));
    }

    var weeksOwing = (report.weeks || []).filter(function (week) { return week.due || week.mismatch; });
    if (weeksOwing.length) {
      host.appendChild(el("h3", "sub", "Weeks touching this month that are not certified"));
      weeksOwing.forEach(function (week) {
        host.appendChild(el("p", "hint", week.message));
      });
    }

    host.appendChild(el("h3", "sub", "The entries, as the certified copy will read"));
    if (!report.entries.length) {
      host.appendChild(el("p", "empty", "No entry for this month. Rule VI, Sec. 2(h) asks for a statement to that effect in place of the copies — the one above."));
    } else {
      report.entries.forEach(function (view) { host.appendChild(entryLine(view)); });
    }
  }

  function drawEmail(host, pack) {
    (pack.cautions || []).forEach(function (c) { host.appendChild(el("p", "verdict amber", c)); });
    var draft = el("pre", "statement");
    draft.tabIndex = 0;
    draft.textContent = "From: " + (pack.from || "[your e-mail address of record]") + "\nSubject: " + pack.subject + "\n\n" + pack.body;
    host.appendChild(draft);
    var ul = el("ul", "hint");
    pack.checklist.forEach(function (item) { ul.appendChild(el("li", null, item)); });
    host.appendChild(ul);
    host.appendChild(el("span", "b", pack.basis));
  }

  // copyCell shows where one acknowledgment stands on the signatories' copy, with the two ways to record it.
  function copyCell(c) {
    var cell = el("td");
    if (!c) { cell.appendChild(document.createTextNode("not owed (act before 21 June 2025)")); return cell; }
    var text = c.waived ? "waived" : (c.sentOn ? "sent " + c.sentOn : (c.overdue ? "OVERDUE, was due " : "due by ") + c.dueOn);
    cell.appendChild(el("span", c.overdue ? "late" : null, text));
    var date = el("input");
    date.type = "date"; date.setAttribute("aria-label", "Date the copy was sent, document " + c.docNumber);
    var sent = el("button", "btn ghost small", "Sent");
    sent.type = "button";
    sent.addEventListener("click", function () { recordCopy(c.entryId, date.value, false); });
    var waived = el("button", "btn ghost small", "Waived");
    waived.type = "button";
    waived.addEventListener("click", function () { recordCopy(c.entryId, "", true); });
    var line = el("div", "copyrow");
    line.appendChild(date); line.appendChild(sent); line.appendChild(waived);
    cell.appendChild(line);
    return cell;
  }

  function recordCopy(entryId, sentOn, waived) {
    if (!waived && !sentOn) { flash("Enter the date the copy was sent.", "bad"); return; }
    api("POST", "/api/signatory-copy", { entryId: entryId, sentOn: sentOn, waived: waived, note: "" })
      .then(function () { flash(waived ? "Recorded as waived." : "Recorded the copy to signatories.", "ok"); loadMonthly(); })
      .catch(fail);
  }

  function markFiled() {
    var month = byId("report-month").value;
    api("POST", "/api/filed", {
      month: month ? month + "-01" : "",
      filedOn: byId("filed-on").value,
      note: byId("filed-note").value,
      nil: !!(lastMonthly && lastMonthly.nil)
    }).then(function (fresh) {
      state = fresh;
      flash("Noted as forwarded to the Clerk of Court.", "ok");
      loadMonthly();
      return refreshBoard();
    }).catch(fail);
  }

  function unmarkFiled() {
    api("DELETE", "/api/filed" + query({ month: byId("report-month").value }))
      .then(function () {
        flash("The filing note was removed.", "ok");
        loadMonthly();
        return refreshBoard();
      }).catch(fail);
  }

  /* ---------- inspection ---------- */

  function inspectSpec() {
    return {
      year: byId("spec-year").value,
      month: byId("spec-month").value,
      act: byId("spec-act").value,
      principal: byId("spec-principal").value
    };
  }

  function doInspect() {
    api("GET", "/api/inspect" + query(inspectSpec())).then(function (out) {
      var host = byId("inspect-out");
      clear(host);
      host.appendChild(el("p", "hint", "Specified: " + (out.sought || "nothing")));
      if (!out.entries.length) {
        host.appendChild(el("p", "empty", out.note));
        return;
      }
      out.entries.forEach(function (entry) { host.appendChild(entryLine({ entry: entry, correctedBy: [] })); });
      host.appendChild(el("p", "hint", out.note));
    }).catch(fail);
  }

  function recordInspection(granted) {
    var spec = inspectSpec();
    api("POST", "/api/inspection", {
      spec: {
        year: Number(spec.year || 0), month: Number(spec.month || 0),
        act: spec.act, principal: spec.principal
      },
      inspector: {
        role: "inspector",
        name: byId("inspector-name").value,
        address: byId("inspector-address").value,
        evidence: byId("inspector-evidence").value,
        mark: byId("inspector-mark").value,
        idType: "", idNumber: "", idIssuedBy: "", idExpiresOn: ""
      },
      granted: granted,
      reasons: byId("inspector-reasons").value,
      remarks: "",
      recordedBy: byId("recorded-by").value
    }).then(function (saved) {
      flash("Recorded in the register at page " + saved.page + ", line " + saved.line + ".", "ok");
      return refreshState();
    }).catch(fail);
  }

  /* ---------- corrections ---------- */

  function loadCorrectTargets() {
    api("GET", "/api/entries").then(function (out) {
      var select = byId("correct-target");
      var candidates = out.entries.filter(function (view) {
        return view.entry.kind !== "correction" && !view.cancelled;
      }).reverse();
      options(select, candidates, function (view) { return view.entry.id; }, function (view) {
        var entry = view.entry;
        return "page " + entry.page + ", line " + entry.line +
          (entry.docNumber ? " · Doc. No. " + entry.docNumber : "") +
          " · " + (entry.title || labelFor(state.kinds, entry.kind));
      });
      drawCorrectPreview(candidates);
      select.onchange = function () { drawCorrectPreview(candidates); };
    }).catch(fail);
  }

  function drawCorrectPreview(candidates) {
    var host = byId("correct-preview");
    clear(host);
    var id = byId("correct-target").value;
    var chosen = candidates.filter(function (view) { return view.entry.id === id; })[0];
    if (!chosen) {
      host.appendChild(el("p", "empty", "There is no entry in this register that can be corrected."));
      return;
    }
    host.appendChild(entryLine(chosen));
  }

  function doCorrect(voiding) {
    var id = byId("correct-target").value;
    if (!id) { flash("Choose the entry being corrected.", "bad"); return; }
    api("POST", "/api/correction", {
      corrects: id,
      entry: {
        title: voiding ? "" : byId("correct-title").value,
        reasons: byId("correct-reasons").value,
        void: voiding,
        parties: [], fee: 0, travelFee: 0, act: "", actAt: "",
        performedAt: "", outsideRegularPlace: false, remarks: ""
      },
      recordedBy: byId("correct-by").value || byId("recorded-by").value
    }).then(function (saved) {
      flash((voiding ? "Cancellation" : "Correction") + " recorded at page " + saved.page +
        ", line " + saved.line + ". The original entry is unchanged.", "ok");
      byId("correct-reasons").value = "";
      byId("correct-title").value = "";
      loadCorrectTargets();
      return refreshState();
    }).catch(fail);
  }

  /* ---------- settings ---------- */

  function fillSettings() {
    var c = state.commission, p = state.params;
    byId("notary-name").value = c.notaryName || "";
    byId("roll-number").value = c.rollNumber || "";
    byId("ibp-chapter").value = c.ibpChapter || "";
    byId("commission-number").value = c.commissionNumber || "";
    byId("court").value = c.court || "";
    byId("territory").value = c.territory || "";
    byId("clerk").value = c.clerkOfCourt || "";
    byId("email-record").value = c.emailOfRecord || "";
    byId("email-notified").value = c.emailNotifiedOn || "";
    byId("regular-place").value = c.regularPlace || "";
    byId("issued-on").value = c.issuedOn || "";
    byId("expires-on").value = c.expiresOn || "";
    byId("surrendered-on").value = c.surrenderedOn || "";
    byId("book").value = c.book || "";

    byId("per-page").value = p.entriesPerPage;
    byId("due-day").value = p.monthlyReportDueDay;
    byId("term-years").value = p.commissionTermYears;
    byId("renewal-days").value = p.renewalWindowDays;
    byId("travel-ceiling").value = p.travelFeeCeiling ? (p.travelFeeCeiling / 100).toFixed(2) : "";

    var host = byId("ceilings");
    clear(host);
    state.acts.forEach(function (act) {
      var row = el("div", "ceiling");
      var label = el("label", null, act.label);
      label.setAttribute("for", "ceiling-" + act.code);
      row.appendChild(label);
      var wrap = el("div", "inp has-pre");
      wrap.appendChild(el("span", "pre", "₱"));
      var input = el("input");
      input.type = "text";
      input.inputMode = "decimal";
      input.autocomplete = "off";
      input.id = "ceiling-" + act.code;
      var current = (p.feeCeilings || {})[act.code];
      input.value = current ? (current / 100).toFixed(2) : "";
      wrap.appendChild(input);
      row.appendChild(wrap);
      host.appendChild(row);
    });

    byId("store-note").textContent = "One JSON file at " + state.dataFile +
      ", written with owner-only permissions and replaced atomically, with the previous few copies kept beside it as numbered backups. " +
      state.entries + " " + plural(state.entries, "entry", "entries") + " in it.";
  }

  function saveSettings() {
    var ceilings = {};
    state.acts.forEach(function (act) {
      var value = byId("ceiling-" + act.code).value.trim();
      if (value) ceilings[act.code] = value;
    });
    api("PUT", "/api/settings", {
      commission: {
        notaryName: byId("notary-name").value,
        rollNumber: byId("roll-number").value,
        ibpChapter: byId("ibp-chapter").value,
        commissionNumber: byId("commission-number").value,
        court: byId("court").value,
        territory: byId("territory").value,
        clerkOfCourt: byId("clerk").value,
        emailOfRecord: byId("email-record").value,
        emailNotifiedOn: byId("email-notified").value,
        regularPlace: byId("regular-place").value,
        issuedOn: byId("issued-on").value,
        expiresOn: byId("expires-on").value,
        surrenderedOn: byId("surrendered-on").value,
        book: byId("book").value
      },
      params: {
        entriesPerPage: Number(byId("per-page").value || state.defaults.entriesPerPage),
        monthlyReportDueDay: Number(byId("due-day").value || state.defaults.monthlyReportDueDay),
        commissionTermYears: Number(byId("term-years").value || state.defaults.commissionTermYears),
        renewalWindowDays: Number(byId("renewal-days").value || state.defaults.renewalWindowDays),
        feeCeilings: ceilings,
        travelFeeCeiling: byId("travel-ceiling").value.trim() || 0
      }
    }).then(function (fresh) {
      state = fresh;
      fillSettings();
      flash("Saved.", "ok");
      return refreshBoard();
    }).catch(fail);
  }

  /* ---------- loading ---------- */

  // The top bar shows only the file's name; the whole path is on the title
  // and under Notary & settings, because a long path pushes the bar off a
  // narrow screen.
  function setDataFile(path) {
    var tag = byId("data-file");
    var parts = String(path).split("/");
    tag.textContent = parts[parts.length - 1];
    tag.title = path;
  }

  function refreshBoard() {
    return api("GET", "/api/board").then(function (board) {
      drawStatus(board);
      return board;
    }).catch(function () { drawStatus(null); });
  }

  function refreshState() {
    return api("GET", "/api/state").then(function (fresh) {
      state = fresh;
      setDataFile(fresh.dataFile);
      drawBooks();
      drawMonthsNote();
      byId("landing-ref").textContent = fresh.next.reference || "—";
      byId("landing-sub").textContent = "Book " + (fresh.next.book || "—") +
        " · page " + fresh.next.page + ", line " + fresh.next.line +
        " · this is the reference to write on the instrument itself (Rule VI, Sec. 2(e))";
      return refreshBoard();
    });
  }

  function drawBooks() {
    [["register-book", loadRegister], ["pages-book", loadPages]].forEach(function (pair) {
      var select = byId(pair[0]);
      var previous = select.value;
      options(select, state.books, function (b) { return b; },
        function (b) { return b ? "Book " + b : "(no book number set)"; });
      select.value = state.books.indexOf(previous) >= 0 ? previous : (state.next.book || state.books[0] || "");
    });
  }

  function drawMonthsNote() {
    if (!byId("report-month").value) {
      var month = state.months.length ? state.months[0] : state.today;
      byId("report-month").value = String(month).slice(0, 7);
    }
  }

  function wire() {
    var buttons = document.querySelectorAll("[data-tab]");
    for (var i = 0; i < buttons.length; i++) {
      (function (button) {
        button.addEventListener("click", function () { showTab(button.getAttribute("data-tab")); });
      })(buttons[i]);
    }

    byId("add-principal").addEventListener("click", function () { addParty("principal"); });
    byId("add-credible").addEventListener("click", function () { addParty("credible-witness"); });
    byId("add-witness").addEventListener("click", function () { addParty("instrumental-witness"); });
    byId("check").addEventListener("click", runCheck);
    byId("record").addEventListener("click", recordEntry);
    byId("clear-form").addEventListener("click", function () { resetForm(); flash(""); });
    byId("kind").addEventListener("change", syncKind);
    byId("act").addEventListener("change", syncKind);
    byId("outside").addEventListener("change", function () {
      byId("performed-field").hidden = !byId("outside").checked;
    });

    byId("register-book").addEventListener("change", loadRegister);
    byId("pages-book").addEventListener("change", loadPages);
    byId("print-pages").addEventListener("click", function () { window.print(); });
    byId("print-report").addEventListener("click", function () { window.print(); });

    byId("week-day").addEventListener("change", loadWeekly);
    byId("certify").addEventListener("click", certifyWeek);
    byId("report-month").addEventListener("change", loadMonthly);
    byId("mark-filed").addEventListener("click", markFiled);
    byId("unmark-filed").addEventListener("click", unmarkFiled);

    byId("do-inspect").addEventListener("click", doInspect);
    byId("record-inspection").addEventListener("click", function () { recordInspection(true); });
    byId("record-denial").addEventListener("click", function () { recordInspection(false); });

    byId("do-correct").addEventListener("click", function () { doCorrect(false); });
    byId("do-cancel").addEventListener("click", function () { doCorrect(true); });

    byId("save-settings").addEventListener("click", saveSettings);
  }

  function start() {
    api("GET", "/api/state").then(function (fresh) {
      state = fresh;
      setDataFile(fresh.dataFile);

      options(byId("kind"), state.kinds.filter(function (kind) {
        // A correction, a weekly certification and an inspection each have
        // their own screen, where the fields they actually need are asked
        // for; offering them here would produce half-filled entries.
        return ["act", "refusal", "note"].indexOf(kind.code) >= 0;
      }), function (k) { return k.code; }, function (k) { return k.label; });
      options(byId("act"), state.acts, function (a) { return a.code; }, function (a) { return a.label; });
      options(byId("spec-act"), [{ code: "", label: "— any type —" }].concat(state.acts),
        function (a) { return a.code; }, function (a) { return a.label; });
      options(byId("spec-month"),
        [{ code: "0", label: "— any month —" }].concat(MONTHS.map(function (name, index) {
          return { code: String(index + 1), label: name };
        })), function (m) { return m.code; }, function (m) { return m.label; });
      options(byId("inspector-evidence"), [{ code: "", label: "— not recorded —" }].concat(state.evidence),
        function (e) { return e.code; }, function (e) { return e.label; });
      options(byId("inspector-mark"), [{ code: "", label: "— not recorded —" }].concat(state.marks),
        function (m) { return m.code; }, function (m) { return m.label; });

      byId("recorded-by").value = state.commission.notaryName || "";
      byId("correct-by").value = state.commission.notaryName || "";
      byId("week-day").value = state.today;
      byId("filed-on").value = state.today;
      byId("spec-year").value = String(state.today).slice(0, 4);

      drawBooks();
      drawMonthsNote();
      fillSettings();
      wire();
      resetForm();
      return refreshBoard();
    }).catch(function (err) {
      fail(err);
      wire();
    });
  }

  start();
})();
