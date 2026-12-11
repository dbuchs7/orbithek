// Browser smoke test of the UI (ADR-0031). It drives a running server in
// Chromium through the main flows and fails on any script error, any
// content-security-policy violation and any dialog — a dialog would mean
// user content ran as code (ADR-0014).
//
//   BASE_URL=http://127.0.0.1:8080 ADMIN_PASSWORD=... node smoke.cjs
//
// With OT_LINK_PREVIEWS=on and OT_LINK_PREVIEWS_ALLOW_PRIVATE=on on the
// server, the web link steps also read the pages of a local site
// (ADR-0208); without, they save links without reading them.
const { chromium } = require("playwright");

const base = process.env.BASE_URL || "http://127.0.0.1:8080";
const adminPassword = process.env.ADMIN_PASSWORD;
const hostile = `<img src=x onerror="alert('xss')">`;

// watchDialogs answers the app's own questions (assets/dialogs.js) on a
// page as answerFor(message) says: true goes on, a string is typed and then
// goes on, false cancels. It must be called before the page first loads.
async function watchDialogs(pg, answerFor) {
  await pg.exposeFunction("__otAsk", answerFor);
  await pg.addInitScript(() => {
    const seen = new WeakSet();
    const look = async () => {
      for (const d of document.querySelectorAll("dialog.ask-dialog[open]")) {
        if (seen.has(d)) continue;
        seen.add(d);
        const a = await window.__otAsk(d.querySelector(".ask-text").textContent);
        if (a === false) {
          d.close();
          continue;
        }
        const input = d.querySelector("input[name=answer]");
        if (input && typeof a === "string") input.value = a;
        d.querySelector("[data-ask=ok]").click();
      }
    };
    new MutationObserver(look).observe(document, { childList: true, subtree: true });
  });
}

function check(cond, msg) {
  if (!cond) throw new Error("check failed: " + msg);
}

// openMenus opens the menus of the album a control stands in
// (ADR-0301): the menu beside the trail, of a card or of
// the chosen pictures. menuClick then clicks the control.
async function openMenus(pg, selector) {
  await pg.locator(selector).first().evaluate((el) => {
    const from = el.matches("summary") ? el.parentElement.parentElement : el.parentElement;
    for (let d = from?.closest("details"); d; d = d.parentElement?.closest("details")) d.open = true;
  });
}
async function menuClick(pg, selector) {
  await openMenus(pg, selector);
  await pg.click(selector);
}

// recordLiveStatus keeps, in the page, every text the status line of a live
// session shows (ADR-0010), with the time since the page loaded. A message
// such as "reloading the body" lasts only until the next save; the record
// keeps it for the report of a failure.
function recordLiveStatus() {
  const log = (window.__liveStatus = []);
  const seen = new WeakMap();
  const note = () => {
    for (const el of document.querySelectorAll(".live-status")) {
      const text = el.textContent;
      if (seen.get(el) === text) continue;
      seen.set(el, text);
      if (!text) continue;
      log.push(`${Math.round(performance.now())}ms${el.classList.contains("error") ? " error" : ""}: ${text}`);
      if (log.length > 40) log.shift();
    }
  };
  new MutationObserver(note).observe(document, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ["class"] });
}

// pageState describes what a failed step left on the page, so that an
// intermittent failure can be told apart afterwards: the address and the
// focus; per editor whether it is editable, the block kind its toolbar
// shows, its blocks and the block the selection is in; per live session
// whether something is unsaved, its status line and the status lines it
// showed before.
function pageState() {
  const short = (s) => (s || "").replace(/\s+/g, " ").trim().slice(0, 60);
  const name = (el) => el ? el.tagName.toLowerCase() + (el.id ? "#" + el.id : "") +
    (typeof el.className === "string" && el.className.trim() ? "." + el.className.trim().split(/\s+/).join(".") : "") : null;
  const sel = window.getSelection();
  const anchor = sel && sel.anchorNode ? (sel.anchorNode.nodeType === 3 ? sel.anchorNode.parentElement : sel.anchorNode) : null;
  return {
    url: location.href,
    focus: name(document.activeElement),
    editors: [...document.querySelectorAll(".ProseMirror")].map((pm) => {
      const blocks = [...pm.children];
      const at = anchor && pm.contains(anchor) ? blocks.findIndex((b) => b.contains(anchor)) : null;
      return {
        editable: pm.contentEditable,
        kind: pm.closest(".pm-wrap")?.querySelector(".pm-toolbar select")?.value ?? null,
        selectionInBlock: at,
        blocks: blocks.map((b, i) => `${i} ${name(b)}: ${short(b.textContent)}`),
      };
    }),
    live: [...document.querySelectorAll(".live")].map((l) => ({
      pending: l.dataset.pending ?? null,
      status: short(l.querySelector(".live-status")?.textContent),
      presence: short(l.querySelector(".live-presence")?.textContent),
    })),
    liveStatusSeen: window.__liveStatus || [],
  };
}

// makePdf writes a PDF of pages of lines in Helvetica, with a table of
// contents naming each page "Chapter n", for the PDF reader (ADR-0210).
function makePdf(pages) {
  const objs = [];
  const add = (s) => { objs.push(s); return objs.length; };
  const catalog = add(null), tree = add(null), outlines = add(null), font = add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>");
  const pageRefs = [];
  for (const lines of pages) {
    const esc = (s) => s.replace(/[\\()]/g, (c) => "\\" + c);
    const body = "BT /F1 14 Tf 72 720 Td 18 TL " + lines.map((l) => `(${esc(l)}) '`).join(" ") + " ET";
    const content = add(`<< /Length ${body.length} >>\nstream\n${body}\nendstream`);
    pageRefs.push(add(`<< /Type /Page /Parent ${tree} 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 ${font} 0 R >> >> /Contents ${content} 0 R >>`));
  }
  const items = pageRefs.map(() => add(null));
  items.forEach((id, i) => {
    objs[id - 1] = `<< /Title (Chapter ${i + 1}) /Parent ${outlines} 0 R /Dest [${pageRefs[i]} 0 R /XYZ 0 792 0]` +
      (i ? ` /Prev ${items[i - 1]} 0 R` : "") + (i + 1 < items.length ? ` /Next ${items[i + 1]} 0 R` : "") + " >>";
  });
  objs[catalog - 1] = `<< /Type /Catalog /Pages ${tree} 0 R /Outlines ${outlines} 0 R >>`;
  objs[tree - 1] = `<< /Type /Pages /Kids [${pageRefs.map((r) => r + " 0 R").join(" ")}] /Count ${pageRefs.length} >>`;
  objs[outlines - 1] = `<< /Type /Outlines /First ${items[0]} 0 R /Last ${items.at(-1)} 0 R /Count ${items.length} >>`;
  let out = "%PDF-1.4\n";
  const offsets = [];
  objs.forEach((o, i) => { offsets.push(out.length); out += `${i + 1} 0 obj\n${o}\nendobj\n`; });
  const xref = out.length;
  out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n` + offsets.map((o) => String(o).padStart(10, "0") + " 00000 n \n").join("");
  out += `trailer\n<< /Size ${objs.length + 1} /Root ${catalog} 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
  return Buffer.from(out, "latin1");
}

// selectInPdf selects a text on a page of the PDF reader, as a person
// would by dragging, and lets the reader see the selection end.
async function selectInPdf(p, pageNo, text) {
  await p.waitForSelector(`.pdf-page[data-page='${pageNo}'][data-rendered='1'] .textLayer span`);
  await p.evaluate(([n, words]) => {
    const layer = document.querySelector(`.pdf-page[data-page='${n}'] .textLayer`);
    const span = [...layer.querySelectorAll("span")].find((s) => s.textContent.includes(words));
    const node = span.firstChild, at = node.data.indexOf(words);
    const r = document.createRange();
    r.setStart(node, at);
    r.setEnd(node, at + words.length);
    getSelection().removeAllRanges();
    getSelection().addRange(r);
  }, [pageNo, text]);
  // Scrolling hides the bar of a selection; a scroll still under way after
  // going to a page may hide it again at once, so the mouse is let go
  // until the bar stays.
  for (let i = 0; i < 20; i++) {
    await p.dispatchEvent("#pdf-pages", "mouseup");
    await p.waitForTimeout(150);
    if (await p.locator("#pdf-selbar:not([hidden])").count()) return;
  }
}

// mailSink is a mail server that keeps every message, for the server under
// test to send to (OT_SMTP_HOST=127.0.0.1, OT_SMTP_PORT=SMTP_SINK_PORT,
// OT_SMTP_SECURITY=none). Without SMTP_SINK_PORT there is none.
function mailSink(port) {
  const mails = [];
  if (!port) return { mails, close() {} };
  const server = require("net").createServer((sock) => {
    let buf = "", data = false, msg = "";
    const say = (line) => sock.write(line + "\r\n");
    say("220 sink");
    sock.on("data", (chunk) => {
      buf += chunk.toString("utf8");
      let i;
      while ((i = buf.indexOf("\r\n")) >= 0) {
        const line = buf.slice(0, i);
        buf = buf.slice(i + 2);
        if (data) {
          if (line === ".") { data = false; mails.push(msg); msg = ""; say("250 kept"); } else msg += line + "\r\n";
          continue;
        }
        const cmd = line.toUpperCase();
        if (cmd === "DATA") { data = true; say("354 go on"); } else if (cmd === "QUIT") { say("221 bye"); sock.end(); } else say("250 ok");
      }
    });
  });
  server.listen(Number(port), "127.0.0.1");
  return { mails, close: () => server.close() };
}

// mailTo waits for a mail to an address and returns its text, decoded.
async function mailTo(sink, address) {
  for (let i = 0; i < 100; i++) {
    const m = sink.mails.find((x) => x.includes(`<${address}>`));
    if (m) {
      const body = m.split("\r\n\r\n").slice(1).join("\r\n\r\n");
      return body.replace(/=\r\n/g, "").replace(/=([0-9A-F]{2})/g, (_, hex) => String.fromCharCode(parseInt(hex, 16)));
    }
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error("no mail to " + address);
}

// wordTemplate builds a Word template without a library: a ZIP archive of
// stored parts with a title control, the place of the text, a heading
// style and a header with a page number (ADR-0167). label tells versions
// apart.
function wordTemplate(label) {
  const W = "http://schemas.openxmlformats.org/wordprocessingml/2006/main";
  const R = "http://schemas.openxmlformats.org/officeDocument/2006/relationships";
  const parts = [
    ["[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.template.main+xml"/></Types>`],
    ["_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="${R}/officeDocument" Target="word/document.xml"/></Relationships>`],
    ["word/_rels/document.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="${R}/styles" Target="styles.xml"/><Relationship Id="rId2" Type="${R}/header" Target="header1.xml"/></Relationships>`],
    ["word/styles.xml", `<w:styles xmlns:w="${W}"><w:style w:type="paragraph" w:default="1" w:styleId="Standard"><w:name w:val="Normal"/></w:style><w:style w:type="paragraph" w:styleId="berschrift1"><w:name w:val="heading 1"/><w:rPr><w:b/><w:color w:val="DC0018"/></w:rPr></w:style></w:styles>`],
    ["word/header1.xml", `<w:hdr xmlns:w="${W}"><w:p><w:r><w:t xml:space="preserve">${label} </w:t></w:r><w:fldSimple w:instr="PAGE"><w:r><w:t>1</w:t></w:r></w:fldSimple></w:p></w:hdr>`],
    ["word/document.xml", `<w:document xmlns:w="${W}" xmlns:r="${R}"><w:body><w:sdt><w:sdtPr><w:tag w:val="orbithek:title"/></w:sdtPr><w:sdtContent><w:p><w:r><w:t>[Title]</w:t></w:r></w:p></w:sdtContent></w:sdt>` +
      `<w:sdt><w:sdtPr><w:tag w:val="orbithek:body"/></w:sdtPr><w:sdtContent><w:p/></w:sdtContent></w:sdt><w:sectPr><w:headerReference w:type="default" r:id="rId2"/></w:sectPr></w:body></w:document>`],
  ];
  const table = new Int32Array(256).map((_, n) => { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; return c; });
  const crc = (b) => { let c = -1; for (const x of b) c = table[(c ^ x) & 0xff] ^ (c >>> 8); return (c ^ -1) >>> 0; };
  const local = [], central = [];
  let offset = 0;
  for (const [name, text] of parts) {
    const n = Buffer.from(name), d = Buffer.from(text), sum = crc(d);
    const head = Buffer.alloc(30);
    head.writeUInt32LE(0x04034b50, 0); head.writeUInt16LE(20, 4); head.writeUInt32LE(sum, 14); head.writeUInt32LE(d.length, 18); head.writeUInt32LE(d.length, 22); head.writeUInt16LE(n.length, 26);
    const dir = Buffer.alloc(46);
    dir.writeUInt32LE(0x02014b50, 0); dir.writeUInt16LE(20, 4); dir.writeUInt16LE(20, 6); dir.writeUInt32LE(sum, 16); dir.writeUInt32LE(d.length, 20); dir.writeUInt32LE(d.length, 24); dir.writeUInt16LE(n.length, 28); dir.writeUInt32LE(offset, 42);
    local.push(head, n, d);
    central.push(dir, n);
    offset += 30 + n.length + d.length;
  }
  const dirBytes = Buffer.concat(central);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(parts.length, 8); end.writeUInt16LE(parts.length, 10); end.writeUInt32LE(dirBytes.length, 12); end.writeUInt32LE(offset, 16);
  return Buffer.concat([...local, dirBytes, end]);
}

// zipEntry reads one part of a ZIP archive, stored or deflated, by its
// central directory, whose sizes are right even where a writer put them
// after the data.
function zipEntry(buf, name) {
  const end = buf.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]));
  let at = buf.readUInt32LE(end + 16);
  for (let i = 0; i < buf.readUInt16LE(end + 10); i++) {
    const method = buf.readUInt16LE(at + 10), size = buf.readUInt32LE(at + 20);
    const nameLen = buf.readUInt16LE(at + 28), extra = buf.readUInt16LE(at + 30), comment = buf.readUInt16LE(at + 32);
    const local = buf.readUInt32LE(at + 42);
    if (buf.toString("utf8", at + 46, at + 46 + nameLen) === name) {
      const start = local + 30 + buf.readUInt16LE(local + 26) + buf.readUInt16LE(local + 28);
      const data = buf.subarray(start, start + size);
      return (method === 8 ? require("zlib").inflateRawSync(data) : data).toString("utf8");
    }
    at += 46 + nameLen + extra + comment;
  }
  return null;
}

// calendarSource publishes a calendar in iCalendar format over https, as
// Google, Outlook or Apple do (ADR-0174), with the certificate the test
// made for 127.0.0.1, which the server trusts through SSL_CERT_DIR.
function calendarSource(cert, key) {
  const ics = ["BEGIN:VCALENDAR", "VERSION:2.0", "X-WR-CALNAME:Holidays", "X-WR-TIMEZONE:Europe/Zurich",
    "BEGIN:VEVENT", "UID:spring@example.org", "SUMMARY:Spring holiday", "DTSTART;VALUE=DATE:20260318", "DTEND;VALUE=DATE:20260320", "END:VEVENT",
    "BEGIN:VEVENT", "UID:dentist@example.org", "SUMMARY:Dentist", "LOCATION:Bahnhofstrasse 1", "DTSTART:20260324T090000Z", "DTEND:20260324T093000Z", "END:VEVENT",
    "END:VCALENDAR", ""].join("\r\n");
  const server = require("https").createServer({ cert: require("fs").readFileSync(cert), key: require("fs").readFileSync(key) }, (req, res) => {
    if (req.url !== "/secret-4711/holidays.ics") {
      res.statusCode = 404;
      res.end();
      return;
    }
    res.setHeader("Content-Type", "text/calendar");
    res.end(ics);
  });
  server.listen(0, "127.0.0.1");
  return server;
}

// ckanSource answers package_search like the CKAN API of opendata.swiss,
// with one data set that publishes an API and a CSV file (ADR-0075).
function ckanSource() {
  const server = require("http").createServer((req, res) => {
    res.setHeader("Content-Type", "application/json");
    res.end(JSON.stringify({ success: true, result: { count: 1, facets: { res_format: { api: 1, CSV: 1 } }, results: [{
      id: "d1", name: "luftqualitaet", title: { de: "Luftqualität", fr: "Qualité de l'air" },
      organization: { name: "bafu", title: { de: "Bundesamt für Umwelt" } },
      contact_points: [{ name: "Luft", email: "luft@example.org" }],
      resources: [{ id: "r-air", format: "api", url: "https://air.example.org/v1", documentation: ["https://air.example.org/docs"] },
        { id: "r-csv", format: "CSV", url: "https://air.example.org/data.csv" }],
    }] } }));
  });
  server.listen(0, "127.0.0.1");
  return server;
}

// processModel is a BPMN model of the process "order" whose task names the
// version, so a reader can tell the versions apart; its start event names
// the form "travel" as its start form (ADR-0148).
const processModel = (version) => `<?xml version="1.0" encoding="UTF-8"?>
<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI" xmlns:dc="http://www.omg.org/spec/DD/20100524/DC" xmlns:di="http://www.omg.org/spec/DD/20100524/DI" xmlns:zeebe="http://camunda.org/schema/zeebe/1.0" id="defs" targetNamespace="http://bpmn.io/schema/bpmn">
  <bpmn:process id="order" name="Order to cash" isExecutable="true">
    <bpmn:startEvent id="start" name="Order received"><bpmn:extensionElements><zeebe:formDefinition formId="travel"/></bpmn:extensionElements></bpmn:startEvent>
    <bpmn:task id="check" name="Check order v${version}"><bpmn:documentation>Compare the order with the stock.</bpmn:documentation></bpmn:task>
    <bpmn:endEvent id="end"/>
    <bpmn:sequenceFlow id="f1" sourceRef="start" targetRef="check"/>
    <bpmn:sequenceFlow id="f2" sourceRef="check" targetRef="end"/>
  </bpmn:process>
  <bpmndi:BPMNDiagram id="dia"><bpmndi:BPMNPlane id="plane" bpmnElement="order">
    <bpmndi:BPMNShape id="start_di" bpmnElement="start"><dc:Bounds x="100" y="100" width="36" height="36"/></bpmndi:BPMNShape>
    <bpmndi:BPMNShape id="check_di" bpmnElement="check"><dc:Bounds x="200" y="78" width="100" height="80"/></bpmndi:BPMNShape>
    <bpmndi:BPMNShape id="end_di" bpmnElement="end"><dc:Bounds x="360" y="100" width="36" height="36"/></bpmndi:BPMNShape>
    <bpmndi:BPMNEdge id="f1_di" bpmnElement="f1"><di:waypoint x="136" y="118"/><di:waypoint x="200" y="118"/></bpmndi:BPMNEdge>
    <bpmndi:BPMNEdge id="f2_di" bpmnElement="f2"><di:waypoint x="300" y="118"/><di:waypoint x="360" y="118"/></bpmndi:BPMNEdge>
  </bpmndi:BPMNPlane></bpmndi:BPMNDiagram>
</bpmn:definitions>`;

// decisionModel is a DMN 1.5 model, as atlas writes one, of two decisions:
// the table "Bonität", whose rule names the version so a reader can tell
// the versions apart, and the table "Kreditentscheid" that requires it,
// with its requirements graph.
const decisionModel = (version) => `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20230324/MODEL/" xmlns:dmndi="https://www.omg.org/spec/DMN/20230324/DMNDI/" xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/" id="defs_credit" name="Credit" namespace="http://atlas/dmn/credit">
  <inputData id="in_income" name="income"/>
  <decision id="dec_rating" name="Bonität">
    <informationRequirement id="ir_rating"><requiredInput href="#in_income"/></informationRequirement>
    <decisionTable id="dt_rating" hitPolicy="FIRST">
      <input id="i_income" label="Monthly income"><inputExpression id="ie_income" typeRef="number"><text>income</text></inputExpression></input>
      <output id="o_rating" label="Rating" name="rating" typeRef="string"/>
      <rule id="r1"><description>High income, rule v${version}</description><inputEntry id="e1"><text>&gt;= 8000</text></inputEntry><outputEntry id="x1"><text>"A"</text></outputEntry></rule>
      <rule id="r2"><inputEntry id="e2"><text>-</text></inputEntry><outputEntry id="x2"><text>"B"</text></outputEntry></rule>
    </decisionTable>
  </decision>
  <decision id="dec_decide" name="Kreditentscheid">
    <informationRequirement id="ir_decide"><requiredDecision href="#dec_rating"/></informationRequirement>
    <decisionTable id="dt_decide" hitPolicy="FIRST">
      <input id="i_rating" label="Rating"><inputExpression id="ie_rating" typeRef="string"><text>rating</text></inputExpression></input>
      <output id="o_decide" label="Decision" name="decision" typeRef="string"/>
      <rule id="r3"><inputEntry id="e3"><text>"A"</text></inputEntry><outputEntry id="x3"><text>"granted"</text></outputEntry></rule>
    </decisionTable>
  </decision>
  <dmndi:DMNDI><dmndi:DMNDiagram id="dia_credit">
    <dmndi:DMNShape id="s_decide" dmnElementRef="dec_decide"><dc:Bounds x="200" y="80" width="180" height="80"/></dmndi:DMNShape>
    <dmndi:DMNShape id="s_rating" dmnElementRef="dec_rating"><dc:Bounds x="200" y="240" width="180" height="80"/></dmndi:DMNShape>
    <dmndi:DMNShape id="s_income" dmnElementRef="in_income"><dc:Bounds x="228" y="400" width="125" height="45"/></dmndi:DMNShape>
    <dmndi:DMNEdge id="d_decide" dmnElementRef="ir_decide"><di:waypoint x="290" y="240"/><di:waypoint x="290" y="160"/></dmndi:DMNEdge>
    <dmndi:DMNEdge id="d_rating" dmnElementRef="ir_rating"><di:waypoint x="290" y="400"/><di:waypoint x="290" y="320"/></dmndi:DMNEdge>
  </dmndi:DMNDiagram></dmndi:DMNDI>
</definitions>`;

// sketchPicture is an architecture sketch as atlas draws one: an SVG
// picture that names its release and the layers asked for in its text.
const sketchPicture = (version, layers) => `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="1140" height="300" viewBox="0 0 1140 300" role="img" aria-labelledby="t">
<title id="t">Bestellwesen v${version}</title><rect x="0" y="0" width="1140" height="300" style="fill:#f4f6fb"/>
<g><title>The application</title><rect x="420" y="40" width="300" height="80" rx="8" style="fill:#fff;stroke:#335"/>
<text x="570" y="88" text-anchor="middle">Bestellwesen v${version}: ${layers || "application,technology"}</text></g>
</svg>`;

// engineSource answers like an atlas engine (ADR-0129), for the credential
// ENGINE_TOKEN, which the server under test holds as OT_ENGINE_ATLAS_TOKEN:
// the versions of the process "order", their models and where the
// newest's instances are. deploy() adds a version. It also answers its
// forms and the deployed versions of its decisions (ADR-0144); decide()
// deploys the decisions anew. And it lists the releases of the application
// Bestellwesen with their architecture sketches and answers each sketch
// (ADR-0146); release() records a new release, and reach(false) makes the
// token reach no application, as a token minted without a reach. Its
// public start links (ADR-0148) are listed for the credential and answer
// anyone, never with a credential: startLink starts "order" with a report
// form, wizardLink starts "approve", which holds a public wizard. starts
// records what reached the start route.
const startLink = "8f14e45fceea167a5a36dedd4bea2543a4c1b5e2f0d6c7b8a9e0f1d2c3b4a596";
const wizardLink = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
function engineSource() {
  let versions = 3;
  let decided = 2;
  let releases = 2;
  let reached = true;
  const starts = [];
  const grants = { codes: new Map(), access: new Set(), refresh: new Set(), revoked: 0, completed: [] };
  // This server connected by one approval (ADR-0152): its system grant, its
  // tokens, and the client assertions the engine accepted.
  const system = { grant: null, access: new Set(), refresh: new Set(), assertions: 0, jtis: new Set(), silent: 0 };
  // The client metadata document of a client named by its address.
  const documentOf = async (id) => {
    try {
      const doc = await (await fetch(id)).json();
      return doc.client_id === id ? doc : null;
    } catch {
      return null;
    }
  };
  // A client assertion (RFC 7523) signed with a key of the document, for
  // this engine's token endpoint, used once.
  const asserted = async (f, self) => {
    const doc = await documentOf(f.get("client_id") || "");
    const parts = (f.get("client_assertion") || "").split(".");
    if (!doc || parts.length !== 3 || f.get("client_assertion_type") !== "urn:ietf:params:oauth:client-assertion-type:jwt-bearer") return false;
    const header = JSON.parse(Buffer.from(parts[0], "base64url"));
    const claims = JSON.parse(Buffer.from(parts[1], "base64url"));
    const jwk = (doc.jwks?.keys || []).find((k) => k.kid === header.kid);
    if (!jwk || header.alg !== "EdDSA") return false;
    const crypto = require("crypto");
    const key = crypto.createPublicKey({ key: { kty: jwk.kty, crv: jwk.crv, x: jwk.x }, format: "jwk" });
    if (!crypto.verify(null, Buffer.from(parts[0] + "." + parts[1]), key, Buffer.from(parts[2], "base64url"))) return false;
    if (claims.iss !== doc.client_id || claims.sub !== doc.client_id || claims.aud !== self + "/oauth/token" || claims.exp * 1000 < Date.now() || system.jtis.has(claims.jti)) return false;
    system.jtis.add(claims.jti);
    system.assertions++;
    return true;
  };
  // The feed of task facts (ADR-0151): a cursor is the position after the
  // last fact read.
  const facts = [];
  const fact = (type, t) => facts.push({ type: "atlas.task." + type, data: { taskKey: t.key, processInstanceKey: t.processInstanceKey,
    elementInstanceKey: t.elementInstanceKey, processId: t.processId, elementId: t.elementId, name: t.name, candidateGroups: t.candidateGroups, assigned: Boolean(t.assignee) } });
  const openTasks = [
    { key: 4711, processInstanceKey: 1, elementInstanceKey: 2, processId: "urlaub", elementId: "genehmigen", name: "Approve holidays", candidateGroups: "hr", dueDate: 1793000000000, formId: "approve-holidays" },
    { key: 4712, processInstanceKey: 3, elementInstanceKey: 4, processId: "onboarding", elementId: "laptop", name: "Prepare the laptop" },
    { key: 4713, processInstanceKey: 5, elementInstanceKey: 6, processId: "urlaub", elementId: "genehmigen", name: "A wizard's step", wizard: "public" }];
  const server = require("http").createServer((req, res) => {
    const pub = /^\/public\/forms\/([0-9a-f]+)\/(schema|start)$/.exec(req.url);
    if (pub) {
      res.setHeader("Content-Type", "application/json");
      if (req.headers.authorization || ![startLink, wizardLink].includes(pub[1])) {
        res.statusCode = req.headers.authorization ? 400 : 404;
        return res.end(JSON.stringify({ error: req.headers.authorization ? "a credential on a public route" : "unknown or revoked link" }));
      }
      if (pub[2] === "schema") {
        return res.end(JSON.stringify(pub[1] === startLink
          ? { processName: "Order to cash", schema: { type: "default", components: [
            { type: "textfield", key: "reporter", label: "Reporter", validate: { required: true } },
            { type: "textfield", key: "email", label: "E-Mail" },
            { type: "textfield", key: "page", label: "Page" },
            { type: "textarea", key: "what", label: "What happened", validate: { required: true } }] } }
          : { processName: "Approve leave", schema: { type: "default", components: [{ type: "textfield", key: "dates", label: "Dates" }] } }));
      }
      let body = "";
      req.on("data", (c) => { body += c; });
      req.on("end", () => {
        starts.push({ link: pub[1], forwarded: req.headers["x-forwarded-for"] || "", body: JSON.parse(body) });
        res.end(JSON.stringify({ started: true }));
      });
      return;
    }
    // A person connects their account (ADR-0151): the engine's metadata,
    // a consent that approves at once, the token endpoint with PKCE and the
    // client's credentials in the form, revocation, and who a grant is.
    // Its own address, as the caller reached it: server.address() is null
    // once the server is closed, and the wiki's rounds may still call then.
    const self = "http://" + req.headers.host;
    const json = (v, status = 200) => { res.statusCode = status; res.setHeader("Content-Type", "application/json"); res.end(JSON.stringify(v)); };
    const path = req.url.split("?")[0];
    if (path === "/.well-known/oauth-protected-resource/tasks") return json({ resource: self + "/tasks", authorization_servers: [self] });
    if (path === "/.well-known/oauth-protected-resource/system") return json({ resource: self + "/system", authorization_servers: [self] });
    if (path === "/.well-known/oauth-authorization-server") {
      return json({ issuer: self, authorization_endpoint: self + "/oauth/authorize", token_endpoint: self + "/oauth/token", revocation_endpoint: self + "/oauth/revoke",
        code_challenge_methods_supported: ["S256"], token_endpoint_auth_methods_supported: ["client_secret_post"] });
    }
    if (path === "/oauth/authorize") {
      const q = new URL(req.url, self).searchParams;
      const back = new URL(q.get("redirect_uri"));
      back.searchParams.set("state", q.get("state"));
      const redirect = () => {
        res.statusCode = 302;
        res.setHeader("Location", back.toString());
        res.end();
      };
      const approve = (kind) => {
        const code = "atlasoc_" + Math.random().toString(16).slice(2);
        grants.codes.set(code, { challenge: q.get("code_challenge"), redirect: q.get("redirect_uri"), kind, client: q.get("client_id"), scopes: (q.get("scope") || "").split(" ") });
        back.searchParams.set("code", code);
      };
      if (q.get("client_id") === "e2e-client" && q.get("resource") === self + "/tasks" && q.get("code_challenge_method") === "S256") {
        approve("person");
        return redirect();
      }
      // A client named by its document (ADR-0152): the administrator
      // approves the system grant, with people approved beforehand; a
      // person of a pre-consented client comes back at once, even with
      // prompt=none.
      documentOf(q.get("client_id") || "").then((doc) => {
        if (!doc || !doc.redirect_uris.includes(q.get("redirect_uri")) || q.get("code_challenge_method") !== "S256") back.searchParams.set("error", "invalid_request");
        else if (q.get("resource") === self + "/system") approve("system");
        else if (q.get("resource") !== self + "/tasks") back.searchParams.set("error", "invalid_target");
        else if (q.get("prompt") === "none" && !(system.grant?.preconsent && system.grant.client === q.get("client_id"))) back.searchParams.set("error", "consent_required");
        else {
          if (q.get("prompt") === "none") system.silent++;
          approve("person");
        }
        redirect();
      });
      return;
    }
    if (path === "/oauth/token" || path === "/oauth/revoke") {
      let body = "";
      req.on("data", (c) => { body += c; });
      req.on("end", async () => {
        const f = new URLSearchParams(body);
        const registered = f.get("client_id") === "e2e-client" && f.get("client_secret") === "e2e-client-secret";
        if (!registered && !(await asserted(f, self))) return json({ error: "invalid_client" }, 401);
        if (path === "/oauth/revoke") {
          grants.revoked += grants.refresh.delete(f.get("token")) ? 1 : 0;
          if (system.refresh.delete(f.get("token"))) system.grant = null;
          return json({});
        }
        const c = grants.codes.get(f.get("code"));
        grants.codes.delete(f.get("code"));
        const verified = c && require("crypto").createHash("sha256").update(f.get("code_verifier") || "").digest("base64url") === c.challenge;
        const kind = f.get("grant_type") === "refresh_token" ? (system.refresh.delete(f.get("refresh_token")) ? "system" : grants.refresh.delete(f.get("refresh_token")) ? "person" : "")
          : f.get("grant_type") === "authorization_code" && verified && c.redirect === f.get("redirect_uri") ? c.kind : "";
        if (!kind) return json({ error: "invalid_grant" }, 400);
        const access = "atlasoa_" + Math.random().toString(16).slice(2), refresh = "atlasor_" + Math.random().toString(16).slice(2);
        if (kind === "system") {
          if (c) system.grant = { client: c.client, scopes: c.scopes.filter((x) => ["diagrams", "tasklist", "events"].includes(x)), preconsent: true };
          system.access.add(access);
          system.refresh.add(refresh);
        } else {
          grants.access.add(access);
          grants.refresh.add(refresh);
        }
        json({ access_token: access, token_type: "Bearer", expires_in: 7200, refresh_token: refresh });
      });
      return;
    }
    // The person sees the task of the process urlaub, offered to hr, and
    // works it: its form, its values, take it on, complete it (ADR-0151).
    const person = grants.access.has((req.headers.authorization || "").replace(/^Bearer /, ""));
    if (path === "/api/v1/tasks" && person) return json({ truncated: false, items: openTasks.filter((t) => t.key === 4711) });
    const work = /^\/api\/v1\/tasks\/(\d+)(?:\/(claim|unclaim|complete))?$/.exec(path);
    if (work && person) {
      const task = openTasks.find((t) => String(t.key) === work[1] && t.key === 4711);
      if (!task) return json({ error: "no open task with that key" }, 404);
      if (!work[2]) return json(task);
      let body = "";
      req.on("data", (c) => { body += c; });
      req.on("end", () => {
        if (work[2] === "claim") task.assignee = "anna";
        if (work[2] === "unclaim") delete task.assignee;
        if (work[2] === "complete") {
          grants.completed.push({ key: task.key, variables: JSON.parse(body || "{}").variables });
          openTasks.splice(openTasks.indexOf(task), 1);
        }
        fact(work[2] === "claim" ? "assigned" : work[2] === "unclaim" ? "unassigned" : "completed", task);
        json({ taskKey: task.key, assignee: task.assignee || "" });
      });
      return;
    }
    if (path === "/api/v1/forms/approve-holidays" && person) {
      return json({ id: "approve-holidays", name: "Approve holidays", schema: { type: "default", components: [
        { type: "radio", key: "approved", label: "Approved", values: [{ label: "Yes", value: "yes" }, { label: "No", value: "no" }], validate: { required: true } },
        { type: "textfield", key: "comment", label: "Comment" }] } });
    }
    if (/^\/api\/v1\/instances\/\d+\/variables$/.test(path) && person) return json({ comment: "Ben's two weeks" });
    const bearer = (req.headers.authorization || "").replace(/^Bearer /, "");
    if (path === "/api/v1/auth/me" && system.access.has(bearer) && system.grant) {
      return json({ authEnabled: true, user: { id: "u-1", username: "patrick", displayName: "Patrick Admin", roles: ["admin"], groups: [] },
        system: { clientId: system.grant.client, clientName: "Orbithek", approvedBy: "patrick", approvedAt: "2026-11-02T09:00:00Z",
          capabilities: system.grant.scopes.map((scope) => ({ scope, projects: [] })), preconsent: system.grant.preconsent } });
    }
    if (path === "/api/v1/auth/me" && grants.access.has((req.headers.authorization || "").replace(/^Bearer /, ""))) {
      return json({ authEnabled: true, user: { id: "u-17", username: "anna", displayName: "Anna Muster", email: "anna@example.org", roles: ["user"],
        groups: [{ id: "g1", name: "hr" }] } });
    }
    // The system grant reads what the environment's token reads (ADR-0152).
    if (req.headers.authorization !== "Bearer " + process.env.ENGINE_TOKEN && !(system.grant && system.access.has(bearer))) {
      res.statusCode = 401;
      return res.end();
    }
    res.setHeader("Content-Type", "application/json");
    if (req.url === "/api/v1/processes") {
      return res.end(JSON.stringify([...Array.from({ length: versions }, (_, i) => ({ key: 100 + i, processId: "order", name: "Order to cash", version: i + 1, deployedAt: 1761400000 + i })),
        { key: 7, processId: "approve", name: "Approve leave", version: 1, deployedAt: 1761300000 }]));
    }
    if (req.url === "/api/v1/forms") return res.end(JSON.stringify([{ id: "travel", name: "Travel request", projectId: "p1", savedAt: 1791795101 }]));
    // The open user tasks (ADR-0151): one of the process urlaub, one of a
    // process no rule names, and a public wizard's step, never linked.
    if (req.url.startsWith("/api/v1/tasks?")) return res.end(JSON.stringify({ truncated: false, items: openTasks }));
    const one = /^\/api\/v1\/tasks\/(\d+)$/.exec(path);
    if (one) {
      const task = openTasks.find((t) => String(t.key) === one[1]);
      return task ? res.end(JSON.stringify(task)) : json({ error: "no open task with that key" }, 404);
    }
    if (path === "/api/v1/events") {
      const after = Number(new URL(req.url, self).searchParams.get("after") || 0);
      return res.end(JSON.stringify({ events: facts.slice(after).map((f, i) => ({ specversion: "1.0", id: String(after + i + 1), type: f.type, data: f.data })),
        next: String(facts.length), more: false }));
    }
    if (req.url === "/api/v1/public-links") {
      return res.end(JSON.stringify([{ token: startLink, processId: "order", formId: "report", createdAt: 1 }, { token: wizardLink, processId: "approve", formId: "leave", createdAt: 2 }]));
    }
    if (req.url === "/api/v1/forms/travel") {
      return res.end(JSON.stringify({ id: "travel", name: "Travel request", savedAt: 1791795101, schema: { type: "default", id: "travel", components: [
        { type: "textfield", key: "destination", label: "Destination", validate: { required: true } },
        { type: "mailview", key: "mail", label: "The request mail" },
        { type: "button", action: "submit", label: "Send request" }] } }));
    }
    if (req.url === "/api/v1/decision-deployments") {
      return res.end(JSON.stringify(Array.from({ length: decided }, (_, i) => [
        { key: 200 + i, decisionId: "Bonität", version: i + 1, modelName: "Credit", deployedAt: 1791000000 + i, current: i === decided - 1 },
        { key: 200 + i, decisionId: "Kreditentscheid", version: i + 1, modelName: "Credit", deployedAt: 1791000000 + i, current: i === decided - 1 }]).flat()));
    }
    if (req.url === "/api/v1/architectures") {
      return res.end(JSON.stringify({ applications: !reached ? [] : [{ applicationId: "c46e-bestell", application: "Bestellwesen",
        releases: Array.from({ length: releases }, (_, i) => ({ version: releases - i, releaseId: "rel-" + (releases - i), publishedAt: 1793094979 + releases - i,
          takenAt: 1793094979 + releases - i, recorded: releases - i === 1 ? ["application", "technology"] : ["strategy", "business", "application", "data", "technology"] })) }] }));
    }
    const a = /^\/api\/v1\/applications\/c46e-bestell\/releases\/(\d+)\/architecture\.embed\.svg(?:\?layers=([a-z,%2C]*))?$/.exec(req.url);
    if (a && reached && Number(a[1]) >= 1 && Number(a[1]) <= releases) {
      res.setHeader("Content-Type", "image/svg+xml; charset=utf-8");
      res.setHeader("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox");
      return res.end(sketchPicture(a[1], decodeURIComponent(a[2] || "")));
    }
    const d = /^\/api\/v1\/decision-deployments\/(\d+)\/xml$/.exec(req.url);
    if (d) {
      res.setHeader("Content-Type", "application/xml; charset=utf-8");
      return res.end(decisionModel(Number(d[1]) - 199));
    }
    const m = /^\/api\/v1\/processes\/(\d+)\/(xml|runtime)$/.exec(req.url);
    if (m && m[2] === "xml" && m[1] === "7") {
      return res.end(`<definitions xmlns:atlas="https://atlas.example/bpmn"><process id="approve"><startEvent id="s"/><subProcess id="w" atlas:wizard="public"/></process></definitions>`);
    }
    if (m && m[2] === "xml") return res.end(processModel(Number(m[1]) - 99));
    if (m) {
      return res.end(JSON.stringify({ instances: 3, finished: 12, tokens: 3, incidentTotal: 1, incidentCountsExact: true,
        elements: [{ elementId: "start", tokens: 0, visits: 15, incidents: 0, terminated: 0 }, { elementId: "check", tokens: 3, visits: 15, incidents: 1, terminated: 0 }],
        incidents: [{ elementId: "check", processInstanceKey: 4711, message: "customer Paul Muster has no address" }] }));
    }
    res.statusCode = 404;
    res.end("{}");
  });
  server.listen(0, "127.0.0.1");
  server.deploy = () => { versions++; };
  server.decide = () => { decided++; };
  server.release = () => { releases++; };
  server.reach = (on) => { reached = on; };
  server.starts = starts;
  server.grants = grants;
  server.system = system;
  // A task opens at the engine, or is cancelled there, and the feed says so.
  server.openTask = (task) => { openTasks.push(task); fact("created", task); };
  server.cancelTask = (key) => {
    const task = openTasks.find((t) => t.key === key);
    openTasks.splice(openTasks.indexOf(task), 1);
    fact("cancelled", task);
  };
  return server;
}

// feedSource answers a list in the connectors' own feed format, with one
// entry and two further values (ADR-0127).
function feedSource() {
  const server = require("http").createServer((req, res) => {
    // Its API description, for the OpenAPI connector (ADR-0130).
    if (req.url === "/openapi.yaml") {
      res.setHeader("Content-Type", "application/yaml");
      res.end(["openapi: 3.0.3", "info: {title: Feed}", "paths:", "  /entries:", "    get:", "      summary: The entries",
        "      responses:", "        200:", "          content:", "            application/json:", "              schema:",
        "                type: object", "                properties:", "                  next: {type: string}",
        "                  entries:", "                    type: array", "                    items:", "                      type: object",
        "                      properties:", "                        id: {type: string}", "                        title: {type: string}",
        "                        url: {type: string, format: uri}", "                        text: {type: string}",
        "                        owner: {type: string}", "                        since: {type: string, format: date}",
        "  /entries/{id}:", "    get: {responses: {200: {description: one}}}",
        "  /paged:", "    get:", "      summary: The entries a page at a time",
        "      parameters:", "        - {in: query, name: page, schema: {type: integer, minimum: 1}}",
        "        - {in: query, name: size, schema: {type: integer, maximum: 2}}",
        "      responses:", "        200:", "          content:", "            application/json:", "              schema:",
        "                type: object", "                properties:", "                  total: {type: integer}",
        "                  items: {type: array, items: {type: object, properties: {id: {type: string}, name: {type: string}}}}",
        ""].join("\n"));
      return;
    }
    // Three entries; asked for what changed since a time, one (ADR-0140).
    if (new URL(req.url, "http://x").pathname === "/changes") {
      const since = new URL(req.url, "http://x").searchParams.get("since");
      const all = ["Alpha", "Beta", "Gamma"].map((title, i) => ({ id: "c" + (i + 1), title }));
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify({ entries: since && !Number.isNaN(Date.parse(since)) ? all.slice(1, 2) : all }));
      return;
    }
    // Three entries, two a page, by a page number (ADR-0135).
    const asked = new URL(req.url, "http://x");
    if (asked.pathname === "/paged") {
      const page = Number(asked.searchParams.get("page") || 1), size = Math.min(Number(asked.searchParams.get("size") || 2), 2);
      const all = ["Erster", "Zweiter", "Dritter"].map((name, i) => ({ id: "p" + (i + 1), name }));
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify({ total: all.length, items: all.slice((page - 1) * size, page * size) }));
      return;
    }
    res.setHeader("Content-Type", "application/json");
    res.end(JSON.stringify({ entries: [{ id: "svc-1", title: "Adressdienst", url: "https://registry.example.org/svc-1",
      text: "Liefert die Adressen des Kantons.", owner: "Amt für Geoinformation", since: "2024-03-01" }], next: "" }));
  });
  server.listen(0, "127.0.0.1");
  return server;
}

// atlassianSource answers the wiki API of an Atlassian Cloud site, with
// one space of two pages, to the account the server's
// environment names for the connector "acme" (ADR-0128).
function atlassianSource() {
  const server = require("http").createServer((req, res) => {
    const [user, pass] = Buffer.from((req.headers.authorization || "").replace(/^Basic /, ""), "base64").toString().split(":");
    if (user !== "e2e@acme.example" || pass !== "e2e-atlassian-token") {
      res.statusCode = 401;
      res.end("unauthorized");
      return;
    }
    const path = new URL(req.url, "http://x").pathname;
    const page = (id, title, parent) => ({ id, title, version: { number: 1 }, body: { storage: { value: `<p>${title} of the engineers.</p>` } },
      ...(parent ? { parentId: parent, parentType: "page" } : {}) });
    res.setHeader("Content-Type", "application/json");
    if (path === "/wiki/api/v2/spaces") res.end(JSON.stringify({ results: [{ id: "7", key: "ENG", name: "Engineering" }] }));
    else if (path === "/wiki/api/v2/pages") res.end(JSON.stringify({ results: [page("1", "Handbook", ""), page("2", "On call", "1")] }));
    // What was said below the handbook and attached to it, and its versions
    // (ADR-0280).
    else if (path === "/wiki/api/v2/pages/1/footer-comments") res.end(JSON.stringify({ results: [{ id: "c1", version: { createdAt: "2026-10-02T08:00:00.000Z", authorId: "acc-anna" }, body: { storage: { value: "<p>Please add the on-call rota.</p>" } } }] }));
    else if (path === "/wiki/api/v2/pages/1/attachments") res.end(JSON.stringify({ results: [{ id: "att1", title: "rota.csv", fileSize: 9, downloadLink: "/download/attachments/1/rota.csv" }] }));
    else if (path === "/wiki/api/v2/pages/1/versions") res.end(JSON.stringify({ results: [{ number: 1, createdAt: "2026-10-01T12:00:00.000Z", authorId: "acc-anna", message: "First" }] }));
    else if (path === "/wiki/download/attachments/1/rota.csv") { res.setHeader("Content-Type", "text/csv"); res.end("mon,anna\n"); }
    else if (path.startsWith("/wiki/api/v2/pages/")) res.end(JSON.stringify({ results: [] }));
    else if (path.startsWith("/wiki/rest/api/content/")) res.end(JSON.stringify({ restrictions: { user: { results: [] }, group: { results: [] } } }));
    else {
      res.statusCode = 404;
      res.end("{}");
    }
  });
  server.listen(0, "127.0.0.1");
  return server;
}

// gitSource answers as a Gitea instance holding one repository, o/r,
// whose folder docs has an index file and one page (ADR-0138).
function gitSource() {
  const commit = "1".repeat(40);
  const files = { "docs/index.md": "# Handbook\n\nRead [the first page](a.md).", "docs/a.md": "# First page\n\nWritten in the *repository*." };
  const server = require("http").createServer((req, res) => {
    const url = new URL(req.url, "http://localhost");
    const api = "/api/v1/repos/o/r";
    res.setHeader("Content-Type", "application/json");
    if (url.pathname === api + "/commits") return res.end(JSON.stringify(url.searchParams.get("sha") === "main" ? [{ sha: commit }] : []));
    if (url.pathname === api + "/git/trees/" + commit) {
      return res.end(JSON.stringify({ tree: Object.keys(files).map((path) => ({ path, type: "blob", sha: "" })), total_count: 2 }));
    }
    const name = url.pathname.slice((api + "/raw/").length);
    if (url.pathname.startsWith(api + "/raw/") && files[name]) {
      res.setHeader("Content-Type", "text/plain");
      return res.end(files[name]);
    }
    res.statusCode = 404;
    res.end("{}");
  });
  server.listen(0, "127.0.0.1");
  return server;
}

// webSource serves pages of the web for the web link steps (ADR-0208): a
// story that names itself, its picture and its text, with a description
// a step changes. The server reads it only with OT_LINK_PREVIEWS=on and
// OT_LINK_PREVIEWS_ALLOW_PRIVATE=on, as it is local.
function webSource() {
  // A 1×1 PNG.
  const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", "base64");
  const web = { description: "What it is about", url: "" };
  const server = require("http").createServer((req, res) => {
    if (req.url === "/card.png") {
      res.writeHead(200, { "Content-Type": "image/png" });
      return res.end(png);
    }
    res.writeHead(200, { "Content-Type": "text/html; charset=utf-8" });
    res.end(`<!doctype html><html><head><title>The story</title><meta property="og:site_name" content="Example News">
<meta property="og:description" content="${web.description}"><meta property="og:image" content="/card.png">
<script>window.parent && alert("never runs")</script></head>
<body><nav>Menu</nav><article><h2>Part one</h2><p>Some <b>words</b>.</p><p><img src=x onerror="alert('xss')">Safe.</p></article></body></html>`);
  });
  server.listen(0, "127.0.0.1");
  server.on("listening", () => { web.url = "http://127.0.0.1:" + server.address().port; });
  web.close = () => server.close();
  return web;
}

(async () => {
  const sink = mailSink(process.env.SMTP_SINK_PORT);
  const web = webSource();
  const atlassian = atlassianSource();
  const ckan = ckanSource();
  const engine = engineSource();
  const feed = feedSource();
  const repo = gitSource();
  // A simulated microphone, allowed without asking, records sound into
  // an item's files (ADR-0219).
  const browser = await chromium.launch({ ...(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {}),
    args: ["--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream"] });
  const page = await browser.newPage();
  await page.addInitScript(recordLiveStatus);
  const problems = [];
  page.on("pageerror", (e) => problems.push("page error: " + e.message));
  // A step that provokes an error on purpose names it here while it runs.
  let expectedConsole = null;
  // dmn-js places its bpmn.io watermark with two style attributes, which
  // the UI's policy drops and style.css puts back (ADR-0144); the browser
  // reports each drop, naming the value by its hash. These two values, and
  // no other inline style, are expected.
  const watermarkStyles = /'sha256-(r3vOsuepBDg6tz\/cOusiNJ9Y4Lp9hGQTT7pzDks1Xxc=|CA\/eh4\+2R0J7cEQ14gBMtx834RIOjzMUqCM\+evtrkp4=)'/;
  // Excalidraw listens for unload only to call its blur handler, which it
  // also registers for blur; Chromium no longer admits unload listeners
  // and reports each refusal. Those from the vendored Excalidraw, and no
  // others, are expected.
  const unloadRefused = (m) => /Permissions policy violation: unload is not allowed/.test(m.text()) && /\/vendor\/excalidraw/.test(m.location()?.url || "");
  page.on("console", (m) => { if (m.type() === "error" && !/status of 401/.test(m.text()) && !watermarkStyles.test(m.text()) && !unloadRefused(m) && !(expectedConsole && expectedConsole.test(m.text()))) problems.push("console: " + m.text() + (m.location()?.url ? " (" + m.location().url + ")" : "")); });
  // A step that expects a confirmation or prompt sets its answer first:
  // true accepts, a string is typed in; any other dialog is a problem.
  let answer = null;
  page.on("dialog", async (d) => {
    if (answer !== null) {
      const a = answer;
      answer = null;
      await (a === true ? d.accept() : d.accept(a));
      return;
    }
    problems.push("dialog: " + d.message());
    await d.dismiss();
  });
  // The app asks its own questions in dialogs of its own; they are
  // answered the same way.
  await watchDialogs(page, (message) => {
    if (answer !== null) {
      const a = answer;
      answer = null;
      return a;
    }
    problems.push("dialog: " + message);
    return false;
  });
  // The step running now, named in the report of a failure.
  let current = "";
  // smallForTouch runs in a page: the buttons, fields, tabs and segments in
  // sight that are lower than 44px, and the fields whose text is smaller
  // than 16px. Round help buttons and links in the form of a button are
  // left out: their area is widened around them.
  const smallForTouch = () => {
    const out = new Set();
    const name = (el) => el.tagName.toLowerCase() + (el.id ? "#" + el.id : "") + (typeof el.className === "string" && el.className ? "." + el.className.trim().split(/\s+/).join(".") : "");
    for (const el of document.querySelectorAll("button:not(.link, .info-btn), .button, select, textarea, input:not([type=checkbox], [type=radio], [type=range], [type=color], [type=file], [type=hidden]), .tabs .tab, .segmented .segment, .subnav a")) {
      const r = el.getBoundingClientRect();
      if (r.width <= 1 || r.height <= 1 || el.offsetParent === null || getComputedStyle(el).visibility === "hidden") continue;
      if (r.height < 43.5) out.add(`${name(el)} is ${Math.round(r.height)}px high`);
      if (/^(INPUT|SELECT|TEXTAREA)$/.test(el.tagName) && parseFloat(getComputedStyle(el).fontSize) < 16) out.add(`${name(el)} has text of ${getComputedStyle(el).fontSize}`);
    }
    return [...out];
  };
  const step = (name) => {
    current = name;
    console.log("·", name);
  };
  // painted waits until the browser has drawn what the page just changed.
  // Chrome moves the caret by the layout it has drawn: an arrow key a few
  // milliseconds after the editor rebuilt a block is sometimes lost, which
  // no person typing can provoke.
  const painted = (p) => p.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));

  try {
    step("login form: help for a forgotten password and an account is always offered");
    await page.goto(base + "/");
    await page.waitForSelector("#forgot-open");
    await page.click("#signup-open"); // requests are off until an administrator allows them
    await page.waitForSelector("#signup-closed");
    await page.click("#login-card button:has-text('Back to sign-in')");

    step("login form, wrong password");
    await page.fill("#login [name=username]", "admin");
    await page.fill("#login [name=password]", "wrong password!");
    await page.click("#login button[type=submit]");
    await page.waitForSelector("#login .error");

    step("log in");
    await page.fill("#login [name=password]", adminPassword);
    await page.click("#login button[type=submit]");
    await page.waitForSelector("text=No rooms yet");

    step("start page: a greeting, quick access and the spaces as tiles");
    await page.waitForSelector("#welcome h1:has-text('admin')");
    await page.waitForSelector("#welcome img.welcome-art");
    await page.waitForSelector("#welcome #home-version:has-text('Version')");
    check(await page.locator(".home-tiles a").count() === 10, "ten quick accesses, the rooms, one's day, one's notes, the conversations, the starmap and the whiteboards among them");
    check(await page.getAttribute("#home-whiteboards", "href") === "#/whiteboards", "a quick access leads to the whiteboards (ADR-0169)");
    check(await page.locator(".home-tiles a .module-icon svg").count() === 10, "each quick access wears the symbol of its module on the station");
    const tileTips = await page.locator(".home-tiles a").evaluateAll((tiles) => tiles.map((a) => a.title));
    check(tileTips.length === 10 && tileTips.every((tip) => tip.length > 40 && !tip.startsWith("home.")) && new Set(tileTips).size === 10,
      "each quick access says on hover what it offers, in a text of its own");
    // The starmap comes first, the rooms follow it.
    check(await page.getAttribute(".home-tiles a:first-child", "id") === "home-starmap" && await page.getAttribute("#home-starmap", "href") === "#/starmap"
      && await page.locator("#home-starmap .module-icon.module-starmap").count() === 1, "the starmap is the first quick access, with its module's symbol");
    check(await page.getAttribute(".home-tiles a:nth-child(2)", "id") === "home-spaces" && await page.getAttribute("#home-spaces", "href") === "#/spaces"
      && await page.locator("#home-spaces .module-icon.module-spaces").count() === 1, "the rooms are the second quick access, with their module's symbol");
    // My journal and one's notes close the tiles: today's daily note, its
    // date and its day of the month on the calendar sheet (ADR-0205), and
    // one's notes beside it (ADR-0113).
    check(await page.getAttribute(".home-tiles a:nth-last-child(2)", "id") === "home-today" && await page.getAttribute("#home-today", "href") === "#/journal"
      && (await page.textContent("#home-today")).includes("My journal")
      && (await page.textContent("#home-today .module-icon.module-day svg text")) === String(new Date().getDate()), "my journal is the last but one quick access and leads to today's daily note");
    check(await page.getAttribute(".home-tiles a:last-child", "id") === "home-my-notes" && await page.getAttribute("#home-my-notes", "href") === "#/my-notes",
      "my notes are the last quick access, right beside the journal");
    await page.click("#home-spaces");
    await page.waitForSelector("h1:text-is('Rooms')");
    check(page.url().endsWith("#/spaces") && await page.locator("#create-space").count() === 1, "the rooms tile leads to the overview of rooms, the first one made there: " + page.url());
    await page.goBack();
    await page.waitForSelector("#home-spaces");
    await page.click("#home-starmap");
    await page.waitForSelector("h1:has-text('Starmap')");
    check(page.url().endsWith("#/starmap"), "the starmap tile leads to the starmap: " + page.url());
    await page.goBack();
    await page.waitForSelector("#home-starmap");

    step("the footer names the running version");
    await page.waitForSelector("footer.footer:has-text('Orbithek')");

    step("header: the language and the light or dark look switch from every page (ADR-0095)");
    await page.click("#lang-toggle [data-lang=de]");
    await page.waitForFunction(() => document.documentElement.lang === "de");
    check((await page.evaluate(async () => (await (await fetch("/api/me")).json()).language)) === "de", "the language switched in the header is saved with the account");
    await page.click("#lang-toggle [data-lang=en]");
    await page.waitForFunction(() => document.documentElement.lang === "en" && document.querySelector("#lang-toggle [data-lang=en]").getAttribute("aria-pressed") === "true");
    const look = await page.evaluate(() => document.documentElement.dataset.theme);
    await page.click("#theme-toggle");
    await page.waitForFunction((was) => document.documentElement.dataset.theme !== was, look);
    await page.waitForFunction((dark) => (getComputedStyle(document.documentElement).getPropertyValue("--bg").trim() === "#0e1014") === dark, look === "light");
    await page.click("#theme-toggle");
    await page.waitForFunction((was) => document.documentElement.dataset.theme === was, look);

    step("account: the cockpit is a personal look, dark-surfaced, and the bulb leads back to light (ADR-0156)");
    await page.goto(base + "/#/account");
    await page.selectOption("#look-select", "cockpit");
    await page.waitForFunction(() => document.documentElement.dataset.look === "cockpit" && document.documentElement.dataset.theme === "dark");
    check((await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--accent").trim())) === "#31e1e6", "the cockpit paints in its cyan");
    await page.reload();
    await page.waitForFunction(() => document.documentElement.dataset.look === "cockpit");
    check(await page.evaluate(() => document.getElementById("dark-css").media !== "not all"), "the cockpit is drawn with the dark stylesheet from the first paint");
    await page.click("#theme-toggle");
    await page.waitForFunction(() => !document.documentElement.dataset.look && document.documentElement.dataset.theme === "light");
    await page.evaluate(() => localStorage.removeItem("ot.theme"));
    await page.reload();
    await page.waitForSelector("#welcome, #app h1");

    step("manual: the account menu opens the user manual, with its contents, in English and German (ADR-0183)");
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/manual']");
    await page.waitForSelector("#manual .pm-toc li");
    check(await page.locator("#manual h1").first().textContent() === "Orbithek user manual", "the manual opens in the UI's language");
    await page.click("#manual-languages a[href='#/manual?lang=de']");
    await page.waitForSelector("#manual[lang=de] .pm-toc li");
    check(await page.locator("#manual h1").first().textContent() === "Orbithek-Benutzerhandbuch", "the German manual is a click away");
    check(await page.locator("#manual .ProseMirror[contenteditable=true]").count() === 0, "the manual is read, not edited");
    // Pictures of the UI, and a help link opening the chapter of its place
    // (ADR-0253).
    check(await page.locator("#manual .pm-image img[src^='/assets/manual/img/']").count() > 5, "the manual shows pictures of the UI");
    await page.goto(base + "/#/roadmap");
    await page.waitForSelector(".page-head .help-link[data-section=roadmap]");
    await page.click(".page-head .help-link[data-section=roadmap]");
    await page.waitForSelector("#manual .manual-target");
    check(await page.evaluate(() => location.hash) === "#/manual?section=roadmap" && (await page.textContent("#manual .manual-target")).trim() === "Roadmap and Gantt chart",
      "the roadmap's help link opens the manual at the roadmap's chapter");
    await page.goto(base + "/#/");
    await page.waitForSelector("#welcome, #app h1");

    step("administration: space, type, user, role");
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/admin']");
    await page.fill("#new-space [name=key]", "PLAT");
    await page.fill("#new-space [name=name]", "Platform");
    await page.click("#new-space button[type=submit]");
    await page.waitForSelector("#grant option[value=PLAT]", { state: "attached" });
    // A type is defined in the type editor (ADR-0201); hand-written JSON
    // stays in it, folded away, and is applied to the form.
    await page.click("#new-type");
    await page.click("#type-editor details.type-json summary");
    // Opening the fold writes the form's definition into the field when its
    // toggle event comes, which is after the click; fill it only then.
    await page.waitForFunction(() => document.querySelector("#type-json")?.value.trim().startsWith("{"));
    await page.fill("#type-json", JSON.stringify({
      name: "task", body: true,
      fields: [{ name: "priority", kind: "enum", required: true, values: ["low", "high"] }, { name: "estimate", kind: "number" }],
      workflow: { initial: "open", states: ["open", "done"], transitions: [{ name: "finish", from: ["open"], to: "done" }] },
    }));
    await page.click("#type-json-apply");
    check(await page.inputValue("#type-name") === "task" && await page.locator("#type-editor .type-field").count() === 2,
      "JSON applied to the form fills the name and the fields");
    await page.click("#type-save");
    await page.waitForSelector("text=task v1");
    // A type nothing uses is removed (ADR-0094).
    await page.click("#new-type");
    await page.fill("#type-name", "scratch");
    await page.click("#type-save");
    await page.waitForSelector("text=scratch v1");
    answer = true;
    await page.click("#types tr:has-text('scratch v1') button:has-text('Remove')");
    await page.waitForSelector("text=scratch v1", { state: "detached" });
    check(!(await page.evaluate(async () => (await (await fetch("/api/types")).json()).types.some((ty) => ty.name === "scratch"))),
      "a removed type is no longer listed");
    await page.fill("#new-user [name=username]", "bert");
    await page.fill("#new-user [name=password]", "bert's password");
    await page.click("#new-user button[type=submit]");
    await page.waitForSelector("#grant option:has-text('bert')", { state: "attached" });
    await page.selectOption("#grant [name=user]", { label: "bert" });
    await page.selectOption("#grant [name=role]", "editor");
    await page.click("#grant button[type=submit]");
    await page.waitForSelector("#grant >> text=Granted.");
    await page.waitForSelector("td:has-text('role.grant')", { state: "attached" }).catch(() => {});
    // A reset link to hand over is shown once, and stays until it is read:
    // the page is not drawn again over it.
    await page.click("button[aria-label='Make a reset link for bert']");
    await page.waitForSelector("#reset-handed code");
    await page.waitForTimeout(500);
    check((await page.locator("#reset-handed code").textContent().catch(() => "") || "").includes("/#/reset/"),
      "a reset link handed out stays on the page");

    step("direct messages: a conversation with bert is opened, a message written, changed and reacted to, and its retention is set in the administration (ADR-0302)");
    await page.goto(base + "/#/conversations");
    await page.click("#conv-new");
    await page.fill("#conv-person", "ber");
    await page.click("#conv-found button:has-text('bert')");
    await page.click("#conv-open");
    await page.fill("#conv-composer", "Hello bert");
    await page.press("#conv-composer", "Enter");
    await page.waitForSelector(".conv-message.own .conv-text:has-text('Hello bert')");
    await page.hover(".conv-message.own");
    await page.click(".conv-message.own .conv-edit-button");
    await page.fill(".conv-edit", "Hello again, bert");
    await page.press(".conv-edit", "Enter");
    await page.waitForSelector(".conv-message.own .conv-edited");
    await page.click(".conv-message.own .conv-add-reaction");
    await page.click(".conv-message.own .conv-palette button >> nth=0");
    await page.waitForSelector(".conv-message.own .conv-reaction.mine");
    check(await page.locator("#conv-list .conv-row:has-text('bert')").count() === 1, "the conversation with bert is listed");
    await page.goto(base + "/#/admin?section=conversations");
    await page.waitForSelector("#conv-retention-preview:has-text('kept for good')");

    step("administration: the storage shows how full it is and what takes the space; its thresholds warn on the start page (ADR-0150)");
    await page.waitForSelector("#storage-level");
    await page.waitForSelector("#storage-parts td:text-is('Event log (texts, history)')");
    check(await page.inputValue("#storage-thresholds [name=warnPercent]") === "15", "the default warning is 15 %");
    // The test machine's own level, which the defaults bring back.
    const storageLevel = await page.$eval("#storage-level", (e) => [...e.classList].find((c) => c.startsWith("storage-") && c !== "storage-level"));
    // A warning at 50 % or 1 TB free is reached on any test machine.
    await page.fill("#storage-thresholds [name=warnPercent]", "50");
    await page.fill("#storage-thresholds [name=warnMB]", "1048576");
    await page.click("#storage-thresholds button[type=submit]");
    await page.waitForSelector("#storage-level:not(.storage-ok)");
    await page.click("a.brand");
    await page.waitForSelector("#home-storage");
    await page.click("#home-storage");
    await page.waitForSelector("#storage-thresholds");
    await page.fill("#storage-thresholds [name=warnPercent]", "15");
    await page.fill("#storage-thresholds [name=warnMB]", "5120");
    await page.click("#storage-thresholds button[type=submit]");
    await page.waitForSelector("#admin-storage .status .notice");
    await page.waitForSelector(`#storage-level.${storageLevel}`);

    step("administration: an encrypted backup downloads");
    await page.fill("#backup [name=passphrase]", "a long backup passphrase");
    await page.fill("#backup [name=repeat]", "a long backup passphrase");
    const [download] = await Promise.all([page.waitForEvent("download"), page.click("#backup button[type=submit]")]);
    check(/^orbithek-.*\.orbithek$/.test(download.suggestedFilename()), "the backup is named " + download.suggestedFilename());
    const saved = require("fs").readFileSync(await download.path());
    check(saved.subarray(0, 8).toString() === "WWBBBAK1", "the download is an encrypted backup");
    if (process.env.BACKUP_OUT) require("fs").writeFileSync(process.env.BACKUP_OUT, saved);

    if (process.env.AUTOBACKUP_DIR) {
      step("administration: an automatic backup goes to its destination (ADR-0073)");
      await page.waitForSelector("#autobackup-settings");
      await page.fill("#autobackup-destination", process.env.AUTOBACKUP_DIR);
      await page.fill("#autobackup-settings [name=keep]", "2");
      await page.click("#autobackup-settings button[type=submit]");
      await page.waitForSelector("#autobackup-settings >> text=Saved");
      await page.click("#autobackup-check-button");
      await page.waitForSelector("#autobackup-check >> text=The destination works");
      await page.click("#autobackup-run-full");
      await page.waitForSelector("#autobackup-history td:has-text('succeeded')");
      await page.waitForSelector("#autobackup-versions tbody tr");
      const stored = require("fs").readdirSync(process.env.AUTOBACKUP_DIR);
      check(stored.length === 1 && /-000-full\.orbithek$/.test(stored[0]), "the destination holds one full backup: " + stored.join(", "));
    }

    step("create an item with a hostile title");
    await page.click("a.brand");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.fill("#new-item [name=title]", hostile);
    await page.selectOption("#new-item [name='p:priority']", "high");
    await page.fill("#new-item [name='p:estimate']", "3");
    await page.click("#new-item button[type=submit]");
    await page.waitForSelector("#title");
    check(await page.inputValue("#title [name=title]") === hostile, "the title shows as typed");
    check(page.url().endsWith("#/item/PLAT-1?edit"), "the item is addressed by key, and a new one opens for writing");
    await page.waitForSelector("#watch[aria-pressed='true'][aria-label='Stop watching']"); // its creator watches it

    step("edit property, transition");
    await page.fill("[name='p:estimate']", "2.5");
    await page.press("[name='p:estimate']", "Tab"); // a field is saved as it changes
    await page.waitForSelector("tr[data-field=estimate] .saved");
    await page.reload();
    await page.waitForSelector("text=version 2");
    // The status leads the details: the state as a badge, each transition
    // from it a button named by it with its target (ADR-0132).
    await page.waitForSelector("#item-status .state-now:text-is('open')");
    await page.waitForSelector("#item-status button[data-transition=finish] .state-move-to:text-is('→ done')");
    await page.click("#item-status button[data-transition=finish]");
    await page.waitForSelector("text=state: done");
    await page.waitForSelector("#item-status .state-now.finished:text-is('done')");

    step("comments: add one with markup, which shows as text, then edit it");
    await page.fill("#add-comment [name=text]", hostile);
    await page.click("#add-comment button[type=submit]");
    await page.waitForSelector("#comments h2:has-text('Comments (1)')");
    check((await page.textContent(".comment-text")) === hostile, "the comment shows as typed");
    await page.click(".comment button:has-text('Edit')");
    await page.fill(".comment [name=text]", "Patched on the staging hosts.");
    await page.click(".comment button:has-text('Save comment')");
    await page.waitForSelector(".comment-text:has-text('Patched on the staging hosts.')");
    check((await page.textContent(".comment .muted")).includes("you") && (await page.textContent(".comment .muted")).includes("edited"), "own, edited comment");

    step("storage: from the critical level on nothing new is made; the banner says so, creating is paused, editing goes on (ADR-0163)");
    {
      const thresholds = (th) => page.evaluate(async (th) => (await fetch("/api/settings/storage", { method: "PUT",
        headers: { "Content-Type": "application/json" }, body: JSON.stringify(th) })).json(), th);
      const kept = await page.evaluate(async () => (await (await fetch("/api/storage")).json()).thresholds);
      // Critical at 50 % or 1 TB free is reached on any test machine.
      const raised = await thresholds({ warnPercent: 50, warnMB: 1048576, criticalPercent: 50, criticalMB: 1048576 });
      check(raised.level === "critical", "the raised thresholds make the storage critical: " + raised.level);
      check((await page.evaluate(async () => (await (await fetch("/api/status")).json()).storage)) === "critical", "the status tells the level");
      await page.goto(base + "/#/");
      await page.waitForSelector("#storage-banner.storage-critical:has-text('new entries are paused')");
      await page.waitForSelector("#nav-new[disabled][data-paused]");
      check((await page.getAttribute("#nav-new", "title")).includes("almost full"), "the paused button says why");
      expectedConsole = /status of 507/; // the creation is refused
      const made = await page.evaluate(async () => {
        const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ space: "PLAT", type: "task", title: "One more", properties: { priority: "low" } }) });
        return [r.status, (await r.json()).error];
      });
      check(made[0] === 507 && made[1].includes("no new pages, tasks or rooms can be created"), "creating is refused: " + made);
      expectedConsole = null;
      await page.goto(base + "/#/item/PLAT-1");
      await page.waitForSelector("#item-new-child[data-paused][aria-disabled=true]");
      await page.fill("[name='p:estimate']", "4");
      await page.press("[name='p:estimate']", "Tab");
      await page.waitForSelector("tr[data-field=estimate] .saved");
      await thresholds(kept);
      await page.goto(base + "/#/");
      await page.waitForSelector("#nav-new:not([disabled]):not([data-paused])");
      check(await page.locator("#storage-banner").count() === 0, "with room again, the banner goes");
      await page.goto(base + "/#/item/PLAT-1");
      await page.waitForSelector("#item-status");
    }

    step("comment overview: one's own comments, across pages, newest first");
    await page.evaluate(async () => fetch("/api/items/PLAT-1/comments", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ text: "@bert please verify on production" }) }));
    await page.click("#app-switcher");
    await page.click("#drawer-apps a:has-text('Comments')");
    await page.waitForSelector("#comment-feed li:first-child:has-text('@bert please verify')");
    await page.click("#comments-tab-mine");
    await page.waitForSelector("#comment-feed li:has-text('Patched on the staging hosts.') .why-mine");
    await page.click("#comments-tab-mentions");
    await page.waitForSelector("#comment-feed-empty");
    await page.goto(base + "/#/item/PLAT-1");

    step("rich text: a second item with formatting, a list, a mention and an embed");
    await page.click("a:has-text('PLAT')");
    await page.fill("#new-item [name=title]", "Runbook");
    await page.selectOption("#new-item [name='p:priority']", "low");
    await page.click("#new-item button[type=submit]");
    await page.waitForSelector(".ProseMirror");
    const editor = page.locator(".ProseMirror");
    await editor.click();
    await page.keyboard.type("Steps");
    await page.selectOption(".pm-toolbar select", "heading:2");
    // A heading takes a text colour and a size, as a paragraph does (ADR-0238).
    await page.waitForFunction(() => !document.querySelector("#pm-text-colour").disabled && !document.querySelector("#pm-text-size").disabled);
    await page.keyboard.press("End");
    await page.keyboard.press("Enter");
    await page.keyboard.type("- first item");
    await page.keyboard.press("Enter");
    await page.keyboard.type("second item");
    await page.keyboard.press("Enter");
    await page.keyboard.press("Enter"); // an empty item ends the list
    // The block kind shows the block the cursor is in, so choosing the kind
    // last chosen elsewhere applies at once (a choice that shows it already
    // would not change).
    check(await page.inputValue(".pm-toolbar select") === "paragraph", "the block kind follows the cursor into a paragraph");
    await painted(page); // the empty item just became a paragraph
    await page.keyboard.press("ArrowUp");
    await page.waitForFunction(() => document.querySelector(".pm-toolbar select").value === "bullet"); // and into a list item
    await page.keyboard.press("ArrowDown");
    await page.waitForFunction(() => document.querySelector(".pm-toolbar select").value === "paragraph");
    // While editing, the toolbar stays below the top bar as the text scrolls.
    check(await page.$eval(".pm-toolbar:not(.pm-readbar)", (e) => getComputedStyle(e).position) === "sticky", "the toolbar stays in view while editing");
    await page.keyboard.press("Control+b");
    await page.keyboard.type("Bold");
    await page.keyboard.press("Control+b");
    // A paragraph's text takes a colour: chosen at the cursor, it colours
    // what is typed next (ADR-0238).
    await page.selectOption("#pm-text-colour", "teal");
    await page.keyboard.type(" Teal");
    await page.selectOption("#pm-text-colour", "");
    await page.waitForSelector(".ProseMirror p .pm-text-teal:text-is(' Teal')");
    await page.keyboard.type(" <script>alert('body')</script> see ");
    // Links, "@" and embedding work as in a word processor (ADR-0096).
    await page.keyboard.type("https://example.com/docs ");
    await page.waitForSelector(".ProseMirror a[href^='https://example.com/docs']");
    await page.keyboard.press("Control+k");
    await page.fill("dialog.pm-dialog [name=text]", "the guide");
    await page.fill("dialog.pm-dialog [name=address]", "www.example.org");
    await page.click("dialog.pm-dialog button[type=submit]");
    await page.waitForSelector(".ProseMirror a[href^='https://www.example.org']:has-text('the guide')");
    await page.keyboard.press("ArrowLeft");
    await page.waitForSelector("#pm-link-bubble:not([hidden]) >> text=https://www.example.org");
    await page.keyboard.press("End");
    await page.keyboard.type(" @PLAT-1");
    await page.waitForSelector("#pm-at:not([hidden]) .pm-at-option:has-text('PLAT-1')");
    await page.keyboard.press("Enter");
    await page.waitForSelector(".ProseMirror .pm-mention");
    await page.selectOption(".pm-toolbar select[aria-label='Insert…']", "embed");
    await page.fill("dialog.pm-dialog [name=q]", "PLAT-1");
    await page.click("dialog.pm-dialog .pm-result[data-key='PLAT-1']");
    await page.waitForSelector(".ProseMirror .pm-embed");
    // A video plays in the text (ADR-0097).
    await page.setInputFiles(".pm-toolbar input[type=file][accept^='video']", { name: "clip.mp4", mimeType: "video/mp4",
      buffer: Buffer.concat([Buffer.from("00000018667479706d70343200000000", "hex"), Buffer.from("mp42isom"), Buffer.alloc(4000, 9)]) });
    await page.waitForSelector(".ProseMirror figure.pm-video video[controls][src*='/attachments/']");
    await page.click("#details h2"); // leaving the editor releases its blocks, which saves them
    await page.waitForSelector(".live[data-pending='0']");

    step("the body survives a reload exactly");
    await page.reload();
    await page.waitForSelector(".ProseMirror h3");
    check((await page.textContent(".ProseMirror h3")) === "Steps", "heading level 2 renders as h3 under the title");
    check(await page.locator(".pm-bullet").count() === 2, "two bulleted items");
    check((await page.textContent(".ProseMirror strong")) === "Bold", "bold text");
    check((await page.textContent(".ProseMirror p .pm-text-teal")) === " Teal", "text in a colour");
    check((await page.textContent(".pm-mention")).startsWith("@") && (await page.getAttribute(".pm-mention", "href")).startsWith("#/item/"), "the mention");
    check(await page.locator(".ProseMirror a[href^='https://example.com/docs']").count() === 1, "the typed address stays a link");
    check((await page.textContent(".pm-embed .pm-embed-title")).includes("PLAT-1"), "the embed");
    await page.waitForSelector(".pm-embed .pm-embed-content[data-embedded='PLAT-1'] .pm-embed-meta");
    check((await page.textContent(".pm-embed .pm-embed-meta")).includes("task"), "the embed shows the item whole, not a link only (ADR-0106)");
    check((await editor.textContent()).includes("<script>alert('body')</script>"), "the script shows as text");
    check(await page.locator(".ProseMirror figure.pm-video video[controls]").count() === 1, "the video stays in the text");

    step("live: two people edit one body at once");
    const other = await browser.newPage();
    other.on("pageerror", (e) => problems.push("bert's page error: " + e.message));
    other.on("dialog", async (d) => { problems.push("bert's dialog: " + d.message()); await d.dismiss(); });
    await watchDialogs(other, (message) => { problems.push("bert's dialog: " + message); return false; });
    await other.goto(base + "/");
    await other.fill("#login [name=username]", "bert");
    await other.fill("#login [name=password]", "bert's password");
    await other.click("#login button[type=submit]");
    await other.waitForSelector("#account-button[aria-label='Account of bert']");
    await other.goto(base + "/#/item/PLAT-2?edit");
    await other.waitForSelector(".ProseMirror h3");
    // Who edits shows as faces beside the bell (ADR-0115).
    await page.waitForSelector("#live-editors .live-editor[title='bert is editing'] .avatar");
    // A list item a level down, as a pasted process description holds
    // them, stays free for the others: an edit elsewhere locked every such
    // item, for everyone else, before.
    await page.click(".ProseMirror .pm-bullet >> nth=1");
    // The editor reads the click's selection on selectionchange; a Tab
    // before it lands in the block the caret was in, or leaves the text.
    await page.waitForTimeout(300);
    await page.keyboard.press("Tab");
    await page.waitForSelector(".ProseMirror .pm-bullet[data-indent='1']");
    await other.waitForSelector(".ProseMirror .pm-bullet[data-indent='1']");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    await page.waitForSelector(".ProseMirror .pm-bullet[data-indent='1']:not(.pm-locked)");
    // admin types in the heading; bert sees it live, marked as held.
    await page.click(".ProseMirror h3");
    await page.keyboard.press("End");
    await page.keyboard.type(" now");
    await other.waitForSelector(".pm-locked[data-holder='admin'] >> text=Steps now");
    // bert cannot type into the held heading…
    await other.click(".ProseMirror h3");
    await other.keyboard.press("End");
    await other.keyboard.type("XYZ");
    check((await other.textContent(".ProseMirror h3")) === "Steps now", "a held block refuses others' typing");
    // …but can edit another block at the same time.
    await other.click(".ProseMirror .pm-bullet >> nth=0");
    await other.keyboard.press("End");
    await other.keyboard.type(" (bert)");
    await page.waitForSelector(".pm-locked[data-holder='bert'] >> text=first item (bert)");
    check(await page.locator(".pm-locked[data-holder='bert'][data-indent='1']").count() === 0, "an item bert did not change is not locked by bert");
    await page.click("#details h2");
    await other.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    await other.waitForSelector(".live[data-pending='0']");
    // A reader sees who edits, and what they save, without a reload; the
    // reader is no editor (ADR-0115).
    await other.goto(base + "/#/item/PLAT-2");
    await other.waitForSelector("#body.reading .ProseMirror h3");
    await other.waitForSelector("#live-editors .live-editor[title='admin is editing']");
    check(await page.locator("#live-editors .live-editor").count() === 0, "a reader is not shown as editing");
    // …but as reading, apart from those who edit (ADR-0311).
    await page.waitForSelector("#live-editors .live-reader[title='bert is reading'] .avatar");
    await page.click(".ProseMirror .pm-bullet >> nth=1");
    await page.keyboard.press("End");
    await page.keyboard.type(" (live)");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    await other.waitForSelector("#body.reading .pm-bullet >> text=second item (live)");
    await other.close();
    await page.reload();
    await page.waitForSelector(".ProseMirror h3");
    check((await page.textContent(".ProseMirror h3")) === "Steps now", "admin's change is saved");
    const bullet = await page.textContent(".pm-bullet >> nth=0");
    check(bullet === "first item (bert)", "bert's change is saved: " + bullet);
    const authors = await page.$$eval("table.history tr", (rows) => rows
      .filter((r) => r.dataset.fKind === "BodyCommitted").map((r) => r.children[1].textContent));
    // The history names a change in the reader's language, not as the log does.
    check(await page.$$eval("table.history tr[data-f-kind=BodyCommitted] td:nth-child(3)", (c) => c.length > 0 && c.every((x) => x.textContent === "Text edited")),
      "a change of the text is named for the reader");
    check(new Set(authors).size >= 2, "each person's change is a version in their name");
    check(authors.includes("bert") && authors.includes("you"), "the history names people, not IDs: " + authors.join(", "));

    step("the mention relates the items");
    await page.click(".pm-mention");
    // The runbook itself lists "mentions (from the body)", so wait for the
    // mentioned item's own page first.
    await page.waitForSelector("text=state: done");
    await page.waitForSelector("text=mentions (from the body)");

    step("start page: what was made or changed last is listed below the tiles, ten rows and more on request");
    const beforeRecent = await page.evaluate(() => location.hash);
    await page.click("#history-nav #nav-home");
    await page.waitForSelector("#home-recent .recent-list tbody tr");
    check(await page.evaluate(() => {
      const recent = document.getElementById("home-recent");
      return recent.previousElementSibling?.classList.contains("home-tiles") && (!document.getElementById("setup-types") || recent.nextElementSibling?.id === "setup-types");
    }), "the list stands right below the tiles, before the first steps with types");
    const recentKeys = await page.locator("#home-recent tbody tr").evaluateAll((rows) => rows.map((r) => r.dataset.key));
    check(recentKeys.includes("PLAT-1") && recentKeys.includes("PLAT-2") && recentKeys.length <= 10, "the items made so far are listed: " + recentKeys.join(", "));
    check(await page.locator("#home-recent tbody tr:has-text('Platform') a[href^='#/item/PLAT-']").count() === recentKeys.filter((k) => k.startsWith("PLAT-")).length,
      "each row names its room by name and leads to its item");
    check(await page.locator("#home-recent-more").count() === 0, "with fewer than eleven items nothing more is offered");
    // More than ten items, as a listing paged by the server answers them.
    const fakeItem = (n) => ({ id: "fake-" + n, key: "FAKE-" + n, title: "Fake " + n, type: "task", space: "PLAT", updated: new Date(Date.UTC(2026, 0, 30 - n)).toISOString() });
    await page.route("**/api/items?*", (r) => {
      const u = new URL(r.request().url());
      if (u.searchParams.get("query") !== "ORDER BY updated DESC") return r.continue();
      const first = !u.searchParams.get("after");
      check(u.searchParams.get("limit") === "10", "the list asks for ten rows at a time");
      const items = first ? Array.from({ length: 10 }, (_, i) => fakeItem(i + 1)) : [11, 12, 13].map(fakeItem);
      return r.fulfill({ contentType: "application/json", body: JSON.stringify({ total: { value: 13, exact: true }, items, ...(first ? { next: "fake-10" } : {}) }) });
    });
    await page.reload();
    await page.waitForSelector("#home-recent-more");
    check(await page.locator("#home-recent tbody tr").count() === 10, "ten rows are shown first");
    await page.click("#home-recent-more");
    await page.waitForSelector("#home-recent tbody tr[data-key='FAKE-13']");
    check(await page.locator("#home-recent tbody tr").count() === 13 && await page.locator("#home-recent-more").count() === 0,
      "Show more adds the next rows below the first, and goes when there are no more");
    // By me narrows the list to what one created or changed, asked by the
    // field contributor; the choice is kept in the browser.
    await page.route("**/api/items?*", (r) => {
      const u = new URL(r.request().url());
      if (u.searchParams.get("query") !== "contributor = currentUser() ORDER BY updated DESC") return r.fallback();
      return r.fulfill({ contentType: "application/json", body: JSON.stringify({ total: { value: 1, exact: true }, items: [fakeItem(42)] }) });
    });
    check(await page.getAttribute("#home-recent-all", "aria-pressed") === "true" && await page.getAttribute("#home-recent-mine", "aria-pressed") === "false",
      "the list starts with everyone's changes");
    await page.click("#home-recent-mine");
    await page.waitForSelector("#home-recent tbody tr[data-key='FAKE-42']");
    check(await page.locator("#home-recent tbody tr").count() === 1 && await page.getAttribute("#home-recent-mine", "aria-pressed") === "true",
      "By me lists only what one created or changed");
    await page.reload();
    await page.waitForSelector("#home-recent tbody tr[data-key='FAKE-42']");
    check(await page.getAttribute("#home-recent-mine", "aria-pressed") === "true", "the choice By me is kept after a reload");
    await page.click("#home-recent-all");
    await page.waitForSelector("#home-recent tbody tr[data-key='FAKE-1']");
    check(await page.evaluate(() => localStorage.getItem("ot.recent")) === "all", "All is chosen again and kept");
    await page.unroute("**/api/items?*");
    await page.evaluate((h) => { location.hash = h; }, beforeRecent);
    await page.waitForSelector("text=mentions (from the body)");

    step("a view opened from a scrolled one starts at the top; Back returns to where one was; the item beside keeps the place (ADR-0288)");
    // A low window, so that the start page scrolls.
    const tallSize = page.viewportSize();
    await page.setViewportSize({ width: tallSize.width, height: 360 });
    await page.click("#history-nav #nav-home");
    const recentLink = "#home-recent tbody tr[data-key='PLAT-1'] a[href^='#/item/PLAT-1']";
    await page.waitForSelector(recentLink);
    const leftAt = await page.evaluate((sel) => {
      document.querySelector(sel).scrollIntoView({ block: "end" });
      return window.scrollY;
    }, recentLink);
    check(leftAt >= 100, `the start page is scrolled down to the row of PLAT-1 (${leftAt}px)`);
    await page.click(recentLink);
    await page.waitForFunction(() => location.hash === "#/item/PLAT-1" && document.querySelector("h1.item-title"));
    await painted(page);
    check(await page.evaluate(() => window.scrollY === 0 && document.querySelector("h1.item-title").getBoundingClientRect().top >= 0),
      "the item starts at the top, its title in sight: " + await page.evaluate(() => window.scrollY) + "px down");
    await page.goBack();
    await page.waitForFunction(() => location.hash === "#/" && document.querySelector("#home-recent tbody tr"));
    await page.waitForFunction((y) => Math.abs(window.scrollY - y) <= 2, leftAt, { timeout: 5000 }).catch(() => {});
    check(Math.abs(await page.evaluate(() => window.scrollY) - leftAt) <= 2,
      `Back returns to where the start page was left: ${await page.evaluate(() => window.scrollY)}px, not ${leftAt}px`);
    await page.goForward();
    await page.waitForFunction(() => location.hash === "#/item/PLAT-1" && document.querySelector("h1.item-title"));
    await painted(page);
    check(await page.evaluate(() => window.scrollY) === 0, "Forward returns to the item at its top, where it was left");
    // The item beside is a parameter of the same view: opening and closing
    // it leaves the page where it is.
    const besideAt = await page.evaluate(() => { window.scrollTo(0, 60); return window.scrollY; });
    check(besideAt > 0, "the item scrolls in a low window");
    await page.evaluate(() => { location.hash = "#/item/PLAT-1?beside=PLAT-2"; });
    await page.waitForSelector("#beside-pane .beside-title");
    await painted(page);
    check(Math.abs(await page.evaluate(() => window.scrollY) - besideAt) <= 2, "opening the item beside keeps the place: " + await page.evaluate(() => window.scrollY) + "px");
    await page.evaluate(() => document.getElementById("beside-close").click()); // as a person would, without scrolling to it first
    await page.waitForFunction(() => location.hash === "#/item/PLAT-1" && !document.getElementById("beside-pane"));
    await painted(page);
    check(Math.abs(await page.evaluate(() => window.scrollY) - besideAt) <= 2, "closing it keeps the place too: " + await page.evaluate(() => window.scrollY) + "px");
    await page.setViewportSize(tallSize);
    await page.evaluate((h) => { location.hash = h; }, beforeRecent);
    await page.waitForSelector("text=mentions (from the body)");

    step("search: the body is found, its markup shows as text");
    const beforeSearch = await page.evaluate(() => location.hash);
    await page.fill("nav input[name=q]", "alert body");
    await page.press("nav input[name=q]", "Enter");
    // This wait has failed now and then on CI only; say what the page
    // showed instead, to find out why.
    await page.waitForSelector(".hits li").catch(async (err) => {
      console.log("search diagnostics: " + JSON.stringify(await page.evaluate(() => ({ hash: location.hash,
        h1: document.querySelector("main h1")?.textContent, total: document.querySelector("#search-total")?.textContent,
        typed: document.querySelector("nav input[name=q]")?.value, none: document.querySelector("main .empty:not([hidden])")?.textContent }))));
      throw err;
    });
    check((await page.textContent(".hits li a")) === "PLAT-2", "the runbook is the hit");
    check((await page.textContent(".hits .snippet")).includes("<script>alert('body')</script>"), "the snippet shows the script as text");
    await page.fill("nav input[name=q]", "staging hosts");
    await page.press("nav input[name=q]", "Enter");
    await page.waitForSelector(".hits .snippet:has-text('In a comment: Patched on the staging hosts.')");
    await page.fill("nav input[name=q]", "zzzz-nothing");
    await page.press("nav input[name=q]", "Enter");
    await page.waitForSelector("text=Nothing found");

    step("clearing the search field returns to the page before the search; home, back and forward beside the nine dots");
    await page.fill("nav input[name=q]", ""); // deleting the words keeps the results
    await page.waitForTimeout(200);
    check(await page.evaluate(() => location.hash.startsWith("#/search/")), "deleting the words by hand stays on the results");
    await page.fill("nav input[name=q]", "zzzz-nothing");
    await page.press("nav input[name=q]", "Escape"); // as the field's ×
    await page.waitForFunction((h) => location.hash === h, beforeSearch);
    await page.click("#nav-back");
    await page.waitForFunction(() => location.hash.startsWith("#/search/"));
    await page.click("#nav-forward");
    await page.waitForFunction((h) => location.hash === h, beforeSearch);
    await page.click("#history-nav #nav-home");
    await page.waitForFunction(() => location.hash === "#/");
    await page.goBack();
    await page.waitForFunction((h) => location.hash === h, beforeSearch);

    step("a slow view does not replace the one chosen after it");
    await page.route("**/api/items/PLAT-1", async (r) => { await new Promise((ok) => setTimeout(ok, 1500)); await r.continue(); });
    await page.evaluate(() => { location.hash = "#/item/PLAT-1"; });
    await page.fill("nav input[name=q]", "alert body");
    await page.press("nav input[name=q]", "Enter");
    await page.waitForSelector(".hits li");
    await page.waitForTimeout(2500); // the item view has answered by now
    check(await page.locator(".hits li").count() > 0 && (await page.textContent(".hits li a")) === "PLAT-2", "the search results stay");
    await page.unroute("**/api/items/PLAT-1");

    step("query: the search's words lead to a query of the fields; a mistake says where it is (ADR-0136)");
    await page.click("#search-to-query");
    await page.waitForSelector("#query-results tbody tr");
    check(await page.inputValue("#query-text") === 'text ~ "alert body"', "the search's words become a condition: " + await page.inputValue("#query-text"));
    check((await page.locator("#query-results tbody tr a.key").allTextContents()).includes("PLAT-2"), "the runbook is selected");
    await page.fill("#query-text", "key = PLAT-2 ORDER BY");
    expectedConsole = /status of 400/; // the mistake is refused
    await page.click("#query-run");
    await page.waitForSelector("#query-error");
    expectedConsole = null;
    check((await page.textContent("#query-error")).startsWith("at character 22:"), "the mistake names its place: " + await page.textContent("#query-error"));
    check(await page.evaluate(() => document.getElementById("query-text").selectionStart) === 21, "the cursor stands at the mistake");
    await page.fill("#query-text", "key IN (PLAT-1, PLAT-2) ORDER BY key DESC");
    await page.press("#query-text", "Control+Enter");
    await page.waitForFunction(() => document.querySelectorAll("#query-results tbody tr").length === 2);
    check((await page.locator("#query-results tbody tr a.key").allTextContents()).join(",") === "PLAT-2,PLAT-1", "ordered by key, the newest first");
    check((await page.getAttribute("#query-csv", "href")).startsWith("/api/items.csv?query="), "the query exports as CSV");
    await page.reload();
    await page.waitForFunction(() => document.querySelectorAll("#query-results tbody tr").length === 2);
    check(await page.inputValue("#query-text") === "key IN (PLAT-1, PLAT-2) ORDER BY key DESC", "the query survives a reload in the address");

    step("app switcher: nine dots open the modules; Planning lists open work across spaces");
    await page.click("#app-switcher");
    await page.waitForSelector("#drawer:not([hidden])");
    const modules = (await page.locator("#drawer-apps a").allTextContents()).join(",");
    check(modules === "Rooms,Create,Planning,My journal,Conversations,Comments,Album,Whiteboards,Starmap,AI access,Governance,Account,Administration", "the modules of an administrator: " + modules);
    await page.keyboard.press("Escape");
    await page.waitForSelector("#drawer", { state: "hidden" });
    // On a low window the list scrolls, so the last module is still reached.
    const fullSize = page.viewportSize();
    await page.setViewportSize({ width: fullSize.width, height: 320 });
    await page.click("#app-switcher");
    check(await page.evaluate(() => { const l = document.getElementById("drawer-apps"); return l.scrollHeight > l.clientHeight; }), "the modules scroll in a low window");
    await page.locator("#drawer-apps a:has-text('Administration')").scrollIntoViewIfNeeded();
    check(await page.evaluate(() => { const r = document.querySelector("#drawer-apps a:last-child").getBoundingClientRect(); return r.bottom <= innerHeight; }), "the last module scrolls into sight");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#drawer", { state: "hidden" });
    await page.setViewportSize(fullSize);
    await page.click("#app-switcher");
    await page.click("#drawer-apps a:has-text('Planning')");
    await page.waitForSelector("#drawer", { state: "hidden" });
    await page.waitForSelector("#tasks td:has-text('PLAT-2')");
    check(await page.locator("#tasks td:has-text('PLAT-1')").count() === 0, "a finished task is not open work");
    check(await page.locator("#drawer-apps a.active").count() === 1, "one module is marked active");
    await page.click("#app-switcher");
    await page.click("#drawer-apps a:has-text('Governance')");
    await page.waitForSelector("#governance-overview td:has-text('PLAT')");
    // An "i" beside each column says what it checks; Escape closes it.
    await page.click("#governance-overview th:has-text('Sensitive data') .info-btn");
    await page.waitForSelector("#governance-overview .info-pop:visible li:has-text('IBAN')");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#governance-overview .info-pop", { state: "hidden" });

    step("task inbox: an overdue unassigned task is taken over and lands under Assigned to me");
    await page.evaluate(async () => {
      const send = (method, path, body) => fetch(path, { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
      await send("POST", "/api/types", { name: "ticket", body: true,
        fields: [{ name: "assignee", kind: "user" }, { name: "due", kind: "date" }, { name: "priority", kind: "enum", values: ["low", "high"] }],
        workflow: { initial: "open", states: ["open", "closed"], transitions: [{ name: "close", from: ["open"], to: "closed" }] } });
      await send("POST", "/api/items", { space: "PLAT", type: "ticket", title: "Renew the certificate", properties: { due: "2020-01-31", priority: "high" } });
      await send("POST", "/api/items", { space: "PLAT", type: "ticket", title: "Tidy the wiki", properties: { priority: "low" } });
    });
    // The old address #/tasks still leads there, sent on to #/planning with its filters.
    await page.goto(base + "/#/tasks/unassigned?space=PLAT");
    await page.waitForFunction(() => location.hash.startsWith("#/planning/unassigned") && location.hash.includes("space=PLAT"));
    await page.waitForSelector("#tasks tr.overdue:has-text('Renew the certificate') .badge:has-text('overdue since Jan 31, 2020')"); // a day of the reader's language, not the raw value
    await page.goto(base + "/#/planning/unassigned");
    await page.waitForSelector("#tasks tr.overdue:has-text('Renew the certificate') .badge:has-text('overdue since Jan 31, 2020')");
    // Every column filters; the filters stay in the address and across a reload.
    await page.selectOption("#tasks select[aria-label='Filter Due']", "overdue");
    await page.waitForSelector("#tasks tbody tr:has-text('Tidy the wiki')", { state: "hidden" });
    check(page.url().includes("due=overdue"), "the filter is in the address: " + page.url());
    await page.reload();
    await page.waitForSelector("#tasks tbody tr:has-text('Renew the certificate')");
    check(await page.locator("#tasks tbody tr:visible").count() === 1 && await page.inputValue("#tasks select[aria-label='Filter Due']") === "overdue", "the filter survives a reload");
    await page.selectOption("#tasks select[aria-label='Filter Priority']", "low");
    await page.waitForSelector("#tasks p:has-text('No task matches the filters.')");
    await page.click("#tasks button:has-text('Reset filters')");
    await page.waitForSelector("#tasks tbody tr:has-text('Tidy the wiki')");
    await page.fill("#tasks input[aria-label='Filter Title']", "tidy");
    await page.waitForSelector("#tasks tbody tr:has-text('Renew the certificate')", { state: "hidden" });
    await page.fill("#tasks input[aria-label='Filter Title']", "");
    await page.click("#tasks tr:has-text('Renew the certificate') button:has-text('Assign to me')");
    await page.goto(base + "/#/planning/mine");
    await page.waitForSelector("#tasks tr:has-text('Renew the certificate') td:has-text('you')");
    await page.click("#tasks tr:has-text('Renew the certificate') button:has-text('close')");
    await page.waitForSelector("#tasks tr:has-text('Renew the certificate')", { state: "detached" });

    step("new task: the form opens with the task type; the assignee is found by a few letters");
    await page.click("#tasks-new");
    await page.waitForSelector("#new-item [name=title]:focus");
    check(await page.inputValue("#new-item [name=type]") === "task", "New task preselects the task type");
    await page.selectOption("#new-item [name=type]", "ticket");
    await page.fill("#new-item [name=title]", "Order new badges");
    await page.fill("#new-item [name='p:assignee']", "nobody");
    await page.click("#new-item button[type=submit]");
    await page.waitForSelector("#new-item .status:has-text('choose a person')");
    await page.fill("#new-item [name='p:assignee']", "ber");
    await page.waitForSelector("#user-options option[value=bert]", { state: "attached" });
    await page.fill("#new-item [name='p:assignee']", "bert");
    await page.waitForFunction(() => document.querySelector("#new-item [name='p:assignee']").dataset.userId !== "");
    await page.click("#new-item button[type=submit]");
    await page.waitForSelector("#title");
    check(await page.inputValue("#details [name='p:assignee']") === "bert", "the assignee shows by name");
    await page.click("#edit-done");

    step("board: columns are the workflow's states; dragging a card performs the transition");
    await page.click("a.brand");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.click("a:has-text('Board: task')");
    await page.waitForSelector(".board");
    const column = (state) => `.board-column[data-state='${state}']`;
    check(await page.locator(".board-column").count() === 2, "one column per state");
    check(await page.locator(`${column("done")} .card-item:has-text('PLAT-1')`).count() === 1, "the finished task is done");
    check(await page.locator(`${column("open")} .card-item:has-text('PLAT-2')`).count() === 1, "the runbook is open");
    check((await page.textContent(`${column("done")} .card-item:has-text('PLAT-1')`)).includes(hostile), "a card's title shows as text");
    await page.dragAndDrop(`${column("open")} .card-item:has-text('PLAT-2')`, column("done"));
    await page.waitForSelector(`${column("done")} .card-item:has-text('PLAT-2')`);
    check(await page.locator(`${column("open")} .card-item`).count() === 0, "the open column is empty");
    // The board of a type has the cards of a kanban (ADR-0139): their
    // details open beside it, and colour and lanes are chosen for the view
    // and kept in its address.
    await page.click(`${column("done")} .card-item:has-text('PLAT-2') .card-title`);
    await page.waitForSelector("#kanban-detail:not([hidden]) .state-bar");
    check(page.url().includes("card=PLAT-2"), "the open card is in the address: " + page.url());
    await page.click("#kanban-detail-close");
    await page.selectOption("#board-color", "priority");
    await page.waitForSelector("#board .card-item.toned:has-text('PLAT-2')");
    await page.waitForSelector("#kanban-legend .legend-chip[data-value=high]");
    await page.selectOption("#board-lanes", "priority");
    await page.waitForSelector("#board .board-lanes .lane-head[data-lane=low]");
    check(page.url().includes("color=priority") && page.url().includes("lanes=priority"), "the view is in the address: " + page.url());
    await page.reload();
    await page.waitForSelector("#board .board-lanes .lane-cell .card-item.toned:has-text('PLAT-2')");
    // A card dropped into another lane of its column takes the lane's value.
    const plat2 = (await (await page.request.get(base + "/api/items/PLAT-2")).json()).item;
    const otherLane = plat2.properties.priority === "high" ? "low" : "high";
    await page.evaluate(([id, lane]) => {
      const cell = document.querySelector(`#board .lane-cell[data-lane=${lane}][data-state=done]`);
      const dt = new DataTransfer();
      dt.setData("text/plain", id);
      cell.dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true, cancelable: true }));
    }, [plat2.id, otherLane]);
    await page.waitForSelector(`#board .lane-cell[data-lane=${otherLane}][data-state=done] .card-item:has-text('PLAT-2')`);
    check((await (await page.request.get(base + "/api/items/PLAT-2")).json()).item.properties.priority === otherLane, "the lane set the task's priority");
    // The browser remembers one's choice: the board reached from the space
    // shows it again, and names it in its address (ADR-0141).
    await page.click("a.brand");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.click("a:has-text('Board: task')");
    await page.waitForSelector("#board .board-lanes .lane-cell .card-item.toned");
    check(page.url().includes("color=priority") && page.url().includes("lanes=priority"), "the remembered view is in the address: " + page.url());
    await page.selectOption("#board-lanes", "");
    await page.waitForSelector("#board .board:not(.board-lanes)");
    await page.click("a.brand");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.click("a:has-text('Board: task')");
    await page.waitForSelector("#board .board:not(.board-lanes) .card-item.toned");
    check(!page.url().includes("lanes=") && page.url().includes("color=priority"), "no lanes are remembered once taken off: " + page.url());

    step("page tree: child pages, reordered by button and by dragging");
    await page.click("a.brand");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.waitForSelector("#home h2:has-text('PLAT-1'), #home h2 a");
    await page.click(".tree a:has-text('Runbook')");
    await page.waitForSelector(".tree a.current:has-text('Runbook')");
    for (const title of ["Install", "Upgrade"]) {
      await page.click("#item-new-child");
      await page.waitForSelector("#new-item [name=under]:checked");
      await page.fill("#new-item [name=title]", title);
      await page.selectOption("#new-item [name='p:priority']", "low");
      await page.click("#new-item button[type=submit]");
      await page.waitForSelector(`.tree a.current:has-text('${title}')`); // the tree opens down to the new page
      await page.click(".tree a:has-text('Runbook')");
      await page.waitForSelector(".tree a.current:has-text('Runbook')");
    }
    const children = () => page.locator(".tree li.open > ul > li > .tree-row a").allTextContents();
    check((await children()).join(",") === "Install,Upgrade", "children in the order made: " + (await children()));
    await page.click(".tree a:has-text('Upgrade')");
    await page.waitForSelector(".tree a.current:has-text('Upgrade')");
    await page.click("button:has-text('Move up')");
    await page.waitForFunction(() => [...document.querySelectorAll(".tree li.open > ul > li > .tree-row a")].map((a) => a.textContent).join(",") === "Upgrade,Install");
    await page.dragAndDrop(".tree .tree-row:has(a:text-is('Install'))", ".tree .tree-row:has(a:text-is('Upgrade'))", { targetPosition: { x: 40, y: 1 } });
    await page.waitForFunction(() => [...document.querySelectorAll(".tree li.open > ul > li > .tree-row a")].map((a) => a.textContent).join(",") === "Install,Upgrade");

    step("creating: New offers a page below the page shown, in its space");
    await page.click(".tree a:has-text('Upgrade')");
    await page.waitForSelector("#item-new-child");
    // The head's buttons stand left of the bell, which is last; the tree
    // makes no pages (ADR-0112).
    check(await page.$eval(".page-head .actions", (p) => p.lastElementChild.id) === "watch" && await page.locator(".tree-box a.tree-new").count() === 0,
      "the bell is the last of the page's buttons");
    // For an administrator New opens a menu: a page or item, or a room.
    await page.click("#nav-new");
    await page.waitForSelector("#new-menu:not([hidden]) #new-menu-space");
    await page.click("#new-menu-item");
    await page.waitForSelector("#new-item [name=under]:checked");
    await page.fill("#new-item [name=title]", "Created from New");
    await page.selectOption("#new-item [name=type]", "task");
    await page.selectOption("#new-item [name='p:priority']", "low");
    await page.click("#new-item button[type=submit]");
    await page.waitForSelector(".tree a.current:has-text('Created from New')");
    check(await page.locator(".tree li.open > .tree-row a:has-text('Upgrade')").count() === 1, "the new page lies below the page it was created from");
    // Each item shows its symbol, a task's or a page's; one with items
    // below it shows it on a stack.
    check(await page.locator(".tree .tree-row:has(a:text-is('Created from New')) .tree-icon[data-kind=task]:not([data-stacked])").count() === 1,
      "a task without items below it shows the task's symbol, alone");
    check(await page.locator(".tree .tree-row:has(a:text-is('Upgrade')) .tree-icon[data-stacked]").count() === 1,
      "an item with items below it shows its symbol on a stack");
    await page.fill("#title [name=title]", "Created from New, renamed"); // Done saves the title too
    await page.click("#edit-done"); // a new page opened for writing; Done shows it for reading
    await page.waitForSelector("#body.reading");
    await page.waitForSelector("h1.item-title:text-is('Created from New, renamed')");
    await page.click("#item-new-child"); // the item's own "new child page"
    await page.waitForSelector("#new-item [name=under]:checked");
    await page.goBack();

    step("child pages: a list of child pages shows the levels chosen (ADR-0239)");
    // A ticket below a task, which a list that leaves tasks out shows in
    // the task's place, naming it (ADR-0240).
    const minutes = await page.evaluate(async () => {
      const [task] = (await (await fetch("/api/items?query=" + encodeURIComponent('title = "Created from New, renamed"'))).json()).items;
      const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "ticket", title: "Minutes", parent: task.id }) });
      return r.status;
    });
    check(minutes === 201, "a ticket is made below a task: " + minutes);
    await page.click(".tree a:has-text('Runbook')");
    await page.waitForSelector(".tree a.current:has-text('Runbook')");
    await page.waitForSelector("#body.reading");
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.locator("#body .ProseMirror").click();
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "children");
    // The list asks for its depth first, as a table of contents does.
    await page.waitForSelector("dialog.pm-children-dialog #pm-children-depth");
    check(await page.inputValue("dialog.pm-children-dialog #pm-children-depth") === "0", "the dialog offers one level first");
    await page.selectOption("dialog.pm-children-dialog #pm-children-depth", { label: "2 levels" });
    // It asks for the types too, every one ticked at first (ADR-0240).
    await page.waitForSelector("dialog.pm-children-dialog #pm-children-types input[value=task]:checked");
    await page.uncheck("dialog.pm-children-dialog #pm-children-types input[value=task]");
    await page.click("dialog.pm-children-dialog #pm-children-ok");
    await page.waitForSelector("#body .pm-children .pm-children-types-toggle:text-is('without task')");
    check(await page.locator("#body .pm-children select.pm-children-depth").inputValue() === "2", "the list keeps the depth chosen on inserting");
    check(await page.locator("#body .pm-children li > a:text-is('Created from New, renamed')").count() === 0, "the list leaves out the types left unticked on inserting");
    await page.waitForSelector("#body .pm-children li:has(> a:text-is('Minutes')) .pm-children-under a:text-is('Created from New, renamed')");
    await page.click("#body .pm-children .pm-children-types-toggle");
    await page.check("#body .pm-children .pm-children-types input[value=task]");
    await page.click("#body .pm-children .pm-children-types-toggle"); // closed again
    await page.waitForSelector("#body .pm-children li:has(> a:text-is('Upgrade')) > ul a:text-is('Created from New, renamed')");
    // The choice on the list changes it.
    await page.selectOption("#body .pm-children select.pm-children-depth", { label: "1 level" });
    await page.waitForSelector("#body .pm-children ul a:text-is('Upgrade')");
    check(await page.locator("#body .pm-children a:text-is('Created from New, renamed')").count() === 0, "one level lists the children alone");
    await page.selectOption("#body .pm-children select.pm-children-depth", { label: "2 levels" });
    await page.waitForSelector("#body .pm-children li:has(> a:text-is('Upgrade')) > ul a:text-is('Created from New, renamed')");
    // Leaving the tasks out takes them out, the pages below them in their
    // place, and taking the type back in shows them again (ADR-0240).
    check(await page.textContent("#body .pm-children .pm-children-types-toggle") === "all", "a new list shows every type");
    await page.click("#body .pm-children .pm-children-types-toggle");
    await page.uncheck("#body .pm-children .pm-children-types input[value=task]");
    await page.waitForSelector("#body .pm-children .pm-children-types-toggle:text-is('without task')");
    check(await page.locator("#body .pm-children li > a:text-is('Created from New, renamed')").count() === 0, "the list leaves the tasks out");
    // The box of types stays open while one ticks.
    await page.check("#body .pm-children .pm-children-types input[value=task]");
    await page.waitForSelector("#body .pm-children .pm-children-types-toggle:text-is('all')");
    await page.waitForSelector("#body .pm-children li:has(> a:text-is('Upgrade')) > ul a:text-is('Created from New, renamed')");
    await page.click("#details h2"); // leave the editor: its blocks are released and saved
    await page.waitForSelector(".live[data-pending='0']");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-children li:has(> a:text-is('Upgrade')) > ul a:text-is('Created from New, renamed')");
    check(await page.locator("#body.reading .pm-children select").count() === 0, "a reader does not choose the depth");
    await page.reload();
    await page.waitForSelector("#body.reading .pm-children li:has(> a:text-is('Upgrade')) > ul a:text-is('Created from New, renamed')");

    step("blocks: a task, a warning panel, a table, a table of contents and lists of tables and figures survive a reload (ADR-0119)");
    await page.click(".tree a:has-text('Install')");
    await page.waitForSelector(".tree a.current:has-text('Install')");
    await page.waitForSelector("#body.reading"); // an existing page opens for reading
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.locator("#body .ProseMirror").click();
    await page.keyboard.type("Prepare");
    await page.selectOption("#body .pm-toolbar select", "heading:2");
    await page.keyboard.press("End");
    await page.keyboard.press("Enter");
    await page.keyboard.type("[] Check the backups");
    await page.waitForSelector("#body .pm-task");
    await page.check("#body .pm-task input[type=checkbox]");
    await page.click("#body .pm-task-text"); // back into the text: the checkbox took the focus
    await page.keyboard.press("End");
    await page.keyboard.press("Enter");
    await page.keyboard.press("Enter"); // an empty task ends the list
    await page.keyboard.type("Writers must be stopped.");
    await page.selectOption("#body .pm-toolbar select", "panel:warning");
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "table");
    // A cell is edited in place, formatted, coloured, and its column and
    // row sized by dragging their edges; text that does not fit wraps
    // (ADR-0214).
    await page.click("#body .pm-table tr:nth-child(2) td:first-child");
    await page.waitForSelector("#body .pm-table tr:nth-child(2) td:first-child .pm-cell-editor");
    // The cell being edited keeps the height of a line, not the page's.
    const editedHeight = await page.locator("#body .pm-table tr:nth-child(2) td:first-child").evaluate((td) => td.getBoundingClientRect().height);
    if (editedHeight > 80) throw new Error(`the cell being edited is ${editedHeight}px high`);
    await page.keyboard.type("db1, the primary database server of the cluster in the main data centre");
    await page.keyboard.press("Control+a");
    await page.keyboard.press("Control+b");
    await page.waitForSelector("#body .pm-table tr:nth-child(2) td:first-child .pm-cell-editor strong");
    await page.selectOption("#body .pm-table-fill", "yellow");
    await page.waitForSelector("#body .pm-table tr:nth-child(2) td:first-child.pm-fill-yellow");
    await page.click("#body .pm-table tr:first-child th:first-child");
    await page.click("#body .pm-table tr:first-child th:nth-child(2)", { modifiers: ["Shift"] });
    await page.selectOption("#body .pm-table-border", "red");
    await page.waitForSelector("#body .pm-table tr:first-child th:nth-child(2).pm-border-red");
    const dragEdge = async (selector, dx, dy) => {
      // The edge is brought to the middle of the screen, out from under the top bar.
      await page.locator(selector).evaluate((el) => el.scrollIntoView({ block: "center" }));
      const box = await page.locator(selector).boundingBox();
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
      await page.mouse.down();
      await page.mouse.move(box.x + box.width / 2 + dx, box.y + box.height / 2 + dy, { steps: 5 });
      await page.mouse.up();
    };
    await dragEdge("#body .pm-table tr:first-child th:first-child .pm-col-handle", -60, 0);
    await page.waitForSelector("#body .pm-table table.pm-table-sized");
    const rowBefore = (await page.locator("#body .pm-table tr:nth-child(2)").boundingBox()).height;
    await dragEdge("#body .pm-table tr:nth-child(2) td:first-child .pm-row-handle", 0, 50);
    await page.waitForFunction((h) => document.querySelector("#body .pm-table tr:nth-child(2)").getBoundingClientRect().height >= h + 40, rowBefore);
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "toc");
    check(await page.locator("#body .pm-toolbar select[aria-label='Insert…']").locator("option[value=toc]").textContent() === "Table of contents", "the insert menu says Table of contents");
    // Inserting asks for the depth; the table of contents changes it too
    // (ADR-0237).
    await page.selectOption("dialog.pm-toc-dialog #pm-toc-depth", "1");
    await page.click("dialog.pm-toc-dialog #pm-toc-ok");
    await page.waitForSelector("#body .pm-toc:has-text('No headings yet.')"); // "Prepare" is a heading of level 2
    await page.selectOption("#body .pm-toc select.pm-toc-depth", "2");
    await page.waitForSelector("#body .pm-toc button:has-text('Prepare')");
    // An item's content alone, without its heading and fields.
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "embedtext");
    await page.fill("dialog.pm-dialog [name=q]", "PLAT-1");
    await page.click("dialog.pm-dialog .pm-result[data-key='PLAT-1']");
    await page.waitForSelector("#body .pm-embed.pm-embed-text.pm-embed-editing .pm-embed-head .pm-embed-title:has-text('PLAT-1')");
    check(await page.locator("#body .pm-embed.pm-embed-text select.pm-embed-view").inputValue() === "text", "the embed shows the content only");
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "tables");
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "figures");
    await page.click("#details h2"); // leave the editor: its blocks are released and saved
    await page.waitForSelector(".live[data-pending='0']");
    await page.reload();
    await page.waitForSelector("#body .pm-task[data-checked='true']:has-text('Check the backups')");
    await page.waitForSelector("#body .pm-panel[data-tone='warning']:has-text('Writers must be stopped.')");
    await page.waitForSelector("#body .pm-table tr:nth-child(2) td:first-child.pm-fill-yellow strong:has-text('db1, the primary database server')");
    check(await page.locator("#body .pm-table th.pm-border-red").count() === 2, "both chosen header cells kept their border");
    check(await page.locator("#body .pm-table table.pm-table-sized col").evaluateAll((cols) => cols.every((c) => c.style.width.endsWith("px"))),
      "the columns kept their widths");
    check(await page.locator("#body .pm-table tr:last-child > td").evaluateAll((cells) => cells.every((td) => getComputedStyle(td).borderBottomStyle !== "none"
      && parseFloat(getComputedStyle(td).borderBottomWidth) >= 1)), "the cells of the last row keep their lower border");
    check(await page.locator("#body .pm-table tr:nth-child(2) td:first-child .pm-cell-text").evaluate((el) => el.scrollWidth <= el.clientWidth + 1 && el.getClientRects().length > 0
      && el.closest("td").getBoundingClientRect().height > 40), "the long text wraps within its cell");
    await page.waitForSelector("#body .pm-toc button:has-text('Prepare')");
    check(await page.locator("#body .pm-toc select.pm-toc-depth").inputValue() === "2", "the table of contents kept its depth");
    await page.waitForSelector("#body .pm-tables button:has-text('Table 1: ')"); // numbered, with its header row
    await page.waitForSelector("#body .pm-figures:has-text('No pictures yet.')");
    // Numbered headings (ADR-0241): the heading and its
    // entry in the table of contents show the number, stored at once.
    check(await page.locator("#body .pm-num, #body [data-num]").count() === 0, "the headings are not numbered before they are asked to be");
    await page.click("#pm-number-headings");
    await page.waitForSelector("#body .pm-toc.pm-toc-numbered button:has-text('Prepare') .pm-num:text-is('1')");
    await page.waitForSelector("#body .ProseMirror :is(h2, h3, h4)[data-num='1']:has-text('Prepare')");
    check(await page.getAttribute("#pm-number-headings", "aria-pressed") === "true", "the button shows the headings numbered");
    await page.click("#edit-done"); // read: the same blocks, shown, with no stray text
    await page.waitForSelector("#body.reading .pm-table td:has-text('db1')");
    await page.waitForSelector("#body.reading .pm-toc button:has-text('Prepare') .pm-num:text-is('1')");
    await page.waitForSelector("#body.reading .pm-embed.pm-embed-text .pm-embed-body:not([aria-busy])");
    check(await page.locator("#body.reading .pm-embed.pm-embed-text .pm-embed-meta, #body.reading .pm-embed.pm-embed-text select").count() === 0,
      "for reading, the content alone shows neither the item's fields nor the choice");
    check(await page.locator("#body.reading .pm-embed.pm-embed-text").evaluate((el) => { const cs = getComputedStyle(el); return cs.borderStyle === "none" && cs.paddingLeft === "0px" && cs.cursor === "auto"; }),
      "for reading, the content alone looks like text written in the page");
    check(!(await page.textContent("#body")).includes("null"), "the page for reading shows no stray text");
    // A table copied from the page being read is pasted with its formats,
    // sizes and colours (ADR-0236).
    // The browser's copy carries inline styles of its own, which the UI's
    // policy refuses to apply while the paste is read; it reports each.
    await page.evaluate(() => {
      const range = document.createRange();
      range.selectNode(document.querySelector("#body .pm-table table"));
      getSelection().removeAllRanges();
      getSelection().addRange(range);
    });
    await page.keyboard.press("Control+c");
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.click("#body .pm-panel");
    await page.keyboard.press("End");
    expectedConsole = /Applying inline style violates/;
    await page.keyboard.press("Control+v");
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-table table.pm-table-sized td.pm-fill-yellow strong").length === 2);
    expectedConsole = null;
    check(await page.locator("#body .pm-table th.pm-border-red").count() === 4, "the pasted table kept its borders");
    await page.keyboard.press("Control+z");
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-table").length === 1);
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-table td:has-text('db1')");
    // A whole column is chosen, copied and pasted into another cell: the
    // cells fill from there, the table growing by a row (ADR-0236).
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.click("#body .pm-table tr:nth-child(2) td:first-child");
    await page.click("#body .pm-table-pick-columns");
    check(await page.locator("#body .pm-table .pm-cell-chosen").count() === 2, "the whole first column is chosen");
    await page.keyboard.press("Control+c");
    await page.click("#body .pm-table tr:nth-child(2) td:nth-child(2)");
    await page.waitForSelector("#body .pm-table tr:nth-child(2) td:nth-child(2) .pm-cell-editor");
    await page.waitForTimeout(600); // the paste is a change of its own in the history
    await page.keyboard.press("Control+v");
    await page.waitForSelector("#body .pm-table tr:nth-child(3) td:nth-child(2).pm-fill-yellow strong:has-text('db1')");
    check(await page.locator("#body .pm-table tr:nth-child(2) td:nth-child(2) .pm-cell-text").textContent()
      === await page.locator("#body .pm-table tr:first-child th:first-child .pm-cell-text").textContent()
      && await page.locator("#body .pm-table .pm-cell-chosen").count() === 2, "the column is pasted from the cell on, the pasted cells chosen");
    await page.keyboard.press("Control+z");
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-table tr").length === 2);
    // The text of a cell takes a colour and a size from the table's tools
    // (ADR-0238).
    await page.click("#body .pm-table tr:nth-child(2) td:first-child");
    await page.waitForSelector("#body .pm-table tr:nth-child(2) td:first-child .pm-cell-editor");
    await page.selectOption("#body .pm-table-text-colour", "purple");
    await page.selectOption("#body .pm-table-text-size", "large");
    await page.waitForSelector("#body .pm-table tr:nth-child(2) td:first-child .pm-cell-editor:has(.pm-text-purple):has(.pm-size-large):has-text('db1')");
    // The keyboard chooses cells: Escape leaves the cell, which stays
    // chosen, Shift and an arrow widen the choice, a second Escape leaves
    // the table (ADR-0236).
    await page.click("#body .pm-table tr:nth-child(2) td:first-child .pm-cell-editor");
    await page.keyboard.press("Escape");
    await page.keyboard.press("Shift+ArrowRight");
    check(await page.locator("#body .pm-table .pm-cell-chosen").count() === 2, "Shift and an arrow choose the cell beside too");
    // The table has two columns: both cells of its second row are that row.
    check(await page.locator("#body .pm-table [role=status]").textContent() === "Row 2 chosen, 2 cells", "a screen reader is told which cells are chosen");
    await page.keyboard.press("Escape");
    check(await page.locator("#body .pm-table .pm-cell-chosen").count() === 0, "a second Escape lets the cells go");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-table td:has(.pm-text-purple):has(.pm-size-large):has-text('db1')"); // either may wrap the other

    step("versions: the changes of a body show word by word, and an earlier body comes back");
    // Two versions written through the API, so their content does not
    // depend on when the live editor saved.
    await page.click(".tree a:has-text('Upgrade')");
    await page.waitForSelector(".tree a.current:has-text('Upgrade')");
    await page.evaluate(async () => {
      const key = decodeURIComponent(location.hash.split("/").pop());
      const put = (blocks) => fetch(`/api/items/${key}/body`, { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ blocks }) });
      await put([{ kind: "paragraph", text: "Upgrade the primary first." }]);
      await put([{ kind: "paragraph", text: "Upgrade the replicas first." }, { kind: "task", text: "Check the version" }]);
    });
    await page.reload();
    await page.waitForSelector("#body .pm-task");
    await page.click("table.history button:has-text('Changes') >> nth=0"); // the newest change
    await page.waitForSelector("#version .diff-change ins:has-text('replicas')");
    await page.waitForSelector("#version .diff-add:has-text('Check the version')");
    await page.click("table.history button:has-text('Changes') >> nth=1"); // the one before
    await page.waitForSelector("#version h3");
    await page.click("#version button:has-text('Restore this version')");
    await page.waitForSelector("#body .ProseMirror:has-text('Upgrade the primary first.')");
    check(await page.locator("#body .pm-task").count() === 0, "the restored body is the earlier one");

    step("filters: every list has one (ADR-0098); the history narrows as one types, keeps it in the address, and resets");
    await page.waitForSelector("#history-filterbar:not([hidden])");
    const historyRows = () => page.locator("table.history tr:not([hidden])").count();
    const allHistory = await historyRows();
    await page.selectOption("#history-filterbar select[data-choice=kind]", "BodyCommitted");
    await page.waitForSelector("#history-filterbar .filter-count:has-text('of')");
    const bodies = await historyRows();
    check(bodies > 0 && bodies < allHistory, `the kind narrows the history: ${bodies} of ${allHistory}`);
    check(page.url().includes("history.kind=BodyCommitted"), "the filter is kept in the address");
    await page.fill("#history-filter", "zzzz-nothing");
    await page.waitForSelector("#history-filter-empty:not([hidden])");
    await page.click("#history-filterbar .filter-reset");
    await page.waitForFunction((n) => document.querySelectorAll("table.history tr:not([hidden])").length === n, allHistory);
    check(!page.url().includes("history."), "a reset clears the address");

    step("columns: the page tree and the side column fold away and stay folded (ADR-0100)");
    await page.click("#fold-side");
    await page.waitForSelector("html.side-folded #comments", { state: "hidden" });
    await page.click("#fold-tree");
    await page.reload();
    await page.waitForSelector("html.tree-folded.side-folded #fold-side");
    await page.click("#fold-side");
    await page.click("#fold-tree");
    await page.waitForSelector("#comments");

    step("columns: the page tree widens by dragging its edge, keeps the width and goes back by a double-click (ADR-0247)");
    const treeWidth = () => page.locator(".tree-col").evaluate((el) => Math.round(el.getBoundingClientRect().width));
    const narrowTree = await treeWidth();
    const edge = await page.locator("#tree-resizer").boundingBox();
    await page.mouse.move(edge.x + edge.width / 2, edge.y + 20);
    await page.mouse.down();
    await page.mouse.move(edge.x + edge.width / 2 + 100, edge.y + 20, { steps: 4 });
    await page.mouse.move(edge.x + edge.width / 2 + 200, edge.y + 20, { steps: 4 });
    await page.mouse.up();
    const wideTree = await treeWidth();
    check(Math.abs(wideTree - narrowTree - 200) <= 2, `the tree follows the drag: ${narrowTree} → ${wideTree} px`);
    await page.reload();
    await page.waitForSelector("#tree-resizer");
    check(Math.abs(await treeWidth() - wideTree) <= 2, "the tree keeps its width after a reload");
    await page.focus("#tree-resizer");
    await page.keyboard.press("ArrowLeft");
    check(Math.abs(await treeWidth() - (wideTree - 16)) <= 2, "the left arrow narrows the tree");
    check(await page.getAttribute("#tree-resizer", "aria-valuenow") === String(await treeWidth()), "the handle announces the width");
    await page.dblclick("#tree-resizer");
    check(Math.abs(await treeWidth() - narrowTree) <= 2, "a double-click brings back the usual width");
    check(await page.evaluate(() => localStorage.getItem("ot.tree.width")) === null, "the usual width is not kept");

    step("reading mode: the content alone, by its button or Ctrl+Shift+F, ended by Esc (ADR-0101)");
    await page.click("#reading-toggle");
    await page.waitForSelector("html.reading-mode header.top", { state: "hidden" });
    await page.waitForSelector("#reading-exit:visible");
    check(await page.locator(".item-side").isHidden(), "the side column is away while reading");
    await page.keyboard.press("Escape");
    await page.waitForSelector("header.top", { state: "visible" });
    await page.keyboard.press("Control+Shift+F");
    await page.waitForSelector("html.reading-mode");
    await page.click("#reading-exit");
    await page.waitForSelector("#reading-toggle", { state: "visible" });

    step("labels: a label added to a page lists the page");
    await page.fill("#labels [name=label]", "Disaster Recovery");
    await page.press("#labels [name=label]", "Enter");
    await page.waitForSelector("#labels .label a:text-is('disaster-recovery')");
    await page.click("#labels .label a:text-is('disaster-recovery')");
    await page.waitForSelector("#labelled td:has-text('Upgrade')");
    await page.goBack();
    await page.waitForSelector("#labels .label");
    // Several at once with commas, by the button; one typed and left is
    // added too; a label that breaks the rule is refused beside the labels.
    await page.fill("#labels [name=label]", "alpha, Beta Gamma");
    await page.click("#labels .label-add-button");
    await page.waitForSelector("#labels .label a:text-is('beta-gamma')");
    await page.fill("#labels [name=label]", "left behind");
    await page.click("h1.item-title");
    await page.waitForSelector("#labels .label a:text-is('left-behind')");
    await page.fill("#labels [name=label]", "Sven's");
    await page.press("#labels [name=label]", "Enter");
    await page.waitForSelector("#labels .error:has-text(\"Not possible: Sven's\")");
    check(await page.locator("#labels .label").count() === 4, "the refused label is not added");
    await page.fill("#labels [name=label]", "");
    while (await page.locator("#labels .label-remove").count()) {
      const n = await page.locator("#labels .label").count();
      await page.click("#labels .label-remove >> nth=0");
      await page.waitForFunction((n) => document.querySelectorAll("#labels .label").length === n - 1, n);
    }

    step("inline comments: a comment on selected text highlights it, takes a reply and is resolved");
    await page.click("#body .ProseMirror p");
    await page.evaluate(() => {
      const text = document.querySelector("#body .ProseMirror p").firstChild;
      const at = text.data.indexOf("primary");
      const range = document.createRange();
      range.setStart(text, at);
      range.setEnd(text, at + "primary".length);
      getSelection().removeAllRanges();
      getSelection().addRange(range);
    });
    await page.waitForTimeout(100); // the editor reads the selection on selectionchange
    await page.click("#comment-selection");
    await page.fill("#inline-comment [name=text]", "Which host is the primary?");
    await page.click("#inline-comment button[type=submit]");
    await page.waitForSelector("#body .comment-anchor:text-is('primary')");
    await page.waitForSelector(".thread.inline .comment-quote:has-text('primary')");
    await page.click(".thread.inline button:has-text('Reply')");
    await page.fill(".thread.inline [name=text]", "db1, see the table.");
    await page.click(".thread.inline button[type=submit]");
    await page.waitForSelector(".thread.inline .replies .comment-text:has-text('db1, see the table.')");
    await page.click(".thread.inline button:has-text('Resolve')");
    await page.waitForSelector(".resolved-threads summary:has-text('Resolved (1)')");
    check(await page.locator("#body .comment-anchor").count() === 0, "a resolved thread's text is not highlighted");

    step("personal notes: a note on selected text, marked and listed for its maker alone, also in reading mode (ADR-0107)");
    await page.click("#body .ProseMirror p");
    await page.evaluate(() => {
      const text = document.querySelector("#body .ProseMirror p").firstChild;
      const at = text.data.indexOf("primary");
      const range = document.createRange();
      range.setStart(text, at);
      range.setEnd(text, at + "primary".length);
      getSelection().removeAllRanges();
      getSelection().addRange(range);
    });
    await page.waitForTimeout(100);
    await page.click("#note-selection");
    await page.waitForSelector("dialog#note-dialog[open] .note-quote:text-is('primary')");
    await page.fill("#note-text", "Check the failover with the ops team");
    await page.click("#note-save");
    await page.waitForSelector("#note-dialog", { state: "detached" });
    await page.waitForSelector("#body .note-anchor:text-is('primary')");
    await page.waitForSelector("#notes-list .note-text:has-text('Check the failover')");
    check((await page.textContent("#notes")).includes("Only you see your notes"), "the list says the notes are private");
    const shared = await page.evaluate(async () => (await (await fetch(location.hash.replace("#/item/", "/api/items/").split("?")[0] + "/history")).text()));
    check(!shared.includes("failover"), "a note is in no shared view of the item, such as its history");
    await page.click("#reading-toggle");
    await page.waitForSelector("html.reading-mode");
    await page.click("#body .note-anchor");
    await page.waitForSelector("dialog#note-dialog[open]");
    check(await page.inputValue("#note-text") === "Check the failover with the ops team", "in reading mode the note opens from its passage");
    await page.fill("#note-text", "Failover tested on Monday");
    await page.click("#note-save");
    await page.waitForSelector("#note-dialog", { state: "detached" });
    await page.click("#reading-exit");
    await page.waitForSelector("#notes-list .note-text:has-text('Failover tested on Monday')");
    // The start page leads to one's notes, wherever they were made, and
    // each back to its page (ADR-0113).
    const notedAt = await page.evaluate(() => location.hash);
    await page.goto(base + "/#/");
    await page.waitForSelector("#home-my-notes:has-text('1 note')");
    await page.click("#home-my-notes");
    await page.waitForSelector("#my-notes li:has-text('Failover tested on Monday') blockquote.my-note-quote:text-is('primary')");
    check((await page.textContent("main")).includes("Only you see your notes"), "the list says the notes are private");
    await page.click("#my-notes li a");
    await page.waitForFunction((h) => location.hash.split("?")[0] === h.split("?")[0], notedAt);
    await page.waitForSelector("#notes-list .note-text:has-text('Failover tested on Monday')");
    await page.click("#notes-list .note-open");
    answer = true;
    await page.click("#note-delete");
    await page.waitForSelector("#body .note-anchor", { state: "detached" });
    await page.waitForSelector("#notes-list li.muted");

    step("relations and access: a page is related by key and unrelated; only I may edit it, then everyone again");
    await page.fill("#add-relation [name=type]", "depends-on");
    await page.fill("#add-relation [name=target]", "PLAT-1");
    await page.click("#add-relation button[type=submit]");
    await page.waitForSelector("#relations li:has-text('depends-on') a:has-text('PLAT-1')");
    await page.click("#relations li:has-text('depends-on') button[aria-label='Remove this relation']");
    await page.waitForSelector("#relations li:has-text('depends-on')", { state: "detached" });
    await page.waitForSelector("#access.access-open .access-bar:has-text('Open')"); // open by default, an open lock
    await page.click("#access button:has-text('Only I may edit')");
    await page.waitForSelector("#access p:has-text('May edit: you')");
    await page.waitForSelector("#access.access-restricted .access-bar:has-text('Restricted')");
    await page.waitForSelector("h1.item-title .lock"); // the title carries the closed lock too
    await page.click("#access button:has-text('Lift the restriction')");
    await page.waitForSelector("#access p:has-text('May edit: everyone with a role in the room')");
    await page.waitForSelector("#access.access-open");

    step("files: an upload is listed and downloads; an image goes into the body and shows after a reload");
    const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64");
    // own is the pixel as a file of its own: bytes after the end of a PNG
    // change its SHA-256, not its picture, so the album's check for
    // duplicates (ADR-0196) does not stop an upload that means a new file.
    const own = (tag) => Buffer.concat([png, Buffer.from(tag)]);
    await page.setInputFiles("#upload", { name: "notes.txt", mimeType: "text/plain", buffer: Buffer.from("<script>alert('file')</script>") });
    await page.waitForSelector("#attachments li:has-text('notes.txt')");
    const notes = await page.getAttribute("#attachments li a:has-text('notes.txt')", "href");
    const served = await page.evaluate(async (href) => { const r = await fetch(href); return [r.headers.get("content-type"), r.headers.get("content-disposition"), await r.text()]; }, notes);
    check(served[0] === "application/octet-stream" && served[1].startsWith("attachment") && served[2].includes("alert('file')"), "a text file only downloads: " + served);
    // A file is renamed in the list, keeping its type (ADR-0182).
    await page.click("#attachments li:has(a:text-is('notes.txt')) .att-rename");
    await page.fill("#attachments .att-rename-input", "Meeting notes");
    await page.press("#attachments .att-rename-input", "Enter");
    await page.waitForSelector("#attachments li a:text-is('Meeting notes.txt')");
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.locator("#body .ProseMirror").click();
    await page.setInputFiles("#body .pm-toolbar input[type=file]", { name: "pixel.png", mimeType: "image/png", buffer: png });
    await page.waitForSelector("#body .pm-image img");
    await page.click("#edit-done"); // Done saves what is not yet saved and shows the page for reading
    await page.waitForSelector("#body.reading");
    await page.waitForFunction(() => { const img = document.querySelector("#body .pm-image img"); return img && img.complete && img.naturalWidth === 1; });
    check(await page.locator("#attachments li").count() === 2, "both files are listed");

    step("drawing: a drawing made in the drawing editor goes into the body, keeps its scene and is edited again");
    const drawingKey = decodeURIComponent(page.url().split("/item/")[1].split("?")[0]);
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.locator("#body .ProseMirror").click();
    await page.selectOption("#body .pm-toolbar select:has(option[value=drawing])", "drawing");
    await page.waitForSelector("dialog.drawing[open] iframe");
    let drawFrame = page.frameLocator("dialog.drawing iframe");
    await drawFrame.locator("body[data-state=open] .excalidraw canvas").first().waitFor();
    await drawFrame.locator("[data-testid=toolbar-rectangle]").click({ force: true }); // the tool is a radio button under its icon
    const box = await page.locator("dialog.drawing iframe").boundingBox();
    await page.mouse.move(box.x + box.width / 2 - 120, box.y + box.height / 2 - 60);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width / 2 + 120, box.y + box.height / 2 + 60, { steps: 8 });
    await page.mouse.up();
    await drawFrame.locator("body[data-elements='1']").waitFor();
    await page.click("dialog.drawing button:has-text('Save drawing')");
    await page.waitForSelector("dialog.drawing", { state: "detached" });
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-image").length === 2);
    // A click on the drawing selects it, and Delete removes it like text; so
    // does its Remove button. Undo brings it back.
    await page.waitForTimeout(600); // changes within 500 ms are undone together
    await page.click("#body .pm-image:has(.pm-redraw) img");
    await page.waitForSelector("#body .pm-image.ProseMirror-selectednode:has(.pm-redraw)");
    await page.keyboard.press("Delete");
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-image").length === 1);
    await page.keyboard.press("Control+z");
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-image").length === 2);
    await page.waitForTimeout(600);
    await page.click("#body .pm-image:has(.pm-redraw) .pm-image-remove");
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-image").length === 1);
    await page.keyboard.press("Control+z");
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-image").length === 2);
    await page.click("#body .pm-redraw"); // only the drawing can be edited as a drawing
    await page.waitForSelector("dialog.drawing[open] iframe");
    drawFrame = page.frameLocator("dialog.drawing iframe");
    await drawFrame.locator("body[data-state=open][data-elements='1']").waitFor(); // the scene came back from the picture
    // A palette (ADR-0117) fills the library; a shape of it goes onto the canvas.
    await drawFrame.locator("select.palette:visible").selectOption("bpmn");
    await drawFrame.locator("body[data-palette=bpmn]").waitFor();
    check(await drawFrame.locator(".library-unit").count() === 34, "the BPMN palette is in the library");
    // The ArchiMate palette ends with its relationships, and the Microsoft
    // palette holds Fluent icons as shapes (ADR-0125).
    await drawFrame.locator("select.palette:visible").selectOption("archimate");
    await drawFrame.locator("body[data-palette=archimate]").waitFor();
    check(await drawFrame.locator(".library-unit").count() === 52, "the ArchiMate palette holds its elements and relationships");
    await drawFrame.locator("select.palette:visible").selectOption("microsoft");
    await drawFrame.locator("body[data-palette=microsoft]").waitFor();
    check(await drawFrame.locator(".library-unit").count() === 67, "the Microsoft palette is in the library");
    await drawFrame.locator("select.palette:visible").selectOption("bpmn");
    await drawFrame.locator("body[data-palette=bpmn]").waitFor();
    await drawFrame.locator(".library-unit").nth(4).click(); // the start event
    await drawFrame.locator("body[data-elements='2']").waitFor();
    await page.click("dialog.drawing button:has-text('Cancel')");
    await page.waitForSelector("dialog.drawing", { state: "detached" });
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    await page.waitForFunction(() => { const imgs = [...document.querySelectorAll("#body .pm-image img")]; return imgs.length === 2 && imgs.every((i) => i.complete && i.naturalWidth > 0) && imgs.some((i) => i.naturalWidth > 100); });
    check(await page.locator("#attachments li:has-text('.drawing.png')").count() === 1, "the drawing is a file of the page");
    check(await page.locator("#body.reading .pm-redraw").count() === 0, "a drawing is edited only while editing");

    step("image size: a picture is set to half the column, then dragged smaller, and keeps its size after a reload");
    const ratio = () => page.evaluate(() => {
      const fig = [...document.querySelectorAll("#body .pm-image")].find((f) => f.querySelector("img").naturalWidth > 100);
      return fig.querySelector(".pm-image-frame").getBoundingClientRect().width / fig.getBoundingClientRect().width;
    });
    await page.click("#edit");
    await page.waitForSelector("#body.editing .pm-redraw");
    const drawingFigure = page.locator("#body .pm-image:has(.pm-redraw)");
    await drawingFigure.locator("select.pm-image-size").selectOption("50");
    await page.waitForFunction(() => document.querySelector("#body .pm-image:has(.pm-redraw) select.pm-image-size").value === "50");
    const half = await ratio();
    check(Math.abs(half - 0.5) < 0.03, "the picture takes half the column: " + half);
    await drawingFigure.hover();
    const grip = await drawingFigure.locator(".pm-resize").boundingBox();
    const columnWidth = (await drawingFigure.boundingBox()).width;
    await page.mouse.move(grip.x + grip.width / 2, grip.y + grip.height / 2);
    await page.mouse.down();
    await page.mouse.move(grip.x + grip.width / 2 - columnWidth * 0.2, grip.y + grip.height / 2, { steps: 6 });
    await page.mouse.up();
    await page.waitForFunction(() => document.querySelector("#body .pm-image:has(.pm-redraw) select.pm-image-size").value === "30");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    await page.reload();
    await page.waitForSelector("#body.reading .pm-image img");
    await page.waitForFunction(() => [...document.querySelectorAll("#body .pm-image img")].every((i) => i.complete));
    const kept = await ratio();
    check(Math.abs(kept - 0.3) < 0.03, "the dragged size is kept: " + kept);

    step("editor: text centred and underlined, a divider, a picture floated right; all kept after a reload");
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    const firstText = page.locator("#body .ProseMirror > p").first();
    await firstText.click({ clickCount: 3 });
    await page.click("#body .pm-toolbar button[aria-label^='Underline']");
    await page.click("#body .pm-toolbar button[aria-label^='Centre']");
    await page.waitForSelector("#body .pm-toolbar button[aria-label^='Centre'][aria-pressed=true]");
    await page.selectOption("#body .pm-toolbar select:has(option[value=divider])", "divider");
    await page.locator("#body .pm-image:has(.pm-redraw) select.pm-image-align").selectOption("right");
    await page.waitForSelector("#body .pm-image.pm-image-right");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    await page.reload();
    await page.waitForSelector("#body.reading p.pm-align-center u");
    await page.waitForSelector("#body.reading hr.pm-divider");
    await page.waitForSelector("#body.reading .pm-image.pm-image-right");

    step("album: every readable picture in one place; one is copied into another page and stays editable as a drawing");
    await page.goto(base + "/#/album");
    await page.waitForSelector("#album .album-card img");
    // The video of the page plays there and shows in the album too
    // (ADR-0189); the text file does not.
    check(await page.locator("#album .album-card").count() === 3, "the album shows the image, the drawing and the video, not the text file");
    // A card keeps what is done with its picture in one menu beside its
    // name, and no row of buttons at its foot (ADR-0301).
    check(await page.locator("#album .album-grid > .album-card > .album-actions").count() === 0, "a card has no row of buttons at its foot");
    check(await page.locator("#album .album-grid > .album-card .album-more .album-copy").count() === 3, "every card offers Copy in its menu");
    await page.selectOption("#album select[aria-label=Kind]", "drawing");
    await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 1);

    step("album export: a picture leaves as PNG or JPEG, a drawing also as SVG drawn from its scene (ADR-0173)");
    {
      const fs = require("fs");
      const card = "#album .album-card";
      const saved = async (format) => {
        await menuClick(page, card + " .album-export summary");
        const [file] = await Promise.all([page.waitForEvent("download"), page.click(`${card} .album-export button[data-format=${format}]`)]);
        await page.waitForSelector("#album .status .notice");
        return { name: file.suggestedFilename(), bytes: fs.readFileSync(await file.path()) };
      };
      await menuClick(page, card + " .album-export summary");
      check((await page.locator(card + " .album-export button").allTextContents()).join("|") === "PNG (lossless)|JPEG (no transparency)|SVG (vector, drawn from the drawing)", "a drawing offers PNG, JPEG and SVG");
      await menuClick(page, card + " .album-export summary");
      // The card shows a thumbnail (ADR-0177); the stored file is its picture's address without it.
      const src = (await page.evaluate(() => (document.querySelector("#album .album-card .album-front") || document.querySelector("#album .album-card .album-thumb > img")).getAttribute("src"))).replace(/\/thumbnail\?edge=\d+$/, "");
      const stored = await (await page.request.get(base + src)).body();
      const svg = await saved("svg");
      const svgText = svg.bytes.toString("utf8");
      check(svg.name.endsWith(".svg") && !svg.name.includes(".drawing"), "the SVG is named after the drawing: " + svg.name);
      check(svgText.startsWith("<svg") && svgText.trimEnd().endsWith("</svg>") && svgText.includes("<path"), "the SVG draws the drawing's shapes: " + svgText.slice(0, 120));
      check(!/<script|\son[a-z]+\s*=/i.test(svgText), "the SVG holds no script");
      check(await page.locator("iframe.export-frame").count() === 0, "the frame that drew the SVG is gone");
      const pngFile = await saved("png");
      check(pngFile.name.endsWith(".png") && !pngFile.name.includes(".drawing") && pngFile.bytes.equals(stored), "a drawing's PNG is its stored picture, scene included");
      const jpg = await saved("jpeg");
      check(jpg.name.endsWith(".jpg") && jpg.bytes[0] === 0xff && jpg.bytes[1] === 0xd8 && jpg.bytes[2] === 0xff, "the drawing as JPEG: " + jpg.name);
      await page.selectOption("#album select[aria-label=Kind]", "image");
      // An image offers PNG and JPEG, no SVG.
      await page.waitForFunction(() => { const c = document.querySelectorAll("#album .album-card"); return c.length === 1 && c[0].querySelectorAll(".album-export button").length === 2; });
      const pixel = await saved("jpeg");
      check(pixel.name === "pixel.jpg" && pixel.bytes[0] === 0xff && pixel.bytes[1] === 0xd8, "the image converted to JPEG: " + pixel.name);
      check((await page.textContent("#album .status")).includes("pixel.jpg saved."), "the album says what it saved");
    }

    await page.goto(base + "/#/item/PLAT-2?edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.locator("#body .ProseMirror").click();
    await page.selectOption("#body .pm-toolbar select:has(option[value=album])", "album");
    await page.waitForSelector("dialog.album-dialog[open] .album-card");
    await page.fill("dialog.album-dialog input[type=search]", "drawing");
    await page.selectOption("dialog.album-dialog select[aria-label=Kind]", "drawing");
    await page.waitForFunction(() => document.querySelectorAll("dialog.album-dialog .album-card").length === 1);
    await page.click("dialog.album-dialog .album-pick");
    await page.waitForSelector("dialog.album-dialog", { state: "detached" });
    await page.waitForSelector("#body .pm-image .pm-redraw"); // the copy is a drawing of this page
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    await page.waitForFunction(() => { const img = document.querySelector("#body .pm-image img"); return img && img.complete && img.naturalWidth > 100; });
    check(await page.locator("#attachments li:has-text('.drawing.png')").count() === 1, "the copy is a file of the page it was inserted into");
    await page.waitForSelector(`#attachments li:has-text('.drawing.png') .att-origin a:has-text('${drawingKey}')`); // the copy names its origin

    step("album folders: a folder is made, a picture uploaded into it, labelled, found by its label and deleted (ADR-0090)");
    await page.goto(base + "/#/album");
    await page.waitForSelector("#album .album-card img");
    await page.selectOption("#album select[aria-label=Room]", "PLAT");
    await menuClick(page, "#album-new-folder");
    check(await page.inputValue("#album-folder-space") === "PLAT", "the room filter preselects the room of a new folder");
    await menuClick(page, "#album-new-folder");
    await page.selectOption("#album select[aria-label=Room]", "");
    await menuClick(page, "#album-new-folder");
    check(await page.inputValue("#album-folder-space") === "", "with all rooms shown, a new folder's room is chosen in its form");
    await page.selectOption("#album-folder-space", "PLAT");
    await page.fill("#album-folder-name", "Logos");
    await page.click("#album .album-new-folder button[type=submit]");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))");
    await page.waitForSelector("#album-add-existing", { state: "attached" }); // inside the folder: the top offers uploading too (ADR-0187)
    await page.setInputFiles("#album-files", { name: "brand.png", mimeType: "image/png", buffer: own("brand") });
    const brandCard = "#album .album-card:has(.album-name:text-is('brand'))";
    await page.waitForSelector(brandCard + " .album-labels-edit");
    check(await page.locator("#album .album-card").count() === 1, "the folder shows its own picture only");
    await page.click(brandCard + " .album-labels-edit"); // the field opens on demand
    await page.fill(brandCard + " .album-labels-input", "Logo, print");
    await page.press(brandCard + " .album-labels-input", "Enter");
    await page.waitForSelector(brandCard + " .album-label:text-is('logo')");
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.waitForSelector("#album-label option[value=logo]", { state: "attached" });
    await page.selectOption("#album-label", "logo");
    await page.waitForFunction(() => { const cards = document.querySelectorAll("#album .album-card"); return cards.length === 1 && cards[0].textContent.includes("brand"); });
    const itemLabels = await page.evaluate(async () => (await (await fetch("/api/labels")).json()).labels.map((l) => l.label));
    check(!itemLabels.includes("logo"), "a picture's label is no label of an item, so no kanban shows it");

    step("album collections: a collection gathers the labelled pictures of every room, and its rule is changed (ADR-0175)");
    await page.selectOption("#album-label", "");
    await menuClick(page, "#album-new-collection");
    await page.selectOption("#album-collection-space", "PLAT");
    await page.fill("#album-collection-name", "Print");
    await page.fill("#album-new-collection-form-labels", "Print");
    await page.click("#album-new-collection-form button[type=submit]");
    await page.click("#album-tree .album-tree-row[data-tree-collection]:has(.album-tree-name:text-is('Print'))");
    await page.waitForSelector("#album-rule-text");
    // The collection's answer replaces the whole album's, which may still be on its way.
    await page.waitForFunction(() => { const c = document.querySelectorAll("#album .album-card"); return c.length === 1 && c[0].textContent.includes("brand"); });
    check((await page.textContent("#album-rule-text")).includes("print"), "the collection says which labels it gathers");
    await menuClick(page, "#album-rule-edit");
    await page.fill("#album-rule-form-labels", "nothing-here");
    await page.click("#album-rule-form button[type=submit]");
    await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 0 && document.querySelector("#album-rule-text").textContent.includes("nothing-here"));

    step("album adding: pictures go into a collection by its labels, uploaded into a folder chosen each time or added from the album; labels set after Show more keep the album shown (ADR-0187)");
    // An empty collection invites pictures instead of saying there are none.
    await page.waitForSelector("#album-drop-zone:not([hidden]) #album-drop-choose");
    check(!(await page.textContent("#album .album-where")).includes("No pictures found"), "an empty collection invites pictures");
    // A file uploaded into a collection asks for its folder and gets the collection's labels.
    await page.setInputFiles("#album-files", { name: "collected.png", mimeType: "image/png", buffer: own("collected") });
    await page.waitForSelector("dialog#album-target[open] #album-target-folder option:has-text('Logos')", { state: "attached" });
    check((await page.textContent("dialog#album-target")).includes("nothing-here"), "the folder's question names the labels the pictures get");
    check((await page.textContent("dialog#album-target")).includes("kept for this collection"), "the question says the folder is kept for the collection (ADR-0221)");
    await page.selectOption("#album-target-folder", { label: "PLAT › Logos" });
    await page.click("#album-target-ok");
    const collected = "#album .album-card:has(.album-name:text-is('collected'))";
    await page.waitForSelector(collected + " .album-label:text-is('nothing-here')");
    // The collection keeps the folder chosen, for everyone who adds to it (ADR-0221).
    const keptFolder = await page.evaluate(async () => {
      const r = await (await fetch("/api/album/folders?space=PLAT")).json();
      return [r.collections.find((c) => c.name === "Print")?.folder, r.folders.find((f) => f.name === "Logos")?.id];
    });
    check(keptFolder[0] && keptFolder[0] === keptFolder[1], "the collection keeps the folder chosen: " + JSON.stringify(keptFolder));
    check((await page.textContent("#album .status")).includes("Kept in the folder Logos."), "the album says which folder keeps the pictures");
    // A picture already in the album is added by giving it the collection's labels.
    await menuClick(page, "#album-add-existing");
    await page.waitForSelector("dialog#album-add[open] .album-card:has(.album-name:text-is('brand')) .album-pick");
    await page.click("dialog#album-add .album-card:has(.album-name:text-is('brand')) .album-pick");
    await page.waitForSelector("dialog#album-add .album-card:has(.album-name:text-is('brand')) .album-pick:text-is('Added')");
    await page.click("#album-add-done");
    await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 2);
    await page.waitForSelector(brandCard + " .album-label:text-is('nothing-here')");
    answer = true;
    await page.click(collected + " .album-more summary");
    await page.click(collected + " .album-delete");
    await page.waitForSelector(collected, { state: "detached" });
    // Labelling a picture after Show more keeps every picture shown; the
    // album pages by 48, so a folder of 50 is made, then put in the trash.
    const many = await page.evaluate(async (b64) => {
      const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
      const { item } = await (await fetch("/api/album/folders", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ space: "PLAT", name: "Many" }) })).json();
      for (let i = 1; i <= 50; i++) {
        await fetch(`/api/items/${item.id}/attachments?name=many-${String(i).padStart(2, "0")}.png`, { method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: bytes });
      }
      return item;
    }, png.toString("base64"));
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Many'))");
    await page.waitForSelector("#album .album-main > button:not([hidden]):text-is('Show more')");
    await page.click("#album .album-main > button:text-is('Show more')");
    await page.waitForFunction(() => document.querySelectorAll("#album .album-grid > li.album-card").length === 50);
    const lastCard = page.locator("#album .album-grid > li.album-card").last();
    await lastCard.locator(".album-labels-edit").click();
    await lastCard.locator(".album-labels-input").fill("Late");
    await lastCard.locator(".album-labels-input").press("Enter");
    await lastCard.locator(".album-label:text-is('late')").waitFor();
    check(await page.locator("#album .album-grid > li.album-card").count() === 50, "labelling after Show more keeps every picture shown");
    // Adding from the album to a folder copies or moves, as the dialog's
    // choice says, which the browser keeps (ADR-0222).
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))");
    await page.waitForSelector("#album-add-existing", { state: "attached" });
    const addPicture = async (name, mode, done) => {
      await menuClick(page, "#album-add-existing");
      await page.waitForSelector("dialog#album-add[open] #album-add-copy");
      await page.click(`#album-add-${mode}`);
      await page.fill("dialog#album-add input[type=search]", name);
      const card = `dialog#album-add .album-card:has(.album-name:text-is('${name}'))`;
      await page.click(card + " .album-pick");
      await page.waitForSelector(`${card} .album-pick:text-is('${done}')`);
      await page.click("#album-add-done");
      await page.waitForSelector("dialog#album-add", { state: "detached" });
    };
    await addPicture("many-01", "move", "Moved");
    await addPicture("many-02", "copy", "Added");
    await page.waitForSelector("#album .album-card:has(.album-name:text-is('many-01'))");
    await page.waitForSelector("#album .album-card:has(.album-name:text-is('many-02'))");
    const stayed = await page.evaluate(async (id) => (await (await fetch(`/api/album?folder=${id}&limit=200`)).json()).pictures.map((p) => p.attachment.name), many.id);
    check(!stayed.includes("many-01.png") && stayed.includes("many-02.png"), "a picture moved leaves its folder, a copy leaves the original: " + stayed.length);
    await menuClick(page, "#album-add-existing");
    await page.waitForSelector("dialog#album-add[open] #album-add-copy[aria-pressed=true]");
    await page.click("#album-add-done");
    // The two pictures added leave again, so later steps count as before.
    await page.evaluate(async () => {
      const { folders } = await (await fetch("/api/album/folders?space=PLAT")).json();
      const logos = folders.find((f) => f.name === "Logos");
      const { pictures } = await (await fetch(`/api/album?folder=${logos.id}&limit=200`)).json();
      for (const p of pictures.filter((p) => /^many-0[12]\.png$/.test(p.attachment.name))) {
        await fetch(`/api/items/${p.item.id}/attachments/${p.attachment.id}`, { method: "DELETE" });
      }
    });
    await page.evaluate(async (id) => fetch(`/api/items/${id}/trash`, { method: "POST" }), many.id);
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))");
    // A screenshot pasted at the top asks for its folder, is named by when
    // it was pasted, and the folder opens.
    await page.evaluate((b64) => {
      const dt = new DataTransfer();
      dt.items.add(new File([Uint8Array.from(atob(b64), (c) => c.charCodeAt(0))], "image.png", { type: "image/png" }));
      document.dispatchEvent(new ClipboardEvent("paste", { clipboardData: dt, bubbles: true, cancelable: true }));
    }, own("pasted").toString("base64"));
    await page.waitForSelector("dialog#album-target[open] #album-target-folder option:has-text('Logos')", { state: "attached" });
    await page.selectOption("#album-target-folder", { label: "PLAT › Logos" });
    await page.click("#album-target-ok");
    const pasted = "#album .album-card:has(.album-name:text-matches('^Pasted [0-9]{4}-'))";
    await page.waitForSelector(pasted);
    check((await page.textContent("#album .album-trail")).includes("Logos"), "the folder chosen at the top opens");
    answer = true;
    await page.click(pasted + " .album-more summary");
    await page.click(pasted + " .album-delete");
    await page.waitForSelector(pasted, { state: "detached" });
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))");
    await page.click("#album-tree .album-tree-row[data-tree-collection]:has(.album-tree-name:text-is('Print'))");
    await page.waitForSelector("#album-rule-text");
    // A collection is deleted from the album, into the trash; its pictures
    // stay where they are (ADR-0193).
    answer = true;
    await menuClick(page, "#album-collection-delete");
    await page.waitForSelector("#album-collection-restore");
    check((await page.textContent("#album .status")).includes('"Print" is in the trash.'), "a deleted collection goes to the trash");
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-collection]:has(.album-tree-name:text-is('Print'))", { state: "detached" }); // a deleted collection leaves the album
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.selectOption("#album-label", "logo");
    await page.waitForSelector(brandCard);
    answer = true;
    await page.click(brandCard + " .album-more summary"); // deleting is under More
    await page.click(brandCard + " .album-delete");
    await page.waitForSelector(brandCard, { state: "detached" });

    step("photos: a ZIP archive comes into a folder, a picture is marked as a favourite, shown on the timeline and in the viewer, chosen with all others and downloaded as one archive (ADR-0177)");
    // A stored ZIP archive as a photo app exports one, with an iPhone photo
    // the album does not take; the browser unpacks it.
    const storedZip = (files) => {
      const parts = [], central = [];
      let offset = 0;
      for (const [name, data] of files) {
        const n = Buffer.from(name);
        const local = Buffer.alloc(30);
        local.writeUInt32LE(0x04034b50, 0); local.writeUInt32LE(data.length, 18); local.writeUInt32LE(data.length, 22); local.writeUInt16LE(n.length, 26);
        const head = Buffer.alloc(46);
        head.writeUInt32LE(0x02014b50, 0); head.writeUInt32LE(data.length, 20); head.writeUInt32LE(data.length, 24); head.writeUInt16LE(n.length, 28); head.writeUInt32LE(offset, 42);
        parts.push(local, n, data);
        central.push(head, n);
        offset += 30 + n.length + data.length;
      }
      const dir = Buffer.concat(central);
      const end = Buffer.alloc(22);
      end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(files.length, 8); end.writeUInt16LE(files.length, 10); end.writeUInt32LE(dir.length, 12); end.writeUInt32LE(offset, 16);
      return Buffer.concat([...parts, dir, end]);
    };
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))");
    await page.waitForSelector("#album-add-existing", { state: "attached" });
    // The place is left behind on import, a choice this browser keeps (ADR-0177, ADR-0178).
    await openMenus(page, "#album-import-place");
    await page.selectOption("#album-import-place", "strip");
    await page.setInputFiles("#album-files", { name: "export.zip", mimeType: "application/zip", buffer: storedZip([["Export/holiday.png", own("holiday")], ["Export/IMG_2.HEIC", Buffer.from("heic")], ["__MACOSX/._holiday.png", Buffer.from("x")]]) });
    const holiday = "#album .album-card:has(.album-name:text-is('holiday'))";
    await page.waitForSelector(holiday);
    await page.waitForSelector("#album .status .notice");
    const imported = await page.textContent("#album .status");
    check(imported.includes("1 picture brought in.") && imported.includes("1 HEIC photo skipped"), "the archive's picture comes in and the HEIC photo is skipped with advice: " + imported);
    check((await page.getAttribute(holiday + " .album-thumb img", "src")).endsWith("/thumbnail?edge=400"), "the album shows thumbnails");

    step("album duplicates: a file already in the album is asked about before it is added, the view Duplicates shows it and deletes the duplicates at once after a warning (ADR-0196)");
    await page.setInputFiles("#album-files", { name: "holiday-again.png", mimeType: "image/png", buffer: own("holiday") });
    await page.waitForSelector("dialog#album-duplicates[open] .duplicate-row:has-text('holiday-again.png')");
    const asked = await page.textContent("dialog#album-duplicates");
    check(asked.includes("Same file") && asked.includes("holiday.png in Logos"), "the dialog names the same file and its folder: " + asked);
    check(await page.isChecked("dialog#album-duplicates input[type=checkbox]"), "a duplicate is skipped unless unticked");
    await page.click("#album-duplicates-skip");
    await page.waitForSelector("#album .status .notice:has-text('1 duplicate skipped.')");
    check(await page.locator("#album .album-card:has(.album-name:text-is('holiday-again'))").count() === 0, "the skipped file is not added");
    await page.setInputFiles("#album-files", { name: "holiday-again.png", mimeType: "image/png", buffer: own("holiday") });
    await page.click("dialog#album-duplicates[open] #album-duplicates-all");
    await page.waitForSelector("#album .album-card:has(.album-name:text-is('holiday-again'))");
    await page.click("#album-view-duplicates");
    await page.waitForSelector("#album .album-duplicate-group .album-card:has(.album-name:text-is('holiday-again')) .duplicate-same");
    const group = await page.textContent("#album .album-timeline");
    check(group.includes("The same file, 2 times") && group.includes("holiday"), "the view groups the same file: " + group);
    // Every duplicate goes at once after a warning; the older holiday stays.
    await page.click("#album-cleanup-start");
    await page.waitForSelector("dialog#album-cleanup[open] #album-cleanup-ok");
    const warned = await page.textContent("dialog#album-cleanup");
    check(warned.includes("cannot be restored") && warned.includes("1 picture will be deleted."), "the warning says the pictures are destroyed and how many go: " + warned);
    check(!(await page.$eval("#album-cleanup-alike", (b) => b.checked)), "pictures that only look the same stay unless ticked");
    await page.click("#album-cleanup-ok");
    await page.waitForSelector("#album .status .notice:has-text('1 duplicate deleted.')");
    await page.waitForSelector("#album .album-card:has(.album-name:text-is('holiday-again'))", { state: "detached" });
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))"); // back in the folder Logos, from the tree of folders
    await page.waitForSelector(holiday);
    check(await page.inputValue("#album-import-place") === "strip", "the choice to remove the place stays after the import");
    check((await page.locator("#album-import-place option").allTextContents()).join("|") === "Keep for every reader|Keep to me only|Remove from the file", "imports keep the place, keep it to oneself or remove it");
    await openMenus(page, "#album-import-place");
    await page.selectOption("#album-import-place", "");
    await page.click(holiday + " .album-favourite");
    await page.waitForSelector(holiday + " .album-favourite[aria-pressed=true]");
    await page.click("#album-view-favourites");
    await page.waitForFunction(() => { const c = document.querySelectorAll("#album .album-timeline .album-card"); return c.length === 1 && c[0].textContent.includes("holiday"); });
    await page.click("#album-view-timeline");
    await page.waitForSelector("#album .album-timeline h2.album-month");
    await page.click("#album .album-timeline .album-card:has(.album-name:text-is('holiday')) .album-open");
    await page.waitForSelector("dialog.photo-viewer[open] .photo-facts");
    check((await page.textContent("dialog.photo-viewer .photo-viewer-title")) === "holiday", "the viewer shows the picture chosen");
    // A place set by hand, on the map: a click sets the point (ADR-0182).
    await page.click("#photo-place-map");
    await page.waitForSelector("dialog.place-picker[open] canvas");
    const pickBox = await page.locator("dialog.place-picker canvas").boundingBox();
    await page.mouse.click(pickBox.x + pickBox.width / 2, pickBox.y + pickBox.height / 2);
    await page.click("#place-picker-ok");
    await page.waitForSelector("dialog.place-picker", { state: "detached" });
    await page.waitForSelector("#photo-place-remove");
    check(/-?\d+\.\d{5}, -?\d+\.\d{5}/.test(await page.textContent("dialog.photo-viewer .photo-facts")), "the place chosen on the map is the photo's");
    await page.click("#photo-place-remove");
    await page.waitForSelector("#photo-place-remove", { state: "detached" });
    // A time set by hand, with its offset, and back to the file's own (ADR-0198).
    await page.fill("#photo-time-input", "1987-06-05T04:03:02");
    await page.selectOption("#photo-time-offset", "+01:00");
    await page.click("#photo-time-save");
    await page.waitForSelector("#photo-time-reset");
    check((await page.textContent("dialog.photo-viewer .photo-facts")).includes("set by hand"), "the viewer says the time was set by hand");
    check((await page.textContent("dialog.photo-viewer .photo-facts")).includes("UTC+01:00"), "the viewer shows the offset set by hand");
    await page.click("#photo-time-reset");
    await page.waitForSelector("#photo-time-reset", { state: "detached" });
    // A quarter turn by hand shows the picture turned, and back again
    // (ADR-0231).
    const viewerSrc = () => page.getAttribute("dialog.photo-viewer .photo-viewer-img", "src");
    await page.click("#photo-turn-right");
    await page.waitForFunction(() => document.querySelector("dialog.photo-viewer .photo-facts")?.textContent.includes("turned by hand"));
    check(/[?&]o=\d$/.test(await viewerSrc()), "the viewer asks for the turned picture by its orientation");
    await page.click("#photo-turn-left");
    await page.waitForFunction(() => !document.querySelector("dialog.photo-viewer .photo-facts")?.textContent.includes("turned by hand"));
    check(!/[?&]o=/.test(await viewerSrc()), "turned back, the picture is shown as its file stands");
    await page.click("#photo-viewer-close");
    await page.waitForSelector("dialog.photo-viewer", { state: "detached" });
    // A picture hidden in the viewer leaves the timeline, is found under
    // Hidden and is shown again with the chosen pictures
    // (ADR-0292).
    await page.click("#album .album-timeline .album-card:has(.album-name:text-is('holiday')) .album-open");
    await page.waitForSelector("dialog.photo-viewer[open] #photo-hide");
    await page.click("#photo-hide");
    await page.waitForSelector("dialog.photo-viewer #photo-hide[aria-pressed=true]");
    await page.click("#photo-viewer-close");
    await page.waitForSelector("dialog.photo-viewer", { state: "detached" });
    await page.waitForSelector("#album .album-timeline .album-card:has(.album-name:text-is('holiday'))", { state: "detached" });
    await page.click("#album-view-hidden");
    await page.waitForFunction(() => { const c = document.querySelectorAll("#album .album-timeline .album-card"); return c.length === 1 && c[0].textContent.includes("holiday"); });
    await page.click("#album-choose");
    await page.click("#album-choose-all");
    await menuClick(page, "#album-bulk-unhide");
    await page.waitForFunction(() => /1 picture shown again\./.test(document.querySelector("#album")?.textContent || ""));
    await page.waitForSelector("#album .album-timeline .album-card", { state: "detached" });
    await page.click("#album-view-timeline");
    await page.waitForSelector("#album .album-timeline .album-card:has(.album-name:text-is('holiday'))");
    // A place in Bern names the town: Places lists it under its country,
    // and the town shows its pictures (ADR-0293).
    const holidayPic = (await (await page.request.get(base + "/api/album?q=holiday&order=taken")).json()).pictures.find((p) => p.attachment.name.startsWith("holiday."));
    const geotag = `${base}/api/items/${holidayPic.item.id}/attachments/${holidayPic.attachment.id}/geotag`;
    check((await page.request.put(geotag, { data: { lat: 46.948, lon: 7.4474, name: "" } })).status() === 200, "a place is set on the picture");
    await page.click("#album-view-towns");
    await page.waitForSelector("#album-towns .album-town[data-town='CH/BE/Bern']");
    check(/\(\d+\)$/.test(await page.textContent("#album-towns h2.album-country[data-country=CH]")), "the town stands under its country, with its pictures counted");
    check((await page.textContent("#album-towns .album-towns-credit")).includes("GeoNames"), "the names are credited");
    check(/list of /.test(await page.textContent("#album-towns .album-towns-credit")), "the credit names the list's date");
    // The towns stand by region; a region shows all its towns' pictures
    // (ADR-0300).
    await page.click("#album-towns .album-region-open[data-region='CH/BE']");
    await page.waitForSelector("#album .album-timeline .album-card:has(.album-name:text-is('holiday'))");
    check((await page.textContent("#album-town-name")).startsWith("Canton of Bern · "), "a region's pictures are headed by its name");
    await page.click("#album-towns-back");
    await page.click("#album-towns .album-town[data-town='CH/BE/Bern']");
    await page.waitForSelector("#album .album-timeline .album-card:has(.album-name:text-is('holiday'))");
    check((await page.textContent("#album-town-name")).startsWith("Bern, Canton of Bern"), "the town's pictures are headed by its name, its region in the reader's language");
    await page.click("#album-towns-back");
    await page.waitForSelector("#album-towns .album-town[data-town='CH/BE/Bern']");
    check((await page.request.delete(geotag)).status() === 200, "the place is removed again");
    await page.click("#album-view-timeline");
    await page.waitForSelector("#album .album-timeline .album-card:has(.album-name:text-is('holiday'))");
    await page.click("#album-choose");
    await page.click("#album-choose-all");
    check(/^[1-9]\d* pictures? chosen$/.test(await page.textContent("#album-chosen-count")), "all shown pictures are chosen");
    const [archive] = await Promise.all([page.waitForEvent("download"), page.click("#album-bulk-zip")]);
    check(archive.suggestedFilename() === "album.zip", "the chosen pictures download as one archive");
    // The chosen pictures' time is shifted by an hour (ADR-0198).
    await menuClick(page, "#album-bulk-time");
    await page.waitForSelector("dialog.photo-time-dialog[open]");
    await page.click("#album-time-mode-shift");
    await page.fill("#album-shift-hours", "1");
    await page.click("#album-time-ok");
    await page.waitForSelector("dialog.photo-time-dialog", { state: "detached" });
    await page.waitForFunction(() => /Time set for \d+ pictures?\./.test(document.querySelector("#album")?.textContent || ""));
    // The chosen pictures are turned and turned back (ADR-0231).
    await menuClick(page, "#album-bulk-turn-right");
    await page.waitForFunction(() => /\d+ pictures? turned\./.test(document.querySelector("#album")?.textContent || ""));
    check(await page.locator("#album .album-thumb img[src*='o=']").count() > 0, "the cards of turned pictures show them turned");
    await menuClick(page, "#album-bulk-turn-left");
    await page.waitForFunction(() => !document.querySelector("#album .album-thumb img[src*='o=']"));
    await page.click("#album-choose");
    await page.click("#album-view-map");
    await page.waitForSelector("#album .photo-map-note");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))");
    await page.waitForSelector("#album-add-existing", { state: "attached" }); // back in the folder, with its tools
    // A picture dragged onto a folder below moves there, and back onto a
    // folder above it in the trail (ADR-0184), keeping its identity
    // (ADR-0188).
    await menuClick(page, "#album-new-folder");
    await page.fill("#album-folder-name", "Prints");
    await page.click("#album .album-new-folder button[type=submit]");
    const prints = "#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Prints'))";
    await page.waitForSelector(prints);
    check((await page.getAttribute(prints, "title")) === "Drop pictures here to move or copy them into Prints, or a folder to move it there.", "a folder says that it takes dropped pictures and folders");
    // Where pictures are dropped, a menu asks to move or copy them (ADR-0226).
    await page.locator(holiday).dragTo(page.locator(prints));
    await page.waitForSelector("#album-drop-menu #album-drop-move:focus");
    check((await page.getAttribute("#album-drop-menu", "aria-label")) === "Move or copy the picture to Prints", "the menu names what it moves or copies, and where");
    await page.click("#album-drop-move");
    await page.waitForSelector(holiday, { state: "detached" });
    check((await page.textContent("#album .status")).includes("1 picture moved with its versions"), "the dragged picture is moved into the folder it is dropped onto");
    await page.click(prints);
    await page.waitForSelector(holiday);
    // A moved picture is the same picture: it stays a favourite (ADR-0188).
    check(await page.locator(holiday + " .album-favourite[aria-pressed=true]").count() === 1, "a moved picture stays a favourite");
    await page.locator(holiday).dragTo(page.locator("#album .album-trail button:has-text('Logos')"));
    await page.click("#album-drop-move");
    await page.waitForSelector(holiday, { state: "detached" });
    await page.click("#album .album-trail button:has-text('Logos')");
    await page.waitForSelector(holiday);
    check(await page.locator(prints).count() === 1, "a picture dropped onto a folder of the trail goes back up");
    // Escape keeps the picture where it is; "Copy here" copies it.
    await page.locator(holiday).dragTo(page.locator(prints));
    await page.waitForSelector("#album-drop-menu");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#album-drop-menu", { state: "detached" });
    await page.locator(holiday).dragTo(page.locator(prints));
    await page.click("#album-drop-copy");
    await page.waitForSelector("#album .status :text('1 picture copied.')");
    check(await page.locator(holiday).count() === 1, "a copied picture stays where it was");
    const copies = await page.evaluate(async () => {
      const { folders } = await (await fetch("/api/album/folders?space=PLAT")).json();
      const logos = folders.find((f) => f.name === "Logos");
      const sub = (await (await fetch(`/api/album/folders?parent=${logos.id}`)).json()).folders.find((f) => f.name === "Prints");
      const { pictures } = await (await fetch(`/api/album?folder=${sub.id}`)).json();
      // The copy leaves again, so the duplicates step counts as before.
      for (const p of pictures) await fetch(`/api/items/${p.item.id}/attachments/${p.attachment.id}`, { method: "DELETE" });
      return pictures.map((p) => p.attachment.name);
    });
    check(copies.length === 1 && copies[0] === "holiday.png", "the copy is in the folder it was dropped onto: " + copies.join(", "));
    // A video comes into the folder with a poster the browser takes from
    // it, and plays in the viewer (ADR-0189). The browser records it, so
    // the test carries no media file.
    const webm = await page.evaluate(async () => {
      const c = document.createElement("canvas");
      c.width = 64;
      c.height = 48;
      const g = c.getContext("2d");
      const rec = new MediaRecorder(c.captureStream(10), { mimeType: "video/webm" });
      const parts = [];
      rec.ondataavailable = (e) => parts.push(e.data);
      const stopped = new Promise((r) => { rec.onstop = r; });
      rec.start();
      for (let i = 0; i < 12; i++) {
        g.fillStyle = `hsl(${i * 30}, 80%, 50%)`;
        g.fillRect(0, 0, 64, 48);
        await new Promise((r) => setTimeout(r, 100));
      }
      rec.stop();
      await stopped;
      return Array.from(new Uint8Array(await new Blob(parts, { type: "video/webm" }).arrayBuffer()));
    });
    await page.setInputFiles("#album-files", { name: "clip.webm", mimeType: "video/webm", buffer: Buffer.from(webm) });
    const clipCard = "#album .album-card:has(.album-name:text-is('clip'))";
    await page.waitForSelector(clipCard + " .album-video-badge");
    check(await page.locator(clipCard + " .album-video-chip").count() === 1, "a video is marked as one on its card");
    const clipPoster = await page.waitForSelector(clipCard + " .album-video img");
    await page.waitForFunction((img) => img.isConnected && img.complete && img.naturalWidth > 0, clipPoster);
    await page.selectOption("#album select[aria-label=Kind]", "video");
    await page.waitForFunction(() => [...document.querySelectorAll("#album .album-card .album-name")].map((n) => n.textContent).join() === "clip");
    await page.click(clipCard + " .album-open");
    await page.waitForSelector("dialog.photo-viewer[open] video.photo-viewer-video[src]");
    await page.click("#photo-viewer-close");
    await page.selectOption("#album select[aria-label=Kind]", "");
    // A folder is moved with what it holds: by Move folder into a folder
    // chosen, up by dragging it onto the trail, and down by dragging it
    // onto a folder beside it (ADR-0200).
    await menuClick(page, "#album-new-folder");
    await page.fill("#album-folder-name", "Sub");
    await page.click("#album .album-new-folder button[type=submit]");
    const sub = "#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Sub'))";
    await page.click(sub);
    await menuClick(page, "#album-folder-move");
    await page.waitForFunction(() => [...document.querySelectorAll("#album-folder-move-target option")].some((o) => o.textContent.endsWith("› Prints")));
    const intoPrints = await page.evaluate(() => [...document.querySelectorAll("#album-folder-move-target option")].find((o) => o.textContent.endsWith("› Prints")).value);
    check(await page.evaluate(() => ![...document.querySelectorAll("#album-folder-move-target option")].some((o) => o.textContent.endsWith("› Sub"))), "a folder is not offered to move into itself");
    await page.selectOption("#album-folder-move-target", intoPrints);
    await page.click("#album-folder-move-form button[type=submit]");
    await page.waitForSelector("#album .album-trail button:has-text('Prints')");
    check((await page.textContent("#album .status")).includes('"Sub" moved with everything in it.'), "a folder moved by Move folder says so");
    check((await page.textContent("#album .album-trail strong")) === "Sub", "the trail leads to the folder where it went");
    // The tree shows where the folder lies: one level below the folder it
    // is in (ADR-0301).
    const depthOf = (name) => page.evaluate((n) => {
      const row = [...document.querySelectorAll("#album-tree .album-tree-row[data-tree-folder]")].find((r) => r.querySelector(".album-tree-name").textContent === n);
      return row ? Number(row.closest("li").style.getPropertyValue("--depth")) : -1;
    }, name);
    await page.click("#album .album-trail button:has-text('Prints')");
    await page.waitForSelector(sub);
    const printsDepth = await depthOf("Prints");
    check(await depthOf("Sub") === printsDepth + 1, "the tree shows the folder moved inside the folder where it went");
    await page.locator(sub).dragTo(page.locator("#album .album-trail button:has-text('Logos')"));
    await page.waitForFunction((d) => {
      const row = [...document.querySelectorAll("#album-tree .album-tree-row[data-tree-folder]")].find((r) => r.querySelector(".album-tree-name").textContent === "Sub");
      return row && Number(row.closest("li").style.getPropertyValue("--depth")) === d;
    }, printsDepth);
    check((await page.textContent("#album .status")).includes('"Sub" moved with everything in it.'), "a folder dropped onto the trail goes up");
    await page.click("#album .album-trail button:has-text('Logos')");
    await page.waitForSelector(sub);
    await page.locator(sub).dragTo(page.locator(prints));
    await page.waitForFunction((d) => {
      const row = [...document.querySelectorAll("#album-tree .album-tree-row[data-tree-folder]")].find((r) => r.querySelector(".album-tree-name").textContent === "Sub");
      return !row || Number(row.closest("li").style.getPropertyValue("--depth")) === d + 1;
    }, printsDepth);
    check(await page.locator(prints).count() === 1, "a folder dropped onto a folder beside it goes into it");
    // A folder is deleted from the album, into the trash with what is in
    // it, and its page restores it (ADR-0190).
    await page.click(prints);
    await page.waitForSelector("#album-folder-delete", { state: "attached" });
    answer = true;
    await menuClick(page, "#album-folder-delete");
    await page.waitForSelector("#album-folder-restore");
    check((await page.textContent("#album .status")).includes('"Prints" is in the trash.'), "a deleted folder goes to the trash");
    await page.waitForSelector(prints, { state: "detached" }); // a deleted folder leaves the album
    // The album is left at its top, as the steps after it begin there.
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Logos'))");
    // Administrators see the place search on, and may turn it off (ADR-0182).
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#places-search", { state: "attached" });
    check(await page.isChecked("#places-search"), "the place search is on until administrators turn it off");
    await page.goto(base + "/#/album");
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]");

    step("album edit: a picture is cut square, mirrored and brightened in the viewer and saved as a new version that keeps its place in the stack (ADR-0294)");
    const editPng = await page.evaluate(async () => {
      const c = document.createElement("canvas");
      c.width = 160; c.height = 90;
      const g = c.getContext("2d");
      g.fillStyle = "#c63"; g.fillRect(0, 0, 80, 90);
      g.fillStyle = "#36c"; g.fillRect(80, 0, 80, 90);
      const b = await new Promise((done) => c.toBlob(done, "image/png"));
      return Array.from(new Uint8Array(await b.arrayBuffer()));
    });
    await menuClick(page, "#album-new-folder");
    await page.selectOption("#album-folder-space", "PLAT");
    await page.fill("#album-folder-name", "Edits");
    await page.click("#album .album-new-folder button[type=submit]");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))");
    await page.waitForSelector("#album-add-existing", { state: "attached" });
    await page.setInputFiles("#album-files", { name: "sunset.png", mimeType: "image/png", buffer: Buffer.from(editPng) });
    const sunset = "#album .album-card:has(.album-name:text-is('sunset'))";
    await page.click(sunset + " .album-open");
    await page.waitForSelector("dialog.photo-viewer[open] #photo-edit");
    await page.click("#photo-edit");
    await page.waitForSelector("dialog.photo-edit-dialog[open] #photo-edit-canvas");
    check(await page.isDisabled("#photo-edit-save"), "an edit that changes nothing is not saved");
    await page.selectOption("#photo-edit-aspect", "1");
    await page.click("#photo-edit-mirror-across");
    await page.$eval("#photo-edit-brightness", (el) => { el.value = "120"; el.dispatchEvent(new Event("input", { bubbles: true })); });
    check((await page.textContent("label[for=photo-edit-brightness] output")) === "120 %", "the brightness chosen is shown");
    await page.waitForFunction(() => !document.querySelector("#photo-edit-save").disabled);
    await page.click("#photo-edit-save");
    await page.waitForSelector("dialog.photo-edit-dialog", { state: "detached" });
    await page.waitForSelector("dialog.photo-viewer", { state: "detached" });
    await page.waitForSelector("#album li.album-stack:has(.album-name:text-is('sunset')) .album-stack-count:text-is('2')");
    const edited = (await (await page.request.get(base + "/api/album?q=sunset")).json()).pictures[0];
    check(edited.attachment.photo?.width === 90 && edited.attachment.photo?.height === 90 && edited.versions.length === 1, "the new version is the square cut, the picture as it was its older version");
    // Straightened and given a look, the cut narrows so no corner is empty
    // (ADR-0299).
    await page.setInputFiles("#album-files", { name: "dawn.png", mimeType: "image/png", buffer: Buffer.from(editPng) });
    const dawn = "#album .album-card:has(.album-name:text-is('dawn'))";
    await page.click(dawn + " .album-open");
    await page.waitForSelector("dialog.photo-viewer[open] #photo-edit");
    await page.click("#photo-edit");
    await page.waitForSelector("dialog.photo-edit-dialog[open] #photo-edit-canvas");
    await page.$eval("#photo-edit-straighten", (el) => { el.value = "10"; el.dispatchEvent(new Event("input", { bubbles: true })); });
    check((await page.textContent("label[for=photo-edit-straighten] output")) === "10°", "the angle chosen is shown");
    await page.selectOption("#photo-edit-look", "mono");
    check((await page.textContent("label[for=photo-edit-saturation] output")) === "0 %", "a look sets the sliders");
    await page.waitForFunction(() => !document.querySelector("#photo-edit-save").disabled);
    await page.click("#photo-edit-save");
    await page.waitForSelector("dialog.photo-edit-dialog", { state: "detached" });
    await page.waitForSelector("#album li.album-stack:has(.album-name:text-is('dawn')) .album-stack-count:text-is('2')");
    const straightened = (await (await page.request.get(base + "/api/album?q=dawn")).json()).pictures[0];
    check(straightened.attachment.photo?.width < 160 && straightened.attachment.photo?.height < 90 && straightened.attachment.photo?.width > 100, "a straightened picture is cut within its turned frame: " + JSON.stringify(straightened.attachment.photo));

    step("album comments: a picture is commented on as a whole and on an area marked by dragging; the area is numbered on the picture and the thread is answered (ADR-0306)");
    // A picture of its own: the top of a stack of versions opens no viewer.
    const noonPng = await page.evaluate(async () => {
      const c = document.createElement("canvas");
      c.width = 200; c.height = 120;
      const g = c.getContext("2d");
      g.fillStyle = "#2a7"; g.fillRect(0, 0, 200, 120);
      g.fillStyle = "#fd3"; g.fillRect(120, 20, 60, 60);
      const b = await new Promise((done) => c.toBlob(done, "image/png"));
      return Array.from(new Uint8Array(await b.arrayBuffer()));
    });
    await page.setInputFiles("#album-files", { name: "noon.png", mimeType: "image/png", buffer: Buffer.from(noonPng) });
    const noon = "#album .album-card:has(.album-name:text-is('noon'))";
    await page.click(noon + " .album-open");
    await page.waitForSelector("dialog.photo-viewer[open] #pic-comments #pic-comment-text");
    await page.fill("#pic-comment-text", "Too dark on the left");
    await page.click("#pic-comment-add");
    await page.waitForSelector("#pic-threads .pic-thread:has-text('Too dark on the left')");
    await page.click("#pic-comment-mark");
    {
      const box = await page.locator("#pic-comment-layer").boundingBox();
      await page.mouse.move(box.x + box.width * 0.5, box.y + box.height * 0.2);
      await page.mouse.down();
      await page.mouse.move(box.x + box.width * 0.9, box.y + box.height * 0.8, { steps: 4 });
      await page.mouse.up();
    }
    await page.waitForSelector("#pic-comment-marked");
    await page.fill("#pic-comment-text", "Crop here");
    await page.click("#pic-comment-add");
    await page.waitForSelector("#pic-comment-layer .pic-comment-area[data-comment] .pic-comment-badge:text-is('1')");
    const noonPic = (await (await page.request.get(base + "/api/album?q=noon")).json()).pictures[0];
    {
      const pic = noonPic;
      const comments = (await (await page.request.get(`${base}/api/items/${pic.item.id}/comments`)).json()).comments;
      const area = comments.find((c) => c.text === "Crop here");
      check(area?.anchor.file === pic.first && area.anchor.version === pic.attachment.id && area.anchor.rects?.length === 1 && !area.anchor.page,
        "the comment names the picture's first version, the version shown and one area: " + JSON.stringify(area?.anchor));
    }
    await page.locator("#pic-threads .pic-thread:has-text('Crop here') button:has-text('Reply')").click();
    await page.fill(".pic-comment-reply-text", "Done.");
    await page.locator("#pic-threads .pic-thread:has-text('Crop here') button[type=submit]").click();
    await page.waitForSelector("#pic-threads .pic-thread:has-text('Crop here') .replies:has-text('Done.')");
    await page.click("#photo-viewer-close");
    // The folder holds again what the steps after this one expect of it.
    check((await page.request.delete(`${base}/api/items/${noonPic.item.id}/attachments/${noonPic.attachment.id}`)).ok(), "the commented picture is deleted again");
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))");

    step("album column: the views and a tree of folders stand beside the pictures; a folder is found by name and opened from any view, and what is done there stands in menus (ADR-0301)");
    {
      const edits = "#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))";
      await page.waitForSelector(edits);
      check(await page.getAttribute("#album-view-folders", "aria-pressed") === "true", "at the top of the folders, All pictures is marked");
      await page.click("#album-view-timeline");
      await page.waitForSelector("#album-title:text-is('Timeline')");
      check(await page.isHidden("#album-add") && await page.isHidden("#album-folder-menu"), "a view that shows no folder adds nothing and changes no folder");
      await page.fill("#album-tree-search", "edi");
      await page.waitForFunction(() => {
        const rows = [...document.querySelectorAll("#album-tree .album-tree-row[data-tree-folder] .album-tree-name")].map((e) => e.textContent);
        return rows.includes("Edits") && !rows.includes("Logos");
      });
      await page.click(edits);
      await page.waitForSelector("#album .album-trail strong:text-is('Edits')");
      await page.fill("#album-tree-search", "");
      await page.waitForSelector(edits + "[aria-current=true]");
      check(await page.getAttribute("#album-view-folders", "aria-pressed") === "false", "an open folder is marked in the tree, not among the views");
      // What adds pictures and what changes the folder are menus beside the trail.
      await page.click("#album-add");
      await page.waitForSelector("#album-upload");
      await page.keyboard.press("Escape");
      await page.waitForSelector("#album-upload", { state: "hidden" });
      await page.click("#album-folder-menu");
      await page.waitForSelector("#album-folder-delete");
      check((await page.locator("#album .album-manage button").allTextContents()).join("|") === "New folder|New collection|Move folder|Links…|Hide folder|Move folder to trash", "the menu of a folder holds what changes it");
      await page.click("#album-new-folder");
      await page.waitForSelector("#album-folder-name");
      check(await page.isHidden("#album-folder-delete"), "the menu closes once an entry is chosen");
      await menuClick(page, "#album-new-folder");
      await page.waitForSelector("#album-folder-name", { state: "hidden" });
      // On a narrow screen the column opens with a button.
      const size = page.viewportSize();
      await page.setViewportSize({ width: 600, height: 800 });
      await page.waitForSelector("#album-side", { state: "hidden" });
      await page.click("#album-side-toggle");
      await page.waitForSelector("#album-view-folders");
      await page.click("#album-view-folders");
      await page.waitForSelector("#album-side", { state: "hidden" });
      await page.setViewportSize(size);
      await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))");
    }

    step("album hidden folder: a reader hides a folder with what lies below it, finds it under Hidden and shows it again; a card hides its picture (ADR-0297)");
    const sunsetCard = (where) => `${where} li.album-card:has(.album-name:text-is('sunset'))`;
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))");
    await page.waitForSelector("#album-folder-hide[aria-pressed=false]", { state: "attached" });
    await menuClick(page, "#album-folder-hide");
    await page.waitForSelector("#album-folder-hide[aria-pressed=true]", { state: "attached" });
    await page.waitForSelector(sunsetCard("#album .album-grid") + " .album-hidden-chip");
    check(await page.isDisabled(sunsetCard("#album .album-grid") + " .album-hide"), "a picture hidden with its folder is shown again with the folder");
    await page.click("#album-view-timeline");
    await page.waitForSelector("#album .album-timeline .album-card");
    check(await page.locator(sunsetCard("#album .album-timeline")).count() === 0, "a hidden folder's picture leaves the timeline");
    await page.click("#album-view-hidden");
    await page.waitForSelector("#album-hidden-folders li .album-folder-unhide");
    await page.waitForSelector(sunsetCard("#album .album-timeline"));
    await page.click("#album-hidden-folders li .album-folder-unhide");
    await page.waitForSelector("#album-hidden-folders li", { state: "detached" });
    await page.click("#album-view-timeline");
    await page.waitForSelector(sunsetCard("#album .album-timeline"));
    await menuClick(page, sunsetCard("#album .album-timeline") + " .album-hide");
    await page.waitForSelector(sunsetCard("#album .album-timeline"), { state: "detached" });
    await page.click("#album-view-hidden");
    await page.waitForSelector(sunsetCard("#album .album-timeline") + " .album-hide[aria-pressed=true]", { state: "attached" });
    await menuClick(page, sunsetCard("#album .album-timeline") + " .album-hide");
    await page.waitForSelector(sunsetCard("#album .album-timeline"), { state: "detached" });
    await page.click("#album-view-folders"); // the first view is the top of the folders
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))");

    step("album link: who may edit a folder shows it by a link; whoever holds the address sees its pictures without signing in, until the link is ended (ADR-0295)");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))");
    await page.waitForSelector("#album-links", { state: "attached" });
    await menuClick(page, "#album-links");
    await page.waitForSelector("dialog.album-links-dialog[open] #album-links-none");
    await page.fill("#album-link-name", "Shown to guests");
    await page.click("#album-link-make");
    await page.waitForSelector("#album-link-address");
    const linkURL = await page.inputValue("#album-link-address");
    check(/\/s\/otalb_[A-Za-z0-9_-]{40,}$/.test(linkURL), "the link's address carries its secret: " + linkURL.replace(/otalb_.*/, "otalb_…"));
    await page.waitForSelector("#album-link-list li.album-link");
    // A browser nobody is signed in with.
    const linkGuests = await browser.newContext();
    const linkGuest = await linkGuests.newPage();
    await linkGuest.goto(base + new URL(linkURL).pathname);
    await linkGuest.waitForSelector("#share-grid .share-tile img");
    check((await linkGuest.textContent("#share-name")) === "Shown to guests", "the page is headed as the link is named");
    check(await linkGuest.locator("#share-grid .share-tile").count() === 2, "the page shows the folder's pictures");
    const linkGuestText = await linkGuest.textContent("body");
    check(!linkGuestText.includes("sunset") && !linkGuestText.includes("Edits"), "the page names neither the pictures nor the folder");
    await linkGuest.click("#share-grid .share-tile >> nth=0");
    await linkGuest.waitForSelector("dialog.share-viewer[open] img");
    check(await linkGuest.isHidden("#share-original"), "a link without the files offers none");
    await linkGuest.click("#share-viewer-close");
    answer = true;
    await page.click("#album-link-list .album-link-end");
    await page.waitForSelector("#album-links-none");
    check((await linkGuest.goto(base + new URL(linkURL).pathname)).status() === 404, "an ended link's address shows nothing");
    await linkGuests.close();
    await page.click("#album-links-close");
    await page.waitForSelector("dialog.album-links-dialog", { state: "detached" });
    await page.click("#album .album-trail button:has-text('All pictures')");
    await page.waitForSelector("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Edits'))");

    step("album presentation: a folder's pictures are slides by name, with speaker's notes, a presentation window, laser pointer, zoom and stepping (ADR-0176)");
    // A picture of 160 by 90 pixels, so the slides have a size to fit.
    const slidePng = await page.evaluate(async () => {
      const c = document.createElement("canvas");
      c.width = 160; c.height = 90;
      const g = c.getContext("2d");
      g.fillStyle = "#2a6"; g.fillRect(0, 0, 160, 90);
      const b = await new Promise((done) => c.toBlob(done, "image/png"));
      return Array.from(new Uint8Array(await b.arrayBuffer()));
    });
    await page.goto(base + "/#/album");
    await page.waitForSelector("#album .album-card img");
    await menuClick(page, "#album-new-folder");
    await page.selectOption("#album-folder-space", "PLAT");
    await page.fill("#album-folder-name", "Talk");
    await page.click("#album .album-new-folder button[type=submit]");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Talk'))");
    await page.waitForSelector("#album-add-existing", { state: "attached" });
    await page.setInputFiles("#album-files", [
      { name: "10 Outlook.png", mimeType: "image/png", buffer: Buffer.from(slidePng) },
      { name: "2 Plan.png", mimeType: "image/png", buffer: Buffer.from(slidePng) },
      { name: "12 Clip.webm", mimeType: "video/webm", buffer: Buffer.from(webm) },
    ]);
    // The two slides are the same picture, chosen twice; both are added.
    await page.waitForSelector("dialog#album-duplicates[open] .duplicate-match:has-text('Chosen twice: 10 Outlook.png')");
    await page.click("#album-duplicates-all");
    await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 3);
    const planCard = "#album .album-card:has(.album-name:text-is('2 Plan'))";
    await page.click(planCard + " .album-notes-edit");
    await page.fill(planCard + " .album-notes-input", "Start with the plan.\nThen the budget.");
    await page.click(planCard + " .album-notes-save");
    await page.waitForSelector(planCard + ' .album-notes-edit:text-is("Edit speaker\'s notes")');
    await page.waitForSelector("#album-present:not([hidden]):text-is('Present 3 pictures')");
    const [show] = await Promise.all([page.waitForEvent("popup"), page.click("#album-present")]);
    show.on("pageerror", (e) => problems.push("presentation window: " + e.message));
    await page.waitForSelector("#present-console #present-name:text-is('2 Plan')"); // by name, numbers by value
    check(await page.textContent("#present-counter") === "1 / 3", "the console counts the slides, a video among them");
    check((await page.textContent("#present-notes .present-notes-text")) === "Start with the plan.\nThen the budget.", "the notes of the slide show");
    // Long notes scroll inside their box rather than run out of it.
    check(await page.$eval("#present-notes", (box) => {
      const text = box.querySelector(".present-notes-text");
      const kept = text.textContent;
      text.textContent = "A line of notes.\n".repeat(400);
      const ok = text.scrollHeight > text.clientHeight && text.getBoundingClientRect().bottom <= box.getBoundingClientRect().bottom + 1;
      text.textContent = kept;
      return ok;
    }), "long notes scroll inside their box");
    check(await page.locator("header.top").isHidden(), "the console takes the whole window");
    await show.waitForSelector("#present-show #show-waiting[hidden]", { state: "attached" });
    await show.waitForFunction(() => { const i = document.querySelector("#show-stage img"); return i && i.complete && i.naturalWidth === 160 && i.alt === "2 Plan"; });
    await page.waitForSelector("#present-link.ok");
    await show.keyboard.press("ArrowRight"); // the presentation window's keys step too
    await page.waitForSelector("#present-name:text-is('10 Outlook')");
    await show.waitForFunction(() => document.querySelector("#show-stage img").alt === "10 Outlook");
    await page.waitForSelector("#present-notes p.muted"); // no notes for this slide
    await page.keyboard.press("ArrowLeft");
    await page.waitForSelector("#present-name:text-is('2 Plan')");
    await page.click("#present-zoom-in");
    await page.waitForSelector("#present-zoom:text-is('125 %')");
    await show.waitForFunction(() => document.querySelector("#show-stage").classList.contains("zoomed"));
    await page.keyboard.press("0");
    await show.waitForFunction(() => !document.querySelector("#show-stage").classList.contains("zoomed"));
    await page.keyboard.press("l");
    await page.waitForSelector("#present-laser[aria-pressed=true]");
    const stageBox = await page.locator("#present-current").boundingBox();
    await page.mouse.move(stageBox.x + stageBox.width / 2 - 5, stageBox.y + stageBox.height / 2 - 5);
    await page.mouse.move(stageBox.x + stageBox.width / 2, stageBox.y + stageBox.height / 2);
    await show.waitForFunction(() => {
      const c = document.querySelector("#show-stage canvas");
      const g = c.getContext("2d");
      const d = g.getImageData(Math.floor(c.width / 2), Math.floor(c.height / 2), 1, 1).data;
      return d[0] > 200 && d[1] < 100; // the laser's red dot, mid-slide in the other window too
    });
    await page.keyboard.press("b");
    await show.waitForSelector("#show-stage .present-black:not([hidden])");
    await page.keyboard.press("b");
    // A video is a slide too: the space bar plays it, with sound in the
    // presentation window only, and it is not zoomed (ADR-0192).
    await page.keyboard.press("End");
    await page.waitForSelector("#present-name:text-is('12 Clip')");
    await page.waitForSelector("#present-laser[aria-pressed=false]"); // the laser goes away on a video by itself
    await show.waitForSelector("#show-stage video.present-video[src]:not([hidden])");
    check(await page.$eval("#present-current video", (v) => v.muted), "the console plays a video without sound");
    await page.keyboard.press(" ");
    await show.waitForFunction(() => { const v = document.querySelector("#show-stage video"); return v.currentTime > 0 || !v.paused; });
    check(await page.textContent("#present-counter") === "3 / 3", "the space bar plays a video rather than moving on");
    await page.click("#present-zoom-in");
    check(await page.textContent("#present-zoom") === "", "a video is not zoomed");
    await page.keyboard.press("Home");
    await show.waitForFunction(() => { const v = document.querySelector("#show-stage video"); return v.hidden && !v.hasAttribute("src"); });
    // Ending closes the presentation window; it may close during the click.
    await Promise.all([show.isClosed() ? null : show.waitForEvent("close"), page.click("#present-end")]);
    check(show.isClosed(), "ending closes the presentation window");
    await page.waitForSelector("#album");

    step("album rename: a picture is renamed from its card's menu, keeping its file type (ADR-0180)");
    await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Talk'))");
    const outlookCard = "#album .album-card:has(.album-name:text-is('10 Outlook'))";
    await page.waitForSelector(outlookCard);
    await page.click(outlookCard + " .album-more summary");
    await page.click(outlookCard + " .album-rename");
    await page.fill("#album .album-rename-input", "3 Outlook");
    await page.press("#album .album-rename-input", "Enter");
    await page.waitForSelector("#album .album-card .album-name:text-is('3 Outlook')");
    await page.waitForSelector("#album .notice:has-text('Renamed to 3 Outlook')");
    const renamedPictures = await page.evaluate(async () => (await (await fetch("/api/album?q=Outlook")).json()).pictures.map((p) => p.attachment.name));
    check(renamedPictures.includes("3 Outlook.png"), "the renamed picture keeps its extension: " + renamedPictures);
    await page.click("#album .album-card:has(.album-name:text-is('2 Plan')) .album-more summary");
    await page.click("#album .album-card:has(.album-name:text-is('2 Plan')) .album-rename");
    await page.fill("#album .album-rename-input", "something else");
    await page.press("#album .album-rename-input", "Escape"); // Escape keeps the name
    await page.waitForSelector("#album .album-card .album-name:text-is('2 Plan')");

    step("album order of slides: a folder's pictures are dragged into an order of their own, in the album and in the presenter's strip, and presented so (ADR-0195)");
    {
      const names = () => page.$$eval("#album .album-grid > .album-card .album-name", (els) => els.map((e) => e.textContent).join(" | "));
      const cardOf = (name) => `#album .album-grid > .album-card:has(.album-name:text-is('${name}'))`;
      // A folder opens in the order of its slides by default (ADR-0259).
      check(await page.inputValue("#album-sort") === "slides", "a folder is shown in the order of its slides by default");
      await page.waitForFunction(() => [...document.querySelectorAll("#album .album-grid > .album-card .album-name")].map((e) => e.textContent).join(" | ") === "2 Plan | 3 Outlook | 12 Clip");
      await page.waitForSelector("#album-order-hint:not([hidden])");
      check(await page.locator("#album-order-reset").isHidden(), "no order to forget before one is set");
      // Dropped onto the left half of a picture, a picture goes before it.
      await page.dragAndDrop(cardOf("12 Clip"), cardOf("2 Plan"), { targetPosition: { x: 4, y: 40 } });
      await page.waitForFunction(() => [...document.querySelectorAll("#album .album-grid > .album-card .album-name")].map((e) => e.textContent).join(" | ") === "12 Clip | 2 Plan | 3 Outlook");
      await page.waitForSelector("#album-order-reset:not([hidden])");
      // Without a mouse, the menu moves a picture one place.
      await page.click(cardOf("2 Plan") + " .album-more summary");
      await page.click(cardOf("2 Plan") + " .album-later");
      await page.waitForFunction(() => [...document.querySelectorAll("#album .album-grid > .album-card .album-name")].map((e) => e.textContent).join(" | ") === "12 Clip | 3 Outlook | 2 Plan");
      // The presentation follows the order; its strip is ordered too.
      const [show] = await Promise.all([page.waitForEvent("popup"), page.click("#album-present")]);
      show.on("pageerror", (e) => problems.push("presentation window: " + e.message));
      await page.waitForSelector("#present-console #present-name:text-is('12 Clip')");
      await page.dragAndDrop("#present-strip .present-thumb[data-index='2']", "#present-strip .present-thumb[data-index='0']", { targetPosition: { x: 4, y: 20 } });
      await page.waitForSelector("#present-counter:text-is('2 / 3')"); // the slide shown stays, one place further
      check(await page.textContent("#present-name") === "12 Clip", "the slide shown stays after reordering the strip");
      await page.waitForSelector("#present-strip .present-thumb[data-index='0'][title='2 Plan']");
      await Promise.all([show.isClosed() ? null : show.waitForEvent("close"), page.click("#present-end")]);
      await page.waitForSelector("#album");
      await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Talk'))");
      await page.waitForFunction(() => [...document.querySelectorAll("#album .album-grid > .album-card .album-name")].map((e) => e.textContent).join(" | ") === "2 Plan | 12 Clip | 3 Outlook");
      // Ordered by name again.
      answer = true;
      await page.click("#album-order-reset");
      await page.waitForFunction(() => [...document.querySelectorAll("#album .album-grid > .album-card .album-name")].map((e) => e.textContent).join(" | ") === "2 Plan | 3 Outlook | 12 Clip");
      check(await names() === "2 Plan | 3 Outlook | 12 Clip", "cleared to the order by name");
      await page.selectOption("#album-sort", "");
      await page.waitForSelector("#album-order-hint", { state: "hidden" });
    }

    step("slide deck in a text: a page keeps copies of an album folder's pictures as slides, steps through them, says when the folder changed and is updated from it, and presents them, ending back on the page (ADR-0260)");
    {
      const { item: deckPage } = await page.evaluate(async () => (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "task", title: "Talk page", properties: { priority: "low" }, body: [{ kind: "paragraph", text: "Our talk." }] }) })).json());
      await page.goto(base + "/#/item/" + deckPage.key + "?edit");
      await page.waitForSelector(".ProseMirror p:text-is('Our talk.')");
      await page.click(".ProseMirror p:text-is('Our talk.')");
      await page.keyboard.press("End");
      await page.selectOption(".pm-toolbar select:has(option[value=slides])", "slides");
      await page.waitForSelector("dialog#slides-dialog[open] #slides-pick-folder");
      const talk = await page.$eval("#slides-pick-folder", (s) => [...s.options].find((o) => o.textContent.endsWith("· Talk"))?.value);
      check(!!talk, "the dialog offers the album's folder by its room and name");
      await page.selectOption("#slides-pick-folder", talk);
      await page.waitForSelector("#slides-pick-preview .slides-pick-thumbs > *");
      await page.fill("#slides-pick-caption", "The talk");
      await page.click("#slides-dialog-ok");
      // The folder's slides are copied into the item before the deck shows.
      await page.waitForSelector(".ProseMirror figure.pm-slides .pm-slides-change");
      await page.waitForSelector(".ProseMirror figure.pm-slides .pm-slides-media");
      check(await page.locator(".ProseMirror figure.pm-slides .pm-slides-present").count() === 0, "editing shows the slides without presenting them");
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading figure.pm-slides .pm-slides-present");
      const saved = await page.evaluate(async (key) => (await (await fetch("/api/items/" + key)).json()).item.body.find((b) => b.kind === "slides"), deckPage.key);
      check(saved?.ref === talk && saved.text === "The talk" && saved.files?.length === 3, "the deck keeps three slides, names its folder by its ID and keeps its caption");
      const copies = await page.evaluate(async (key) => (await (await fetch(`/api/items/${key}/attachments`)).json()).attachments.map((a) => a.id), deckPage.key);
      check(saved.files.every((f) => copies.includes(f)), "the kept slides are files of the page itself");
      await page.waitForSelector("figure.pm-slides .pm-slides-counter:text-is('1 / 3')"); // in the folder's order of slides
      check(await page.getAttribute("figure.pm-slides .pm-slides-media", "alt") === "2 Plan", "the first slide is the folder's first");
      await page.click("figure.pm-slides .pm-slides-next");
      await page.waitForSelector("figure.pm-slides .pm-slides-counter:text-is('2 / 3')");
      await page.focus("figure.pm-slides .pm-slides-stage");
      await page.keyboard.press("End");
      await page.waitForSelector("figure.pm-slides video.pm-slides-media"); // a video is a slide too
      await page.keyboard.press("Home");
      await page.waitForSelector("figure.pm-slides .pm-slides-counter:text-is('1 / 3')");
      check((await page.textContent("figure.pm-slides figcaption")) === "The talk", "the caption shows below the deck");
      await page.waitForSelector("#body.reading figure.pm-slides .pm-slides-counter");
      check(await page.locator("#body.reading figure.pm-slides .pm-slides-newer").isHidden(), "a deck just kept is not behind its folder");
      // A note changed in the album: the deck keeps its slides and says so.
      const outlook = await page.evaluate(async (id) => (await (await fetch(`/api/album?folder=${id}&order=slides`)).json()).pictures
        .find((p) => p.attachment.name.startsWith("3 Outlook")), talk);
      const setNotes = (notes) => page.evaluate(async ([p, n]) => fetch(`/api/items/${p.item.id}/attachments/${p.attachment.id}/notes`,
        { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ notes: n }) }), [outlook, notes]);
      await setNotes("A new closing line.");
      await page.reload();
      await page.waitForSelector("#body.reading figure.pm-slides .pm-slides-newer:not([hidden])");
      await page.goto(base + "/#/item/" + deckPage.key + "?edit");
      await page.click(".ProseMirror figure.pm-slides .pm-slides-update");
      // Copying runs in the editor; the deck is saved with the new copies
      // once it is done.
      let updated = false;
      for (let i = 0; i < 100 && !updated; i++) {
        updated = await page.evaluate(async ([key, before]) => {
          const deck = (await (await fetch("/api/items/" + key)).json()).item.body.find((b) => b.kind === "slides");
          return deck?.files?.length === 3 && !deck.files.includes(before[0]);
        }, [deckPage.key, saved.files]);
        if (!updated) await page.waitForTimeout(100);
      }
      check(updated, "updating from the folder saves the deck with new copies");
      await page.click("#edit-done");
      // The counter shows once the deck has compared itself with its folder.
      await page.waitForSelector("#body.reading figure.pm-slides .pm-slides-counter");
      check(await page.locator("#body.reading figure.pm-slides .pm-slides-newer").isHidden(), "the deck is up to date after updating from the folder");
      await setNotes("");
      const [show] = await Promise.all([page.waitForEvent("popup"), page.click("figure.pm-slides .pm-slides-present")]);
      show.on("pageerror", (e) => problems.push("presentation window: " + e.message));
      await page.waitForSelector("#present-console #present-name:text-is('2 Plan')");
      check(await page.textContent("#present-counter") === "1 / 3", "the presentation shows the deck's slides");
      await Promise.all([show.isClosed() ? null : show.waitForEvent("close"), page.click("#present-end")]);
      await page.waitForSelector("#body.reading figure.pm-slides");
      check(page.url().endsWith("#/item/" + deckPage.key), "ending the presentation returns to the page");
      // The album shows the folder's pictures, not the copies the deck keeps,
      // also after the page no longer shows the deck.
      await page.evaluate(async (id) => fetch(`/api/items/${id}/body`, { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ blocks: [{ kind: "paragraph", text: "Our talk." }] }) }), deckPage.id);
      const inAlbum = await page.evaluate(async (id) => (await (await fetch("/api/album?q=Plan")).json()).pictures.filter((p) => p.item.id === id).length, deckPage.id);
      check(inAlbum === 0, "the album leaves out the slides a deck kept");
      await page.goto(base + "/#/album");
      await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Talk'))");
      await page.waitForSelector("#album .album-card:has(.album-name:text-is('2 Plan'))");
    }

    step("faces: a picture opened is searched for faces in the browser; a face named shows in the viewer, under People and in the person's album (ADR-0194)");
    {
      const planCard = "#album .album-card:has(.album-name:text-is('2 Plan'))";
      await page.click(planCard + " .album-open");
      // The picture was never searched, so the viewer looks for faces with
      // the vendored library; a plain green picture shows none.
      await page.waitForSelector("#photo-faces p.muted:text-is('No faces found.')", { timeout: 60000 });
      await page.click("#photo-viewer-close");
      // A face named on the picture, as the viewer stores it.
      const plan = await page.evaluate(async () => (await (await fetch("/api/album?q=Plan")).json()).pictures.find((p) => p.attachment.name === "2 Plan.png"));
      check(plan.attachment.facesSeen === true, "the searched picture is marked searched");
      const stored = await page.evaluate(async (p) => (await fetch(`/api/items/${p.item.id}/attachments/${p.attachment.id}/faces`, { method: "PUT", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ faces: [{ x: 0.3, y: 0.2, w: 0.25, h: 0.4, person: "Ada Lovelace" }] }) })).status, plan);
      check(stored === 200, "faces stored: " + stored);
      await page.click("#album-view-people");
      const ada = "#album-people .album-person[data-person='Ada Lovelace']";
      await page.waitForSelector(ada);
      check((await page.textContent(ada)).includes("1 picture"), "a person counts their pictures");
      await page.click(ada);
      await page.waitForSelector("#album-person-name:text-is('Ada Lovelace')");
      await page.waitForFunction(() => [...document.querySelectorAll("#album .album-card .album-name")].map((n) => n.textContent).join() === "2 Plan");
      await page.click("#album .album-card .album-open");
      await page.waitForSelector("#photo-faces #photo-face-0");
      check(await page.inputValue("#photo-face-0") === "Ada Lovelace", "the viewer names the face");
      check(await page.locator(".photo-faces-layer .photo-face.named").count() === 1, "the face is marked on the picture");
      await page.click("#photo-viewer-close");
      await page.click("#album-people-back");
      await page.waitForSelector(ada);
      await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Talk'))");
      await page.waitForSelector("#album .album-card .album-name:text-is('2 Plan')"); // back in the folder Talk
    }

    step("faces suggested for a person: with recognition on, a person's album offers the unnamed faces that resemble them, and those chosen are named together (ADR-0199)");
    {
      // Administrators turn recognition on and are told that pictures
      // searched before are recognised once searched again.
      const back = page.url();
      await page.goto(base + "/#/admin");
      await page.waitForSelector("#faces-recognition", { state: "attached" });
      check(!(await page.isChecked("#faces-recognition")), "recognition is off until administrators turn it on");
      await page.check("#faces-recognition");
      await page.click("#faces-form button[type=submit]");
      await page.waitForSelector("#faces-search-hint a#faces-search-link[href='#/album?view=people']");
      // The album opens at its top again; the folder Talk is opened, as
      // the steps after this one begin there.
      await page.goto(back);
      await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Talk'))");
      await page.waitForSelector("#album .album-card .album-name:text-is('2 Plan')");
      const pics = await page.evaluate(async () => (await (await fetch("/api/album")).json()).pictures);
      const plan = pics.find((p) => p.attachment.name === "2 Plan.png");
      const other = pics.find((p) => p.attachment.id !== plan.attachment.id && /^image\//.test(p.attachment.type) && !p.video && p.editable);
      check(plan && other, "two pictures to compare");
      const near = (seed) => Array.from({ length: 128 }, (_, i) => seed + (i % 7) / 100);
      const setFaces = (p, faces) => page.evaluate(async ([p, faces]) => (await fetch(`/api/items/${p.item.id}/attachments/${p.attachment.id}/faces`, { method: "PUT",
        headers: { "Content-Type": "application/json" }, body: JSON.stringify({ faces }) })).status, [p, faces]);
      check(await setFaces(plan, [{ x: 0.3, y: 0.2, w: 0.25, h: 0.4, person: "Ada Lovelace", vector: near(0.1) }]) === 200, "Ada's face with its vector");
      check(await setFaces(other, [{ x: 0.2, y: 0.2, w: 0.3, h: 0.4, vector: near(0.11) }]) === 200, "an unnamed face that resembles Ada");
      await page.click("#album-view-people");
      await page.click("#album-people .album-person[data-person='Ada Lovelace']");
      await page.waitForSelector("#album-suggested .album-suggested-face");
      check(await page.textContent("#album-suggested .album-suggested-title") === "Is this Ada Lovelace?", "the suggestions name the person");
      check(await page.isDisabled("#album-suggested-confirm"), "nothing is confirmed before a face is chosen");
      await page.click("#album-suggested .album-suggested-face");
      check(await page.getAttribute("#album-suggested .album-suggested-face", "aria-pressed") === "true", "a click chooses a face");
      await page.click("#album-suggested-confirm");
      await page.waitForSelector("#album .status .notice:text-is('1 face named Ada Lovelace.')");
      await page.waitForSelector("#album-suggested", { state: "hidden" });
      await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 2);
      check((await setFaces(other, [])) === 200, "the face named for the test is removed again");
      check((await page.request.put(base + "/api/settings/faces", { data: { recognition: false } })).status() === 200, "recognition turned off again");
      await page.click("#album-people-back");
      await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Talk'))");
      await page.waitForSelector("#album .album-card .album-name:text-is('2 Plan')");
    }

    step("slide import: a presentation, alone or with its slides exported as pictures, becomes a folder of slides with their notes, hidden slides left out (ADR-0186)");
    {
      const ns = `xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"`;
      const relType = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/";
      const rels = (list) => `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">${list.map(([id, type, target]) =>
        `<Relationship Id="${id}" Type="${relType}${type}" Target="${target}"/>`).join("")}</Relationships>`;
      const sp = (ph, text) => `<p:sp><p:nvSpPr><p:cNvPr id="2" name="x"/><p:cNvSpPr/><p:nvPr><p:ph type="${ph}"/></p:nvPr></p:nvSpPr>` +
        `<p:txBody><a:bodyPr/>${text.split("\n").map((l) => `<a:p><a:r><a:t>${l}</a:t></a:r></a:p>`).join("")}</p:txBody></p:sp>`;
      const slideXml = (title, hidden, more = "") => `<p:sld ${ns}${hidden ? ' show="0"' : ""}><p:cSld><p:spTree>${sp("title", title)}${more}</p:spTree></p:cSld></p:sld>`;
      // A column chart, drawn from the values the presentation keeps for it.
      const chartFrame = `<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="5" name="Chart"/><p:cNvGraphicFramePr/><p:nvPr/></p:nvGraphicFramePr>` +
        `<p:xfrm><a:off x="1000000" y="1700000"/><a:ext cx="10000000" cy="4800000"/></p:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart">` +
        `<c:chart xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" r:id="rId2"/></a:graphicData></a:graphic></p:graphicFrame>`;
      const pts = (vals) => `<c:ptCount val="${vals.length}"/>${vals.map((v, i) => `<c:pt idx="${i}"><c:v>${v}</c:v></c:pt>`).join("")}`;
      const chartXml = `<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" ${ns}><c:chart><c:plotArea><c:barChart><c:barDir val="col"/><c:grouping val="clustered"/>` +
        `<c:ser><c:idx val="0"/><c:tx><c:strRef><c:strCache>${pts(["Revenue"])}</c:strCache></c:strRef></c:tx><c:cat><c:strRef><c:strCache>${pts(["Q1", "Q2", "Q3"])}</c:strCache></c:strRef></c:cat>` +
        `<c:val><c:numRef><c:numCache><c:formatCode>General</c:formatCode>${pts([10, 14, 18])}</c:numCache></c:numRef></c:val></c:ser></c:barChart>` +
        `<c:catAx><c:axId val="1"/><c:axPos val="b"/></c:catAx><c:valAx><c:axId val="2"/><c:axPos val="l"/><c:majorGridlines/></c:valAx></c:plotArea></c:chart></c:chartSpace>`;
      const deck = storedZip([
        ["_rels/.rels", rels([["rId1", "officeDocument", "ppt/presentation.xml"]])],
        ["ppt/presentation.xml", `<p:presentation ${ns}><p:sldIdLst><p:sldId id="256" r:id="rId1"/><p:sldId id="257" r:id="rId2"/><p:sldId id="258" r:id="rId3"/></p:sldIdLst></p:presentation>`],
        ["ppt/_rels/presentation.xml.rels", rels([["rId1", "slide", "slides/slide1.xml"], ["rId2", "slide", "slides/slide2.xml"], ["rId3", "slide", "slides/slide3.xml"]])],
        ["ppt/slides/slide1.xml", slideXml("Kick-off")],
        ["ppt/slides/_rels/slide1.xml.rels", rels([["rId1", "notesSlide", "../notesSlides/notesSlide1.xml"]])],
        ["ppt/notesSlides/notesSlide1.xml", `<p:notes ${ns}><p:cSld><p:spTree>${sp("body", "Welcome everyone.\nIntroduce the team.")}</p:spTree></p:cSld></p:notes>`],
        ["ppt/slides/slide2.xml", slideXml("Backup", true)],
        ["ppt/slides/slide3.xml", slideXml("Next steps", false, chartFrame)],
        ["ppt/slides/_rels/slide3.xml.rels", rels([["rId2", "chart", "../charts/chart1.xml"]])],
        ["ppt/charts/chart1.xml", chartXml],
      ].map(([name, text]) => [name, Buffer.from(text)]));
      await page.setInputFiles("#album-files", [
        { name: "Quarterly review.pptx", mimeType: "application/vnd.openxmlformats-officedocument.presentationml.presentation", buffer: deck },
        { name: "Slide1.PNG", mimeType: "image/png", buffer: Buffer.from(slidePng) },
        { name: "Slide2.PNG", mimeType: "image/png", buffer: Buffer.from(slidePng) },
        { name: "Slide3.PNG", mimeType: "image/png", buffer: Buffer.from(slidePng) },
      ]);
      await page.waitForSelector("#album .status .notice:has-text('2 slides brought into the folder Quarterly review.')");
      check((await page.textContent("#album .status")).includes("1 hidden slide left out."), "the hidden slide is left out");
      await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 2);
      check((await page.textContent("#album")).includes("Quarterly review"), "the presentation's folder opens");
      const kickoff = "#album .album-card:has(.album-name:text-is('01 Kick-off'))";
      await page.waitForSelector(kickoff + ' .album-notes-edit:text-is("Edit speaker\'s notes")');
      await page.waitForSelector("#album .album-card .album-name:text-is('02 Next steps')");
      const imported = await page.evaluate(async () => (await (await fetch("/api/album?q=Kick-off")).json()).pictures.map((p) => [p.attachment.name, p.notes]));
      check(JSON.stringify(imported) === JSON.stringify([["01 Kick-off.png", "Welcome everyone.\nIntroduce the team."]]), "the slide's notes are the picture's: " + JSON.stringify(imported));
      await page.waitForSelector("#album-present:not([hidden]):text-is('Present 2 pictures')");
      // Pictures that do not match the slides bring nothing in.
      await page.setInputFiles("#album-files", [
        { name: "Quarterly review.pptx", mimeType: "application/vnd.openxmlformats-officedocument.presentationml.presentation", buffer: deck },
        { name: "Slide1.PNG", mimeType: "image/png", buffer: Buffer.from(slidePng) },
      ]);
      await page.waitForSelector("#album .status .error:has-text('The pictures do not match the slides')");
      check(await page.locator("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Quarterly review'))").count() === 1, "no folder is made for pictures that do not match");
      const outer = await page.evaluate(async () => (await (await fetch("/api/album?q=Kick-off")).json()).pictures[0].item.id);
      // The presentation alone: the browser draws its slides.
      await page.setInputFiles("#album-files", [
        { name: "Quarterly review.pptx", mimeType: "application/vnd.openxmlformats-officedocument.presentationml.presentation", buffer: deck },
      ]);
      await page.waitForSelector("#album .status .notice:has-text('2 slides brought into the folder Quarterly review.')", { timeout: 60000 });
      await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 2);
      await page.waitForSelector(kickoff + ' .album-notes-edit:text-is("Edit speaker\'s notes")');
      const drawn = await page.evaluate(async (outer) => {
        const { pictures } = await (await fetch("/api/album?q=Kick-off")).json();
        const p = pictures.find((x) => x.item.id !== outer);
        const img = new Image();
        img.src = `/api/items/${p.item.id}/attachments/${p.attachment.id}`;
        await img.decode();
        const c = document.createElement("canvas");
        c.width = img.naturalWidth; c.height = img.naturalHeight;
        const g = c.getContext("2d");
        g.drawImage(img, 0, 0);
        const d = g.getImageData(0, 0, c.width, c.height).data;
        let dark = 0;
        for (let i = 0; i < d.length; i += 4) if (d[i] < 100 && d[i + 1] < 100 && d[i + 2] < 100) dark++;
        return { name: p.attachment.name, notes: p.notes, w: img.naturalWidth, h: img.naturalHeight, dark };
      }, outer);
      check(drawn.name === "01 Kick-off.png" && drawn.notes === "Welcome everyone.\nIntroduce the team.", "a drawn slide is named by its title and keeps its notes: " + JSON.stringify(drawn));
      check(drawn.w === 1920 && drawn.h === 1080, "a drawn slide is 1920 pixels wide, in the slide's proportions: " + drawn.w + "×" + drawn.h);
      check(drawn.dark > 500, "the slide's title is drawn: " + drawn.dark + " dark pixels");
      check(!(await page.textContent("#album .status")).includes("grey box"), "a chart is drawn, not left as a grey box");
      const bars = await page.evaluate(async (outer) => {
        const { pictures } = await (await fetch("/api/album?q=Next")).json();
        const p = pictures.find((x) => x.item.id !== outer);
        const img = new Image();
        img.src = `/api/items/${p.item.id}/attachments/${p.attachment.id}`;
        await img.decode();
        const c = document.createElement("canvas");
        c.width = img.naturalWidth; c.height = img.naturalHeight;
        const g = c.getContext("2d");
        g.drawImage(img, 0, 0);
        const d = g.getImageData(0, 0, c.width, c.height).data;
        let blue = 0;
        for (let i = 0; i < d.length; i += 4) if (Math.abs(d[i] - 69) < 12 && Math.abs(d[i + 1] - 115) < 12 && Math.abs(d[i + 2] - 196) < 12) blue++;
        return blue;
      }, outer);
      check(bars > 5000, "the chart's columns are drawn in the first accent: " + bars + " pixels");
      // The folders go into the trash, so the room's map later on is as before.
      const trashed = await page.evaluate(async (outer) => (await fetch(`/api/items/${outer}/trash`, { method: "POST" })).status, outer);
      check(trashed === 200, "the imported folder goes into the trash: " + trashed);
    }

    step("provenance: the original is drawn again; its copy learns of it and takes the newer version over");
    await page.goto(base + "/#/item/" + drawingKey + "?edit");
    await page.waitForSelector("#body.editing .pm-redraw");
    await page.click("#body .pm-redraw");
    await page.waitForSelector("dialog.drawing[open] iframe");
    let again = page.frameLocator("dialog.drawing iframe");
    await again.locator("body[data-state=open][data-elements='1']").waitFor();
    await again.locator("[data-testid=toolbar-ellipse]").click({ force: true });
    const box2 = await page.locator("dialog.drawing iframe").boundingBox();
    await page.mouse.move(box2.x + box2.width / 2 + 160, box2.y + box2.height / 2 - 40);
    await page.mouse.down();
    await page.mouse.move(box2.x + box2.width / 2 + 260, box2.y + box2.height / 2 + 40, { steps: 8 });
    await page.mouse.up();
    await again.locator("body[data-elements='2']").waitFor();
    await page.click("dialog.drawing button:has-text('Save drawing')");
    await page.waitForSelector("dialog.drawing", { state: "detached" });
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    await page.goto(base + "/#/item/PLAT-2");
    await page.waitForSelector("#attachments .att-origin .chip:has-text('original changed')");
    await page.goto(base + "/#/item/PLAT-2?edit");
    await page.waitForSelector(`#body.editing .pm-take-over:has-text('${drawingKey}')`);
    await page.click("#body .pm-take-over");
    await page.waitForFunction(() => !document.querySelector("#body .pm-take-over")); // the block now shows the newer version
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    check(await page.locator("#attachments li:has-text('.drawing.png')").count() === 2, "the newer version is a copy of its own");

    step("album versions: the drawing drawn again is one stack, the newest on top; it fans out and folds (ADR-0103)");
    await page.goto(base + "/#/album");
    await page.waitForSelector("#album .album-card img");
    await page.fill("#album .album-filters input[type=search]", drawingKey);
    await page.selectOption("#album select[aria-label=Kind]", "drawing");
    const stackCard = "#album .album-stack";
    await page.waitForSelector(stackCard + " .album-stack-top[aria-expanded=false]");
    check(await page.locator(stackCard).count() === 1, "the versions of the drawing are one stack");
    const versions = Number(await page.locator(stackCard + " .album-stack-count").textContent());
    check(versions >= 2, "the stack counts the drawing's versions");
    check(await page.locator(stackCard + " .album-version").textContent() === "Version " + versions, "the top is the newest version");
    check(await page.locator(stackCard + " .album-behind").count() === Math.min(versions - 1, 2), "older versions lie half hidden behind it");
    await page.click(stackCard + " .album-stack-top");
    await page.waitForSelector("#album .album-fan .album-card .album-version:text-is('Version 1')");
    check(await page.locator("#album .album-fan .album-card").count() === versions - 1, "fanned out, every older version shows");
    await page.click(stackCard + " .album-stack-top");
    await page.waitForSelector("#album .album-fan", { state: "detached" });

    step("album retention: the default is set in the administration with a preview; a picture's own rule takes precedence and cleans it up (ADR-0104)");
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#admin-album #album-retention-preview p");
    check((await page.textContent("#album-retention-preview")).includes("Nothing would be removed"), "the default keeps every version");
    await page.fill("#album-retention-keep", "1");
    await page.waitForSelector("#album-retention-pictures td:has-text('" + drawingKey + "')");
    await page.click("#album-retention-save");
    await page.waitForSelector("#admin-album .notice:has-text('Saved')");
    await page.goto(base + "/#/album");
    await page.waitForSelector("#album .album-card img");
    await page.fill("#album .album-filters input[type=search]", drawingKey);
    await page.selectOption("#album select[aria-label=Kind]", "drawing");
    await page.click(stackCard + " .album-more summary"); // cleaning up is under More
    await page.click(stackCard + " .album-retention");
    await page.waitForSelector("dialog#retention-dialog[open] #retention-list li");
    check(await page.inputValue("#retention-keep") === "1", "the picture starts from the album's default");
    check((await page.textContent("#retention-source")).includes("default"), "the dialog says the default applies");
    await page.waitForSelector("#retention-list li[data-state=remove]");
    await page.fill("#retention-keep", String(versions));
    await page.waitForFunction(() => !document.querySelector("#retention-list li[data-state=remove]"));
    check(await page.isDisabled("#retention-clean"), "keeping every version leaves nothing to remove");
    await page.click("#retention-save");
    await page.waitForSelector("#retention-dialog .notice");
    check((await page.textContent("#retention-source")).includes("own"), "the picture has a rule of its own");
    await page.fill("#retention-keep", "1");
    await page.waitForSelector("#retention-list li[data-state=remove]");
    answer = true;
    await page.click("#retention-clean");
    await page.waitForFunction(() => document.querySelectorAll("#retention-list li").length === 1);
    await page.click("#retention-close");
    await page.waitForSelector("#retention-dialog", { state: "detached" });
    await page.waitForFunction(() => !document.querySelector("#album .album-stack"));
    check(await page.locator("#album .album-card").count() === 1, "one version is left, so the stack is a single picture");

    step("album copy: a picture copied in the album is pasted into a page with Ctrl+V as a copy of its original, or inserted as the copied picture (ADR-0108)");
    await page.context().grantPermissions(["clipboard-read", "clipboard-write"], { origin: base });
    await page.goto(base + "/#/album");
    await page.waitForSelector("#album .album-card img");
    await page.fill("#album .album-filters input[type=search]", drawingKey);
    await page.selectOption("#album select[aria-label=Kind]", "drawing");
    await page.waitForFunction(() => document.querySelectorAll("#album .album-card").length === 1);
    await menuClick(page, "#album .album-card .album-copy");
    await page.waitForSelector("#album .notice:has-text('copied')");
    check(await page.evaluate(() => Boolean(JSON.parse(localStorage.getItem("ot.albumClip"))?.attachment?.id)), "this browser keeps the copied picture");
    await page.goto(base + "/#/item/PLAT-2?edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    const copiesBefore = await page.locator("#body .pm-image").count();
    await page.click("#body .ProseMirror");
    await page.keyboard.press("End");
    await page.keyboard.press("Control+V");
    await page.waitForFunction((n) => document.querySelectorAll("#body .pm-image").length === n + 1, copiesBefore);
    await page.selectOption("#body .pm-toolbar select:has(option[value=clip])", "clip");
    await page.waitForFunction((n) => document.querySelectorAll("#body .pm-image").length === n + 2, copiesBefore);
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    check(await page.locator(`#attachments li:has-text('.drawing.png') .att-origin a:has-text('${drawingKey}')`).count() >= 3, "each pasted picture is a copy that names its original");

    step("starmap: a room's items, pictures and shared labels in their context; the search narrows, a kind is hidden, a node shows its panel (ADR-0157)");
    // PLAT holds pages and tasks related by hand and by a mention, pictures
    // and their copies; a label both first items carry makes a label node.
    // The relation made by hand earlier was taken back; one is made here.
    await page.evaluate(async () => {
      const ids = [];
      for (const key of ["PLAT-1", "PLAT-2"]) {
        const { item } = await (await fetch(`/api/items/${key}`)).json();
        ids.push(item.id);
        await fetch(`/api/items/${key}/labels`, { method: "PUT", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ labels: [...(item.labels || []), "constellation"] }) });
      }
      await fetch("/api/relations", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ type: "depends-on", from: ids[1], to: ids[0] }) });
    });
    // A long page, whose preview on the map is clipped (ADR-0157).
    const longPage = await page.evaluate(async () => {
      const body = Array.from({ length: 30 }, (_, i) => ({ kind: "paragraph", text: `Line ${i + 1} of the long star chart: the constellations rise and set.` }));
      const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "task", title: "Star chart", properties: { priority: "low" }, body }) });
      return (await r.json()).item.key;
    });
    // A finished task, which the map draws green (ADR-0250):
    // made and moved along its workflow to a state no transition leaves, or its last.
    const doneTask = await page.evaluate(async () => {
      const { types } = await (await fetch("/api/types")).json();
      const wf = types.find((ty) => ty.name === "task").workflow;
      const end = (st) => st === wf.states[wf.states.length - 1] || !wf.transitions.some((tr) => tr.from.includes(st));
      const { item } = await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "task", title: "Charted star", properties: { priority: "low" } }) })).json();
      let state = item.state;
      for (let i = 0; i < wf.states.length && !end(state); i++) {
        const tr = wf.transitions.find((x) => x.from.includes(state) && end(x.to)) || wf.transitions.find((x) => x.from.includes(state));
        await fetch(`/api/items/${item.key}/transitions`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name: tr.name }) });
        state = tr.to;
      }
      return item.key;
    });
    await page.goto(base + "/#/starmap/PLAT");
    await page.waitForSelector("#starmap-canvas .star-node");
    check(await page.inputValue("#starmap-space") === "PLAT", "the room of the address is chosen");
    check(await page.locator(`#starmap-canvas .star-node[data-key='${longPage}'] .star-symbol[data-symbol=task]`).count() === 1
      && await page.locator(`#starmap-canvas .star-node[data-key='${longPage}'].done`).count() === 0, "an open task shows the page tree's ticked box, not green");
    check(await page.locator(`#starmap-canvas .star-node.done[data-key='${doneTask}'] .star-symbol[data-symbol=task]`).count() === 1
      && (await page.getAttribute(`.star-node[data-key='${doneTask}']`, "aria-label")).endsWith(", finished"), "a finished task is green and says so in its name");
    check(await page.locator("#starmap-canvas .star-node.kind-item .star-symbol[data-symbol=page]").count() > 0
      && await page.locator("#starmap-canvas .star-node.kind-item circle.star-shape").count() === 0, "pages show the page tree's sheet, no item is a circle");
    check(await page.locator("#starmap-legend-page, #starmap-legend-task, #starmap-legend-done, #starmap-legend-stack").count() === 4, "the legend explains the symbols");
    await page.uncheck("#starmap-kinds [data-filter=done] input");
    check(await page.locator(`#starmap-canvas .star-node[data-key='${doneTask}'][hidden]`).count() === 1
      && await page.locator(`#starmap-canvas .star-node[data-key='${longPage}']:not([hidden])`).count() === 1, "the switch of finished tasks hides them and keeps the open ones");
    await page.check("#starmap-kinds [data-filter=done] input");
    check(await page.locator(`#starmap-canvas .star-node[data-key='${doneTask}']:not([hidden])`).count() === 1, "switched on again, the finished task shows");
    check((await page.getAttribute("#starmap-canvas", "aria-label")).includes("PLAT"), "the canvas is named");
    for (const sel of [".star-node.kind-item[data-key='PLAT-1']", ".star-node.kind-item[data-key='PLAT-2']", ".star-node.kind-picture",
      ".star-node.kind-label[data-id='label:constellation']", ".star-link[data-kind=mentions]", ".star-link[data-kind=relation]",
      ".star-link[data-kind=parent]", ".star-link[data-kind=picture]", ".star-link[data-kind=copy]", ".star-link[data-kind=label]"]) {
      check(await page.locator("#starmap-canvas " + sel).count() > 0, "the starmap draws " + sel);
    }
    check(await page.getAttribute(".star-node[data-key='PLAT-2']", "tabindex") === "0" && await page.getAttribute(".star-node[data-key='PLAT-2']", "role") === "button", "a node is a button one reaches by keyboard");
    const shown = () => page.locator("#starmap-canvas .star-node:not([hidden])").count();
    const all = await shown();
    await page.fill("#starmap-search", "constellation");
    await page.waitForFunction(() => document.querySelectorAll("#starmap-canvas .star-node.match").length === 3);
    const narrowed = await shown();
    check(narrowed < all && narrowed >= 3, `the search narrows the map to its matches and their neighbours: ${narrowed} of ${all}`);
    await page.fill("#starmap-search", "");
    await page.waitForFunction((n) => document.querySelectorAll("#starmap-canvas .star-node:not([hidden])").length === n, all);
    await page.uncheck("#starmap-kinds [data-filter=picture] input");
    check(await page.locator("#starmap-canvas .star-node.kind-picture:not([hidden])").count() === 0 && await shown() < all, "pictures are hidden by their switch");
    await page.check("#starmap-kinds [data-filter=picture] input");
    await page.click(".star-node[data-key='PLAT-2']");
    await page.waitForSelector("#starmap-panel:not([hidden])");
    check((await page.getAttribute("#starmap-open", "href")) === "#/item/PLAT-2", "the panel links the item");
    // The panel shows the page itself, read-only, without leaving the map.
    const plat2Text = await page.evaluate(async () => (await (await fetch("/api/items/PLAT-2")).json()).item.body.map((b) => b.text).filter(Boolean)[0] || "");
    await page.waitForSelector("#starmap-preview .pm-embed-content");
    check(plat2Text === "" || (await page.textContent("#starmap-preview")).includes(plat2Text), "the panel shows the page's text: " + plat2Text);
    check(await page.evaluate(() => document.activeElement?.id === "starmap-panel"), "the keyboard follows into the panel");
    check(await page.locator(".star-node.dim").count() > 0 && await page.locator(".star-node.focused[data-key='PLAT-2']").count() === 1, "the node's neighbourhood stands out, the rest is dimmed");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#starmap-panel", { state: "hidden" });
    check(await page.locator(".star-node.dim").count() === 0, "Escape clears the focus");
    // A long page is clipped, and Read more opens it in the panel; in
    // German, it says Weiterlesen.
    await page.evaluate(async () => fetch("/api/me/language", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ language: "de" }) }));
    await page.reload();
    await page.waitForSelector(`.star-node[data-key='${longPage}']`);
    await page.click(`.star-node[data-key='${longPage}']`);
    await page.waitForSelector("#starmap-preview #starmap-more:not([hidden])");
    check((await page.textContent("#starmap-more")) === "Weiterlesen" && await page.locator("#starmap-preview-body.clipped").count() === 1, "a long page is clipped with Weiterlesen");
    if (process.env.STARMAP_PREVIEW_PNG) await page.screenshot({ path: process.env.STARMAP_PREVIEW_PNG });
    const clipped = await page.evaluate(() => document.querySelector("#starmap-preview-body").clientHeight);
    await page.click("#starmap-more");
    await page.waitForSelector("#starmap-preview-body:not(.clipped)");
    check(await page.evaluate(() => document.querySelector("#starmap-preview-body").clientHeight) > clipped && (await page.textContent("#starmap-more")) === "Weniger",
      "Read more opens the whole page in the panel");
    await page.click("#starmap-more");
    await page.waitForSelector("#starmap-preview-body.clipped");
    await page.evaluate(async () => fetch("/api/me/language", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ language: "" }) }));
    await page.reload();
    // A picture shows itself in the panel, with its item.
    await page.waitForSelector("#starmap-canvas .star-node.kind-picture");
    // By keyboard: the picture's small mark may lie under another one.
    await page.focus("#starmap-canvas .star-node.kind-picture >> nth=0");
    await page.keyboard.press("Enter");
    await page.waitForSelector("#starmap-preview #starmap-picture");
    await page.waitForFunction(() => { const img = document.querySelector("#starmap-picture"); return img && img.complete && img.naturalWidth > 0; });
    await page.keyboard.press("Escape");
    await page.waitForSelector("#starmap-panel", { state: "hidden" });

    step("starmap of all rooms: every readable item of every room, or a bubble per room and type; a label shown across the rooms (ADR-0191)");
    // Without a room in the address the starmap opens on every room (ADR-0228).
    await page.goto(base + "/#/starmap");
    await page.waitForSelector("#starmap-canvas .star-node");
    check(await page.inputValue("#starmap-space") === "*", "the starmap opens on every room");
    await page.goto(base + "/#/starmap/*");
    await page.waitForSelector("#starmap-canvas .star-node");
    check(await page.inputValue("#starmap-space") === "*", "the room chooser offers every room");
    if (await page.locator("#starmap-grouped").count()) {
      check(await page.locator("#starmap-canvas .star-node.kind-group").count() > 0, "too many items show as clouds per room and type");
      check(await page.locator("#starmap-canvas .star-node.kind-group > path.star-shape.star-cloud").count() === await page.locator("#starmap-canvas .star-node.kind-group").count(),
        "every group is drawn as a cloud (ADR-0230)");
      check(await page.locator("#starmap-legend-group .star-cloud").count() === 1, "the legend explains the clouds");
      // The clouds of one room share a tone.
      const tones = await page.$$eval("#starmap-canvas .star-node.kind-group", (els) => els.map((el) =>
        [el.dataset.id.replace(/^group:/, "").split("/")[0], [...el.classList].find((c) => c.startsWith("tone-"))]));
      const toneOfRoom = new Map();
      check(tones.every(([room, t]) => t && (toneOfRoom.get(room) ?? (toneOfRoom.set(room, t), t)) === t), "the clouds of one room share a tone: " + JSON.stringify(tones));
      // Every room with two clouds or more has one outline in its tone (ADR-0233).
      await page.waitForSelector("#starmap-canvas[data-settled=true]");
      const clouds = new Map();
      for (const [room] of tones) clouds.set(room, (clouds.get(room) || 0) + 1);
      for (const [room, n] of clouds) {
        const outline = page.locator(`#starmap-canvas .star-hull[data-space="${room}"]:not([hidden])`);
        check(await outline.count() === (n > 1 ? 1 : 0), `room ${room} with ${n} cloud(s) has ${n > 1 ? "one outline" : "none"}`);
        if (n > 1) check((await outline.getAttribute("class")).includes(toneOfRoom.get(room)) && /^M.+Z$/.test(await outline.getAttribute("d")), `room ${room}'s outline is drawn in its tone`);
      }
      // No two clouds lie on each other: their middles keep their reaches apart (ADR-0234).
      const touching = await page.$$eval("#starmap-canvas .star-node.kind-group:not([hidden])", (els) => {
        const n = els.map((el) => {
          const m = el.transform.baseVal.consolidate().matrix;
          const count = Number(el.querySelector(".star-caption").textContent.match(/\((\d+)\)\s*$/)[1]);
          return { id: el.dataset.id, x: m.e, y: m.f, reach: 1.3 * Math.min(64, 11 + 4 * Math.sqrt(count)) };
        });
        const out = [];
        for (let i = 0; i < n.length; i++) for (let j = i + 1; j < n.length; j++)
          if (Math.hypot(n[i].x - n[j].x, n[i].y - n[j].y) < n[i].reach + n[j].reach - 2) out.push(n[i].id + " x " + n[j].id);
        return out;
      });
      check(touching.length === 0, "no two clouds lie on each other: " + touching.join(", "));
      // Rooms keep apart: no two outlines overlap (convex outlines, by a separating axis; ADR-0235).
      const crossing = await page.$$eval("#starmap-canvas .star-hull:not([hidden])", (els) => {
        const polys = els.map((el) => ({ space: el.dataset.space, pts: el.getAttribute("d").slice(1, -1).split("L").map((p) => p.split(" ").map(Number)) }));
        const axes = (pts) => pts.map((p, i) => { const q = pts[(i + 1) % pts.length]; return [p[1] - q[1], q[0] - p[0]]; });
        const span = (pts, [ax, ay]) => pts.reduce(([lo, hi], [x, y]) => [Math.min(lo, x * ax + y * ay), Math.max(hi, x * ax + y * ay)], [Infinity, -Infinity]);
        const out = [];
        for (let i = 0; i < polys.length; i++) for (let j = i + 1; j < polys.length; j++) {
          const A = polys[i].pts, B = polys[j].pts;
          if (![...axes(A), ...axes(B)].some((ax) => { const [a0, a1] = span(A, ax), [b0, b1] = span(B, ax); return a1 < b0 || b1 < a0; })) out.push(polys[i].space + " x " + polys[j].space);
        }
        return out;
      });
      check(crossing.length === 0, "no two rooms' outlines overlap: " + crossing.join(", "));
      check(await page.locator("#starmap-canvas.zoom-far").count() > 0 || await page.locator("#starmap-canvas .star-node.kind-group .star-caption").first().evaluate((el) => getComputedStyle(el).opacity !== "0"),
        "a cloud's caption shows unless the map is zoomed far out");
      // A double-click on a cloud opens the map of its room.
      const bubble = page.locator("#starmap-canvas .star-node.kind-group").first();
      const room = (await bubble.getAttribute("data-id")).replace(/^group:/, "").split("/")[0];
      await bubble.locator(".star-shape").dblclick();
      await page.waitForFunction((want) => document.querySelector("#starmap-space")?.value === want, room);
      check(page.url().endsWith("#/starmap/" + encodeURIComponent(room)), "a double-click on a cloud opens its room's map: " + page.url());
      await page.goto(base + "/#/starmap/*");
      await page.waitForSelector("#starmap-canvas .star-node");
    } else {
      check(await page.locator("#starmap-canvas .star-node.kind-item[data-key='PLAT-1']").count() === 1, "the map shows the items of the rooms");
      check(await page.locator("#starmap-canvas .star-node.outside").count() === 0, "on the map of all rooms no item stands outside");
    }
    await page.fill("#starmap-label", "constellation");
    await page.click("#starmap-label-form button[type=submit]");
    await page.waitForFunction(() => location.hash === "#/starmap/*?label=constellation");
    await page.waitForFunction(() => [...document.querySelectorAll("#starmap-canvas .star-node.kind-item")].map((n) => n.dataset.key).sort().join() === "PLAT-1,PLAT-2");
    await page.goto(base + "/#/starmap/PLAT");
    await page.waitForSelector("#starmap-canvas .star-node[data-key='PLAT-2']");
    check(await page.locator("#starmap-legend-group").count() === 0, "a room's map shows no clouds and the legend explains none");

    step("starmap moves: the map settles, pointing lights a neighbourhood, a dragged node moves, a double-click separates a node, Escape and the trail step back, the address keeps the drill path (ADR-0158)");
    // The map is a live simulation; the canvas says when it rests, so the
    // steps wait for that instead of for time.
    const settled = () => page.waitForSelector("#starmap-canvas[data-settled=true]");
    const centre = async (key) => {
      const box = await page.locator(`.star-node[data-key='${key}'] .star-shape`).boundingBox();
      return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
    };
    await settled();
    let at = await centre("PLAT-2");
    await page.mouse.move(at.x, at.y);
    await page.waitForSelector("#starmap-canvas.hovering .star-node.hover[data-key='PLAT-2']");
    check(await page.locator(".star-node.lit[data-key='PLAT-1']").count() === 1 && await page.locator(".star-link.lit").count() > 0
      && await page.locator(".star-node.lit[data-id='label:constellation']").count() === 1, "pointing at a node lights its neighbours and their edges");
    check(await page.locator(".star-node.lit").count() < all, "the rest of the map is not lit");
    check(await page.isHidden("#starmap-panel"), "pointing opens no panel");
    const placed = await page.getAttribute(".star-node[data-key='PLAT-2']", "transform");
    await page.mouse.down();
    await page.mouse.move(at.x + 90, at.y + 70, { steps: 10 });
    await page.mouse.up();
    await settled();
    check(await page.getAttribute(".star-node[data-key='PLAT-2']", "transform") !== placed, "a dragged node moves: " + placed);
    check(await page.isHidden("#starmap-panel"), "a drag chooses no node");
    // A dropped node stays where it was put until it is released
    // (ADR-0263).
    check(await page.locator("#starmap-canvas .star-node.pinned[data-key='PLAT-2']").count() === 1 && !(await page.isDisabled("#starmap-release")), "a dropped node is pinned and Release is offered");
    const dropped = await page.getAttribute(".star-node[data-key='PLAT-2']", "transform");
    await page.click("#starmap-fit");
    await settled();
    check(await page.getAttribute(".star-node[data-key='PLAT-2']", "transform") === dropped, "Fit frames the map and leaves a dropped node where it is");
    await page.click("#starmap-release");
    await settled();
    check(await page.locator("#starmap-canvas .star-node.pinned").count() === 0 && await page.isDisabled("#starmap-release"), "Release lets every dropped node go");
    check(await page.locator("#starmap-side #starmap-kinds").count() === 1, "the filters stand in the column at the right");
    at = await centre("PLAT-2");
    await page.mouse.dblclick(at.x, at.y);
    await page.waitForSelector("#starmap-trail:not([hidden]) .starmap-crumb.here:has-text('PLAT-2')");
    await settled();
    const separated = await shown();
    check(separated < all && separated >= 3, `a double-click separates a node with its neighbourhood: ${separated} of ${all}`);
    check(await page.locator(".star-node.root[data-key='PLAT-2']").count() === 1, "the separated node is marked");
    check(page.url().endsWith("#/starmap/PLAT/PLAT-2"), "the address holds the drill path: " + page.url());
    await page.keyboard.press("Escape");
    await page.waitForFunction((n) => document.querySelectorAll("#starmap-canvas .star-node:not([hidden])").length === n, all);
    check(await page.isHidden("#starmap-trail") && page.url().endsWith("#/starmap/PLAT"), "Escape steps back to the whole room");
    await page.goBack();
    await page.waitForSelector("#starmap-trail:not([hidden]) .starmap-crumb.here:has-text('PLAT-2')");
    check(await shown() === separated, "the back button returns to the separated node");
    await page.click("#starmap-trail [data-crumb='-1']");
    await page.waitForFunction((n) => document.querySelectorAll("#starmap-canvas .star-node:not([hidden])").length === n, all);
    await page.focus(".star-node[data-key='PLAT-2']");
    await page.keyboard.press("Shift+Enter");
    await page.waitForSelector("#starmap-trail:not([hidden]) .starmap-crumb.here:has-text('PLAT-2')");
    await page.selectOption("#starmap-depth", "2");
    await page.waitForFunction(() => location.hash === "#/starmap/PLAT/PLAT-2?depth=2");
    const deeper = await shown();
    check(deeper >= separated, `a depth of two keeps more of the neighbourhood: ${deeper}`);
    await page.reload();
    await page.waitForSelector("#starmap-trail:not([hidden]) .starmap-crumb.here:has-text('PLAT-2')");
    check(await shown() === deeper && await page.inputValue("#starmap-depth") === "2", "a reload keeps the drill path and its depth");
    await settled();
    await page.click(".star-node[data-key='PLAT-1']");
    await page.waitForSelector("#starmap-panel:not([hidden]) #starmap-drill");
    await page.click("#starmap-drill");
    await page.waitForSelector("#starmap-trail .starmap-crumb.here:has-text('PLAT-1')");
    check(await page.locator("#starmap-trail li").count() === 3, "the panel's button separates one station further");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#starmap-trail .starmap-crumb.here:has-text('PLAT-2')");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#starmap-trail", { state: "hidden" });
    await settled();
    await page.focus(".star-node.kind-label[data-id='label:constellation']");
    await page.keyboard.press("Enter");
    await page.waitForSelector("#starmap-panel:not([hidden]) #starmap-open[href='#/label/constellation']");
    await page.click("#starmap-open");
    await page.waitForURL(/#\/label\/constellation$/);

    step("starmap impact: what depends on PLAT-2 and what it depends on, across rooms, to a chosen depth, kept in the address; Escape leaves it (ADR-0159)");
    // A chain of two: Impact one depends on PLAT-2, Impact two on Impact one.
    await page.evaluate(async () => {
      const json = { "Content-Type": "application/json" };
      const two = (await (await fetch("/api/items/PLAT-2")).json()).item.id;
      const made = async (title) => (await (await fetch("/api/items", { method: "POST", headers: json,
        body: JSON.stringify({ space: "PLAT", type: "task", title, properties: { priority: "low" } }) })).json()).item.id;
      const first = await made("Impact one");
      const second = await made("Impact two");
      for (const [from, to] of [[first, two], [second, first]]) {
        await fetch("/api/relations", { method: "POST", headers: json, body: JSON.stringify({ type: "depends-on", from, to }) });
      }
    });
    await page.goto(base + "/#/starmap/PLAT");
    await settled();
    await page.click(".star-node[data-key='PLAT-2']");
    await page.waitForSelector("#starmap-panel:not([hidden]) #starmap-impact-open");
    await page.click("#starmap-impact-open");
    await page.waitForSelector("#starmap-impact-list");
    check(await page.evaluate(() => location.hash) === "#/starmap/PLAT/PLAT-2?impact=affected&depth=1", "the address holds the impact view: " + page.url());
    await settled();
    const impactNodes = () => page.locator("#starmap-canvas .star-node").count();
    const distances = () => page.$$eval("#starmap-impact-list li", (lis) => lis.map((li) => Number(li.dataset.distance)));
    const sorted = (list) => list.every((d, i) => i === 0 || list[i - 1] <= d);
    const nearOnly = await impactNodes();
    check(await page.locator(".star-node.impact-start[data-key='PLAT-2']").count() === 1, "the start is marked");
    check(await page.locator("#starmap-impact-list li:has-text('Impact one')").count() === 1 && await page.locator("#starmap-impact-list li:has-text('Impact two')").count() === 0,
      "depth 1 holds what depends on PLAT-2 directly");
    check((await page.locator("#starmap-impact-count").textContent()).includes("depth 1"), "the header says the depth");
    check((await page.getAttribute("#starmap-canvas .star-node[aria-label*='Impact one']", "aria-label")).includes("1 step away"),
      "a node's name says its distance");
    check(sorted(await distances()) && (await distances()).every((d) => d === 1), "the list is in the order of distance");
    await page.selectOption("#starmap-impact-depth", "2");
    await page.waitForFunction(() => location.hash === "#/starmap/PLAT/PLAT-2?impact=affected&depth=2");
    await page.waitForSelector("#starmap-impact-list li:has-text('Impact two')");
    await settled();
    const deeperImpact = await impactNodes();
    check(deeperImpact >= nearOnly, `depth 2 holds as much as depth 1 or more: ${deeperImpact} of ${nearOnly}`);
    check(sorted(await distances()) && (await distances()).includes(2), "the list is sorted by distance: " + (await distances()).join(","));
    check(await page.locator("#starmap-canvas .star-link.walk").count() > 0, "the edges the walk followed are marked");
    await page.click("#starmap-impact-direction [data-direction=dependson]");
    await page.waitForFunction(() => location.hash === "#/starmap/PLAT/PLAT-2?impact=dependson&depth=2");
    // The view is drawn anew once the other direction's walk has arrived; its
    // pressed button says so. ':has-text' matches parts of words, and
    // 'PLAT-1' is part of 'PLAT-10' on the list being left, so the key is
    // matched as a whole word.
    await page.waitForSelector("#starmap-impact-direction [data-direction=dependson][aria-pressed=true]");
    await page.waitForSelector("#starmap-impact-list li a:text-matches('^PLAT-1 ')");
    check(await page.locator("#starmap-impact-list li:has-text('Impact one')").count() === 0, "what PLAT-2 depends on is not what depends on it");
    await page.reload();
    await page.waitForSelector("#starmap-impact-direction [data-direction=dependson][aria-pressed=true]");
    check(await page.inputValue("#starmap-impact-depth") === "2" && await page.locator("#starmap-impact-list li a:text-matches('^PLAT-1 ')").count() > 0,
      "a reload keeps the direction and the depth");
    await settled();
    await page.keyboard.press("Escape");
    await page.waitForFunction(() => location.hash === "#/starmap/PLAT");
    await page.waitForSelector("#starmap-canvas .star-node[data-id='label:constellation']");
    check(await page.locator("#starmap-impact").count() === 0, "Escape leaves the impact view for the room's map");

    step("markdown: Markdown copied as text is pasted with Ctrl+V as formatted, editable blocks between two paragraphs, and kept after a reload (ADR-0133)");
    const mdItem = await page.evaluate(async () => {
      const made = (await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "task", title: "Markdown import", properties: { priority: "low" } }) })).json()).item;
      await fetch(`/api/items/${made.key}/body`, { method: "PUT", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ blocks: [{ kind: "paragraph", text: "Before" }, { kind: "paragraph", text: "After" }] }) });
      return made;
    });
    const mdSource = [
      "# Installationsanleitung", "", "## Voraussetzungen", "", "- Docker installieren", "- Go installieren", "- **Zugriffsrechte** prüfen 😀", "",
      "### Konfiguration", "", "1. Repository klonen", "2. Konfigurationsdatei anpassen", "3. Anwendung starten", "",
      "> Hinweis: Die Konfiguration ist erforderlich.", "", "Weitere Informationen findest du in der", "[Dokumentation](https://example.com).", "",
      "```bash", "docker compose up -d", "```", "", "---", "", "- [x] Backups prüfen", "", "| Name | Status |", "|---|---|", "| Atlas | **Aktiv** |",
    ].join("\n");
    const clip = (text, html) => page.evaluate(([t, hm]) => navigator.clipboard.write([new ClipboardItem({
      "text/plain": new Blob([t], { type: "text/plain" }), ...(hm ? { "text/html": new Blob([hm], { type: "text/html" }) } : {}) })]), [text, html]);
    const bodyOrder = () => page.$$eval("#body .ProseMirror > *", (els) => els.map((e) => e.tagName.toLowerCase() + ":" + (e.querySelector("input")?.value ?? e.textContent)));
    const mdChecks = async (when) => {
      await page.waitForSelector("#body .ProseMirror h2:has-text('Installationsanleitung')");
      check((await page.textContent("#body .ProseMirror h3")) === "Voraussetzungen" && (await page.textContent("#body .ProseMirror h4")) === "Konfiguration", "headings 2 and 3 " + when);
      check(await page.locator("#body .pm-bullet").count() === 3 && await page.locator("#body .pm-ordered").count() === 3, "three bulleted and three numbered items " + when);
      check((await page.textContent("#body .pm-bullet strong")) === "Zugriffsrechte", "bold text in an item " + when);
      check((await page.textContent("#body .pm-bullet >> nth=2")) === "Zugriffsrechte prüfen 😀", "Unicode kept " + when);
      check((await page.textContent("#body .ProseMirror blockquote")).startsWith("Hinweis: Die Konfiguration ist erforderlich."), "the quote " + when);
      check((await page.textContent("#body .ProseMirror a[href='https://example.com/']")) === "Dokumentation", "the link " + when);
      check((await page.textContent("#body .ProseMirror pre")) === "docker compose up -d", "the code block " + when);
      check(await page.locator("#body .ProseMirror hr.pm-divider").count() === 1, "the divider " + when);
      check(await page.locator("#body .pm-task[data-checked='true']:has-text('Backups prüfen')").count() === 1, "the checked task " + when);
      check((await page.textContent("#body .pm-table tr:nth-child(2) td:nth-child(2) .pm-cell-text strong")) === "Aktiv", "the table, its cell still bold (ADR-0214), " + when);
      const order = await bodyOrder();
      check(order[0] === "p:Before" && order[order.length - 1] === "p:After" && order[1] === "h2:Installationsanleitung", "inserted between the paragraphs, which stay: " + order.join(" | "));
    };
    await page.context().grantPermissions(["clipboard-read", "clipboard-write"], { origin: base });
    await page.goto(base + "/#/item/" + mdItem.key + "?edit");
    await page.waitForSelector("#body.editing .ProseMirror[contenteditable=true] p:has-text('After')");
    await page.click("#body .ProseMirror p:has-text('Before')");
    await page.keyboard.press("End");
    await clip(mdSource);
    await page.keyboard.press("Control+V");
    await mdChecks("as pasted");
    // The editor's shortcuts work on the pasted text as on any other.
    await page.click("#body .ProseMirror blockquote");
    await page.keyboard.press("End");
    await page.keyboard.press("Control+b");
    await page.keyboard.type(" Wichtig");
    await page.keyboard.press("Control+b");
    await page.waitForSelector("#body .ProseMirror blockquote strong:has-text('Wichtig')");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    await page.reload();
    await mdChecks("after a reload");
    await page.waitForSelector("#body .ProseMirror blockquote strong:has-text('Wichtig')");
    const mdStored = await page.evaluate(async (k) => (await (await fetch(`/api/items/${k}`)).json()).item.body, mdItem.key);
    check(mdStored.map((b) => b.kind).join(",") === "paragraph,heading,heading,bullet,bullet,bullet,heading,ordered,ordered,ordered,quote,paragraph,code,divider,task,table,paragraph",
      "the body is stored as blocks of the model, not as Markdown: " + mdStored.map((b) => b.kind).join(","));
    check(mdStored[5].marks.some((m) => m.type === "bold" && m.start === 0 && m.end === 14), "marks count code points");

    step("markdown: Insert → Paste Markdown… puts Markdown the paste would not recognise where the cursor was; plain text and HTML paste as before");
    await page.click("#body .ProseMirror p:has-text('Before')");
    await page.keyboard.press("End");
    // A dash list alone is not taken for Markdown when pasted…
    await clip("Einkaufsliste:\n- Milch\n- Brot");
    await page.keyboard.press("Control+V");
    await page.waitForSelector("#body .ProseMirror p:text-is('- Milch')");
    check(await page.locator("#body .pm-bullet").count() === 3, "plain text stays text");
    await page.keyboard.press("Control+z");
    await page.waitForSelector("#body .ProseMirror p:text-is('- Milch')", { state: "detached" });
    // …but converted when asked to.
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "markdown");
    await page.waitForSelector("dialog.pm-dialog h2:has-text('Insert Markdown')");
    await page.fill("dialog.pm-dialog textarea[name=markdown]", "Einkaufsliste:\n- Milch\n- Brot");
    await page.click("dialog.pm-dialog button[type=submit]:has-text('Insert')");
    await page.waitForSelector("dialog.pm-dialog", { state: "detached" });
    const afterDialog = await bodyOrder();
    check(afterDialog.slice(0, 4).join(" | ") === "p:Before | p:Einkaufsliste: | div:Milch | div:Brot", "the dialog inserts where the cursor was: " + afterDialog.join(" | "));
    check(await page.evaluate(() => Boolean(document.activeElement?.closest(".ProseMirror"))), "the focus is back in the text");
    // Cancelling inserts nothing.
    await page.selectOption("#body .pm-toolbar select[aria-label='Insert…']", "markdown");
    await page.fill("dialog.pm-dialog textarea[name=markdown]", "# Never");
    await page.click("dialog.pm-dialog button:has-text('Cancel')");
    await page.waitForSelector("dialog.pm-dialog", { state: "detached" });
    check(await page.locator("#body .ProseMirror h2:has-text('Never')").count() === 0, "a cancelled dialog inserts nothing");
    // Formatted HTML on the clipboard pastes as the source rendered it.
    await page.click("#body .ProseMirror p:has-text('After')");
    await page.keyboard.press("End");
    await clip("**From Markdown**\n\n- a\n- b", "<p>From <em>HTML</em></p>");
    await page.keyboard.press("Control+V");
    await page.waitForSelector("#body .ProseMirror em:has-text('HTML')");
    check(!(await page.textContent("#body .ProseMirror")).includes("From Markdown"), "formatted HTML wins over the plain text");
    // Ctrl+Shift+V pastes plain text: Markdown stays as written.
    await clip("## Not a heading\n\n- **literal**");
    await page.keyboard.press("Control+Shift+V");
    await page.waitForSelector("#body .ProseMirror p:has-text('## Not a heading')");
    // A picture pasted from a file still becomes an image of the item (ADR-0108).
    const imagesBefore = await page.locator("#body .pm-image").count();
    await page.evaluate(() => {
      const png = Uint8Array.from(atob("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="), (c) => c.charCodeAt(0));
      const data = new DataTransfer();
      data.items.add(new File([png], "pasted.png", { type: "image/png" }));
      document.querySelector("#body .ProseMirror").dispatchEvent(new ClipboardEvent("paste", { clipboardData: data, bubbles: true, cancelable: true }));
    });
    await page.waitForFunction((n) => document.querySelectorAll("#body .pm-image").length === n + 1, imagesBefore);

    step("markdown: undo takes a pasted document back in one step, redo brings it again");
    await page.click("#body .ProseMirror p:has-text('Einkaufsliste:')");
    await page.keyboard.press("End");
    await page.waitForTimeout(600); // a new step in the history, not part of the typing before
    const beforeUndo = await bodyOrder();
    await clip("## Undo me\n\n- **one**\n- two");
    await page.keyboard.press("Control+V");
    await page.waitForSelector("#body .ProseMirror h3:has-text('Undo me')");
    await page.keyboard.press("Control+z");
    await page.waitForSelector("#body .ProseMirror h3:has-text('Undo me')", { state: "detached" });
    check((await bodyOrder()).join(" | ") === beforeUndo.join(" | "), "undo restores the text as it was");
    await page.keyboard.press("Control+y");
    await page.waitForSelector("#body .ProseMirror h3:has-text('Undo me')");
    await page.waitForSelector("#body .pm-bullet strong:has-text('one')");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");

    step("markdown: script and javascript: links stay harmless text");
    await page.click("#body .ProseMirror p:has-text('After')");
    await page.keyboard.press("End");
    await clip("## Hostile\n\n**Careful:** <script>alert('md')</script>\n\n[Click](javascript:alert(1)) and ![pic](javascript:alert(2)) <img src=x onerror=alert(3)>");
    await page.keyboard.press("Control+V");
    await page.waitForSelector("#body .ProseMirror h3:has-text('Hostile')");
    check((await page.textContent("#body .ProseMirror")).includes("<script>alert('md')</script>"), "the script shows as text");
    check(await page.locator("#body .ProseMirror a[href^='javascript'], #body .ProseMirror img[src='x']").count() === 0, "no javascript: link, no element from the markup");
    await page.waitForSelector("#body .pm-toolbar .error:has-text('2 links kept only their text')");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    const hostileBody = await page.evaluate(async (k) => JSON.stringify((await (await fetch(`/api/items/${k}`)).json()).item.body), mdItem.key);
    check(!hostileBody.includes("javascript:") && hostileBody.includes("<script>alert('md')</script>"), "no link target that is not allowed is stored");

    step("markdown: a block someone else holds in a live session is not overwritten by a paste (ADR-0010)");
    await page.click("#edit-done"); // a fresh body for the session of two
    await page.waitForSelector("#body.reading");
    await page.evaluate((k) => fetch(`/api/items/${k}/body`, { method: "PUT", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ blocks: [{ kind: "paragraph", text: "Free" }, { kind: "paragraph", text: "Held" }] }) }), mdItem.key);
    const holder = await browser.newPage();
    holder.on("pageerror", (e) => problems.push("bert's page error: " + e.message));
    holder.on("dialog", async (d) => { problems.push("bert's dialog: " + d.message()); await d.dismiss(); });
    await watchDialogs(holder, (message) => { problems.push("bert's dialog: " + message); return false; });
    await holder.goto(base + "/");
    await holder.fill("#login [name=username]", "bert");
    await holder.fill("#login [name=password]", "bert's password");
    await holder.click("#login button[type=submit]");
    await holder.waitForSelector("#account-button[aria-label='Account of bert']");
    await holder.goto(base + "/#/item/" + mdItem.key + "?edit");
    await page.goto(base + "/#/item/" + mdItem.key + "?edit");
    await holder.waitForSelector("#body.editing .ProseMirror[contenteditable=true] p:text-is('Held')");
    await page.waitForSelector("#body.editing .ProseMirror[contenteditable=true] p:text-is('Held')");
    await holder.click("#body .ProseMirror p:text-is('Held')");
    await holder.keyboard.press("End");
    await holder.keyboard.type(" (bert)");
    await page.waitForSelector(".pm-locked[data-holder='bert'] >> text=Held (bert)");
    // Text pasted into the held paragraph is refused: it stays bert's.
    await page.click(".pm-locked[data-holder='bert'] >> text=Held (bert)");
    await page.keyboard.press("End");
    await clip("**Not** into *held* text");
    await page.keyboard.press("Control+V");
    await page.waitForSelector("#body .pm-toolbar .error:has-text('someone else is editing')");
    check(!(await page.textContent("#body .ProseMirror")).includes("Not into"), "nothing is pasted into a held block");
    // Blocks pasted at its end go after it and leave it as it is.
    await clip("## Beside held\n\n- after it\n- and this");
    await page.keyboard.press("Control+V");
    await holder.waitForSelector("#body .ProseMirror h3:has-text('Beside held')");
    // Pasted into a free paragraph: inserted, and bert sees it at once.
    await page.click("#body .ProseMirror p:text-is('Free')");
    await page.keyboard.press("End");
    await clip("## Shared live\n\n- seen by bert\n- at once");
    await page.keyboard.press("Control+V");
    await holder.waitForSelector("#body .ProseMirror h3:has-text('Shared live')");
    await holder.waitForSelector("#body .pm-bullet:has-text('seen by bert')");
    check((await holder.textContent("#body .ProseMirror p:has-text('Held')")) === "Held (bert)", "bert's paragraph is as bert left it");
    await holder.click("#details h2");
    await page.click("#details h2");
    await holder.waitForSelector(".live[data-pending='0']");
    await page.waitForSelector(".live[data-pending='0']");
    await holder.close();
    await page.reload();
    await page.waitForSelector("#body .ProseMirror h3:has-text('Shared live')");
    const sharedBody = await bodyOrder();
    check(sharedBody.join(" | ") === "p:Free | h3:Shared live | div:seen by bert | div:at once | p:Held (bert) | h3:Beside held | div:after it | div:and this", "one consistent body for both: " + sharedBody.join(" | "));
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .ProseMirror h3:has-text('Shared live')");
    // The server validates what any client sends (ADR-0014, ADR-0032);
    // the browser reports the refusal on its console.
    expectedConsole = /status of 400/;
    const refused = await page.evaluate(async (k) => (await fetch(`/api/items/${k}/body`, { method: "PUT", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ blocks: [{ kind: "paragraph", text: "x", marks: [{ type: "link", start: 0, end: 1, href: "javascript:alert(1)" }] }] }) })).status, mdItem.key);
    expectedConsole = null;
    check(refused === 400, "the server refuses a javascript: link whatever the client sends: " + refused);
    // The page goes to the trash, so the steps after these see what they saw before.
    await page.evaluate((k) => fetch(`/api/items/${k}/trash`, { method: "POST" }), mdItem.key);

    step("links: the link check page says when checking is off");
    await page.click("a.brand");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.click("a:has-text('Link check')");
    await page.waitForSelector("#linkcheck >> text=switched off");

    step("governance: the check of a space lists its three kinds of findings");
    await page.click("a.brand");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.click("main a:has-text('Governance')");
    await page.waitForSelector("#governance h2:has-text('Sensitive data')");
    await page.waitForSelector("#governance h2:has-text('Not changed')");
    await page.waitForSelector("#governance h2:has-text('Implausible')");

    step("catalog: a url field opens its address, a unique field refuses a second value, and a review is recorded from the governance check (ADR-0074)");
    // Through the page's own session, outside the page: the refused
    // request is expected and must not count as a console error.
    const api = (path, data) => page.request.post(base + path, { data });
    check((await api("/api/types", { name: "service", body: false,
      fields: [{ name: "source-id", kind: "text", unique: true }, { name: "specification", kind: "url" },
        { name: "contact", kind: "text", recommended: true }, { name: "owner", kind: "user" }, { name: "reviewed", kind: "date" }],
      review: { everyDays: 365, field: "reviewed", owner: "owner" } })).status() === 201, "a catalog type is defined");
    const created = await api("/api/items", { space: "PLAT", type: "service", title: "Weather API", properties: { "source-id": "meteo-1", specification: "https://example.org/openapi.json" } });
    const catalog = { key: (await created.json()).item.key,
      twice: (await api("/api/items", { space: "PLAT", type: "service", title: "Again", properties: { "source-id": "meteo-1" } })).status() };
    check(catalog.twice === 400, "a second item with the same unique value is refused");
    await page.goto(base + "/#/item/" + catalog.key);
    await page.waitForSelector("tr[data-field=specification] a.prop-link[href='https://example.org/openapi.json'][target=_blank]");
    check(await page.getAttribute("tr[data-field=specification] input", "type") === "url", "a url field takes a web address");
    await page.goto(base + "/#/governance/PLAT");
    await page.waitForSelector(`#governance tr[data-key='${catalog.key}'] button.mark-reviewed`);
    await page.waitForSelector("#governance td:has-text('recommended field \"contact\" is empty')");
    await page.click(`#governance tr[data-key='${catalog.key}'] button.mark-reviewed`);
    await page.waitForSelector(`#governance tr[data-key='${catalog.key}']`, { state: "detached" });

    step("governance in the bell: a password saved in a page restricts it, the bell tells, the finding stays listed until resolved");
    const leaked = await page.evaluate(async () => {
      const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "ticket", title: "Leaked note", properties: { priority: "low" }, body: [{ kind: "paragraph", text: "Passwort: Sommer2026!" }] }) });
      return (await r.json()).item.key;
    });
    await page.goto(base + "/#/");
    await page.waitForSelector("#nav-notifications.findings.unread");
    check((await page.getAttribute("#nav-notifications", "aria-label")).includes("open governance finding"), "the bell names the open findings");
    await page.click("#nav-notifications");
    await page.waitForSelector(`#notifications li.governance:has-text('${leaked}'):has-text('because of sensitive data')`);
    await page.waitForSelector(`#my-findings li.finding-sensitive:has-text('${leaked}')`);

    step("data protection: a template is adopted; a medical certificate holds a ticket as a draft until a second person releases it");
    await page.goto(base + "/#/admin");
    await page.click("#admin-regulations button:has-text('Adopt template: DSG')");
    await page.waitForSelector("#regulation-dsg");
    // An own regulation explains its format and says what is missing.
    await page.click("#admin-regulations summary");
    await page.click("#regulation-new .info-btn");
    await page.waitForSelector("#regulation-new .info-pop:visible:has-text('One line per category')");
    await page.fill("#regulation-new [name=id]", "own");
    await page.fill("#regulation-new [name=name]", "Own rules");
    await page.click("#regulation-new button[type=submit]");
    await page.waitForSelector("#regulation-new .status:has-text('Enter at least one category')");
    await page.fill("#regulation-new [name=categories]", "Health");
    await page.click("#regulation-new button[type=submit]");
    await page.waitForSelector("#regulation-new .status:has-text('no colon')");
    await page.check("#regulation-dsg [name=active]");
    // The box is checked before saving; wait for the save itself, so the
    // ticket below is assessed against the active regulation.
    await Promise.all([
      page.waitForResponse((r) => r.url().endsWith("/api/regulations/dsg") && r.request().method() === "PUT" && r.ok()),
      page.click("#regulation-dsg button[type=submit]"),
    ]);
    const absence = await page.evaluate(async () => {
      const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "ticket", title: "Absence", properties: { priority: "low" }, body: [{ kind: "paragraph", text: "Arztzeugnis bis Freitag" }] }) });
      return (await r.json()).item.key;
    });
    await page.goto(base + "/#/item/" + absence);
    await page.waitForSelector("#hold:has-text('Draft: data protection review open') .chip:has-text('Arztzeugnis')");
    check(await page.locator("#hold form").count() === 0, "who saved the content cannot release it");
    const reviewer = await browser.newPage();
    reviewer.on("pageerror", (e) => problems.push("reviewer's page error: " + e.message));
    await reviewer.goto(base + "/");
    await reviewer.fill("#login [name=username]", "bert");
    await reviewer.fill("#login [name=password]", "bert's password");
    await reviewer.click("#login button[type=submit]");
    await reviewer.waitForSelector("#nav-notifications.findings");
    await reviewer.goto(base + "/#/notifications");
    await reviewer.waitForSelector(`#my-findings li.finding-personal:has-text('${absence}'):has-text('waiting for your release')`);
    await reviewer.goto(base + "/#/item/" + absence);
    await reviewer.waitForSelector("#hold form");
    check(await reviewer.isDisabled("#hold input[value=restricted]"), "an open item cannot be released as restricted");
    await reviewer.check("#hold input[value=false-alarm]");
    await reviewer.fill("#hold [name=reason]", "a template, no real person");
    await reviewer.click("#hold button[type=submit]");
    await reviewer.waitForSelector("#hold", { state: "detached" });
    await reviewer.close();
    await page.reload();
    await page.waitForSelector("h1.item-title");
    check(await page.locator("#hold").count() === 0, "released for everyone");

    step("kanbans: two kanbans on topics; a new card and an existing ticket; one ticket on both; taken off one");
    await page.goto(base + "/#/planning");
    await page.click("#tab-kanbans");
    await page.fill("#new-kanban [name=name]", "Website relaunch");
    await page.selectOption("#new-kanban [name=type]", "ticket");
    await page.click("#new-kanban button[type=submit]");
    await page.waitForSelector("h1:has-text('Website relaunch')");
    // A new card is made in its column, with the "+" in the column's head (ADR-0132).
    await page.click("#kanban .board-column[data-state=open] .column-add");
    await page.fill("#kanban .board-column[data-state=open] .card-new [name=title]", "Hero image");
    await page.press("#kanban .board-column[data-state=open] .card-new [name=title]", "Enter");
    await page.waitForSelector("#kanban .board-column[data-state=open] .card-item:has-text('Hero image')");
    await page.selectOption("#kanban-assign [name=item]", { label: (await page.locator("#kanban-assign option:has-text('Tidy the wiki')").textContent()).trim() });
    await page.click("#kanban-assign button[type=submit]");
    await page.waitForSelector("#kanban .card-item:has-text('Tidy the wiki')");
    await page.goto(base + "/#/kanbans");
    await page.fill("#new-kanban [name=name]", "Operations");
    await page.selectOption("#new-kanban [name=type]", "ticket");
    await page.click("#new-kanban button[type=submit]");
    await page.waitForSelector("h1:has-text('Operations')");
    await page.selectOption("#kanban-assign [name=item]", { label: (await page.locator("#kanban-assign option:has-text('Tidy the wiki')").textContent()).trim() });
    await page.click("#kanban-assign button[type=submit]");
    await page.waitForSelector("#kanban .card-item:has-text('Tidy the wiki')");
    await page.goto(base + "/#/kanbans");
    await page.waitForSelector("#kanbans .space-tile:has-text('Website relaunch'):has-text('2 cards')");
    await page.waitForSelector("#kanbans .space-tile:has-text('Operations'):has-text('1 card')");
    await page.click("#kanbans .space-tile:has-text('Website relaunch')");
    // Taking a card off is offered in its details, not on every card.
    check(await page.locator("#kanban .card-item .kanban-off").count() === 0, "no card carries a take-off link");
    await page.click("#kanban .card-item:has-text('Tidy the wiki') .card-title");
    await page.click("#kanban-detail:not([hidden]) #kanban-detail-off");
    await page.waitForSelector("#kanban .card-item:has-text('Tidy the wiki')", { state: "detached" });
    await page.goto(base + "/#/kanbans");
    await page.waitForSelector("#kanbans .space-tile:has-text('Operations'):has-text('1 card')"); // still on the other kanban

    step("kanban board: details beside the board, the fields cards show, an own column, cards moved back and forth");
    await page.click("#kanbans .space-tile:has-text('Website relaunch')");
    await page.click("#kanban .card-item:has-text('Hero image') .card-title");
    await page.waitForSelector("#kanban-detail:not([hidden]) h2:has-text('Hero image')");
    check(/[?&]card=/.test(page.url()), "the open card is in the address");
    await page.click("#kanban-settings-open");
    await page.waitForSelector("dialog#kanban-settings[open]");
    // A kanban made here shows who has a card, its dates and its choices.
    check(await page.isChecked("#kanban-card-fields input[value=assignee]") && await page.isChecked("#kanban-card-fields input[value=due]"),
      "a new kanban's cards show its people and dates");
    await page.check("#kanban-card-fields input[value=priority]");
    await page.fill("#kanban-new-column", "Blocked");
    await page.click("#kanban-add-column");
    await page.click("#kanban-settings-save");
    await page.waitForSelector("#kanban .own-column h2:has-text('Blocked')");
    await page.waitForSelector("#kanban-detail:not([hidden]) tr[data-field=priority] select"); // still open after the redraw
    await page.selectOption("#kanban-detail tr[data-field=priority] select", "high");
    await page.waitForSelector("#kanban .card-item:has-text('Hero image') .card-chip:has-text('priority: high')");
    await page.dragAndDrop("#kanban .card-item:has-text('Hero image')", "#kanban .own-column");
    await page.waitForSelector("#kanban .own-column .card-item:has-text('Hero image')");
    await page.dragAndDrop("#kanban .card-item:has-text('Hero image')", "#kanban .board-column[data-state=closed]");
    await page.waitForSelector("#kanban .board-column[data-state=closed] .card-item:has-text('Hero image')");
    // Back to open: the workflow has no such transition; an administrator adds it.
    await page.dragAndDrop("#kanban .card-item:has-text('Hero image')", "#kanban .board-column[data-state=open]");
    await page.click("#kanban-add-transition");
    await page.waitForSelector("#kanban .board-column[data-state=open] .card-item:has-text('Hero image')");

    step("kanban cards and columns (ADR-0132): dates and people on a card; a column folds away and stays folded; a card made in a later column");
    await page.selectOption("#kanban-assign [name=item]", { label: (await page.locator("#kanban-assign option:has-text('Renew the certificate')").textContent()).trim() });
    await page.click("#kanban-assign button[type=submit]");
    const renew = "#kanban .card-item:has-text('Renew the certificate')";
    // Closed, so its date is only a date; open again, it is overdue.
    await page.waitForSelector(`#kanban .board-column[data-state=closed] ${renew.slice(8)} .card-chip.card-date:not(.late)`);
    await page.waitForSelector(`${renew} .card-person .avatar`);
    await page.dragAndDrop(renew, "#kanban .board-column[data-state=open]");
    await page.waitForSelector(`${renew} .card-chip.late:has-text('overdue')`);
    await page.click("#kanban .board-column[data-state=closed] .column-fold");
    await page.waitForSelector("#kanban .board-column.folded[data-state=closed]");
    await page.reload();
    await page.waitForSelector("#kanban .board-column.folded[data-state=closed]");
    await page.click("#kanban .board-column[data-state=closed] .column-fold");
    await page.waitForSelector("#kanban .board-column[data-state=closed]:not(.folded) .column-add");
    await page.click("#kanban .board-column[data-state=closed] .column-add");
    await page.fill("#kanban .board-column[data-state=closed] .card-new [name=title]", "Archive old pages");
    await page.press("#kanban .board-column[data-state=closed] .card-new [name=title]", "Enter");
    // A finished column lists its newest card first, under the day it was finished (ADR-0134).
    await page.waitForSelector("#kanban .board-column[data-state=closed] .card-day:text-is('Today')");
    check((await page.locator("#kanban .board-column[data-state=closed] .card-item").first().textContent()).includes("Archive old pages"), "the newest finished card comes first");
    // The status in the details: the state as a badge, the way on as a button.
    await page.click(`${renew} .card-title`);
    await page.waitForSelector("#kanban-detail:not([hidden]) #item-status .state-now:text-is('open')");
    await page.click("#kanban-detail #item-status button[data-transition=close]");
    await page.waitForSelector(`#kanban .board-column[data-state=closed] ${renew.slice(8)}`);
    for (const title of ["Renew the certificate", "Archive old pages"]) {
      await page.click(`#kanban .card-item:has-text('${title}') .card-title`);
      await page.click("#kanban-detail:not([hidden]) #kanban-detail-off");
      await page.waitForSelector(`#kanban .card-item:has-text('${title}')`, { state: "detached" });
    }

    step("kanban filter, limits and colours (ADR-0134): cards coloured by a field of the task, a column over its limit, a filter kept in the address, counts on a card");
    await page.click("#kanban-settings-open");
    await page.selectOption("#kanban-color-field", "priority");
    await page.selectOption("#kanban-tones select[data-value=high]", "red");
    await page.fill("#kanban-columns li[data-column='state:open'] .column-limit", "1");
    await page.click("#kanban-settings-save");
    await page.waitForSelector("#kanban .card-item.toned.tone-red:has-text('Hero image')");
    await page.waitForSelector("#kanban-legend .legend-chip[data-value=high]");
    await page.click("#kanban .board-column[data-state=open] .column-add");
    await page.fill("#kanban .board-column[data-state=open] .card-new [name=title]", "Second card");
    await page.press("#kanban .board-column[data-state=open] .card-new [name=title]", "Enter");
    await page.waitForSelector("#kanban .board-column[data-state=open] .column-count.over:text-is('2 / 1')");
    // The legend filters by its value; the filter stays in the address across a reload.
    await page.click("#kanban-legend .legend-chip[data-value=high]");
    await page.waitForSelector("#kanban .card-item:has-text('Second card')", { state: "hidden" });
    check(page.url().includes("cards.color=high"), "the filter is in the address");
    await page.reload();
    await page.waitForSelector("#kanban-legend .legend-chip[data-value=high][aria-pressed=true]");
    await page.waitForSelector("#kanban .card-item:has-text('Second card')", { state: "hidden" });
    await page.click("#cards-filterbar .filter-reset");
    await page.waitForSelector("#kanban .card-item:has-text('Second card')");
    // A comment shows as a count at the card's foot.
    const heroKey = (await page.textContent("#kanban .card-item:has-text('Hero image') .card-key")).trim();
    check((await page.request.post(base + `/api/items/${heroKey}/comments`, { data: { text: "Looks good" } })).status() === 201, "a comment on the card");
    await page.reload();
    await page.waitForSelector("#kanban .card-item:has-text('Hero image') .card-comments");
    await page.click("#kanban .card-item:has-text('Second card') .card-title");
    await page.click("#kanban-detail:not([hidden]) #kanban-detail-off");
    await page.waitForSelector("#kanban .card-item:has-text('Second card')", { state: "detached" });

    step("kanban swimlanes and relations (ADR-0137): lanes by a field of the task, a move to another lane sets it, a card that waits on another says so");
    await page.click("#kanban-settings-open");
    await page.selectOption("#kanban-lane-field", "priority");
    await page.click("#kanban-settings-save");
    for (const lane of ["low", "high", ""]) await page.waitForSelector(`#kanban .lane-head[data-lane='${lane}']`);
    await page.waitForSelector("#kanban .lane-cell[data-lane=high] .card-item:has-text('Hero image')");
    // A card dropped into another lane takes the lane's value.
    await page.evaluate(() => {
      const card = [...document.querySelectorAll("#kanban .card-item")].find((c) => c.textContent.includes("Hero image"));
      const cell = document.querySelector("#kanban .lane-cell[data-lane=low][data-state=open]");
      const dt = new DataTransfer();
      dt.setData("text/plain", card.dataset.id);
      cell.dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true, cancelable: true }));
    });
    await page.waitForSelector("#kanban .lane-cell[data-lane=low][data-state=open] .card-item:has-text('Hero image')");
    check((await (await page.request.get(base + `/api/items/${heroKey}`)).json()).item.properties.priority === "low", "the lane set the task's priority");
    // A card that depends on unfinished work waits on it.
    const tidyItem = (await (await page.request.get(base + "/api/items?space=PLAT&q=Tidy")).json()).items[0];
    const heroItem = (await (await page.request.get(base + `/api/items/${heroKey}`)).json()).item;
    check((await page.request.post(base + "/api/relations", { data: { type: "depends-on", from: heroItem.id, to: tidyItem.id } })).status() === 201, "the card depends on another");
    await page.reload();
    await page.waitForSelector("#kanban .card-item:has-text('Hero image') .card-waiting");
    await page.waitForSelector("#kanban .card-item:has-text('Hero image') .card-relations");
    await page.click("#kanban .card-item:has-text('Hero image') .card-title");
    await page.waitForSelector("#kanban-detail:not([hidden]) #relations li:has-text('depends-on'):has-text('Tidy the wiki')");
    await page.click("#kanban-detail-close");

    step("kanban picture and boards by label: a kanban shows its logo; every label is a board without making one (ADR-0087)");
    if (!(await page.$("#kanban-settings[open]"))) await page.click("#kanban-settings-open");
    await page.setInputFiles("#kanban-icon-file", { name: "logo.png", mimeType: "image/png",
      buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64") });
    await page.waitForSelector(".kanban-title img.kanban-icon[src*='/icon?v=']");
    await page.goto(base + "/#/kanbans");
    await page.waitForSelector("#kanbans .space-tile:has-text('Website relaunch') img.kanban-icon");
    // Boards by label on the left, the kanbans in the middle, a new kanban
    // on the right (ADR-0110).
    const leftOf = async (sel) => (await page.locator(sel).boundingBox()).x;
    check(await leftOf("#label-boards") < await leftOf(".kanbans-main") && await leftOf(".kanbans-main") < await leftOf(".kanbans-new #new-kanban"),
      "boards by label left, kanbans in the middle, a new kanban right");
    // The labels are filtered as one types, suggested, and Enter opens the
    // one left.
    check(await page.getAttribute("#labelboards-filter", "list") === "labelboards-suggest" &&
      await page.locator("#labelboards-suggest option[value*=relaunch]").count() === 1, "the filter suggests the labels");
    await page.fill("#labelboards-filter", "relaun");
    await page.waitForFunction(() => [...document.querySelectorAll("#label-boards li")].filter((li) => !li.hidden).length === 1);
    await page.press("#labelboards-filter", "Enter");
    await page.waitForFunction(() => location.hash.startsWith("#/labelboard/") && location.hash.includes("relaunch"));
    await page.goto(base + "/#/kanbans");
    await page.click("#label-boards a:has-text('relaunch')");
    await page.waitForSelector("#labelboard .board-column[data-state=open] .card-item:has-text('Hero image')");
    await page.waitForSelector("a.kanban-chip:has-text('Website relaunch')"); // the kept kanban of the label
    await page.dragAndDrop("#labelboard .card-item:has-text('Hero image')", "#labelboard .board-column[data-state=closed]");
    await page.waitForSelector("#labelboard .board-column[data-state=closed] .card-item:has-text('Hero image')");
    await page.dragAndDrop("#labelboard .card-item:has-text('Hero image')", "#labelboard .board-column[data-state=open]");
    await page.waitForSelector("#labelboard .board-column[data-state=open] .card-item:has-text('Hero image')");
    // A board by label has the cards of a kanban (ADR-0139): the label is
    // not repeated on them, a card is made in the one space it shows,
    // with the label, and its details take the label off again.
    check(await page.locator("#labelboard .card-item:has-text('Hero image') .card-label:has-text('website-relaunch')").count() === 0,
      "the board's own label is not repeated on its cards");
    await page.waitForSelector("#labelboard .card-item:has-text('Hero image') .card-waiting");
    await page.click("#labelboard .board-column[data-state=open] .column-add");
    await page.fill("#labelboard .board-column[data-state=open] .card-new [name=title]", "Press kit");
    await page.click("#labelboard .board-column[data-state=open] .card-new button[type=submit]");
    await page.waitForSelector("#labelboard .board-column[data-state=open] .card-item:has-text('Press kit')");
    await page.click("#labelboard .card-item:has-text('Press kit') .card-title");
    await page.waitForSelector("#kanban-detail:not([hidden]) #kanban-detail-off:has-text('Remove the label')");
    await page.click("#kanban-detail-off");
    await page.waitForSelector("#labelboard .card-item:has-text('Press kit')", { state: "detached" });
    await page.selectOption("#board-lanes", "priority");
    await page.waitForSelector("#labelboard .lane-cell[data-lane=low] .card-item:has-text('Hero image')");
    check(page.url().includes("lanes=priority"), "the lanes are in the address: " + page.url());
    await page.goto(base + "/#/labelboard/no-such-label");
    await page.waitForSelector("#labelboard-empty");
    // Labelling suggests the labels in use while typing.
    const tidy = (await (await page.request.get(base + "/api/items?label=operations")).json()).items[0].key;
    await page.goto(base + "/#/item/" + tidy);
    await page.locator("#labels [name=label]").pressSequentially("relau");
    await page.waitForSelector("#label-options option[value='website-relaunch']", { state: "attached" });
    await page.fill("#labels [name=label]", "");
    // The search in the header finds items by their labels, and offers the
    // labels themselves (ADR-0092).
    await page.fill("#nav .search input", "relaunch");
    await page.press("#nav .search input", "Enter");
    await page.waitForSelector("#search-labels a:has-text('website-relaunch')");
    await page.waitForSelector("ol.hits li:has-text('Hero image')");

    step("roadmap and Gantt chart: items with dates on a time axis, in lanes by label or a row each; the view is its address (ADR-0164)");
    const planned = await page.evaluate(async () => {
      const send = (method, path, body) => fetch(path, { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }).then((r) => r.json());
      await send("POST", "/api/types", { name: "epic", body: true, fields: [{ name: "start", kind: "date" }, { name: "due", kind: "date" }],
        workflow: { initial: "open", states: ["open", "done"], transitions: [{ name: "finish", from: ["open"], to: "done" }] } });
      const make = async (title, properties, labels) => {
        const { item } = await send("POST", "/api/items", { space: "PLAT", type: "epic", title, properties });
        await send("PUT", `/api/items/${item.id}/labels`, { labels });
        return item.key;
      };
      return {
        design: await make("Design the plan", { start: "2026-03-02", due: "2026-03-20" }, ["plan-q1"]),
        launch: await make("Launch day", { due: "2026-03-31" }, ["plan-q1", "plan-ops"]),
        idea: await make("Someday idea", {}, ["plan-q1"]),
      };
    });
    await page.goto(base + "/#/label/plan-q1");
    await page.click("#label-roadmap");
    await page.waitForSelector(`#roadmap-chart .tl-lane[data-label=plan-q1] .tl-bar[data-key='${planned.design}']:not(.tl-milestone)`);
    // One date only is a milestone; an item without one is listed apart.
    await page.waitForSelector(`#roadmap-chart .tl-lane[data-label=plan-q1] .tl-milestone[data-key='${planned.launch}']`);
    await page.waitForSelector(`#roadmap-unscheduled li:has-text('Someday idea')`, { state: "attached" });
    check(await page.inputValue("#roadmap-start") === "start" && await page.inputValue("#roadmap-end") === "due", "start and end are guessed by their names");
    check((await page.getAttribute(`.tl-bar[data-key='${planned.design}']`, "aria-label")).includes("Design the plan"), "a bar says what it is in words");
    // A second label is a lane of its own, the item in both.
    // Labels are found by typing, the labels in use suggested; Enter adds one.
    await page.fill("#roadmap-label", "plan");
    await page.waitForSelector("#roadmap-label-options option[value=plan-ops]", { state: "attached" });
    check(await page.locator("#roadmap-label-options option[value=plan-q1]").count() === 0, "a chosen label is not suggested again");
    await page.fill("#roadmap-label", "plan-ops");
    await page.press("#roadmap-label", "Enter");
    await page.waitForFunction(() => location.hash.includes("labels=plan-q1%2Cplan-ops"));
    await page.waitForSelector(`#roadmap-chart .tl-lane[data-label=plan-ops] .tl-milestone[data-key='${planned.launch}']`);
    check(await page.locator("#roadmap-labels .tl-chosen").evaluateAll((els) => els.map((e) => e.dataset.label).join()) === "plan-q1,plan-ops", "the chosen labels stand as chips in their order");
    await page.click("#roadmap-mode-gantt");
    await page.waitForSelector(`#roadmap-chart.tl-scroll .tl-gantt .tl-row:has(a.key:has-text('${planned.design}')) .tl-bar`);
    check(await page.locator(".tl-gantt .tl-body > .tl-row").count() === 2, "a Gantt chart has a row per scheduled item, each once");
    await page.selectOption("#roadmap-scale", "week");
    await page.waitForFunction(() => location.hash.includes("mode=gantt") && location.hash.includes("scale=week"));
    await page.reload();
    await page.waitForSelector(".tl-gantt .tl-tick:has-text('W10')");

    step("roadmap picture: the chart leaves as PNG or JPEG, drawn in the browser with every row (ADR-0218)");
    {
      const fs = require("fs");
      const saved = async (format) => {
        await page.click("#roadmap-export summary");
        const [file] = await Promise.all([page.waitForEvent("download"), page.click(`#roadmap-export-${format}`)]);
        await page.waitForFunction(() => document.querySelector("#roadmap-export-status")?.textContent.endsWith("saved."));
        return { name: file.suggestedFilename(), bytes: fs.readFileSync(await file.path()) };
      };
      await page.click("#roadmap-export summary");
      check((await page.locator("#roadmap-export button").allTextContents()).join("|") === "PNG (lossless)|JPEG (smaller file)", "the chart offers PNG and JPEG");
      await page.click("#roadmap-export summary");
      const png = await saved("png");
      check(/^Gantt chart plan-q1 plan-ops \d{4}-\d{2}-\d{2}\.png$/.test(png.name), "the picture is named after what the view shows: " + png.name);
      check(png.bytes.subarray(0, 8).equals(Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])), "the PNG is a PNG");
      // Two rows, the axis and the title, drawn twice as sharp as the page.
      check(png.bytes.readUInt32BE(20) === 2 * (16 + 36 + 28 + 2 * 30 + 16), "the PNG holds every row, twice as sharp");
      const jpeg = await saved("jpeg");
      check(jpeg.name.endsWith(".jpg") && jpeg.bytes[0] === 0xff && jpeg.bytes[1] === 0xd8, "the JPEG is a JPEG");
    }
    step("roadmap period: a chosen period bounds the axis, and a bar that goes on beyond it fades out at that edge");
    {
      const long = await page.evaluate(async () => {
        const send = (method, path, body) => fetch(path, { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }).then((r) => r.json());
        const { item } = await send("POST", "/api/items", { space: "PLAT", type: "epic", title: "Across the year", properties: { start: "2030-11-01", due: "2031-02-15" } });
        await send("PUT", `/api/items/${item.id}/labels`, { labels: ["plan-long"] });
        return item.key;
      });
      const bar = `#roadmap-chart .tl-bar[data-key='${long}']`;
      await page.goto(base + "/#/roadmap?labels=plan-long");
      await page.waitForSelector(`${bar}:not(.tl-cut-before):not(.tl-cut-after)`);
      check(await page.locator("#roadmap-period-clear").count() === 0, "without a period the chart spans every bar, none of them cut");
      await page.fill("#roadmap-to", "2030-12");
      await page.waitForFunction(() => location.hash.includes("to=2030-12"));
      await page.waitForSelector(`${bar}.tl-cut-after:not(.tl-cut-before)`);
      check((await page.getAttribute(bar, "aria-label")).includes("ends after the period shown"), "a cut bar says so in words");
      check((await page.locator(bar).evaluate((el) => getComputedStyle(el).maskImage || getComputedStyle(el).webkitMaskImage)).includes("linear-gradient"), "a cut bar fades out");
      await page.goto(base + "/#/roadmap?labels=plan-long&from=2030-12&to=2030-12");
      await page.waitForSelector(`${bar}.tl-cut-before.tl-cut-after`);
      check((await page.getAttribute(bar, "aria-label")).includes("2031"), "a cut bar names its own days, not the period's");
      await page.goto(base + "/#/roadmap?labels=plan-long&from=2032-01");
      await page.waitForSelector("#roadmap-empty");
      await page.click("#roadmap-period-clear");
      await page.waitForFunction(() => !location.hash.includes("from="));
      await page.waitForSelector(`${bar}:not(.tl-cut-before):not(.tl-cut-after)`);
    }

    // The tasks page and a room lead there too.
    await page.goto(base + "/#/planning");
    await page.click("#tab-roadmap");
    await page.waitForSelector("#roadmap-controls");

    step("calendar: items with dates on the days of a month, a week or an agenda, read for the period only; the view is its address (ADR-0166)");
    await page.goto(base + "/#/label/plan-q1");
    await page.click("#label-calendar");
    await page.waitForFunction(() => location.hash === "#/calendar?labels=plan-q1");
    await page.waitForSelector("#calendar-controls");
    // The choices are folded away until asked for; a sentence says what is shown.
    check(!(await page.locator("#calendar-filters[open]").count()) && !(await page.locator("#calendar-text").isVisible()), "the filters are folded by default");
    check((await page.textContent("#calendar-summary")).includes("plan-q1"), "the sentence names the label");
    await page.goto(base + "/#/calendar?labels=plan-q1&at=2026-03-01");
    // A span from Monday 2 to Friday 20 March stands in each of its three
    // weeks; one date is an entry on its day; no date, no entry.
    await page.waitForSelector(`#calendar-grid .cal-entry.cal-span[data-key='${planned.design}']`);
    check(await page.locator(`#calendar-grid .cal-entry[data-key='${planned.design}']`).count() === 3, "a span is drawn in each week it touches");
    await page.waitForSelector(`#calendar-grid .cal-entry[data-key='${planned.launch}']:not(.cal-span)`);
    check(await page.locator("#calendar-grid .cal-entry:has-text('Someday idea')").count() === 0, "an item without a date has no entry");
    check((await page.getAttribute(`.cal-entry[data-key='${planned.launch}']`, "aria-label")).includes("Launch day"), "an entry says what it is in words");
    check((await page.textContent("#calendar-period")).includes("2026"), "the period is named");
    await page.click("#calendar-view-agenda");
    await page.waitForFunction(() => location.hash.includes("view=agenda") && location.hash.includes("at=2026-03-01"));
    await page.waitForSelector(`.cal-agenda li[data-day] .cal-entry[data-key='${planned.launch}']`);
    await page.click("#calendar-next");
    await page.waitForFunction(() => location.hash.includes("at=2026-04-01"));
    await page.waitForSelector("p#calendar-grid.empty");
    await page.click("#calendar-view-week");
    await page.waitForSelector("#calendar-grid.cal-view-week .cal-week-big");
    // A mistake in the query typed is told at its place in it. The query
    // is offered under Advanced only.
    check(!(await page.locator("#calendar-q").isVisible()), "the query language is not in the way");
    if (!(await page.locator("#calendar-filters[open]").count())) await page.click("#calendar-filters summary");
    await page.click("#calendar-advanced summary");
    await page.fill("#calendar-q", "state = (");
    expectedConsole = /status of 400/; // the mistake is refused
    await page.click("#calendar-apply");
    await page.waitForSelector("#calendar-error");
    expectedConsole = null;
    check((await page.textContent("#calendar-error")).includes("9"), "a query's mistake is told at its character: " + await page.textContent("#calendar-error"));
    check(await page.evaluate(() => document.getElementById("calendar-q").selectionStart) === 8, "the cursor stands at the mistake");
    // The tasks page hands its tab to the calendar as choices in words, and
    // a sentence says what they show.
    await page.goto(base + "/#/planning/mine");
    await page.click("#tab-calendar");
    await page.waitForFunction(() => location.hash.includes("who=me") && location.hash.includes("status=open"));
    await page.waitForSelector("#calendar-summary");
    check(await page.inputValue("#calendar-who") === "me" && await page.inputValue("#calendar-status") === "open", "the tab's choices stand in the filters");
    check(!(await page.locator("#calendar-error").count()), "the tasks' choices are read without a mistake");
    await page.goto(base + "/#/calendar?labels=plan-q1&at=2026-03-01");
    // The calendar of the tasks' tab is still on the page until this one is
    // drawn; its sentence names the label.
    await page.waitForFunction(() => document.querySelector("#calendar-summary")?.textContent.includes("plan-q1"));
    // Opened once, the choices stay open while one chooses.
    if (!(await page.locator("#calendar-filters[open]").count())) await page.click("#calendar-filters summary");
    await page.fill("#calendar-text", "launch");
    await page.click("#calendar-apply");
    await page.waitForFunction(() => location.hash.includes("text=launch") && document.querySelector("#calendar-summary")?.textContent.includes("launch"));
    await page.waitForSelector(`#calendar-grid .cal-entry[data-key='${planned.launch}']`);
    check(await page.locator(`#calendar-grid .cal-entry[data-key='${planned.design}']`).count() === 0, "the words of the text narrow the calendar");
    check(await page.waitForSelector("#calendar-text", { state: "visible", timeout: 3000 }).then(() => true, () => false),
      "opened filters stay open while one chooses: " + await page.evaluate(() => `${document.querySelector("#calendar-filters")?.open} ${sessionStorage.getItem("ot-calendar-filters-open")}`));
    check((await page.textContent("#calendar-summary")).includes("launch"), "the sentence names the words: " + await page.textContent("#calendar-summary"));
    check((await page.textContent("#calendar-sent", { timeout: 1000 }).catch(() => "")).includes('text ~ "launch"'), "the advanced part shows the query sent");

    step("calendar: an entry moves by dragging or by Shift and an arrow key; a datetime field holds a point in time, shown where the reader is (ADR-0166)");
    await page.setViewportSize({ width: 1280, height: 1200 });
    const propsOf = (key) => page.evaluate((k) => fetch("/api/items/" + k).then((r) => r.json()).then((d) => d.item.properties), key);
    await page.goto(base + "/#/calendar?labels=plan-q1&view=week&at=2026-03-30");
    await page.waitForSelector(`.cal-week-big .cal-entry.cal-movable[data-key='${planned.launch}']`);
    // Launch day stands on Tuesday 31 March; dropped on Thursday it is due
    // on 2 April.
    await page.dragAndDrop(`.cal-entry[data-key='${planned.launch}']`, ".cal-week-big .cal-day >> nth=3", { targetPosition: { x: 20, y: 30 } });
    await page.waitForSelector(`#calendar-moved:has-text('${planned.launch}')`);
    check(String((await propsOf(planned.launch)).due).startsWith("2026-04-02"), "a dropped entry is due on the day it was dropped on: " + (await propsOf(planned.launch)).due);
    await page.focus(`.cal-entry[data-key='${planned.launch}']`);
    await page.keyboard.press("Shift+ArrowLeft");
    await page.waitForFunction((k) => document.activeElement?.dataset.key === k && document.querySelector("#calendar-moved")?.textContent.includes(k), planned.launch);
    check(String((await propsOf(planned.launch)).due).startsWith("2026-04-01"), "Shift and the left arrow move it a day back");
    const meeting = await page.evaluate(async () => {
      const send = (method, path, body) => fetch(path, { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }).then((r) => r.json());
      await send("POST", "/api/types", { name: "meeting", body: true, fields: [{ name: "starts", kind: "datetime" }] });
      return (await send("POST", "/api/items", { space: "PLAT", type: "meeting", title: "Steering committee", properties: { starts: "2026-03-31T12:30:15+02:00" } })).item;
    });
    check(meeting.properties.starts === "2026-03-31T10:30:15Z", "a point in time is kept in UTC to the second: " + meeting.properties.starts);
    await page.goto(base + "/#/calendar?view=week&at=2026-03-30&type=meeting");
    await page.waitForSelector(`#calendar-hours .cal-timed[data-key='${meeting.key}'] .cal-time`);
    const shownTime = await page.evaluate(() => new Date("2026-03-31T10:30:15Z").toLocaleTimeString(document.documentElement.lang || undefined, { hour: "2-digit", minute: "2-digit" }));
    check((await page.textContent(`.cal-entry[data-key='${meeting.key}'] .cal-time`)) === shownTime, "the time is shown where the reader is");
    await page.focus(`.cal-entry[data-key='${meeting.key}']`);
    await page.keyboard.press("Shift+ArrowRight");
    await page.waitForFunction((k) => document.querySelector("#calendar-moved")?.textContent.includes(k), meeting.key);
    const moved = await page.evaluate(() => { const d = new Date("2026-03-31T10:30:15Z"); d.setDate(d.getDate() + 1); return d.getTime(); });
    check(Date.parse((await propsOf(meeting.key)).starts) === moved, "a moved point in time keeps its time of day");
    // On the axis of hours, a meeting dropped on Friday at 15:00 goes there.
    await page.waitForSelector(`#calendar-hours .cal-timed[data-key='${meeting.key}']`);
    const movedBefore = await page.textContent("#calendar-moved");
    const friday = page.locator("#calendar-hours .cal-hour-day").nth(4);
    const fridayBox = await friday.boundingBox();
    await page.dragAndDrop(`#calendar-hours .cal-timed[data-key='${meeting.key}']`, "#calendar-hours .cal-hour-day >> nth=4",
      { sourcePosition: { x: 4, y: 2 }, targetPosition: { x: 20, y: (15 * 60 / 1440) * fridayBox.height + 2 } });
    await page.waitForFunction((was) => { const m = document.querySelector("#calendar-moved")?.textContent; return m && m !== was; }, movedBefore);
    const at15 = await page.evaluate(() => new Date(2026, 3, 3, 15, 0).getTime());
    check(Date.parse((await propsOf(meeting.key)).starts) === at15, "a meeting dropped on the axis of hours goes to that day and time: " + (await propsOf(meeting.key)).starts);
    // The item's page edits it in the reader's time zone.
    await page.goto(base + "/#/item/" + meeting.key);
    await page.waitForSelector("[name='p:starts'][type=datetime-local]");
    const local = await page.evaluate((ms) => { const d = new Date(ms); const p = (n) => String(n).padStart(2, "0"); return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`; }, at15);
    check(await page.inputValue("[name='p:starts']") === local, "the input shows the point in time where the reader is: " + await page.inputValue("[name='p:starts']"));

    step("calendar: a repeating item, one occurrence moved alone and one cancelled; a saved view subscribed to as iCalendar (ADR-0168)");
    const standup = await page.evaluate(async () => {
      const send = (method, path, body) => fetch(path, { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }).then((r) => r.json());
      await send("POST", "/api/types", { name: "standup", body: true, fields: [{ name: "starts", kind: "datetime" }, { name: "ends", kind: "datetime" }, { name: "repeats", kind: "recurrence" }] });
      return (await send("POST", "/api/items", { space: "PLAT", type: "standup", title: "Daily standup",
        properties: { starts: "2026-03-02T09:00:00Z", ends: "2026-03-02T09:15:00Z", repeats: "freq=weekly;byday=we,mo" } })).item;
    });
    check(standup.properties.repeats === "FREQ=WEEKLY;BYDAY=MO,WE", "a rule is kept in its one form: " + standup.properties.repeats);
    await page.goto(base + "/#/calendar?at=2026-03-01&type=standup");
    await page.waitForSelector(`#calendar-grid .cal-entry[data-key='${standup.key}'] .cal-repeat`);
    // Mondays and Wednesdays from 2 March to the 1 April the month's last row shows.
    check(await page.locator(`#calendar-grid .cal-entry[data-key='${standup.key}']`).count() === 10, "a repeating item stands on each of its days");
    // Monday 9 March dropped on Tuesday: only this occurrence moves.
    await page.dragAndDrop(`.cal-week >> nth=2 >> .cal-entry[data-key='${standup.key}'] >> nth=0`, ".cal-week >> nth=2 >> .cal-day >> nth=1", { targetPosition: { x: 20, y: 40 } });
    await page.waitForSelector("#calendar-dialog");
    await page.click("#calendar-dialog [data-choice=one]");
    await page.waitForSelector(`#calendar-moved:has-text('${standup.key}')`);
    let rule = (await propsOf(standup.key)).repeats;
    check(rule.includes("MOVE=2026-03-09@2026-03-10"), "one occurrence moved is an exception of the rule: " + rule);
    // Wednesday 11 March cancelled with Delete.
    await page.focus(`.cal-week >> nth=2 >> .cal-entry[data-key='${standup.key}'] >> nth=-1`);
    await page.keyboard.press("Delete");
    await page.waitForSelector("#calendar-dialog");
    await page.click("#calendar-dialog [data-choice=yes]");
    await page.waitForFunction(() => /cancelled|abgesagt/i.test(document.querySelector("#calendar-moved")?.textContent || ""));
    rule = (await propsOf(standup.key)).repeats;
    check(rule.includes("EXDATE=2026-03-11"), "a cancelled occurrence is an exception of the rule: " + rule);
    check(await page.locator(`#calendar-grid .cal-entry[data-key='${standup.key}']`).count() === 9, "a cancelled occurrence is gone from the calendar");
    // The view is saved under a name, and subscribed to.
    await page.click("#calendar-saved-new");
    await page.fill("#calendar-saved-name", "Standups");
    await page.click("#calendar-saved-save");
    await page.waitForFunction(() => document.querySelector("#calendar-saved-select")?.selectedOptions[0]?.textContent === "Standups");
    await page.click("#calendar-feed-new");
    await page.waitForSelector("#calendar-feed-url");
    const calFeedURL = await page.inputValue("#calendar-feed-url");
    check(/\/calendar\/otcal_[0-9a-f]{64}\.ics$/.test(calFeedURL), "the feed has an address of its own: " + calFeedURL.replace(/otcal_[0-9a-f]+/, "otcal_…"));
    const outsider = await browser.newContext();
    const calFeed = await outsider.request.get(calFeedURL);
    const calIcs = (await calFeed.text()).replace(/\r\n /g, "");
    check(calFeed.status() === 200 && calIcs.startsWith("BEGIN:VCALENDAR") && calIcs.includes(`SUMMARY:${standup.key} Daily standup`) && calIcs.includes("X-WR-CALNAME:Standups"),
      "a calendar program reads the view without signing in: " + calFeed.status());
    await page.click("#calendar-feed-revoke");
    await page.waitForSelector("#calendar-feed-new");
    check((await outsider.request.get(calFeedURL)).status() === 404, "an ended feed opens nothing");
    await outsider.close();
    await page.setViewportSize({ width: 1280, height: 720 });

    step("calendar: a calendar of another service, allowed by an administrator, stands beside the items, read only (ADR-0174)");
    if (!process.env.CALENDAR_CERT || !process.env.CALENDAR_KEY) {
      console.log("  skipped: CALENDAR_CERT and CALENDAR_KEY are not set");
    } else {
      const holidays = calendarSource(process.env.CALENDAR_CERT, process.env.CALENDAR_KEY);
      await new Promise((resolve) => holidays.listening ? resolve() : holidays.once("listening", resolve));
      const icsURL = `https://127.0.0.1:${holidays.address().port}/secret-4711/holidays.ics`;
      await page.goto(base + "/#/calendar?at=2026-03-01&type=standup");
      await page.waitForSelector("#calendar-grid");
      check(await page.locator("#calendar-others").count() === 0, "calendars of other services are not offered until an administrator allows them");
      await page.goto(base + "/#/admin");
      await page.waitForSelector("#calendars-external");
      await page.check("#calendars-external");
      await page.click("#calendars-form button[type=submit]");
      await page.waitForSelector("#admin-calendars .notice");
      check(/OT_GOOGLE_CLIENT_ID/.test(await page.textContent("#calendars-google")), "the administration says what Google needs");
      await page.goto(base + "/#/calendar?at=2026-03-01&type=standup");
      await page.click("#calendar-others > summary");
      await page.click("#calendar-add-ics");
      await page.fill("#calendar-ics-url", icsURL.replace("https://", "webcal://"));
      await page.click("#calendar-ics-add");
      await page.waitForSelector("#calendar-others-list li:has-text('Holidays')");
      await page.waitForSelector("#calendar-grid .cal-external:has-text('Dentist')");
      // The holiday spans two days in one row; the dentist has a time.
      check(await page.locator("#calendar-grid .cal-external:has-text('Spring holiday')").count() === 1, "an all-day entry of another calendar spans its days");
      check(await page.getAttribute("#calendar-grid .cal-external:has-text('Dentist')", "draggable") === null, "an entry of another calendar cannot be moved");
      check(!(await page.content()).includes("secret-4711"), "the address, a credential, is not shown again");
      await page.click("#calendar-grid .cal-external:has-text('Dentist')");
      await page.waitForSelector("#calendar-dialog:has-text('Bahnhofstrasse 1')");
      await page.click("#calendar-dialog button");
      // Hidden, it is not shown; removed, it is gone.
      await page.uncheck("#calendar-others-list [data-show-source]");
      await page.waitForSelector("#calendar-grid .cal-external", { state: "detached" });
      await page.click("#calendar-others-list [data-remove-source]");
      await page.click("#calendar-dialog [data-choice=yes]");
      await page.waitForSelector("#calendar-others-none");
      holidays.close();
    }

    step("calendar: a double-click on a day of the month, or on an hour of the week, makes a new entry there");
    await page.goto(base + "/#/calendar?at=2026-03-01&type=standup");
    await page.waitForSelector("#calendar-grid .cal-week");
    // Thursday 19 March, in the fourth row of the month.
    await page.dblclick(".cal-week >> nth=3 >> .cal-day >> nth=3", { position: { x: 30, y: 70 } });
    await page.waitForSelector("#calendar-new");
    check(await page.inputValue("#calendar-new-type") === "standup", "the new entry takes the type the calendar shows");
    check(await page.inputValue("#calendar-new [name='p:starts']") === "2026-03-19T09:00", "a day of the month gives nine o'clock: " + await page.inputValue("#calendar-new [name='p:starts']"));
    await page.fill("#calendar-new-title", "Retrospective");
    await page.click("#calendar-new-create");
    await page.waitForFunction(() => /created|erstellt/i.test(document.querySelector("#calendar-moved")?.textContent || ""));
    const retroKey = (await page.textContent("#calendar-moved")).trim().split(" ")[0];
    await page.waitForSelector(`#calendar-grid .cal-entry[data-key='${retroKey}']`);
    const retroAt = await page.evaluate(() => new Date(2026, 2, 19, 9, 0).toISOString());
    check(Date.parse((await propsOf(retroKey)).starts) === Date.parse(retroAt) && Date.parse((await propsOf(retroKey)).ends) === Date.parse(retroAt) + 3600000,
      "the new entry stands on the day double-clicked, an hour long: " + JSON.stringify(await propsOf(retroKey)));
    // Friday 20 March at two o'clock on the axis of hours, opened at once.
    await page.goto(base + "/#/calendar?at=2026-03-16&view=week&type=standup");
    const fridayHours = page.locator(".cal-hour-day >> nth=4");
    await fridayHours.scrollIntoViewIfNeeded();
    const hoursBox = await fridayHours.boundingBox();
    await fridayHours.dblclick({ position: { x: 20, y: (hoursBox.height * (14 * 60 + 3)) / 1440 } });
    await page.waitForSelector("#calendar-new");
    check(await page.inputValue("#calendar-new [name='p:starts']") === "2026-03-20T14:00", "an hour of the week gives that time: " + await page.inputValue("#calendar-new [name='p:starts']"));
    await page.fill("#calendar-new-title", "Planning");
    await page.click("#calendar-new-open");
    await page.waitForFunction(() => location.hash.startsWith("#/item/"));
    const opened = await page.evaluate(() => decodeURIComponent(location.hash.slice("#/item/".length).split("?")[0]));
    const planning = await page.evaluate((k) => fetch("/api/items/" + k).then((r) => r.json()).then((d) => d.item), opened);
    const planningAt = await page.evaluate(() => new Date(2026, 2, 20, 14, 0).toISOString());
    check(planning.title === "Planning" && Date.parse(planning.properties.starts) === Date.parse(planningAt), "Create and open goes to the new item, at the hour double-clicked: " + planning.properties.starts);

    step("starmap of the labels: a star per label, sized by its items, lines between labels carried together, filtered by labels (ADR-0165)");
    await page.goto(base + "/#/label/plan-q1");
    await page.click("#label-labelmap");
    await page.waitForSelector("#labelmap-canvas .lm-star[data-label=plan-q1]");
    await page.waitForFunction(() => location.hash === "#/labelmap?labels=plan-q1");
    check(await page.getAttribute("#labelmap-canvas .lm-star[data-label=plan-q1]", "data-count") === "3", "a star tells how many items carry its label");
    // Launch day carries both labels: plan-ops is connected and shown.
    await page.waitForSelector("#labelmap-canvas .lm-star[data-label=plan-ops]");
    check(await page.locator("#labelmap-canvas .lm-line").count() >= 1, "labels carried together are joined by a line");
    check((await page.getAttribute("#labelmap-canvas .lm-star[data-label=plan-q1]", "aria-label")).includes("plan-q1"), "a star says its label and count in words");
    const fewHeight = Number(await page.getAttribute("#labelmap-canvas", "height"));
    await page.uncheck("#labelmap-near");
    await page.waitForFunction(() => location.hash.includes("near=off"));
    await page.waitForSelector("#labelmap-canvas .lm-star[data-label=plan-ops]", { state: "detached" });
    await page.click("#labelmap-canvas .lm-star[data-label=plan-q1]");
    await page.waitForSelector("#labelmap-panel:not([hidden]) #labelmap-near-list [data-label=plan-ops]");
    // Choosing a connected label from the panel adds it to the filter.
    await page.click("#labelmap-near-list [data-label=plan-ops]");
    await page.waitForSelector("#labelmap-canvas .lm-star[data-label=plan-ops]");
    await page.waitForSelector("#labelmap-chosen [data-label=plan-ops]");
    await page.click("#labelmap-reset");
    await page.waitForFunction(() => location.hash === "#/labelmap");
    await page.waitForSelector("#labelmap-canvas .lm-star[data-label=website-relaunch]");
    const allStars = Number(await page.getAttribute("#labelmap-canvas", "data-stars"));
    check(allStars > 2 && Number(await page.getAttribute("#labelmap-canvas", "height")) >= fewHeight, "the map grows with the number of labels");
    // Typing a label in the picker filters by it.
    await page.fill("#labelmap-pick", "website-relaunch");
    await page.press("#labelmap-pick", "Enter");
    await page.waitForFunction(() => location.hash.includes("labels=website-relaunch"));
    await page.reload();
    await page.waitForSelector("#labelmap-chosen [data-label=website-relaunch]");
    await page.waitForSelector("#labelmap-canvas .lm-star.match[data-label=website-relaunch]");
    // The starmap's tabs lead between the room and the labels.
    await page.goto(base + "/#/starmap");
    await page.click("#tab-starmap-labels");
    await page.waitForSelector("#labelmap-canvas");
    // While typing, the search at the top suggests labels; the arrow keys
    // and Enter open the chosen one.
    await page.locator("#nav .search input").fill("");
    await page.locator("#nav .search input").pressSequentially("relau");
    await page.waitForSelector("#search-suggest:not([hidden]) [role=option][data-label='website-relaunch']");
    await page.press("#nav .search input", "ArrowDown");
    await page.press("#nav .search input", "Enter");
    await page.waitForFunction(() => location.hash === "#/label/website-relaunch");
    await page.waitForSelector("#labelled tr:has-text('Hero image')");
    // The suggestions offer items too; choosing one opens it.
    await page.locator("#nav .search input").pressSequentially("Hero ima");
    await page.click("#search-suggest:not([hidden]) [role=option][data-item]:has-text('Hero image')");
    await page.waitForFunction(() => location.hash.startsWith("#/item/"));
    await page.waitForSelector("h1:has-text('Hero image'), .page-head :has-text('Hero image')");
    // They offer the people who made or changed readable items, by
    // username; choosing one lists what they made or changed as a query
    // (ADR-0263, ADR-0291).
    const myName = await page.evaluate(async () => (await (await fetch("/api/me")).json()).user.username);
    await page.locator("#nav .search input").pressSequentially(myName.slice(0, 4));
    await page.click(`#search-suggest:not([hidden]) [role=option][data-person='${myName}']`);
    await page.waitForFunction(() => location.hash.startsWith("#/query?") && (new URLSearchParams(location.hash.split("?")[1]).get("q") || "").startsWith("contributor ="));
    await page.waitForSelector("table tr:has-text('Hero image')");

    step("task list: tasks on a kanban are listed too, with their label; the labels at the right filter the list");
    await page.goto(base + "/#/planning/all");
    await page.waitForSelector("#tasks tr:has-text('Hero image') .task-labels a.kanban-chip");
    await page.waitForSelector("#tasks tr:has-text('Tidy the wiki') .task-labels a.kanban-chip");
    await page.click("#tasks-labels label:has-text('relaunch') input");
    await page.waitForSelector("#tasks tbody tr:has-text('Tidy the wiki')", { state: "hidden" });
    await page.waitForSelector("#tasks tbody tr:has-text('Hero image')");
    check(/labels=/.test(page.url()), "the label filter is in the address");
    await page.click("#tasks-labels label:has-text('operations') input");
    await page.waitForSelector("#tasks tbody tr:has-text('Tidy the wiki')");
    await page.selectOption("#tasks-label-mode", "all");
    await page.waitForSelector("#tasks p:has-text('No task matches the filters.')");
    await page.click("#tasks button:has-text('Reset filters')");
    await page.waitForSelector("#tasks tbody tr:has-text('Tidy the wiki')");

    step("access: an item is protected for a group from its page, and opened again");
    const meID = (await (await page.request.get(base + "/api/me")).json()).user.id;
    check((await page.request.put(base + "/api/groups/redaktion/members/" + meID)).status() === 204, "a group is made");
    await page.click("#tasks tr:has-text('Hero image') td:first-child a");
    await page.waitForSelector("#access-edit");
    await page.click("#access-edit summary");
    await page.fill("#access-who", "@redaktion");
    await page.waitForSelector("#access-options option[value='@redaktion']", { state: "attached" });
    await page.click("#access-add");
    await page.waitForSelector("#access-entries li[data-principal='@redaktion']");
    await page.click("#access-save button[type=submit]");
    await page.waitForSelector("#access.access-restricted p:has-text('May read: group redaktion')");
    await page.click("#access button:has-text('Lift the restriction')");
    await page.waitForSelector("#access.access-open");
    check((await page.request.delete(base + "/api/groups/redaktion/members/" + meID)).status() === 204, "the group is taken away again");

    step("account requests: someone asks at the sign-in page, an administrator approves, the new account sets its message channels");
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/admin']");
    await page.waitForSelector("#setup-reset.on"); // the server under test sends mail
    await page.waitForSelector("#setup-sso.off");
    // What is not set up says where it is set: the server's environment.
    await page.click("#setup-sso .info-button");
    await page.waitForSelector("#login-env-help[open] >> text=OT_SMTP_HOST");
    await Promise.all([page.waitForResponse((r) => r.url().endsWith("/api/settings/access") && r.request().method() === "PUT"), page.check("#requests-open")]);
    // Whether a first sign-in with single sign-on creates an account
    // (ADR-0229): on by default, turned off and on again here. Every change
    // on this page shows it again; one shown again after a change that came
    // before can land after the next click and show the earlier state, so
    // the page is read afresh after each change before the next.
    const signInSaved = () => page.waitForResponse((r) => r.url().endsWith("/api/settings/sign-in") && r.request().method() === "PUT" && r.ok());
    const signInShown = async (on) => {
      await page.reload();
      await page.waitForSelector(on ? "#signin-new-accounts:checked" : "#signin-new-accounts:not(:checked)");
    };
    await signInShown(true); // on by default
    await Promise.all([signInSaved(), page.uncheck("#signin-new-accounts")]);
    await signInShown(false);
    await Promise.all([signInSaved(), page.check("#signin-new-accounts")]);
    await signInShown(true);
    const guestCtx = await browser.newContext();
    const guest = await guestCtx.newPage();
    guest.on("pageerror", (e) => problems.push("guest page error: " + e.message));
    guest.on("dialog", async (d) => { problems.push("guest dialog: " + d.message()); await d.dismiss(); });
    await watchDialogs(guest, (message) => { problems.push("guest dialog: " + message); return false; });
    await guest.goto(base + "/");
    await guest.click("#signup-open");
    await guest.fill("#signup [name=username]", "dana");
    await guest.fill("#signup [name=email]", "dana@example.org");
    await guest.fill("#signup [name=password]", "dana's password");
    await guest.fill("#signup [name=reason]", hostile);
    await guest.click("#signup button[type=submit]");
    await guest.waitForSelector("#signup-sent");
    await page.reload();
    await page.waitForSelector("#account-button.pending");
    await page.waitForSelector("#account-requests tr[data-username=dana]");
    check(await page.locator("#account-requests tr[data-username=dana] td").nth(2).textContent() === hostile, "the note of a request shows as text");
    // The request waits on the start page and is decided under the tasks.
    await page.goto(base + "/#/");
    await page.waitForSelector("#home-requests:has-text('1 account request')");
    await page.waitForSelector("#home-tasks .chip");
    await page.click("#home-requests");
    await page.waitForSelector("#tasks-requests tr[data-username=dana]");
    check(await page.locator("#tasks-requests tr[data-username=dana] td").nth(2).textContent() === hostile, "the note of a request shows as text among the tasks");
    await page.click("#tasks-requests tr[data-username=dana] button.approve");
    await page.waitForSelector("#tasks-requests", { state: "detached" });
    await page.waitForFunction(() => !document.querySelector("#account-button.pending"));
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#no-requests");
    await page.waitForSelector("#users tr:has-text('dana'):has-text('dana@example.org')");
    await guest.click("#signup-sent ~ p button");
    await guest.fill("#login [name=username]", "dana");
    await guest.fill("#login [name=password]", "dana's password");
    await guest.click("#login button[type=submit]");
    await guest.waitForSelector("#account-button");
    await guest.goto(base + "/#/account");
    check(await guest.inputValue("#contacts [name=email]") === "dana@example.org", "the address of the request is on the account");
    await guest.fill("#contacts [name=slack]", "https://hooks.slack.com/services/T0/B0/x");
    await guest.click("#contacts button[type=submit]");
    await guest.waitForSelector("#channels:has-text('Mail address, Slack')");
    step("requests for a room: dana, who holds no role, asks for a room; an administrator approves it with another key, and dana administers the room (ADR-0286)");
    const accessSaved = () => page.waitForResponse((r) => r.url().endsWith("/api/settings/access") && r.request().method() === "PUT" && r.ok());
    await page.goto(base + "/#/admin");
    await Promise.all([accessSaved(), page.check("#space-requests-open")]);
    await guest.goto(base + "/#/spaces");
    await guest.fill("#space-request-form [name=key]", "DANA");
    await guest.fill("#space-request-form [name=name]", "Dana's room");
    await guest.fill("#space-request-form [name=purpose]", hostile);
    await guest.click("#space-request-form button[type=submit]");
    await guest.waitForSelector('.space-request[data-request-key="DANA"][data-state="waiting"]');
    await page.reload();
    await page.waitForSelector("#account-button.pending");
    await page.waitForSelector('#space-requests-table tr[data-request-key="DANA"]');
    // The administration is told of the new request among its
    // notifications (ADR-0290); read
    // through the API, so the bell keeps what it has not shown.
    const roomRequestTold = (await (await page.request.get(base + "/api/notifications?limit=10")).json()).notifications;
    check(roomRequestTold.some((n) => n.kind === "SpaceRequested" && n.space === "DANA" && n.title === "Dana's room"), "the administration is told of the request for a room");
    check(await page.locator('#space-requests-table tr[data-request-key="DANA"] td').nth(3).textContent() === hostile, "the purpose of a request for a room shows as text");
    await page.click('#space-requests-table tr[data-request-key="DANA"] button.approve');
    await page.fill("#approve-space-request [name=key]", "DANAROOM");
    await page.click("#approve-space-request-ok");
    await page.waitForSelector("#no-space-requests");
    await page.waitForFunction(() => !document.querySelector("#account-button.pending"));
    await guest.reload();
    await guest.waitForSelector('[data-space-key="DANAROOM"]');
    await guest.waitForSelector('.space-request[data-request-key="DANA"][data-state="approved"]', { state: "attached" });
    // Dana is told of the decision among the notifications, without
    // watching anything (ADR-0289).
    await guest.goto(base + "/#/notifications");
    await guest.waitForSelector("#notifications li:has-text('approved your request for the room') a[href='#/space/DANAROOM']");
    await Promise.all([accessSaved(), page.uncheck("#space-requests-open")]);
    // The room goes again, so the steps after this one see the rooms they
    // made. The administration is left first, and every request of its
    // page has ended, so nothing it draws asks for the room once it is gone.
    await page.goto(base + "/#/");
    await page.waitForSelector("#home-recent");
    await page.waitForLoadState("networkidle");
    check((await page.request.delete(base + "/api/spaces/DANAROOM")).status() === 204, "dana's room goes into the trash");
    check((await page.request.post(base + "/api/spaces/DANAROOM/purge", { data: { confirm: "DANAROOM" } })).status() === 204, "dana's room is deleted for good");
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#no-requests");
    await guestCtx.close();
    if (process.env.SMTP_SINK_PORT) {
      check((await mailTo(sink, "dana@example.org")).includes("Your account dana was approved"), "dana is told of the approval");
      step("password reset: a link by mail sets a new password");
      const resetCtx = await browser.newContext();
      const reset = await resetCtx.newPage();
      reset.on("pageerror", (e) => problems.push("reset page error: " + e.message));
      sink.mails.length = 0;
      await reset.goto(base + "/");
      await reset.click("#forgot-open");
      await reset.fill("#forgot [name=username]", "dana");
      await reset.click("#forgot button[type=submit]");
      await reset.waitForSelector("#forgot-sent");
      const link = (await mailTo(sink, "dana@example.org")).match(/http\S*#\/reset\/[0-9a-f]+/)[0];
      await reset.goto(link);
      await reset.fill("#reset [name=password]", "dana's second password");
      await reset.fill("#reset [name=repeat]", "dana's second password");
      await reset.click("#reset button[type=submit]");
      await reset.waitForSelector("#reset-done");
      await reset.click("#reset-login");
      await reset.fill("#login [name=username]", "dana");
      await reset.fill("#login [name=password]", "dana's second password");
      await reset.click("#login button[type=submit]");
      await reset.waitForSelector("#account-button");
      await resetCtx.close();
    }

    step("audit trail: the hash chain is checked over the whole journal and holds (ADR-0123)");
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/admin']");
    await page.click("#audit-verify");
    await page.waitForSelector("#audit-chain .notice.success");
    check(/^[0-9a-f]{64}$/.test(await page.textContent("#audit-chain code")), "the newest entry's hash is shown");

    step("administration: an account is suspended, reactivated and deleted (ADR-0262)");
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#users-lifecycle-help");
    answer = true;
    await page.click("#users button[data-suspend=dana]");
    await page.waitForSelector("#users tr:has-text('dana') .badge:has-text('Suspended')");
    const lockedCtx = await browser.newContext();
    const locked = await lockedCtx.newPage();
    locked.on("dialog", async (d) => { problems.push("locked dialog: " + d.message()); await d.dismiss(); });
    await watchDialogs(locked, (message) => { problems.push("locked dialog: " + message); return false; });
    await locked.goto(base + "/");
    await locked.fill("#login [name=username]", "dana");
    await locked.fill("#login [name=password]", process.env.SMTP_SINK_PORT ? "dana's second password" : "dana's password");
    await locked.click("#login button[type=submit]");
    await locked.waitForSelector("#login .error:has-text('suspended')");
    await page.click("#users button[data-reactivate=dana]");
    await page.waitForSelector("#users button[data-suspend=dana]");
    check(await page.locator("#users tr:has-text('dana') .badge:has-text('Suspended')").count() === 0, "a reactivated account is not marked");
    await locked.click("#login button[type=submit]");
    await locked.waitForSelector("#account-button");
    await lockedCtx.close();
    answer = "not dana";
    await page.click("#users button[data-delete-user=dana]");
    await page.waitForSelector(".status .error:has-text('does not match')");
    check(await page.locator("#users button[data-delete-user=dana]").count() === 1, "a mistyped username deletes nothing");
    answer = "dana";
    await page.click("#users button[data-delete-user=dana]");
    await page.waitForSelector("#users button[data-delete-user=dana]", { state: "detached" });
    check(await page.locator("#users button[data-delete-user=admin]").count() === 0, "one's own account offers no deletion");

    await page.click("#account-button");
    await page.click("#account-menu a[href='#/admin']");
    await page.fill("#add-member [name=group]", "ops");
    await page.selectOption("#add-member [name=user]", { label: "bert" });
    await page.click("#add-member button[type=submit]");
    await page.waitForSelector("#groups th:text-is('@ops')");
    await page.click("#users tr:has-text('bert') label:has-text('erasure') input");
    await page.waitForSelector("#users tr:has-text('bert') label:has-text('erasure') input:checked");
    answer = true; // taking a system role back asks first
    await page.click("#users tr:has-text('bert') label:has-text('erasure') input");
    await page.waitForSelector("#users tr:has-text('bert') label:has-text('erasure') input:not(:checked)");
    await page.click("#admin-spaces a:has-text('Settings')");
    // A group nobody belongs to takes no role (ADR-0255).
    expectedConsole = /status of 400/; // the grant is refused
    await page.fill("#add-role [name=group]", "nobody-here");
    await page.click("#add-role button[type=submit]");
    await page.waitForSelector("#add-role .error:has-text('there is no group @nobody-here')");
    expectedConsole = null;
    check(await page.locator("#members tr:has-text('@nobody-here')").count() === 0, "a group without members is not granted a role");
    await page.fill("#add-role [name=group]", "ops");
    await page.selectOption("#add-role [name=role]", "editor");
    await page.click("#add-role button[type=submit]");
    await page.waitForSelector("#members tr:has-text('@ops')");
    check(await page.inputValue("#members tr:has-text('@ops') select") === "editor", "the group holds the role granted");
    await page.setInputFiles("#space-icon-file", { name: "icon.png", mimeType: "image/png",
      buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64") });
    await page.waitForSelector("#space-icon img.space-icon[src*='/api/spaces/PLAT/icon']");
    // The settings rename the space; its key stays (ADR-0086).
    const spaceName = await page.inputValue("#space-name [name=name]");
    await page.fill("#space-name [name=name]", "Platform renamed");
    await page.click("#space-name button[type=submit]");
    await page.waitForSelector("h1:has-text('Settings of Platform renamed')");
    await page.fill("#space-name [name=name]", spaceName);
    await page.click("#space-name button[type=submit]");
    await page.waitForSelector(`h1:has-text('Settings of ${spaceName}')`);

    step("rooms overview: the spaces as tiles with their icon, or as a list, as each reader chooses");
    await page.goto(base + "/#/spaces");
    await page.waitForSelector("#spaces-overview .space-tile:has-text('Platform') img.space-icon");
    await page.click("#spaces-list");
    await page.waitForSelector("#spaces-overview table.space-list a:has-text('Platform') img.space-icon");
    await page.reload();
    await page.waitForSelector("#spaces-list[aria-pressed=true]"); // the choice is kept
    await page.click("#spaces-tiles");
    await page.waitForSelector("#spaces-overview .space-tile");

    step("rooms overview: a star marks a space as a favourite; favourites come first, as tiles, in the list and in every choice of a space (ADR-0145)");
    // A second space, last in the order, to bring to the front; removed for
    // good at the end of the step.
    // It is made from the button beside the layout switch, which opens
    // the same dialog as "New room" under New in the header.
    await page.click("#spaces-new");
    await page.waitForSelector("dialog#new-space-dialog[open]");
    await page.click("#new-space-dialog-cancel");
    await page.waitForSelector("dialog#new-space-dialog", { state: "detached" });
    await page.click("#nav-new");
    await page.click("#new-menu-space");
    await page.fill("#new-space-dialog [name=key]", "ZFAV");
    await page.fill("#new-space-dialog [name=name]", "Favourite");
    await page.click("#new-space-dialog-ok");
    await page.waitForFunction(() => location.hash === "#/space/ZFAV");
    await page.goto(base + "/#/spaces");
    await page.waitForSelector("#spaces-overview .space-tile:has-text('Favourite')");
    check(await page.locator("#new-space-card").count() === 0, "with rooms, the overview has no form for a new room below them");
    const tileKeys = () => page.$$eval("#spaces-overview .space-tiles > li .space-key", (els) => els.map((e) => e.textContent));
    const before = await tileKeys();
    check(before.length >= 2, "more than one space to order");
    const last = before[before.length - 1];
    await page.click(`#spaces-overview .favourite-star[data-space="${last}"]`);
    await page.waitForSelector(`#spaces-overview .space-tiles > li.favourite .favourite-star[data-space="${last}"][aria-pressed=true]`);
    check((await tileKeys())[0] === last, "the favourite is the first tile");
    check(await page.evaluate((k) => document.activeElement?.dataset.space === k, last), "the star keeps the focus");
    await page.click("#spaces-list");
    await page.waitForSelector("#spaces-overview table.space-list tr.favourite");
    check(await page.$eval("#spaces-overview table.space-list tr:nth-child(2) .favourite-star", (e) => e.dataset.space) === last,
      "the favourite is the first row of the list");
    await page.reload(); // kept with the account, not the page
    await page.waitForSelector(`#spaces-overview table.space-list tr.favourite .favourite-star[data-space="${last}"][aria-pressed=true]`);
    // A choice of a space puts favourites first too, and "New" without a
    // space chooses the first of them.
    await page.goto(base + "/#/new");
    await page.waitForSelector("#new-item select[name=space]");
    check(await page.$eval("#new-item select[name=space]", (e) => e.options[0].value) === last, "the favourite is the first choice of a space");
    check(await page.inputValue("#new-item select[name=space]") === last, "and is chosen for a new page");
    await page.goto(base + "/#/spaces");
    await page.waitForSelector(`#spaces-overview .favourite-star[data-space="${last}"]`);
    await page.click(`#spaces-overview .favourite-star[data-space="${last}"]`);
    await page.waitForSelector(`#spaces-overview .favourite-star[data-space="${last}"][aria-pressed=false]`);
    await page.click("#spaces-tiles");
    await page.waitForSelector("#spaces-overview .space-tile");
    check(JSON.stringify(await tileKeys()) === JSON.stringify(before), "unmarked, the space is back in its place");
    // Arranged with the arrows, which a finger reaches, and back to the
    // order the spaces come in (ADR-0277).
    await page.click("#spaces-arrange");
    await page.waitForSelector("#spaces-arrange[aria-pressed=true]");
    check(await page.isDisabled(`[data-space-key="${before[0]}"] .space-move[data-move=back]`), "the first space moves no further back");
    await page.click(`[data-space-key="${before[0]}"] .space-move[data-move=on]`);
    await page.waitForFunction((k) => document.querySelectorAll("#spaces-overview .space-tiles > li .space-key")[1]?.textContent === k, before[0]);
    // The arrow keeps the focus, once the order is saved.
    await page.waitForFunction(() => document.activeElement?.classList.contains("space-move"));
    await page.reload(); // kept with the account
    await page.waitForSelector("#spaces-overview .space-tile");
    check((await tileKeys())[1] === before[0], "the order made with the arrows is kept");
    await page.click("#spaces-arrange");
    answer = true; // dropping one's order asks first
    await page.click("#spaces-order-reset");
    await page.waitForFunction((k) => document.querySelector("#spaces-overview .space-tiles > li .space-key")?.textContent === k, before[0]);
    check(JSON.stringify(await tileKeys()) === JSON.stringify(before), "reset, the spaces come in their order again");
    await page.click("#spaces-arrange");
    await page.waitForSelector("#spaces-order-reset", { state: "detached" });
    check((await page.request.delete(base + "/api/spaces/ZFAV")).ok(), "the second space goes to the trash");
    check((await page.request.post(base + "/api/spaces/ZFAV/purge", { data: { confirm: "ZFAV" } })).ok(), "and is deleted for good");
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/admin']");
    answer = true; // taking a person out of a group asks first
    await page.click("#groups button[aria-label^='Take bert out']");
    await page.waitForSelector("#admin-groups p:has-text('No groups yet.')");

    step("appearance: a logo, an accent colour and a name give the installation its corporate design");
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/admin']");
    await page.setInputFiles("#design-logo", { name: "logo.png", mimeType: "image/png",
      buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64") });
    await page.waitForSelector("header .brand img.brand-logo[src^='/branding/logo']");
    check(await page.locator("head link[rel=icon][href^='/branding/logo']").count() === 0, "the design's logo is not the browser's icon");
    check(await page.locator("head link[rel=icon][href^='/favicon.ico']").count() === 1, "the browser's icon stays the product's");
    // A logo for the dark look comes in by the scheme, and follows the
    // look chosen with the bulb (ADR-0109).
    await page.setInputFiles("#design-logo-dark", { name: "logo-dark.png", mimeType: "image/png",
      buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64") });
    await page.waitForSelector("header .brand picture source[srcset^='/branding/logo-dark']", { state: "attached" });
    await page.waitForSelector(".design-asset[data-asset=logo-dark] img.design-preview-dark");
    const darkLogoMedia = () => page.$eval("header .brand picture source", (s) => s.media);
    const lookWas = await page.evaluate(() => document.documentElement.dataset.theme);
    await page.click("#theme-toggle");
    await page.waitForFunction((was) => document.documentElement.dataset.theme !== was, lookWas);
    const darkNow = (await page.evaluate(() => document.documentElement.dataset.theme)) === "dark";
    check((await darkLogoMedia()) === (darkNow ? "all" : "not all"), "the logo for the dark look follows the chosen look");
    await page.click("#theme-toggle");
    await page.waitForFunction((was) => document.documentElement.dataset.theme === was, lookWas);
    await page.click(".design-asset[data-asset=logo-dark] button.danger");
    await page.waitForSelector("header .brand > img.brand-logo[src^='/branding/logo']");
    // An own picture on the start page (ADR-0095).
    await page.setInputFiles("#design-welcome", { name: "welcome.png", mimeType: "image/png",
      buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64") });
    await page.waitForSelector(".design-asset img[src^='/branding/welcome']");
    // A removal that does not reach the server, e.g. a proxy refusing
    // DELETE, says so beside the picture; one answered but not done too.
    expectedConsole = /status of 403/;
    await page.route("**/api/branding/welcome", (r) => r.request().method() === "DELETE" ? r.fulfill({ status: 403, contentType: "application/json", body: '{"error":"blocked by a proxy"}' }) : r.continue());
    await page.click(".design-asset[data-asset=welcome] button.danger");
    await page.waitForSelector(".design-asset[data-asset=welcome] .design-asset-status:has-text('blocked by a proxy')");
    await page.unroute("**/api/branding/welcome");
    await page.route("**/api/branding/welcome", (r) => r.request().method() === "DELETE" ? r.fulfill({ status: 204 }) : r.continue());
    await page.click(".design-asset[data-asset=welcome] button.danger");
    await page.waitForSelector(".design-asset[data-asset=welcome] .design-asset-status:has-text('still set')");
    await page.unroute("**/api/branding/welcome");
    expectedConsole = null;
    // And one for the dark look, shown when the look is dark (ADR-0109).
    await page.setInputFiles("#design-welcome-dark", { name: "welcome-dark.png", mimeType: "image/png",
      buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64") });
    await page.waitForSelector(".design-asset[data-asset=welcome-dark] img.design-preview-dark");
    await page.goto(base + "/#/");
    await page.waitForSelector("#welcome-art.welcome-own[src^='/branding/welcome']");
    const startLook = await page.evaluate(() => document.documentElement.dataset.theme);
    const startArt = () => page.$eval("#welcome-art", (i) => new URL(i.src).pathname);
    check((await startArt()) === (startLook === "dark" ? "/branding/welcome-dark" : "/branding/welcome"), "the start picture fits the look");
    await page.click("#theme-toggle");
    await page.waitForFunction((was) => document.documentElement.dataset.theme !== was, startLook);
    check((await startArt()) === (startLook === "dark" ? "/branding/welcome" : "/branding/welcome-dark"), "the start picture follows the chosen look");
    await page.click("#theme-toggle");
    await page.waitForFunction((was) => document.documentElement.dataset.theme === was, startLook);
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/admin']");
    await page.click(".design-asset[data-asset=welcome-dark] button.danger");
    await page.waitForSelector(".design-asset[data-asset=welcome-dark]:not(:has(img))");
    await page.fill("#design [name=name]", "ACME");
    await page.check("#design [name=accent-on]");
    await page.fill("#design [name=accent]", "#d40000");
    await page.click("#design button[type=submit]");
    await page.waitForSelector("#design .notice");
    await page.waitForFunction(() => getComputedStyle(document.documentElement).getPropertyValue("--accent").trim() === "#d40000");
    // The title follows once the design is fetched again, which may be after the stylesheet.
    // The view's heading and the instance's name (ADR-0097, ADR-0266).
    await page.waitForFunction(() => document.title.endsWith(" – ACME") && document.title.length > " – ACME".length);
    check(await page.title() === (await page.evaluate(() => document.querySelector("#app h1").firstChild.textContent.trim())) + " – ACME", "the tab names the view, then the instance: " + await page.title());
    check(await page.locator("#design-contrast li").count() === 0, "a readable design brings no contrast warning");
    // In the dark scheme the corporate red is lightened until it reads on the
    // dark cards, and its buttons carry dark text (ADR-0052).
    await page.emulateMedia({ colorScheme: "dark" });
    const darkAccent = await page.evaluate(() => { const s = getComputedStyle(document.documentElement); return [s.getPropertyValue("--accent").trim(), s.getPropertyValue("--accent-ink").trim()]; });
    check(darkAccent[0] === "#e35959" && darkAccent[1] === "#0b0d12", "the dark scheme's accent and its text: " + darkAccent);
    await page.emulateMedia({ colorScheme: "light" });
    // An own stylesheet without a dark look turns the dark scheme off for everyone (ADR-0070).
    await page.fill("#design [name=css]", ".brand { letter-spacing: .5px; }");
    await page.click("#design button[type=submit]");
    await page.waitForSelector("#design-dark:has-text('dark scheme is off')");
    await page.waitForSelector("#theme-toggle", { state: "hidden" });
    await page.emulateMedia({ colorScheme: "dark" });
    await page.waitForFunction(() => getComputedStyle(document.documentElement).getPropertyValue("--bg").trim() === "#f5f6f8");
    await page.emulateMedia({ colorScheme: "light" });
    await page.fill("#design [name=css]", "");
    await page.click("#design button[type=submit]");
    await page.waitForSelector("#design-dark:has-text('stays on')");
    // Yellow is unreadable as link text on white: saved, with a warning.
    await page.fill("#design [name=accent]", "#ffcc00");
    await page.click("#design button[type=submit]");
    await page.waitForSelector("#design-contrast li:has-text('link text on white cards')");
    await page.fill("#design [name=accent]", "#d40000");
    await page.click("#design button[type=submit]");
    await page.waitForFunction(() => document.querySelectorAll("#design-contrast li").length === 0);
    await page.click("#admin-design button:has-text('Delete')"); // the product's logo comes back
    await page.waitForSelector("header .brand picture");
    await page.waitForSelector("head link[rel=icon][href^='/favicon.ico']", { state: "attached" });
    // A ready-made theme applies under the design; the comic one has no
    // dark scheme (ADR-0085).
    // The Swiss theme says whom it is for (ADR-0120).
    check((await page.textContent("#design-themes label.theme-swiss .theme-notice")).includes("Swiss Confederation"), "the Swiss theme names whom it is for");
    await page.click("#design-themes label.theme-comic");
    await page.click("#design button[type=submit]");
    await page.waitForSelector("#design-dark:has-text('The dark scheme is off')");
    check((await (await page.request.get(base + "/branding.css")).text()).includes("/* The theme comic"), "the theme is in the design's stylesheet");
    check((await (await page.request.get(base + "/branding.json")).json()).theme === "comic", "the theme is kept");
    // The Capacity theme has a light and a dark scheme (ADR-0213).
    await page.click("#design-themes label.theme-capacity");
    await page.click("#design button[type=submit]");
    await page.waitForSelector("#design-dark:has-text('stays on')");
    check((await (await page.request.get(base + "/branding.css")).text()).includes("/* The theme capacity"), "the Capacity theme is in the design's stylesheet");
    await page.click("#design-themes label.theme-none");
    await page.click("#design button[type=submit]");
    await page.waitForSelector("#design-dark:has-text('stays on')");

    step("AI access: an administrator registers Claude and gets the three values for its connector");
    await page.click("#app-switcher");
    await page.click("#drawer-apps a:has-text('AI access')");
    await page.waitForSelector(".tools li:has-text('create_item')");
    check(await page.inputValue("#aiaccess-register [name=redirect]") === "https://claude.ai/api/mcp/auth_callback", "Claude's redirect address is filled in");
    await page.click("#aiaccess-register button[type=submit]");
    await page.waitForSelector("#aiaccess-client-secret");
    const clientId = (await page.textContent("#aiaccess-client-id")).trim();
    const clientSecret = (await page.textContent("#aiaccess-client-secret")).trim();
    check(/^otc_/.test(clientSecret) && (await page.textContent("#aiaccess-url")).trim().endsWith("/mcp"), "the secret and the MCP address are shown");
    await page.waitForSelector(`#aiaccess-apps td:has-text('${clientId}')`);

    step("AI access: the person approves Claude on the consent page, and Claude's token works on /mcp only");
    const verifier = "e2e-verifier-0123456789-abcdefghijklmnopqrstuvwxyz";
    const challenge = await page.evaluate(async (v) => {
      const d = new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(v)));
      return btoa(String.fromCharCode(...d)).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
    }, verifier);
    // The callback is Claude's; here it only records where it was sent.
    let callback = null;
    await page.route("https://claude.ai/**", (r) => { callback = r.request().url(); r.fulfill({ status: 200, contentType: "text/html", body: "<p>back at the assistant</p>" }); });
    const authorize = new URLSearchParams({ response_type: "code", client_id: clientId, redirect_uri: "https://claude.ai/api/mcp/auth_callback",
      state: "e2e-state", code_challenge: challenge, code_challenge_method: "S256", resource: base + "/mcp" });
    await page.goto(base + "/oauth/authorize?" + authorize);
    await page.waitForSelector("#oauth-consent h1:has-text('Allow access?')");
    check((await page.textContent("#oauth-consent")).includes("Claude wants to act as you"), "the consent page names the application");
    check(!(await page.$("#oauth-self")), "an application added by an administrator is not marked self-registered");
    check(await page.isChecked("#oauth-access input[value=read]"), "reading only is preselected");
    await page.check("#oauth-access input[value=full]");
    await page.click("#oauth-allow");
    await page.waitForURL("https://claude.ai/**");
    const back = new URL(callback);
    check(back.searchParams.get("state") === "e2e-state" && back.searchParams.get("code"), "the code comes back with the state: " + callback);
    await page.unroute("https://claude.ai/**");
    await page.goto(base + "/#/");
    const oauth = await page.evaluate(async ({ code, id, secret, verifier, base }) => {
      const tok = await (await fetch("/oauth/token", { method: "POST", credentials: "omit", headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: new URLSearchParams({ grant_type: "authorization_code", code, redirect_uri: "https://claude.ai/api/mcp/auth_callback",
          code_verifier: verifier, client_id: id, client_secret: secret, resource: base + "/mcp" }) })).json();
      const mcp = await fetch("/mcp", { method: "POST", credentials: "omit", headers: { "Content-Type": "application/json", Authorization: "Bearer " + tok.access_token },
        body: JSON.stringify({ jsonrpc: "2.0", id: 1, method: "tools/call", params: { name: "list_spaces", arguments: {} } }) });
      const listed = (await mcp.json()).result;
      const api = await fetch("/api/me", { credentials: "omit", headers: { Authorization: "Bearer " + tok.access_token } });
      const anon = await fetch("/mcp", { method: "POST", credentials: "omit", headers: { "Content-Type": "application/json" }, body: "{}" });
      return { prefix: (tok.access_token || "").slice(0, 4), mcp: mcp.status, spaces: listed && !listed.isError && listed.content[0].text.includes("PLAT"), api: api.status, challenge: anon.headers.get("WWW-Authenticate") };
    }, { code: back.searchParams.get("code"), id: clientId, secret: clientSecret, verifier, base });
    check(oauth.prefix === "ota_" && oauth.mcp === 200 && oauth.spaces && oauth.api === 401, "the OAuth token reaches /mcp and nothing else: " + JSON.stringify(oauth));
    check((oauth.challenge || "").includes("resource_metadata="), "an anonymous MCP call points to the OAuth metadata: " + oauth.challenge);

    step("AI access: the person withdraws the approval; local clients still use an API token");
    await page.goto(base + "/#/mcp");
    await page.waitForSelector("#aiaccess-grants td:has-text('read and write')");
    answer = true; // withdrawing an approval asks first
    await page.click("#aiaccess-grants button:has-text('Withdraw')");
    await page.waitForSelector("#aiaccess-grants p:has-text('not approved any application')");
    await page.click("#aiaccess-token summary");
    answer = adminPassword; // a token asks for the password again (ADR-0229)
    await page.click("#mcp-token button[type=submit]");
    await page.waitForSelector("#mcp-setup pre:has-text('Bearer ot_')");
    const mcpToken = (await page.textContent("#mcp-setup pre")).match(/Bearer (ot_\S+?)"/)[1];
    const made = await page.evaluate(async (tok) => {
      const call = async (body) => (await fetch("/mcp", { method: "POST", credentials: "omit",
        headers: { "Content-Type": "application/json", Authorization: "Bearer " + tok }, body: JSON.stringify(body) })).json();
      await call({ jsonrpc: "2.0", id: 1, method: "initialize", params: { protocolVersion: "2025-06-18", capabilities: {}, clientInfo: { name: "e2e", version: "1" } } });
      const res = await call({ jsonrpc: "2.0", id: 2, method: "tools/call", params: { name: "create_item", arguments: {
        space: "PLAT", type: "task", title: "Written by an assistant", properties: { priority: "low" },
        body: [{ kind: "heading", level: 1, text: "Summary" }, { kind: "paragraph", text: "Made through MCP." }] } } });
      const key = JSON.parse(res.result.content[0].text).item.key;
      // An agent reads a page as Markdown (ADR-0131).
      const md = await call({ jsonrpc: "2.0", id: 3, method: "tools/call", params: { name: "get_item_markdown", arguments: { ref: key } } });
      return { key, md: md.result.isError ? "" : md.result.content[0].text };
    }, mcpToken).then((x) => {
      check(x.md.startsWith("# Written by an assistant\n") && x.md.includes("\n## Summary\n\nMade through MCP.\n"), "an agent reads the page as Markdown: " + JSON.stringify(x.md));
      return x.key;
    });
    await page.goto(base + "/#/item/" + made);
    await page.waitForSelector("#body .ProseMirror:has-text('Made through MCP.')");

    step("account: token");
    await page.click("#account-button");
    await page.click("#account-menu a[href='#/account']");
    await page.fill("#new-token [name=name]", "ci");
    // A token asks for the password again; a wrong one makes none (ADR-0229).
    const tokenCount = () => page.evaluate(async () => (await (await fetch("/api/tokens")).json()).tokens.length);
    const tokensBefore = await tokenCount();
    expectedConsole = /status of 403/; // the refusal of the wrong password
    answer = "not the password";
    await page.click("#new-token button[type=submit]");
    await page.waitForSelector("#new-token :text('The password does not match.')");
    check(await tokenCount() === tokensBefore, "a wrong password makes no token");
    expectedConsole = null;
    answer = adminPassword;
    await page.click("#new-token button[type=submit]");
    await page.waitForSelector("text=Copy this token now");
    check(/ot_[0-9a-f]{64}/.test(await page.textContent("code")), "the token secret is shown once");

    step("account: sign-in with other accounts is offered only where a provider is set up (ADR-0229)");
    // The server under test has no sign-in provider: the card stays hidden,
    // and the way back of a link that went wrong is still told and cleaned.
    check(await page.isHidden("#identities"), "no sign-in provider, no card to link one");
    const identities = await page.evaluate(() => fetch("/api/me/identities").then((r) => r.json()));
    check(Array.isArray(identities.providers) && identities.providers.length === 0 && identities.password === true, "the account's identities are listed without providers");

    step("account: a profile picture replaces the initials in the header, and goes again");
    check((await page.getAttribute("#account-button .avatar", "data-initials")) === "A", "without a picture the header shows the initials");
    await page.setInputFiles("#avatar-file", { name: "me.png", mimeType: "image/png",
      buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64") });
    await page.waitForSelector("#account-button .avatar img");
    await page.goto(base + "/#/item/PLAT-1"); // the picture also shows beside one's comments and changes
    await page.waitForSelector(".comment .comment-head .avatar img");
    await page.waitForSelector("table.history .who .avatar img");
    await page.goto(base + "/#/account");
    await page.click("#avatar button:has-text('Remove the picture')");
    await page.waitForSelector("#account-button .avatar:not(:has(img))");

    step("account: the start page greets by the display name one chose, else by the username (ADR-0246)");
    check((await page.getAttribute("#display-name-input", "placeholder")) === "admin", "the field names the username that stands in");
    await page.fill("#display-name-input", "  Ada Admin ");
    await page.click("#display-name button[type=submit]");
    await page.waitForSelector("#display-name .notice.success");
    await page.goto(base + "/#/");
    await page.waitForSelector("#welcome-greeting:has-text(', Ada Admin')");
    await page.goto(base + "/#/account");
    check((await page.inputValue("#display-name-input")) === "Ada Admin", "the display name is kept, trimmed");
    await page.fill("#display-name-input", "");
    await page.click("#display-name button[type=submit]");
    await page.waitForSelector("#display-name .notice.success");
    await page.goto(base + "/#/");
    await page.waitForSelector("#welcome-greeting:has-text(', admin')");
    await page.goto(base + "/#/account");

    step("language: German on request, kept across sign-ins");
    await page.selectOption("#language [name=language]", "de");
    await page.waitForSelector("#nav-notifications[aria-label^='Benachrichtigungen']");
    check(await page.getAttribute("html", "lang") === "de", "the document is marked German");
    check((await page.textContent("#password h2")) === "Passwort ändern", "the account page is German");
    // A German browser does not override bert's own earlier choice (English,
    // taken from his browser at his first sign-in).
    const german = await browser.newContext({ locale: "de-CH" });
    const bertDe = await german.newPage();
    bertDe.on("pageerror", (e) => problems.push("bert's German page: " + e.message));
    await bertDe.goto(base + "/");
    await bertDe.waitForSelector("#login >> text=Anmelden"); // signed out: the browser's language
    await bertDe.fill("#login [name=username]", "bert");
    await bertDe.fill("#login [name=password]", "bert's password");
    await bertDe.click("#login button[type=submit]");
    await bertDe.waitForSelector("#nav-notifications[aria-label^='Notifications']");
    await german.close();
    await page.selectOption("#language [name=language]", "en");
    await page.waitForSelector("#nav-notifications[aria-label^='Notifications']");

    step("copy and move: a page is copied with its child pages, then moved below another page");
    await page.goto(base + "/#/space/PLAT");
    await page.waitForSelector("#space-new-page");
    check(await page.$eval(".page-head .actions", (p) => p.firstElementChild.id === "space-new-page" && p.lastElementChild.id === "watch"),
      "a space offers a new page first and the bell last");
    await page.click(".tree a:has-text('Runbook')");
    await page.waitForSelector(".tree a.current:has-text('Runbook')");
    await page.click("#item-copy");
    await page.waitForSelector("#relocate-form #relocate-children:checked");
    await page.selectOption("#relocate-parent", "");
    await page.fill("#relocate-title", "Runbook template");
    await page.click("#relocate-form button[type=submit]");
    await page.waitForSelector("h1.item-title:text-is('Runbook template')");
    await page.waitForSelector(".tree a.current:has-text('Runbook template')");
    await page.waitForSelector(".tree li:has(> .tree-row a.current) > ul a:text-is('Install')"); // its child pages came along
    await page.click("#item-move");
    await page.selectOption("#relocate-parent", { label: (await page.locator("#relocate-parent option:has-text('Tidy the wiki')").textContent()).trim() });
    await page.click("#relocate-form button[type=submit]");
    await page.waitForSelector("p:has(a[href='#/spaces']) >> text=PLAT"); // the page shown again after moving
    await page.waitForFunction(() => document.querySelector(".tree a.current")?.closest("ul")?.closest("li")?.querySelector(".tree-row a")?.textContent === "Tidy the wiki");

    step("change type: a task becomes an item of another type, keeps what that type takes and stays itself");
    const retyped = await page.evaluate(async () => {
      const post = (path, body) => fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
      const made = await post("/api/types", { name: "issue", body: true, fields: [
        { name: "priority", kind: "enum", values: ["low", "high"] }, { name: "severity", kind: "enum", required: true, values: ["minor", "major"] }] });
      const item = (await (await post("/api/items", { space: "PLAT", type: "task", title: "Retype me", properties: { priority: "low", estimate: 2 } })).json()).item;
      return { type: made.status, item };
    });
    check(retyped.type === 201 && retyped.item?.key, "a type and a task to change are made");
    await page.goto(base + "/#/item/" + retyped.item.key);
    await page.waitForSelector("h1.item-title:text-is('Retype me')");
    await page.click("#item-retype");
    await page.waitForSelector("#retype-form #retype-type");
    await page.selectOption("#retype-type", "issue");
    await page.waitForSelector("#retype-plan p:has-text('Kept: priority')");
    await page.waitForSelector("#retype-plan p.notice:has-text('estimate')");
    await page.waitForSelector("#retype-fields select[name='p:severity']");
    await page.selectOption("#retype-fields select[name='p:severity']", "major");
    await page.click("#retype-form button[type=submit]");
    await page.waitForFunction(async (id) => (await (await fetch("/api/items/" + id)).json()).item.type === "issue", retyped.item.id);
    const after = await page.evaluate(async (id) => (await (await fetch("/api/items/" + id)).json()).item, retyped.item.id);
    check(after.key === retyped.item.key && after.properties.priority === "low" && after.properties.severity === "major" && after.properties.estimate === undefined,
      "the item kept its key and the value the new type takes, took the required one and lost the other");
    await page.waitForSelector("table.history td:text-is('task → issue')");

    step("Word templates: a type's pages begin with its start text, read as the template's document, export into it and stay on their version (ADR-0167)");
    const putTemplate = (label) => page.evaluate(async (bytes) => {
      const res = await fetch("/api/word-templates/report?name=Report&file=report.dotx", { method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: new Uint8Array(bytes) });
      return res.status;
    }, [...wordTemplate(label)]);
    check(await putTemplate("First office") === 201, "an administrator uploads a Word template");
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#word-templates .wt-entry[data-template=report]");
    const reportKey = await page.evaluate(async () => {
      await fetch("/api/types", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({
        name: "report", body: true, template: "report", startMarkdown: "# Background\n\nDescribe it here." }) });
      const res = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ space: "PLAT", type: "report", title: "Quarterly report" }) });
      return (await res.json()).item.key;
    });
    await page.goto(base + "/#/item/" + reportKey);
    await page.waitForSelector("#word-document .wt-sheet .wt-head:has-text('First office 1')");
    check(await page.isVisible("#word-document .wt-body .ProseMirror h2:text-is('Background')"), "the page begins with its type's start text, inside the template's sheet");
    check(await page.isVisible("#word-document .wt-main p:text-is('Quarterly report')"), "the template's title control shows the page's title");
    const reportDocx = await (await page.request.get(base + "/api/items/" + reportKey + "/export/docx")).body();
    check((zipEntry(reportDocx, "word/header1.xml") || "").includes("First office") && (zipEntry(reportDocx, "word/document.xml") || "").includes(">Quarterly report</w:t>"),
      "the Word export is written into the template, its title control filled");
    check(await putTemplate("Second office") === 201, "a new version of the template is kept");
    await page.reload();
    await page.waitForSelector("#word-template-upgrade");
    check(await page.isVisible("#word-document .wt-head:has-text('First office')"), "the page stays on the version it was made with");
    await page.click("#word-template-upgrade");
    await page.waitForSelector("#word-document .wt-head:has-text('Second office')");
    check(!(await page.isVisible("#word-template-upgrade")), "after moving to the newest version nothing newer is offered");
    await page.goto(base + "/#/item/" + reportKey + "?edit");
    await page.waitForSelector("#body.editing");
    check(!(await page.isVisible("#word-document")), "the page is edited in the editor as every page is");
    await page.click("#edit-done");
    await page.waitForSelector("#word-document");

    step("export: a page as Word and its table as CSV; printing hides the surroundings; lists as CSV");
    const exported = await page.evaluate(async () => {
      const res = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({
        space: "PLAT", type: "task", title: "Price list", properties: { priority: "low" },
        body: [{ kind: "heading", level: 1, text: "Prices" }, { kind: "table", text: "Item\tPrice\nTea\t3" }] }) });
      return (await res.json()).item.key;
    });
    await page.goto(base + "/#/item/" + exported);
    await page.waitForSelector("h1.item-title:text-is('Price list')"); // not the menu of the page shown before
    await page.click("#item-export summary");
    await page.waitForSelector("#item-export a.export-table:has-text('Item, Price')");
    const [docx] = await Promise.all([page.waitForEvent("download"), page.click("#export-docx")]);
    check(docx.suggestedFilename() === exported + " Price list.docx", "the Word file is named after the page: " + docx.suggestedFilename());
    await page.click("#item-export summary"); // a download closes the menu
    const [table] = await Promise.all([page.waitForEvent("download"), page.click("#item-export a.export-table")]);
    const tableText = require("fs").readFileSync(await table.path(), "utf8");
    check(tableText === "\ufeffItem,Price\r\nTea,3\r\n", "the table as CSV: " + JSON.stringify(tableText));
    // As Markdown: an archive with the text and its pictures for people,
    // the text alone for the API and agents (ADR-0131).
    await page.click("#item-export summary");
    const [mdZip] = await Promise.all([page.waitForEvent("download"), page.click("#export-md")]);
    check(mdZip.suggestedFilename() === exported + " Price list.zip", "the Markdown archive is named after the page: " + mdZip.suggestedFilename());
    const zipBytes = require("fs").readFileSync(await mdZip.path());
    check(zipBytes.subarray(0, 4).toString("latin1") === "PK\x03\x04" && zipBytes.includes(Buffer.from(exported + " Price list.md")), "the archive holds the Markdown");
    const mdText = await (await page.request.get(base + "/api/items/" + exported + "/export/md")).text();
    check(mdText.startsWith("# Price list\n") && mdText.includes("\n## Prices\n") && mdText.includes("| Item | Price |\n| --- | --- |\n| Tea | 3 |"),
      "the page as Markdown: " + JSON.stringify(mdText));
    await page.emulateMedia({ media: "print" });
    check(!(await page.isVisible("header.top")) && !(await page.isVisible("#item-export")) && await page.isVisible("h1.item-title"), "printing shows the page without the surroundings");
    await page.emulateMedia({ media: "screen" });
    // A page with subpages exports as a handbook, with them and what they embed.
    await page.goto(base + "/#/space/PLAT");
    await page.click(".tree a:text-is('Tidy the wiki')");
    await page.waitForSelector("h1.item-title:text-is('Tidy the wiki')");
    await page.click("#item-export summary");
    await page.waitForSelector("#export-docx-handbook");
    const [book] = await Promise.all([page.waitForEvent("download"), page.click("#export-docx-handbook")]);
    check(book.suggestedFilename().endsWith("Tidy the wiki.docx"), "the handbook is named after its root page: " + book.suggestedFilename());
    await page.click("#item-export summary");
    const [mdBook] = await Promise.all([page.waitForEvent("download"), page.click("#export-md-handbook")]);
    check(mdBook.suggestedFilename().endsWith("Tidy the wiki.zip"), "the Markdown handbook is an archive named after its root page: " + mdBook.suggestedFilename());
    await page.click("#item-export summary");
    // Each print the frame asks for is noted instead of opening the dialog.
    await page.evaluate(() => {
      window.printed = [];
      const own = Object.getOwnPropertyDescriptor(HTMLIFrameElement.prototype, "contentWindow");
      Object.defineProperty(HTMLIFrameElement.prototype, "contentWindow", { configurable: true, get() {
        const w = own.get.call(this);
        if (w) w.print = () => window.printed.push(w.location.href);
        return w;
      } });
    });
    await page.click("#export-pdf-handbook");
    const frame = await (await page.waitForSelector("#export-frame")).contentFrame();
    await frame.waitForSelector("h2.page-title:text-is('Runbook template')");
    check(await frame.isVisible("nav.contents"), "the printable handbook lists its pages");
    await page.waitForFunction(() => window.printed.length > 0);
    await page.waitForTimeout(300);
    const printed = await page.evaluate(() => window.printed);
    check(printed.length === 1 && printed[0].includes("/export/html?children=true"), "the handbook is printed once, with its content: " + JSON.stringify(printed));
    // The search without a term asks for one instead of failing; the start
    // page has no search button of its own, the top bar searches.
    await page.goto(base + "/#/");
    await page.waitForSelector("#welcome");
    check(await page.locator("#welcome a[href='#/search/']").count() === 0, "the start page has no search button");
    // A ready-made type defined before it gained a field gets it from the
    // start page: a decision defined without an assignee.
    check((await page.request.post(base + "/api/types", { data: { name: "decision", body: true, fields: [{ name: "decided", kind: "date" }],
      workflow: { initial: "proposed", states: ["proposed", "accepted"], transitions: [{ name: "accept", from: ["proposed"], to: "accepted" }] } } })).status() === 201, "an old decision type");
    await page.reload();
    await page.waitForSelector("#setup-types :text('decision (assignee)')");
    await page.click("#setup-fields");
    await page.waitForSelector("#setup-types :text('decision (assignee)')", { state: "detached" });
    const decision = (await (await page.request.get(base + "/api/types")).json()).types.find((ty) => ty.name === "decision");
    check(decision.fields.map((f) => f.name).join(",") === "decided,assignee" && decision.workflow.states.length === 2, "the decision gained its assignee and kept the rest");
    // The start page counts what one may read: pages, tasks, pictures.
    await page.waitForSelector("#home-stats #home-pages strong");
    await page.waitForSelector("#home-stats a#home-task-count[href='#/planning/all'] strong");
    await page.waitForSelector("#home-stats a#home-album-count[href='#/album'] strong");
    check(Number(await page.textContent("#home-task-count strong")) > 0, "tasks are counted");
    await page.goto(base + "/#/search/");
    await page.waitForSelector("#search-page input:focus");
    await page.waitForSelector("#search-hint");
    check(await page.locator(".error").count() === 0, "an empty search is no error");
    await page.fill("#search-page input", "Price");
    await page.click("#search-page button[type=submit]");
    await page.waitForSelector(".hits li:has-text('Price list')");
    await page.goto(base + "/#/search/%2A%2A");
    await page.waitForSelector("#search-hint:has-text('at least one letter')");
    await page.goto(base + "/#/search/Price");
    await page.waitForSelector(".hits li:has-text('Price list') .stars[aria-label='5 of 5 stars']"); // every word whole in the title (ADR-0083)
    // A hit holds any of the words; it names those it holds and those it lacks.
    await page.goto(base + "/#/search/" + encodeURIComponent("Price zebraquark"));
    await page.waitForSelector(".hits li:has-text('Price list') .hit-words .hit-matched:has-text('Price')");
    await page.waitForSelector(".hits li:has-text('Price list') .hit-words s.hit-missing:has-text('zebraquark')");
    const [found] = await Promise.all([page.waitForEvent("download"), page.click("#search-csv")]);
    check(require("fs").readFileSync(await found.path(), "utf8").includes(exported + ",Price list,PLAT,task"), "the search as CSV");
    await page.goto(base + "/#/planning/all");
    const [tasks] = await Promise.all([page.waitForEvent("download"), page.click("#tasks-csv")]);
    const tasksText = require("fs").readFileSync(await tasks.path(), "utf8");
    check(tasksText.includes(exported + ",Price list"), "the task list as CSV: " + JSON.stringify(tasksText.slice(0, 300)));

    step("share: an item's link to copy and send by mail; it reaches the item after signing in (ADR-0287)");
    await page.context().grantPermissions(["clipboard-read", "clipboard-write"], { origin: base });
    await page.goto(base + "/#/item/" + exported);
    await page.waitForSelector("h1.item-title:text-is('Price list')");
    await page.click("#item-share summary");
    const itemLinkShared = await page.inputValue("#share-link");
    check(itemLinkShared === base + "/#/item/" + exported, "the menu shows the item's link: " + itemLinkShared);
    await page.click("#share-copy");
    await page.waitForSelector("#share-status:not(:empty)");
    check(await page.evaluate(() => navigator.clipboard.readText()) === itemLinkShared, "Copy link puts the link on the clipboard");
    const shareMailto = await page.getAttribute("#share-mail", "href");
    const shareMailQuery = new URLSearchParams(shareMailto.slice("mailto:?".length));
    check(shareMailto.startsWith("mailto:?") && shareMailQuery.get("subject") === "Price list" && shareMailQuery.get("body") === "Price list\r\n" + itemLinkShared,
      "Send by e-mail carries the title and the link: " + shareMailto);
    await page.click("#item-share summary");
    // Whoever is not signed in signs in first and then sees the item, also
    // when the sign-in returns to the start page, as single sign-on does.
    const linkReceiverCtx = await browser.newContext();
    const linkReceiver = await linkReceiverCtx.newPage();
    await linkReceiver.goto(itemLinkShared);
    await linkReceiver.waitForSelector("#login [name=username]");
    await linkReceiver.goto(base + "/");
    await linkReceiver.fill("#login [name=username]", "admin");
    await linkReceiver.fill("#login [name=password]", adminPassword);
    await linkReceiver.click("#login button[type=submit]");
    await linkReceiver.waitForSelector("h1.item-title:text-is('Price list')");
    check(linkReceiver.url() === itemLinkShared, "the link reaches the item after signing in: " + linkReceiver.url());
    await linkReceiverCtx.close();

    step("connectors: opendata.swiss as a connector; a dry run reports, a run mirrors the source's API into a catalog space, linked to its data set (ADR-0075, ADR-0077)");
    check((await page.request.post(base + "/api/spaces", { data: { key: "APIS", name: "Interfaces" } })).status() === 201, "the catalog's space is created");
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#connectors >> text=No connector yet.");
    await page.click("#connector-new");
    await page.waitForSelector("#connector-settings");
    check(await page.inputValue("#connector-settings [name=id]") === "opendata.swiss", "a new connector starts from the template of opendata.swiss");
    await page.selectOption("#connector-settings [name=space]", "APIS");
    await page.click("#connector-settings details summary");
    await page.fill("#connector-settings [name=baseURL]", `http://127.0.0.1:${ckan.address().port}/api/3/action`);
    // The source's formats are listed to choose from; its own spelling,
    // here "api", is matched.
    await page.click("#connector-source-formats");
    await page.waitForSelector("#connector-formats label:has-text('api') input:checked");
    await page.click("#connector-formats label:has-text('CSV') input");
    check((await page.inputValue("#connector-settings [name=formats]")).split(", ").includes("CSV"), "ticking a format adds it to the list");
    await page.click("#connector-formats label:has-text('CSV') input");
    await page.click("#connector-settings button[type=submit]");
    await page.waitForSelector("#connector-list tr[data-connector='opendata.swiss']");
    await page.waitForSelector("#connector-credential >> text=OT_CONNECTOR_OPENDATA_SWISS_TOKEN");
    check(await page.getAttribute("#connector-settings [name=id]", "readonly") !== null, "a saved connector keeps its ID");
    await page.click("#connector-dry-run");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Dry run'):has-text('1 new')");
    await page.click("#connector-run-now");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Sync'):has-text('1 new') a");
    await page.waitForSelector("#connector-list tr[data-connector='opendata.swiss'] >> text=1 page");
    await page.click("#connector-history .catalog-run a");
    await page.waitForSelector("#item-origin a[href='https://opendata.swiss/de/dataset/luftqualitaet']");
    // One ordinary page per data set, written from what the source says
    // (ADR-0080, ADR-0093): publisher and contact are in its text.
    await page.waitForSelector(".item-main :text('Bundesamt für Umwelt')");
    await page.waitForSelector(".item-main :text('luft@example.org')");
    check(await page.$("tr[data-field=publisher]") === null, "the page has no fields of its own");
    await page.waitForSelector(".item-main :text('Schnittstellen')");
    await page.waitForSelector(".item-main a[href='https://air.example.org/v1']");
    await page.waitForSelector(".item-main a[href='https://air.example.org/data.csv']");
    // A catalog page is no task.
    await page.goto(base + "/#/planning/all");
    await page.waitForSelector("#tasks");
    check(await page.locator("#tasks tr:has-text('Luftqualität')").count() === 0, "a catalog entry is not in the task list");

    step("connectors: a JSON source in the feed format fills items of a type of one's own, its values mapped to the type's fields (ADR-0127)");
    check((await page.request.post(base + "/api/types", { data: { name: "service", body: true,
      fields: [{ name: "owner", kind: "text", required: true }, { name: "since", kind: "date" }] } })).status() === 201, "a type of one's own");
    await page.goto(base + "/#/admin");
    await page.click("#connector-new-json");
    await page.waitForSelector("#connector-settings [name=url]");
    await page.fill("#connector-settings [name=id]", "registry");
    await page.fill("#connector-settings [name=name]", "Registry");
    await page.selectOption("#connector-settings [name=space]", "APIS");
    await page.fill("#connector-settings [name=url]", `http://127.0.0.1:${feed.address().port}/entries`);
    check(await page.inputValue("#connector-settings [name=items]") === "entries", "the paths read the feed format by default");
    await page.fill("#connector-settings [name=values]", "owner = owner\nsince = since");
    await page.dispatchEvent("#connector-settings [name=values]", "change");
    await page.selectOption("#connector-type", "service");
    await page.waitForSelector("#connector-fields select[data-field=owner] option[value=owner]", { state: "attached" });
    await page.selectOption("#connector-fields select[data-field=owner]", "owner");
    await page.selectOption("#connector-fields select[data-field=since]", "since");
    await page.click("#connector-settings button[type=submit]");
    await page.waitForSelector("#connector-list tr[data-connector='registry']");
    check(await page.inputValue("#connector-type") === "service", "the type is kept");
    check(await page.inputValue("#connector-fields select[data-field=owner]") === "owner", "the mapping is kept");
    await page.click("#connector-run-now");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Sync'):has-text('1 new') a");
    await page.click("#connector-history .catalog-run a");
    await page.waitForSelector("#item-origin a[href='https://registry.example.org/svc-1']");
    await page.waitForSelector("tr[data-field=owner] input");
    check(await page.inputValue("tr[data-field=owner] input") === "Amt für Geoinformation", "the text field is filled from the source");
    check(await page.inputValue("tr[data-field=since] input") === "2024-03-01", "the date field is filled from the source");
    await page.waitForSelector(".item-main :text('Liefert die Adressen des Kantons.')");
    step("BPMN: a diagram drawn in the modeler and a .bpmn file are files of the page, shown and drawn again (ADR-0129)");
    const flow = await (await page.request.post(base + "/api/items", { data: { space: "PLAT", type: "task", title: "Order to cash", properties: { priority: "low" } } })).json();
    await page.goto(base + "/#/item/" + flow.item.key);
    await page.click("#edit");
    await page.waitForSelector("#body.editing .ProseMirror");
    await page.locator("#body .ProseMirror").click();
    await page.selectOption("#body .pm-toolbar select:has(option[value=bpmnnew])", "bpmnnew");
    await page.waitForSelector("dialog.bpmn-modeler[open] .djs-element[data-element-id^=StartEvent]"); // a new model starts with a start event
    await page.click("dialog.bpmn-modeler .djs-palette .entry.bpmn-icon-task");
    const canvasBox = await page.locator("dialog.bpmn-modeler .bpmn-modeler-canvas").boundingBox();
    await page.mouse.click(canvasBox.x + canvasBox.width / 2 + 120, canvasBox.y + canvasBox.height / 2);
    await page.waitForSelector("dialog.bpmn-modeler .djs-element[data-element-id^=Activity]");
    await page.click("dialog.bpmn-modeler button:has-text('Save diagram')");
    await page.waitForSelector("dialog.bpmn-modeler", { state: "detached" });
    await page.waitForSelector("#body .pm-diagram .djs-element[data-element-id^=Activity]");
    await page.setInputFiles("#body .pm-toolbar input[type=file][accept*=bpmn]", { name: "order.bpmn", mimeType: "application/octet-stream", buffer: Buffer.from(processModel(1)) });
    await page.waitForFunction(() => document.querySelectorAll("#body .pm-diagram").length === 2);
    await page.setInputFiles("#body .pm-toolbar input[type=file][accept*=bpmn]", { name: "chart.png", mimeType: "image/png", buffer: png });
    await page.waitForSelector("#body .pm-toolbar :text('This file is no BPMN model')"); // a picture is no model
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    for (let i = 0; i < 2; i++) {
      const d = page.locator("#body .pm-diagram").nth(i);
      await d.scrollIntoViewIfNeeded(); // diagrams are drawn when they come into sight
      await d.locator(".djs-element").first().waitFor();
      check(await d.locator(".bjs-powered-by").isVisible(), "the bpmn.io watermark stays visible");
    }
    await page.waitForSelector("#body .pm-diagram :text('Check order v1')");
    check(await page.locator("#attachments li:has-text('.bpmn')").count() === 2, "both models are files of the page");
    check(await page.locator("#body.reading .pm-diagram-edit").count() === 0, "a diagram is drawn anew only while editing");
    await page.click("#edit");
    await page.waitForSelector("#body.editing .pm-diagram-edit");
    await page.locator("#body .pm-diagram:has(:text('Check order v1')) .pm-diagram-edit").click();
    await page.waitForSelector("dialog.bpmn-modeler[open] .djs-element[data-element-id=check]"); // the stored model opens
    await page.click("dialog.bpmn-modeler button:has-text('Cancel')");
    await page.waitForSelector("dialog.bpmn-modeler", { state: "detached" });
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");

    step("BPMN: a diagram lists its tasks with their description below it, or in its place; a title and its element show each other (ADR-0143)");
    await page.click("#edit");
    await page.waitForSelector("#body.editing .pm-diagram-view");
    const fileDiagram = page.locator("#body .pm-diagram:has(:text('Check order v1'))");
    await fileDiagram.locator("select.pm-diagram-view").selectOption("both");
    await fileDiagram.locator(".pm-doc-step[data-element=check]").waitFor();
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    const described = page.locator("#body .pm-diagram:has(.pm-doc-step[data-element=check])");
    await described.scrollIntoViewIfNeeded();
    await described.locator(".pm-doc-step[data-element=check] .pm-doc-text:has-text('Compare the order with the stock.')").waitFor();
    check(await described.locator(".pm-doc-step[data-element=check] .pm-doc-kind").textContent() === "Task", "a step names its kind");
    check(await described.locator(".pm-doc-step").count() === 1, "events the model does not describe are left out");
    check(await described.locator("select.pm-diagram-view").count() === 0, "readers see what the page chose to show");
    await described.locator(".pm-doc-step[data-element=check] button.pm-doc-title").click();
    await described.locator(".djs-element.pm-doc-lit[data-element-id=check]").waitFor(); // the title shows its element
    await described.locator(".djs-element[data-element-id=check]").click();
    await described.locator(".pm-doc-step[data-element=check].pm-doc-flash").waitFor(); // the element shows its entry
    await page.click("#edit");
    await page.waitForSelector("#body.editing .pm-diagram-view");
    await page.locator("#body .pm-diagram:has(.pm-doc-step[data-element=check]) select.pm-diagram-view").selectOption("text");
    await page.waitForSelector("#body .pm-diagram .pm-diagram-canvas[hidden]", { state: "attached" });
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");
    const textOnly = page.locator("#body .pm-diagram:has(.pm-diagram-canvas[hidden])");
    await textOnly.scrollIntoViewIfNeeded();
    await textOnly.locator(".pm-doc-step[data-element=check] strong.pm-doc-title:has-text('Check order v1')").waitFor(); // the description alone
    check(await textOnly.locator(".pm-diagram-fit").count() === 0, "nothing to fit without the diagram");
    await page.click("#edit");
    await page.waitForSelector("#body.editing .pm-diagram-view");
    await page.locator("#body .pm-diagram:has(.pm-diagram-canvas[hidden]) select.pm-diagram-view").selectOption("");
    await page.waitForFunction(() => !document.querySelector("#body .pm-diagram-canvas[hidden]"));
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");

    if (process.env.ENGINE_TOKEN) {
      console.log("PROBE before-process", JSON.stringify((await (await page.request.get(base + "/api/items/" + flow.item.id)).json()).item.body.map((b) => b.kind)), (await (await page.request.get(base + "/api/items/" + flow.item.id + "/attachments")).json()).attachments.length);
      step("BPMN: a process of an engine shows its newest version and, where allowed, its operations as counts only (ADR-0129)");
      await page.goto(base + "/#/admin");
      await page.waitForSelector("#engines >> text=No process engine is set up yet.");
      await page.click("#engine-new");
      await page.fill("#engine-settings [name=id]", "atlas");
      await page.fill("#engine-settings [name=name]", "Atlas test");
      await page.fill("#engine-settings [name=baseURL]", `http://127.0.0.1:${engine.address().port}`);
      await page.click("#engine-settings button[type=submit]");
      await page.waitForSelector("#engine-list tr[data-engine=atlas]");
      await page.waitForSelector("#engine-credential >> text=OT_ENGINE_ATLAS_TOKEN; it is set");
      await page.click("#engine-check-now");
      await page.waitForSelector("#engine-check >> text=The engine answered with 2 processes.");
      await page.goto(base + "/#/item/" + flow.item.key);
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .ProseMirror").click();
      await page.selectOption("#body .pm-toolbar select:has(option[value=process])", "process");
      await page.click("dialog.bpmn-pick[open] .bpmn-processes button:has-text('Order to cash')");
      await page.waitForSelector("dialog.bpmn-pick", { state: "detached" });
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      const proc = page.locator("#body .pm-diagram:has(.pm-diagram-refresh)");
      await proc.scrollIntoViewIfNeeded();
      await proc.locator(".pm-diagram-info:has-text('Order to cash · version 3 · Atlas test')").waitFor();
      await proc.locator(":text('Check order v3')").waitFor();
      check(await proc.locator(".pm-diagram-operations").count() === 0, "operations are offered only where an administrator allowed them");
      engine.deploy();
      await proc.locator(".pm-diagram-refresh").click();
      await proc.locator(":text('Check order v4')").waitFor(); // always the newest version
      await page.goto(base + "/#/admin");
      await page.click("#engine-list tr[data-engine=atlas] button:has-text('Edit')");
      await page.check("#engine-settings [name=operations]");
      await page.click("#engine-settings button[type=submit]");
      await page.waitForSelector("#engine-list tr[data-engine=atlas] >> text=shown");
      await page.goto(base + "/#/item/" + flow.item.key);
      const live = page.locator("#body .pm-diagram:has(.pm-diagram-refresh)");
      await live.scrollIntoViewIfNeeded();
      await live.locator(".pm-diagram-operations input").check();
      await live.locator(".pm-ops-badge.pm-ops-incidents").waitFor();
      check((await live.locator(".pm-ops-badge").allTextContents()).join(" ") === "15 12 3 1", "passed, waiting and held tokens per element");
      await live.locator(".pm-diagram-ops:has-text('Version 4 · running: 3 · finished: 12 · incidents: 1')").waitFor();
      check(!(await page.content()).includes("Paul Muster"), "no incident message reaches the reader");

      console.log("PROBE before-tasklinks", JSON.stringify((await (await page.request.get(base + "/api/items/" + flow.item.id)).json()).item.body.map((b) => b.kind)), (await (await page.request.get(base + "/api/items/" + flow.item.id + "/attachments")).json()).attachments.length);
      step("task links: an administrator sets a rule for the engine's user tasks, tries it and links them; a linked task is hidden until the engine says who sees it (ADR-0151)");
      check((await page.request.post(base + "/api/types", { data: { name: "approval", body: true, fields: [{ name: "due", kind: "date" }],
        workflow: { initial: "open", states: ["open", "done", "cancelled"], transitions: [
          { name: "approve", from: ["open"], to: "done" }, { name: "drop", from: ["open"], to: "cancelled" }] } } })).ok(), "the type of linked tasks is made");
      await page.goto(base + "/#/admin");
      await page.click("#engine-list tr[data-engine=atlas] button:has-text('Edit')");
      await page.waitForSelector("#task-links-credential >> text=OT_ENGINE_ATLAS_TASKLIST_TOKEN; it is set");
      await page.click("#task-rule-add");
      const rule = page.locator("#task-rules .task-rule").first();
      await rule.locator("[name=processes]").fill("urlaub");
      await rule.locator("[name=space]").selectOption("PLAT");
      await rule.locator("[name=type]").selectOption("approval");
      check((await rule.locator("[name=completed] option").allTextContents()).join(",") === "done,cancelled", "the end states are the type's finished ones");
      await rule.locator("[name=cancelled]").selectOption("cancelled");
      await rule.locator("[name=dueField]").selectOption("due");
      await rule.locator("[name=labels]").fill("atlas, {process}");
      // The rule is saved, tried and run while the task links are still
      // switched off: once on, the server runs a round of its own every
      // minute (tasklink.Every), which could link the task between saving
      // and the click on Run, and the round asked for would then report
      // 0 linked, or find that round running.
      await page.click("#task-links-save");
      await page.waitForSelector("#task-links-status >> text=The task links are saved.");
      await page.click("#task-links-dry");
      await page.waitForSelector("#task-links-status >> text=1 would be linked");
      await page.click("#task-links-run");
      await page.waitForSelector("#task-links-status >> text=1 linked");
      const linked = (await (await page.request.get(base + "/api/items?type=approval")).json()).items;
      check(linked.length === 1 && linked[0].title === "Approve holidays" && linked[0].linked === "atlas" &&
        linked[0].labels.join(",") === "atlas,urlaub", "the task of the process urlaub is linked, with its labels; the other two are not");
      check(linked[0].restriction?.read?.join(",") === "engine:atlas", "a linked task is read by nobody until the engine says who may");
      await page.check("#task-links [name=enabled]");
      await page.click("#task-links-save");
      await page.waitForSelector("#task-links-status >> text=The task links are saved.");
      check(await page.isChecked("#task-links [name=enabled]"), "the task links are switched on");

      step("connected engines: a person connects their account to the engine by its sign-in and consent, sees who they are there and reads the linked tasks the engine shows them, and disconnects (ADR-0151)");
      await page.waitForSelector("#task-links-connect >> text=People connect their accounts to the engine under Account; 0 did.");
      check(await page.textContent("#task-links-connect code") === base + "/api/engines/atlas/connect/callback", "the administrator sees the redirect address to register");
      await page.goto(base + "/#/account");
      await page.click("#engines li[data-engine=atlas] a:has-text('Connect')"); // to the engine's consent, and back
      await page.waitForSelector("#engine-connected >> text=Your account is connected to Atlas test.");
      await page.waitForSelector("#engines li.connected >> text=Connected as anna (Anna Muster, anna@example.org)");
      await page.waitForSelector("#engines >> text=Groups at the engine: hr");
      check(!new URL(page.url()).search, "the engine's answer leaves the address");
      check(engine.grants.access.size === 1 && engine.grants.refresh.size === 1, "the code was exchanged once, with its verifier");
      // Who reads the linked task follows the person's own task list at the
      // engine, read soon after connecting and again after disconnecting.
      const meID = (await (await page.request.get(base + "/api/me")).json()).user.id;
      const readersOf = async () => ((await (await page.request.get(base + "/api/items?type=approval")).json()).items[0].restriction?.read || []).join(",");
      const readersBecome = async (want, what) => {
        for (let i = 0; i < 50 && (await readersOf()) !== want; i++) await page.waitForTimeout(200);
        check((await readersOf()) === want, what + ": " + (await readersOf()));
      };
      await readersBecome(["engine:atlas", meID].sort().join(","), "the person whose task list holds the task reads it");

      answer = true; // the confirmation to disconnect
      await page.click("#engines li.connected button:has-text('Disconnect')");
      await page.waitForSelector("#engines li[data-engine=atlas] a:has-text('Connect')");
      check(engine.grants.revoked === 1, "disconnecting revokes the grant at the engine");
      await readersBecome("engine:atlas", "a person no longer connected no longer reads it");

      step("task dialog: the person takes the task on at the engine, and moving its card to done opens its form, which completes it there (ADR-0151)");
      await page.goto(base + "/#/account");
      await page.click("#engines li[data-engine=atlas] a:has-text('Connect')"); // again
      await page.waitForSelector("#engine-connected");
      await readersBecome(["engine:atlas", meID].sort().join(","), "connected again, the person reads the task again");
      const approval = (await (await page.request.get(base + "/api/items?type=approval")).json()).items[0];
      await page.goto(base + "/#/item/" + approval.key);
      await page.waitForSelector("#engine-task-holder >> text=Offered to hr; nobody holds it yet.");
      await page.click("#engine-task-claim");
      await page.waitForSelector("#engine-task-holder >> text=You hold this task.");
      await page.goto(base + "/#/board/PLAT/approval");
      await page.waitForSelector(`#board .board-column[data-state=open] .card-item[data-id='${approval.id}']`);
      await page.evaluate((id) => {
        const dt = new DataTransfer();
        dt.setData("text/plain", id);
        document.querySelector("#board .board-column[data-state=done]").dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true, cancelable: true }));
      }, approval.id);
      await page.waitForSelector("#task-dialog .fjs-container input[type=radio]");
      check(await page.inputValue("#task-dialog .fjs-container input[type=text]") === "Ben's two weeks", "the form opens with the task's values");
      await page.click("#task-dialog-send"); // the required choice is missing: form-js says so, nothing is sent
      check(engine.grants.completed.length === 0, "a form with a missing required value is not sent");
      await page.click("#task-dialog .fjs-container label:has-text('Yes')");
      await page.click("#task-dialog-send");
      await page.waitForSelector("#task-dialog", { state: "detached" });
      await page.waitForSelector(`#board .board-column[data-state=done] .card-item[data-id='${approval.id}']`);
      check(engine.grants.completed.length === 1 && engine.grants.completed[0].variables.approved === "yes" &&
        engine.grants.completed[0].variables.comment === "Ben's two weeks", "the engine completed the task with the form's values");
      check((await (await page.request.get(base + "/api/items/" + approval.id)).json()).item.state === "done", "the item is done once the engine completed its task");
      await page.waitForSelector("#task-freshness .task-fresh >> text=Tasks of Atlas test read at"); // the board says how current its linked cards are

      // A round asked for while the server's own round of every minute
      // runs is answered 409 (tasklink.ErrBusy); it is asked for again
      // once that round is done.
      const runTaskLinks = async () => {
        for (let i = 0; ; i++) {
          const res = await page.request.post(base + "/api/engines/atlas/task-links/run");
          if (res.status() !== 409 || i >= 50) return res;
          await page.waitForTimeout(100);
        }
      };
      step("the feed: a task opened at the engine is linked, and one cancelled there goes to the state of a cancelled task, which no comparison could tell (ADR-0151)");
      engine.openTask({ key: 4714, processInstanceKey: 7, elementInstanceKey: 8, processId: "urlaub", elementId: "genehmigen", name: "Approve the trip", candidateGroups: "hr" });
      check((await runTaskLinks()).ok(), "a round runs");
      const trip = async () => (await (await page.request.get(base + "/api/items?type=approval")).json()).items.find((it) => it.title === "Approve the trip");
      check((await trip())?.state === "open", "the task the feed told of is linked");
      engine.cancelTask(4714);
      const round = await (await runTaskLinks()).json();
      check((await trip()).state === "cancelled", "the cancelled task goes to the state of a cancelled one: " + JSON.stringify(round));
      await page.goto(base + "/#/item/" + (await trip()).key);
      await page.waitForSelector("#engine-task >> text=This task is no longer open at Atlas test, or not yours to see.");
      await page.waitForSelector("#engine-task .task-fresh[data-stale=false]");
      await page.goto(base + "/#/admin");
      await page.click("#engine-list tr[data-engine=atlas] button:has-text('Edit')");
      await page.waitForSelector("#task-links-events >> text=OT_ENGINE_ATLAS_EVENTS_TOKEN; it is set");
      await page.goto(base + "/#/item/" + flow.item.key); // where the drawing begins
      await page.waitForSelector("#edit");

      step("one approval: an administrator connects an engine from its page, the engine's administrator approves, its processes are read with that connection, and a person is connected silently (ADR-0152)");
      const clientDoc = await (await page.request.get(base + "/api/engines/client-metadata")).json();
      check(clientDoc.client_id === base + "/api/engines/client-metadata" && clientDoc.token_endpoint_auth_method === "private_key_jwt" &&
        clientDoc.jwks.keys[0].crv === "Ed25519" && !JSON.stringify(clientDoc).includes("secret"), "the server names itself by its client metadata document");
      await page.goto(base + "/#/admin");
      await page.click("#engine-new");
      await page.fill("#engine-settings [name=id]", "grant");
      await page.fill("#engine-settings [name=name]", "Atlas connected");
      await page.fill("#engine-settings [name=baseURL]", `http://127.0.0.1:${engine.address().port}`);
      await page.click("#engine-settings button[type=submit]");
      await page.waitForSelector("#engine-credential >> text=OT_ENGINE_GRANT_TOKEN");
      await page.click("#engine-system-connect"); // to the engine, approved there, and back
      await page.waitForSelector("#engine-system-done >> text=This server is connected to the engine.");
      await page.waitForSelector("#engine-system-status >> text=approved by patrick");
      await page.waitForSelector("#engine-system-preconsent");
      await page.waitForSelector("#engine-credential >> text=read with this server's connection to the engine");
      check(!new URL(page.url()).search, "the engine's answer leaves the address");
      check(engine.system.assertions >= 1 && engine.system.grant?.scopes.join(",") === "diagrams,tasklist,events", "the grant was asked for with a signed assertion: " + JSON.stringify(engine.system.grant));
      await page.click("#engine-check-now");
      await page.waitForSelector("#engine-check >> text=The engine answered with 2 processes.");
      // A new browser session of the same person is connected on its first page.
      const silentCtx = await browser.newContext();
      await silentCtx.addCookies(await page.context().cookies());
      const silentPage = await silentCtx.newPage();
      await silentPage.goto(base + "/#/account");
      // Away to the engine and back to the page; the connection is kept on the way.
      const grantOf = async () => (await (await silentPage.request.get(base + "/api/me/engines")).json()).engines.find((e) => e.id === "grant");
      let mine = await grantOf();
      for (let i = 0; i < 50 && !mine?.connection; i++) {
        await silentPage.waitForTimeout(200);
        mine = await grantOf();
      }
      for (let i = 0; i < 50 && !silentPage.url().endsWith("/#/account"); i++) await silentPage.waitForTimeout(200);
      check(silentPage.url() === base + "/#/account", "the person is back on the page they began from: " + silentPage.url());
      check(engine.system.silent === 1, "the person was connected without a page of the engine");
      check(mine?.connection?.username === "anna" && mine.silent === false, "the silent connection is the person's own: " + JSON.stringify(mine));
      await silentPage.reload(); // once a session: no second round trip
      await silentPage.waitForTimeout(1000);
      check(engine.system.silent === 1, "a reload is not connected again");
      await silentCtx.close();
      answer = true; // the confirmation to end the connection
      await page.click("#engine-system-disconnect");
      await page.waitForSelector("#engine-system-connect");
      check(engine.system.grant === null, "ending the connection gives the grant back at the engine");
      check((await page.request.delete(base + "/api/engines/grant")).status() === 204, "the engine is removed again");
      await page.goto(base + "/#/item/" + flow.item.key); // where the drawing begins
      await page.waitForSelector("#edit");

      step("drawing: a model of its own and a process of an engine go into a drawing; the latter shows live over its picture, with its operations (ADR-0142)");
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .ProseMirror").click();
      await page.selectOption("#body .pm-toolbar select:has(option[value=drawing])", "drawing");
      await page.waitForSelector("dialog.drawing[open] iframe");
      const procFrame = page.frameLocator("dialog.drawing iframe");
      await procFrame.locator("body[data-state=open] .excalidraw canvas").first().waitFor();
      await procFrame.locator("select.process:visible").selectOption("edit");
      await page.waitForSelector("dialog.drawing :text('Select one process in the drawing first.')"); // nothing to edit yet
      await procFrame.locator("select.process:visible").selectOption("new");
      await page.waitForSelector("dialog.bpmn-modeler[open] .djs-element[data-element-id^=StartEvent]");
      await page.click("dialog.bpmn-modeler button:has-text('Save diagram')");
      await page.waitForSelector("dialog.bpmn-modeler", { state: "detached" });
      await procFrame.locator("body[data-elements='1']").waitFor(); // the model is a picture in the drawing
      await procFrame.locator("select.process:visible").selectOption("file"); // a BPMN file of the page
      await page.click("dialog.bpmn-pick[open] .bpmn-processes button:has-text('order.bpmn')");
      await page.waitForSelector("dialog.bpmn-pick", { state: "detached" });
      await procFrame.locator("body[data-elements='2']").waitFor();
      await procFrame.locator("select.process:visible").selectOption("process");
      await page.waitForSelector("dialog.bpmn-pick[open] .bpmn-pick-operations:visible"); // the engine allows its operations
      await page.click("dialog.bpmn-pick[open] .bpmn-processes button:has-text('Order to cash')");
      await page.waitForSelector("dialog.bpmn-pick", { state: "detached" });
      await procFrame.locator("body[data-elements='3']").waitFor();
      // The process placed is selected; edited, it is read again in place.
      await procFrame.locator("select.process:visible").selectOption("edit");
      await page.waitForTimeout(500);
      check(await procFrame.locator("body[data-elements='3']").count() === 1 && await page.locator("dialog.bpmn-pick, dialog.bpmn-modeler").count() === 0,
        "an engine's process is read again in place, without a dialog");
      // Its margin and whether its operations show at first are its settings.
      await procFrame.locator("select.process:visible").selectOption("settings");
      await page.selectOption("dialog.bpmn-settings[open] select.bpmn-margin", "80");
      await page.click("dialog.bpmn-settings[open] button:has-text('Apply')");
      await page.waitForSelector("dialog.bpmn-settings", { state: "detached" });
      await procFrame.locator("body[data-elements='3']").waitFor();
      await page.click("dialog.drawing button:has-text('Save drawing')");
      await page.waitForSelector("dialog.drawing", { state: "detached" });
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      engine.deploy(); // the picture holds version 4; the page shows the newest
      await page.reload();
      const region = page.locator("#body .pm-image .pm-live-region");
      await region.first().waitFor({ state: "attached" });
      check(await region.count() === 1, "only the process of the engine is live; the model of its own is part of the picture");
      await region.scrollIntoViewIfNeeded();
      await region.locator(":text('Check order v5')").waitFor();
      await region.locator(".pm-ops-badge.pm-ops-incidents").waitFor(); // operations at first, as chosen
      check((await region.locator(".pm-ops-badge").allTextContents()).join(" ") === "15 12 3 1", "passed, waiting and held tokens over the drawing");
      check(await region.locator(".bjs-powered-by").isVisible(), "the bpmn.io watermark stays visible over the drawing");
      // It is drawn at the process's scale, within bounds, and wholly
      // within the region.
      const logo = await region.evaluate((el) => {
        const [r, a] = [el.getBoundingClientRect(), el.querySelector(".bjs-powered-by").getBoundingClientRect()];
        const scale = Number(getComputedStyle(el.querySelector(".pm-live-canvas")).getPropertyValue("--pm-mark"));
        return { scale, width: a.width, inside: a.left >= r.left && a.top >= r.top && a.right <= r.right && a.bottom <= r.bottom };
      });
      check(logo.scale >= 0.5 && logo.scale <= 1 && Math.abs(logo.width - 53 * logo.scale) < 1, "the watermark is drawn at the process's scale: " + JSON.stringify(logo));
      check(logo.inside, "the watermark lies wholly within its region");
      // At rest the switch is a small sign; pointed at, it names itself.
      await page.mouse.move(0, 0);
      const pill = await region.locator(".pm-live-ops").boundingBox();
      check(pill.height <= 20 && pill.width <= 24, "the operations switch stays small over a drawing");
      check(!(await region.locator(".pm-live-ops-label").isVisible()), "the switch's name shows only when pointed at");
      check(await region.locator(".pm-live-ops").getAttribute("aria-label") === "Operations", "the switch is named for assistive technology");
      await region.locator(".pm-live-ops").hover();
      await region.locator(".pm-live-ops-label").waitFor();
      await region.locator(".pm-live-ops").click();
      await page.waitForFunction(() => !document.querySelector("#body .pm-live-region .pm-ops-badge"));
      check(!(await page.content()).includes("Paul Muster"), "no incident message reaches the reader of a drawing");
      // A drawing with processes opens again in the drawing editor, its
      // scene whole: the regions' chunk does not hide it from Excalidraw.
      await page.click("#edit");
      await page.waitForSelector("#body.editing .pm-image:has(.pm-live-region) .pm-redraw");
      await page.click("#body .pm-image:has(.pm-live-region) .pm-redraw");
      await page.waitForSelector("dialog.drawing[open] iframe");
      await page.frameLocator("dialog.drawing iframe").locator("body[data-state=open][data-elements='3']").waitFor();
      check(await page.locator("dialog.drawing .error:has-text('scene')").count() === 0, "the drawing's scene is found");
      await page.click("dialog.drawing button:has-text('Cancel')");
      await page.waitForSelector("dialog.drawing", { state: "detached" });
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");

      step("forms and decisions: a form of a process's step is a preview that sends nothing; a decision shows its newest deployed table and its model's graph (ADR-0144, ADR-0148)");
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .ProseMirror").click();
      await page.selectOption("#body .pm-toolbar select:has(option[value=form])", "form");
      await page.click("dialog.bpmn-pick[open] .bpmn-processes button:has-text('Order to cash')"); // the processes first
      await page.click("dialog.bpmn-pick[open] .bpmn-processes button:has-text('Order received')"); // then the steps that name a form
      await page.waitForSelector("dialog.bpmn-pick", { state: "detached" });
      await page.selectOption("#body .pm-toolbar select:has(option[value=decision])", "decision");
      await page.waitForSelector("dialog.bpmn-pick[open] .bpmn-processes button:has-text('Kreditentscheid')"); // the list is read
      await page.fill("dialog.bpmn-pick[open] input[type=search]", "bon");
      check(await page.locator("dialog.bpmn-pick[open] .bpmn-processes li").count() === 1, "the decisions are filtered");
      await page.click("dialog.bpmn-pick[open] .bpmn-processes button:has-text('Bonität')");
      await page.waitForSelector("dialog.bpmn-pick", { state: "detached" });
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      const formBlock = page.locator("#body .pm-form:not(.pm-start)");
      await formBlock.scrollIntoViewIfNeeded();
      await formBlock.locator(".pm-diagram-info:has-text('Travel request')").waitFor();
      await formBlock.locator(".pm-diagram-ops:has-text('Preview: what is entered here is not sent.')").waitFor();
      await formBlock.locator(":text('A field of the kind “mailview” is shown only by the engine.')").waitFor(); // atlas's own component
      await formBlock.getByLabel("Destination").fill("Bern");
      await formBlock.locator("button:has-text('Send request')").click();
      await formBlock.locator(".pm-diagram-ops:has-text('Nothing was sent')").waitFor();
      check(await formBlock.locator(".fjs-powered-by").isVisible(), "the bpmn.io watermark stays visible on a form");
      // Its fields are listed below it.
      await page.click("#edit");
      await page.waitForSelector("#body.editing .pm-form select.pm-diagram-view");
      await page.locator("#body .pm-form select.pm-diagram-view").selectOption("both");
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      await formBlock.scrollIntoViewIfNeeded();
      await formBlock.locator(".pm-form-doc :text('Used at: Order received (start form)')").waitFor();
      await formBlock.locator(".pm-form-doc .pm-doc-step:has-text('Destination') .pm-doc-kind:has-text('text · destination · required')").waitFor();
      check(await formBlock.locator(".pm-form-doc :text('Send request')").count() === 0, "a button is no field");
      check(await formBlock.locator(".fjs-form").count() === 1, "the form is shown above its fields");
      const decisionBlock = page.locator("#body .pm-dmn");
      await decisionBlock.scrollIntoViewIfNeeded();
      await decisionBlock.locator(".pm-diagram-info:has-text('Bonität · Credit · version 2 · Atlas test')").waitFor();
      await decisionBlock.locator(".dmn-decision-table-container :text('High income, rule v2')").waitFor(); // the newest version, at its own table
      await decisionBlock.locator(".pm-diagram-ops:has-text('A DMN 1.5 model, shown as DMN 1.3.')").waitFor();
      check(await decisionBlock.locator(".bjs-powered-by").isVisible(), "the bpmn.io watermark stays visible on a decision table");
      engine.decide();
      await decisionBlock.locator(".pm-diagram-refresh").click();
      await decisionBlock.locator(".dmn-decision-table-container :text('High income, rule v3')").waitFor(); // always the newest version
      await decisionBlock.locator("select.pm-dmn-views").selectOption({ label: "Requirements graph" });
      await decisionBlock.locator(".djs-element[data-element-id=dec_decide]").waitFor();
      const mark = await decisionBlock.locator(".bjs-powered-by").boundingBox();
      const box = await decisionBlock.locator(".pm-dmn-canvas").boundingBox();
      check(mark && box && mark.x + mark.width <= box.x + box.width && mark.y + mark.height <= box.y + box.height && mark.y > box.y + box.height / 2,
        "the watermark of the graph stays at its corner, as dmn-js places it");
      await decisionBlock.locator("select.pm-dmn-views").selectOption({ label: "Kreditentscheid" });
      await decisionBlock.locator(".dmn-decision-table-container :text('granted')").waitFor();

      step("architecture: a release's sketch is a picture of this site; the newest release is followed, a fixed one stays, and a token that reaches nothing says so (ADR-0146)");
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .ProseMirror").click();
      await page.selectOption("#body .pm-toolbar select:has(option[value=architecture])", "architecture");
      const pick = page.locator("dialog.arch-pick[open]");
      await pick.locator("select.arch-application option[value=c46e-bestell]").waitFor({ state: "attached" });
      check(await pick.locator("select.arch-release").inputValue() === "0", "the newest release is chosen at first");
      check((await pick.locator("select.arch-release option").allTextContents())[0].startsWith("Newest release (currently v2, recorded"), "the newest release names its version");
      check(await pick.locator(".arch-layer-list input").count() === 5, "the layers the release records are offered");
      check((await pick.locator(".arch-layer-list input:checked").evaluateAll((boxes) => boxes.map((b) => b.value))).join(",") === "application,technology",
        "application and technology are checked at first");
      check(await pick.locator("input.arch-caption").inputValue() === "Bestellwesen", "the caption is the application's name");
      await pick.locator(".arch-layer-list input[value=data]").check();
      await pick.locator("button.arch-apply").click();
      await page.waitForSelector("dialog.arch-pick", { state: "detached" });
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      const sketchBlock = page.locator("#body .pm-arch");
      await sketchBlock.scrollIntoViewIfNeeded();
      await sketchBlock.locator(".pm-diagram-info:has-text('Bestellwesen · newest — currently v2 · recorded')").waitFor();
      const sketchImg = sketchBlock.locator("img.pm-arch-img");
      await page.waitForFunction(() => document.querySelector("#body .pm-arch img.pm-arch-img")?.naturalWidth > 0);
      check(await sketchImg.getAttribute("src") === "/api/engines/atlas/architectures/c46e-bestell/2?layers=application,data,technology", "the sketch is the newest release's, with the layers chosen");
      check(await sketchBlock.locator("a.pm-arch-open").getAttribute("target") === "_blank", "a click opens the sketch in a new tab");
      const served = await page.evaluate(async (src) => {
        const r = await fetch(src);
        return { type: r.headers.get("content-type"), policy: r.headers.get("content-security-policy"), cache: r.headers.get("cache-control"), text: await r.text() };
      }, await sketchImg.getAttribute("src"));
      check(served.type === "image/svg+xml" && served.policy === "default-src 'none'; style-src 'unsafe-inline'; sandbox" && served.cache === "private, no-store", "the sketch is served as a picture that runs nothing");
      check(served.text.includes("Bestellwesen v2: application,data,technology"), "the engine is asked for the layers chosen");
      engine.release();
      await sketchBlock.locator(".pm-diagram-refresh").click();
      await sketchBlock.locator(".pm-diagram-info:has-text('newest — currently v3')").waitFor(); // always the newest release
      await page.waitForFunction(() => /\/3\?layers=/.test(document.querySelector("#body .pm-arch img.pm-arch-img")?.getAttribute("src") || ""));
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .pm-arch .pm-arch-edit").click();
      await pick.locator("select.arch-application option[value=c46e-bestell]").waitFor({ state: "attached" });
      check(await pick.locator(".arch-layer-list input[value=data]").isChecked(), "the picker opens with the block's layers");
      await pick.locator("select.arch-release").selectOption("2");
      await pick.locator(".arch-layer-list input[value=data]").uncheck();
      await pick.locator("button.arch-apply").click();
      await page.waitForSelector("dialog.arch-pick", { state: "detached" });
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      await sketchBlock.scrollIntoViewIfNeeded();
      await sketchBlock.locator(".pm-diagram-info:has-text('Bestellwesen · v2 · recorded')").waitFor(); // a fixed release
      await page.waitForFunction(() => document.querySelector("#body .pm-arch img.pm-arch-img")?.getAttribute("src") === "/api/engines/atlas/architectures/c46e-bestell/2?layers=application,technology");
      check(await sketchBlock.locator("figcaption:has-text('Bestellwesen')").count() === 1, "the caption is shown");
      expectedConsole = /status of 404/;
      engine.reach(false);
      await sketchBlock.locator(".pm-diagram-refresh").click();
      await sketchBlock.locator(".pm-diagram-error:has-text('The architecture sketch cannot be shown: engine atlas: not found at the engine')").waitFor();
      check((await sketchBlock.locator(".pm-diagram-error").textContent()).includes("token's reach"), "a token that reaches no application points at its reach");
      check(await sketchBlock.locator(".pm-arch-canvas").isHidden(), "no picture stays when the engine refuses it");
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .ProseMirror").click();
      await page.selectOption("#body .pm-toolbar select:has(option[value=architecture])", "architecture");
      await pick.locator(".arch-status:has-text('The engine shows no application with an architecture sketch to this installation.')").waitFor();
      check(await pick.locator("button.arch-apply").isDisabled(), "nothing is inserted when nothing is offered");
      await pick.locator(".drawing-bar button:has-text('Cancel')").click();
      await page.waitForSelector("dialog.arch-pick", { state: "detached" });
      engine.reach(true);
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      await sketchBlock.scrollIntoViewIfNeeded();
      await sketchBlock.locator(".pm-diagram-info:has-text('Bestellwesen · v2 · recorded')").waitFor(); // shown again once the token reaches it
      expectedConsole = null;

      step("start forms: a public start link's form opens filled in with the reader's username and the page, and starts its process through this server without the credential; a process with a wizard is started in the engine (ADR-0148)");
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .ProseMirror").click();
      await page.selectOption("#body .pm-toolbar select:has(option[value=startform])", "startform");
      await page.click("dialog.bpmn-pick[open] .bpmn-processes button:has-text('Order to cash')");
      const prefill = page.locator("dialog.bpmn-pick[open][aria-label='Fill in beforehand']");
      await prefill.locator("select[aria-label=Reporter]").waitFor();
      check(await prefill.locator("select[aria-label=Reporter]").inputValue() === "username", "a reporter is proposed to be the reader's username");
      check(await prefill.locator("select[aria-label=E-Mail]").inputValue() === "email", "a mail field is proposed to be the reader's address");
      check(await prefill.locator("select[aria-label=Page]").inputValue() === "page", "a page field is proposed to be the page's title");
      check(await prefill.locator("select[aria-label='What happened']").inputValue() === "", "a field without a hint is not filled in");
      await prefill.locator("select[aria-label=E-Mail]").selectOption("");
      await prefill.locator("button:has-text('Save')").click();
      await page.waitForSelector("dialog.bpmn-pick", { state: "detached" });
      const startBlock = page.locator("#body .pm-start").first();
      await startBlock.scrollIntoViewIfNeeded(); // read when it comes into sight
      await startBlock.locator(".pm-start-send[disabled]").waitFor(); // nothing is sent while the text is edited
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      await startBlock.scrollIntoViewIfNeeded();
      await startBlock.locator(".pm-diagram-info:has-text('Start: Order to cash · Atlas test')").waitFor();
      const me = await page.evaluate(async () => (await (await fetch("/api/me")).json()).user.username);
      const title = await page.evaluate(() => document.querySelector("h1.item-title")?.textContent?.trim() || "");
      await startBlock.locator(".pm-diagram-ops:has-text('Filled in beforehand, to be checked: Reporter (the reader’s username), Page (the title of this page)')").waitFor();
      check(await startBlock.getByLabel("Reporter").inputValue() === me, "the reporter is the reader's username");
      check(await startBlock.getByLabel("E-Mail").inputValue() === "", "a field the editor left out is not filled in");
      check(title !== "" && await startBlock.getByLabel("Page").inputValue() === title, "the page is the page's title");
      await startBlock.locator(".pm-start-hint:has-text('it learns what is entered here, not who you are')").waitFor();
      await startBlock.locator(".pm-start-send").click(); // a required field is empty: nothing is sent
      await page.waitForTimeout(300);
      check(engine.starts.length === 0, "a form with an empty required field is not sent");
      await startBlock.getByLabel("What happened").fill("The printer is on fire");
      await startBlock.locator(".pm-start-send").click();
      await startBlock.locator(".pm-start-done:has-text('Sent: Order to cash was started. Thank you.')").waitFor();
      const sent = engine.starts.at(-1);
      const v = sent.body.variables;
      check(sent.link === startLink && sent.forwarded === "127.0.0.1" && v.reporter === me && v.page === title && v.what === "The printer is on fire" && !v.email,
        "the form's values reach the engine's public route, with the reader's address: " + JSON.stringify(sent));
      await startBlock.locator("button:has-text('Fill in again')").click();
      await startBlock.getByLabel("Reporter").waitFor();
      // A pasted link of a process with a public wizard is started in the
      // engine's own pages.
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror");
      await page.locator("#body .ProseMirror").click();
      await page.selectOption("#body .pm-toolbar select:has(option[value=startform])", "startform");
      await page.fill("dialog.bpmn-pick[open] input[aria-label='Or paste a start link']", "not a link");
      await page.click("dialog.bpmn-pick[open] button:has-text('Use')");
      await page.waitForSelector("dialog.bpmn-pick[open] .error:has-text('This is no public start link')");
      await page.fill("dialog.bpmn-pick[open] input[aria-label='Or paste a start link']", `http://127.0.0.1:${engine.address().port}/public/forms/${wizardLink}`);
      await page.click("dialog.bpmn-pick[open] button:has-text('Use')");
      await page.click("dialog.bpmn-pick[open][aria-label='Fill in beforehand'] button:has-text('Save')");
      await page.waitForSelector("dialog.bpmn-pick", { state: "detached" });
      await page.click("#edit-done");
      await page.waitForSelector("#body.reading");
      const wizardBlock = page.locator("#body .pm-start:has(.pm-diagram-info:has-text('Approve leave'))");
      await wizardBlock.scrollIntoViewIfNeeded();
      await wizardBlock.locator(":text('This process leads you through further steps in the engine')").waitFor();
      check(await wizardBlock.locator("a:has-text('Open in the engine')").getAttribute("href") === `http://127.0.0.1:${engine.address().port}/public/forms/${wizardLink}`, "the block links to the engine's page of the link");
      check(await wizardBlock.locator(".pm-start-send:visible").count() === 0, "a process with a wizard is not sent from here");
      check(engine.starts.length === 1, "only the one form was sent");
    }

    step("connectors: an API description offers its lists; the one picked fills a JSON source's settings (ADR-0130)");
    await page.goto(base + "/#/admin");
    await page.click("#connector-new-openapi");
    await page.waitForSelector("#openapi [name=specURL]");
    await page.fill("#connector-settings [name=id]", "described");
    await page.fill("#connector-settings [name=name]", "Described");
    await page.selectOption("#connector-settings [name=space]", "APIS");
    await page.fill("#openapi [name=specURL]", `http://127.0.0.1:${feed.address().port}/openapi.yaml`);
    await page.click("#openapi-read");
    await page.waitForSelector("#openapi-lists :text('“Feed” offers 2 lists')");
    await page.click("#openapi-lists details summary");
    await page.waitForSelector("#openapi-lists li:has-text('it needs path parameters')");
    await page.click("#openapi-lists button[data-operation='GET /entries']");
    check(await page.inputValue("#connector-settings [name=url]") === `http://127.0.0.1:${feed.address().port}/entries`, "the list's address is taken");
    check(await page.inputValue("#connector-settings [name=items]") === "entries" && await page.inputValue("#connector-settings [name=link]") === "url" &&
      await page.inputValue("#connector-settings [name=next]") === "next", "the paths are taken");
    check((await page.inputValue("#connector-settings [name=values]")).split("\n").sort().join(",") === "owner = owner,since = since", "the further values are taken");
    await page.click("#connector-settings button[type=submit]");
    await page.waitForSelector("#connector-list tr[data-connector='described']");
    await page.waitForSelector("#openapi-picked:has-text('GET /entries')");
    await page.click("#connector-dry-run");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Dry run'):has-text('1 new')");

    step("connectors: a list is read page by page by a page number its description names (ADR-0135)");
    await page.goto(base + "/#/admin");
    await page.click("#connector-new-openapi");
    await page.waitForSelector("#openapi [name=specURL]");
    await page.fill("#connector-settings [name=id]", "paged");
    await page.fill("#connector-settings [name=name]", "Paged");
    await page.selectOption("#connector-settings [name=space]", "APIS");
    await page.fill("#openapi [name=specURL]", `http://127.0.0.1:${feed.address().port}/openapi.yaml`);
    await page.click("#openapi-read");
    await page.click("#openapi-lists button[data-operation='GET /paged']");
    check(await page.inputValue("#paging-kind") === "page" && await page.inputValue("#connector-settings [name=pagingParam]") === "page" &&
      await page.inputValue("#connector-settings [name=pageSize]") === "2" && await page.inputValue("#connector-settings [name=totalPath]") === "total",
      "the description's paging is taken");
    check(await page.isHidden("#connector-settings [name=next]"), "a next page's address is not asked for");
    await page.click("#connector-settings button[type=submit]");
    await page.waitForSelector("#connector-list tr[data-connector='paged']");
    check(await page.inputValue("#paging-kind") === "page", "the paging is kept");
    await page.click("#connector-dry-run");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Dry run'):has-text('3 new')");

    step("connectors: a run reads only what changed since the last one, and in full when asked (ADR-0140)");
    await page.goto(base + "/#/admin");
    await page.click("#connector-new-json");
    await page.waitForSelector("#since [name=sinceParam]");
    await page.fill("#connector-settings [name=id]", "changes");
    await page.fill("#connector-settings [name=name]", "Changes");
    await page.selectOption("#connector-settings [name=space]", "APIS");
    await page.fill("#connector-settings [name=url]", `http://127.0.0.1:${feed.address().port}/changes`);
    await page.fill("#since [name=sinceParam]", "since");
    await page.click("#connector-settings button[type=submit]");
    await page.waitForSelector("#connector-list tr[data-connector='changes']");
    await page.click("#connector-run-now");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Sync'):has-text('3 new')");
    check(await page.locator("#connector-history .catalog-run[open] .run-since").count() === 0, "the first run reads in full");
    await page.click("#connector-run-now");
    await page.waitForSelector("#connector-history .catalog-run[open] .run-since");
    await page.waitForSelector("#connector-history .catalog-run[open]:has-text('1 unchanged'):has-text('0 withdrawn')");
    await page.click("#connector-run-full");
    await page.waitForSelector("#connector-history .catalog-run[open]:has-text('3 unchanged')");
    check(await page.locator("#connector-history .catalog-run[open] .run-since").count() === 0, "a run asked for in full reads in full");

    step("connectors: an Atlassian site is imported on a schedule; its pages are read-only until the cut-over (ADR-0128)");
    await page.goto(base + "/#/admin");
    await page.click("#connector-new-atlassian");
    await page.waitForSelector("#connector-settings [name=site]");
    check(await page.inputValue("#connector-settings [name=edition]") === "cloud", "an Atlassian import reads a Cloud site unless another edition is chosen");
    await page.selectOption("#connector-settings [name=edition]", "datacenter");
    check(await page.isHidden("#connector-settings [name=projects]"), "a Data Center site's projects are not read");
    await page.waitForSelector("#connector-edition-help:has-text('OT_CONNECTOR_<ID>_TOKEN')");
    await page.selectOption("#connector-settings [name=edition]", "cloud");
    check(await page.$("#connector-settings [name=space]") === null, "the import names its rooms itself");
    await page.fill("#connector-settings [name=id]", "acme");
    await page.fill("#connector-settings [name=name]", "Acme");
    await page.fill("#connector-settings [name=site]", `http://127.0.0.1:${atlassian.address().port}`);
    await page.fill("#connector-settings [name=spaces]", "eng");
    await page.fill("#connector-settings [name=grants]", "bert=viewer");
    await page.click("#connector-settings button[type=submit]");
    await page.waitForSelector("#connector-list tr[data-connector='acme']");
    await page.waitForSelector("#connector-credential:has-text('OT_CONNECTOR_ACME_EMAIL'):has-text('are set')");
    check(await page.inputValue("#connector-settings [name=spaces]") === "ENG", "the keys are kept in capitals");
    await page.click("#connector-dry-run");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Dry run'):has-text('2 new')");
    check(!(await (await page.request.get(base + "/api/spaces")).json()).spaces.some((sp) => sp.key === "ENG"), "the dry run wrote nothing");
    await page.click("#connector-run-now");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Sync'):has-text('2 new')");
    const handbook = (await (await page.request.get(base + "/api/items?space=ENG")).json()).items.find((it) => it.title === "Handbook");
    check(handbook && handbook.managed === "sync:acme", "the page is kept in step by the connector");
    await page.goto(base + "/#/item/" + handbook.key);
    await page.waitForSelector(".item-main :text('Handbook of the engineers.')");
    await page.waitForSelector("text=read-only here until the cut-over");
    // The comment and the file of the source came along, and its history as a file.
    await page.waitForSelector("text=Please add the on-call rota.");
    await page.waitForSelector("text=rota.csv");
    await page.waitForSelector("text=History in Confluence.md"); // the import's history file (ADR-0023)
    check(await page.$("#edit") === null, "a page kept in step is not edited here");
    await page.goto(base + "/#/admin");
    await page.click("#connector-list tr[data-connector='acme'] button");
    answer = true;
    await page.click("#connector-release");
    await page.waitForSelector("#connector-list tr[data-connector='acme'] td:text-is('by hand')");
    await page.goto(base + "/#/item/" + handbook.key);
    await page.waitForSelector("#edit");

    step("connectors: an old link of the switched-off site leads to its imported page, through signing in when followed signed out (ADR-0310)");
    const oldSite = `127.0.0.1:${atlassian.address().port}`;
    const wikiSystem = "confluence"; // the system the import names a wiki page's origin by (ADR-0023)
    await page.goto(base + `/go/${wikiSystem}/${oldSite}/1`);
    await page.waitForSelector("h1.item-title:text-is('Handbook')");
    check(page.url().endsWith("#/item/" + handbook.key), "the old link reaches the page: " + page.url());
    expectedConsole = /status of 404/; // the lookup of a page nobody imported is refused
    await page.goto(base + `/go/${wikiSystem}/${oldSite}/999`);
    await page.waitForSelector("text=This link leads to nothing here");
    check(await page.isVisible("a:text-is('Search instead')"), "a link that leads nowhere offers the search");
    expectedConsole = null;
    const oldLinkCtx = await browser.newContext();
    const oldLink = await oldLinkCtx.newPage();
    await oldLink.goto(base + `/go/${wikiSystem}/${oldSite}/1`);
    await oldLink.waitForSelector("#login [name=username]");
    await oldLink.fill("#login [name=username]", "admin");
    await oldLink.fill("#login [name=password]", adminPassword);
    await oldLink.click("#login button[type=submit]");
    await oldLink.waitForSelector("h1.item-title:text-is('Handbook')");
    check(oldLink.url().endsWith("#/item/" + handbook.key), "the old link reaches the page after signing in: " + oldLink.url());
    await oldLinkCtx.close();

    step("connectors: a folder of a Git repository becomes a tree of pages, its index file the folder's text, links between its files mentions (ADR-0138)");
    await page.goto(base + "/#/admin");
    await page.click("#connector-new-git");
    await page.waitForSelector("#connector-settings [name=url]");
    check(await page.inputValue("#connector-settings [name=intervalHours]") === "1", "a Git connector runs every hour");
    await page.fill("#connector-settings [name=id]", "handbook");
    await page.fill("#connector-settings [name=name]", "Handbook");
    await page.selectOption("#connector-settings [name=space]", "APIS");
    await page.fill("#connector-settings [name=url]", `http://127.0.0.1:${repo.address().port}/o/r/src/branch/main/docs`);
    await page.click("#connector-settings button[type=submit]");
    await page.waitForSelector("#connector-list tr[data-connector='handbook']");
    await page.click("#connector-run-now");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Sync'):has-text('2 new') a");
    await page.waitForSelector("#connector-history .catalog-run:has-text('Commit 11111111 read.')");
    await page.click("#connector-history .catalog-run a:has-text('Handbook')");
    await page.waitForSelector(`#item-origin a[href='http://127.0.0.1:${repo.address().port}/o/r/src/branch/main/docs']`);
    await page.click(".item-main a.pm-mention:has-text('the first page')");
    await page.waitForSelector(".item-main em:text('repository')");

    step("spaces: an administrator deletes a space into the trash, restores it, and deletes it for good");
    await page.goto(base + "/#/admin");
    await page.fill("#new-space [name=key]", "TMP");
    await page.fill("#new-space [name=name]", "Temporary");
    await page.click("#new-space button[type=submit]");
    await page.waitForSelector("button[data-trash-space=TMP]");
    answer = true;
    await page.click("button[data-trash-space=TMP]");
    await page.waitForSelector("#space-trash td:text-is('TMP')");
    check(!(await page.$("button[data-trash-space=TMP]")), "a space in the trash leaves the list of spaces");
    await page.click("#space-trash button:has-text('Restore')");
    await page.waitForSelector("button[data-trash-space=TMP]");
    answer = true;
    await page.click("button[data-trash-space=TMP]");
    await page.waitForSelector("#space-trash td:text-is('TMP')");
    answer = "TMP";
    await page.click("#space-trash button:has-text('Delete for good')");
    await page.waitForFunction(() => !document.querySelector("#space-trash") && !document.querySelector("button[data-trash-space=TMP]"));

    step("filters: a paged list is filtered by the server (ADR-0098)");
    await page.goto(base + "/#/notifications?notifications.kind=mentions");
    await page.waitForSelector("#notifications-filterbar select[data-choice=kind]");
    check(await page.inputValue("#notifications-filterbar select[data-choice=kind]") === "mentions", "the filter comes back from the address");
    const mentionsShown = await page.locator("#notifications li").count();
    await page.selectOption("#notifications-filterbar select[data-choice=kind]", "");
    await page.waitForFunction(() => !location.hash.includes("notifications.kind"));
    await page.waitForFunction((n) => document.querySelectorAll("#notifications li").length >= n, mentionsShown);

    step("tasks in a text: a new task below the item, as a link and shown whole; a list of the tasks of a label, sorted and filtered, and one by a query (ADR-0114, ADR-0151)");
    const plan = await page.evaluate(async () => (await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ space: "PLAT", type: "task", title: "Release plan", properties: { priority: "low" } }) })).json()).item);
    await page.goto(base + "/#/item/" + plan.key + "?edit");
    await page.waitForSelector(".ProseMirror[contenteditable=true]");
    await page.click(".ProseMirror");
    const newTask = async (title, display) => {
      await page.selectOption(".pm-toolbar select[aria-label='Insert…']", "newtask");
      await page.fill("#newtask-dialog [name=title]", title);
      if (await page.locator("#newtask-dialog [name=type]").count()) await page.selectOption("#newtask-dialog [name=type]", "task");
      await page.selectOption("#newtask-dialog [name='p:priority']", "high");
      await page.check(`#newtask-dialog [name=display][value=${display}]`);
      await page.click("#newtask-dialog-ok");
      await page.waitForSelector("#newtask-dialog", { state: "detached" });
    };
    await newTask("Write the release notes", "full");
    await page.waitForSelector(".ProseMirror .pm-embed .pm-embed-title:has-text('Write the release notes')");
    await newTask("Tag the build", "link");
    await page.waitForSelector(".ProseMirror .pm-mention:has-text('Tag the build')");
    const below = await page.evaluate(async (k) => (await (await fetch(`/api/spaces/PLAT/tree?parent=${k}`)).json()).items.map((n) => n.key), plan.key);
    check(below.length === 2, "both tasks are made below the item: " + below.join(", "));
    for (const key of below) {
      await page.evaluate(async (k) => fetch(`/api/items/${k}/labels`, { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ labels: ["release-2"] }) }), key);
    }
    await page.selectOption(".pm-toolbar select[aria-label='Insert…']", "tasklist");
    await page.fill("#tasklist-dialog [name=label]", "Release 2");
    await page.click("#tasklist-dialog-ok");
    await page.waitForSelector(".ProseMirror section.pm-tasklist[data-label='release-2'] tbody tr >> nth=1");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    await page.goto(base + "/#/item/" + plan.key);
    const rows = "#body section.pm-tasklist tbody tr";
    await page.waitForSelector(rows + " >> nth=1");
    // Each click redraws the list; the check waits for the order it asks for.
    await page.click("#body section.pm-tasklist th button[data-sort=title]");
    await page.waitForSelector("#body section.pm-tasklist th[aria-sort=ascending]:has(button[data-sort=title])");
    check((await page.locator(rows + " td:nth-child(2)").allTextContents()).join("|") === "Tag the build|Write the release notes", "sorted by title");
    await page.click("#body section.pm-tasklist th button[data-sort=title]");
    await page.waitForSelector("#body section.pm-tasklist th[aria-sort=descending]:has(button[data-sort=title])");
    check((await page.locator(rows + " td:nth-child(2)").first().textContent()) === "Write the release notes", "and the other way round");
    await page.fill("#body section.pm-tasklist .filter-text", "notes");
    await page.waitForFunction((sel) => [...document.querySelectorAll(sel)].filter((r) => !r.hidden).length === 1, rows);
    // A list by a query keeps the query's order until one sorts it (ADR-0151).
    await page.goto(base + "/#/item/" + plan.key + "?edit");
    await page.waitForSelector(".ProseMirror[contenteditable=true] section.pm-tasklist");
    await page.focus(".ProseMirror");
    await page.keyboard.press("Control+End"); // after the list by label, which stays
    await page.selectOption(".pm-toolbar select[aria-label='Insert…']", "tasklist");
    await page.fill("#tasklist-dialog [name=query]", "label = release-2 ORDER BY title DESC");
    await page.click("#tasklist-dialog-ok");
    await page.waitForSelector(".ProseMirror section.pm-tasklist[data-query] tbody tr >> nth=1");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    await page.goto(base + "/#/item/" + plan.key);
    const queried = "#body section.pm-tasklist[data-query='label = release-2 ORDER BY title DESC'] tbody tr";
    await page.waitForSelector(queried + " >> nth=1");
    check((await page.locator(queried + " td:nth-child(2)").allTextContents()).join("|") === "Write the release notes|Tag the build", "the query's order");
    check(await page.locator("#body section.pm-tasklist[data-label='release-2'] tbody tr").count() === 2, "the list by label stays");

    step("a Markdown file in a text: a pasted link offers its content, a page below the item shown whole, following its branch; pinned and read again from its page (ADR-0138)");
    const notesHost = await page.evaluate(async () => (await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ space: "PLAT", type: "page", title: "Release notes" }) })).json()).item);
    await page.goto(base + "/#/item/" + notesHost.key + "?edit");
    await page.waitForSelector(".ProseMirror[contenteditable=true]");
    await page.click(".ProseMirror");
    const fileURL = `http://127.0.0.1:${repo.address().port}/o/r/src/branch/main/docs/a.md`;
    // The link is pasted, which leaves the cursor in it. Typed, it would
    // need arrow keys pressed at once after the space that makes it a
    // link, and those now and then do not move the cursor.
    await page.evaluate((url) => {
      const data = new DataTransfer();
      data.setData("text/plain", url);
      document.querySelector("#body .ProseMirror").dispatchEvent(new ClipboardEvent("paste", { clipboardData: data, bubbles: true, cancelable: true }));
    }, fileURL);
    // A bubble of an editor left before may still be in the page, hidden.
    await page.click("#pm-link-bubble:not([hidden]) #pm-link-show-file:not([hidden])");
    await page.waitForSelector("#markdown-dialog");
    check(await page.inputValue("#markdown-url") === fileURL, "the link's address is offered");
    await page.click("#markdown-dialog-ok");
    await page.waitForSelector("#markdown-dialog", { state: "detached" });
    await page.waitForSelector(".ProseMirror .pm-embed .pm-embed-title:has-text('First page')");
    await page.waitForSelector(".ProseMirror .pm-embed .pm-embed-source:has-text('follows main')");
    check(await page.locator(`.ProseMirror[contenteditable=true] > p a[href='${fileURL}']`).count() === 0, "the page takes the place of the link");
    await page.click("#details h2");
    await page.waitForSelector(".live[data-pending='0']");
    const mirrored = await page.evaluate(async (k) => (await (await fetch(`/api/spaces/PLAT/tree?parent=${k}`)).json()).items, notesHost.key);
    check(mirrored.length === 1 && mirrored[0].title === "First page", "the file is a page below the item");
    await page.goto(base + "/#/item/" + mirrored[0].key);
    await page.waitForSelector("#item-origin:has-text('follows main, at commit 11111111')");
    await page.waitForSelector(".item-main em:text('repository')");
    await page.click("#gitfile-pin");
    await page.waitForSelector("#item-origin:has-text('at commit 11111111') #gitfile-follow");
    await page.click("#gitfile-update");
    await page.waitForSelector("text=The file is unchanged.");

    step("phones: no view is wider than the screen; the drawing editor fills it and closes again (ADR-0116)");
    const phoneCtx = await browser.newContext({ viewport: { width: 375, height: 700 }, isMobile: true, hasTouch: true });
    const phone = await phoneCtx.newPage();
    phone.on("pageerror", (e) => problems.push("phone page error: " + e.message));
    await phone.goto(base + "/");
    await phone.fill("#login [name=username]", "admin");
    await phone.fill("#login [name=password]", adminPassword);
    await phone.press("#login [name=password]", "Enter");
    await phone.waitForSelector("#account-button");
    for (const view of ["#/", "#/space/PLAT", "#/item/PLAT-2", "#/item/" + plan.key, "#/item/" + plan.key + "?edit", "#/planning/all", "#/kanbans", "#/board/PLAT/task?lanes=priority", "#/labelboard/website-relaunch", "#/calendar", "#/calendar?view=week", "#/governance", "#/governance/PLAT", "#/mcp", "#/admin", "#/search/runbook"]) {
      await phone.goto(base + "/" + view);
      await phone.waitForSelector("main h1, main .welcome, #body");
      await phone.waitForTimeout(400);
      const wide = await phone.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      check(wide <= 0, `${view} is ${wide}px wider than a phone's screen`);
      // What a finger presses is 44px high, and a field's text is 16px, so
      // the browser does not zoom into it (ADR-0284).
      const small = await phone.evaluate(smallForTouch);
      check(small.length === 0, `${view} on a phone: ${small.slice(0, 6).join("; ")}`);
    }
    // A tablet, upright and on its side: no view is wider than the screen.
    for (const [width, height] of [[820, 1180], [1024, 768]]) {
      const tabletCtx = await browser.newContext({ viewport: { width, height }, isMobile: true, hasTouch: true, storageState: await phoneCtx.storageState() });
      const tablet = await tabletCtx.newPage();
      for (const view of ["#/space/PLAT", "#/item/PLAT-2", "#/planning/all", "#/kanbans", "#/calendar", "#/album", "#/admin"]) {
        await tablet.goto(base + "/" + view);
        await tablet.waitForSelector("main h1, main .welcome, #body");
        await tablet.waitForTimeout(400);
        const wide = await tablet.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
        check(wide <= 0, `${view} is ${wide}px wider than a tablet's screen of ${width}px`);
        const small = await tablet.evaluate(smallForTouch);
        check(small.length === 0, `${view} on a tablet: ${small.slice(0, 6).join("; ")}`);
      }
      await tabletCtx.close();
    }
    // A kanban's board scrolls within itself, its cards' counts included (ADR-0134).
    await phone.goto(base + "/#/kanbans");
    await phone.click("#kanbans .space-tile:has-text('Website relaunch')");
    await phone.waitForSelector("#kanban .card-item .card-comments");
    const boardWide = await phone.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    check(boardWide <= 0, `a kanban's board is ${boardWide}px wider than a phone's screen`);
    await phone.goto(base + "/#/item/" + plan.key + "?edit");
    await phone.waitForSelector(".ProseMirror[contenteditable=true]");
    await phone.click(".ProseMirror");
    await phone.selectOption(".pm-toolbar select[aria-label='Insert…']", "drawing");
    await phone.waitForSelector("dialog.drawing[open]");
    const cancel = await phone.locator("dialog.drawing button:has-text('Cancel')").boundingBox();
    check(cancel && cancel.y >= 0 && cancel.y + cancel.height <= 700, "the drawing editor's Cancel is in sight on a phone");
    const editorBox = await phone.locator("dialog.drawing").boundingBox();
    check(editorBox && editorBox.x === 0 && editorBox.y === 0 && editorBox.width === 375 && editorBox.height === 700, "the drawing editor fills a phone's screen: " + JSON.stringify(editorBox));
    await phone.click("dialog.drawing button:has-text('Cancel')");
    await phone.waitForSelector("dialog.drawing[open]", { state: "detached" });
    await phoneCtx.close();

    step("log out, log in as bert, read the item");
    await page.click("#account-button");
    await page.click("#logout");
    await page.waitForSelector("#login");
    await page.fill("#login [name=username]", "bert");
    await page.fill("#login [name=password]", "bert's password");
    await page.click("#login button[type=submit]");
    await page.click("#home-spaces");
    await page.click("#spaces-overview a:has-text('Platform')");
    await page.click("a:has-text('PLAT-1')");
    await page.waitForSelector("text=state: done");
    check(await page.$("text=Administration") === null, "bert sees no administration");
    check((await page.textContent(".comment-text")) === "Patched on the staging hosts.", "bert reads the comment");
    check((await page.textContent(".comment .muted")).startsWith("admin · "), "the comment names its author");
    check(await page.$(".comment button:has-text('Edit')") === null, "bert cannot edit admin's comment");
    await page.goto(base + "/#/comments/mentions");
    await page.waitForSelector("#comment-feed li:has-text('@bert please verify') .why-mentions");
    await page.goto(base + "/#/item/PLAT-1");
    check(!(await page.textContent(".comment")).includes("null"), "another's comment shows no stray text");

    step("watching: bert watches the item, admin renames it and mentions bert in a comment, bert is told (ADR-0084)");
    await page.click("#watch[aria-pressed='false'][aria-label='Watch']");
    await page.waitForSelector("#watch[aria-pressed='true'][aria-label='Stop watching']");
    const adminCtx = await browser.newContext();
    const admin = await adminCtx.newPage();
    await admin.goto(base + "/");
    await admin.fill("#login [name=username]", "admin");
    await admin.fill("#login [name=password]", adminPassword);
    await admin.click("#login button[type=submit]");
    await admin.waitForSelector("#nav a");
    const renamed = await admin.evaluate(async () => (await fetch("/api/items/PLAT-1/title", {
      method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ title: "Renamed by admin" }),
    })).status);
    check(renamed === 200, "admin renames the item: " + renamed);
    // A comment names bert: typing "@be" suggests him, and he is told.
    await admin.goto(base + "/#/item/PLAT-1");
    await admin.locator("#add-comment textarea").pressSequentially("Over to @be");
    await admin.click("#add-comment .mention-list button:text-is('@bert')");
    check(await admin.inputValue("#add-comment textarea") === "Over to @bert ", "the suggestion completes the name");
    await admin.locator("#add-comment textarea").pressSequentially("for a check");
    await admin.click("#add-comment button[type=submit]");
    await admin.waitForSelector(".comment-text:has-text('Over to @bert for a check')");
    await adminCtx.close();
    await page.reload();
    await page.waitForSelector("#nav-notifications[aria-label='Notifications (2)'] .count:text-is('2')");
    await page.click("#nav-notifications");
    await page.waitForSelector("#notifications li.unread:has-text('admin mentioned you in a comment on PLAT-1')");
    await page.waitForSelector("#notifications li.unread:has-text('admin renamed PLAT-1 Renamed by admin')");
    await page.waitForSelector("#nav-notifications[aria-label='Notifications'] .count[hidden]", { state: "attached" }); // seen now
    await page.waitForSelector("#watches a:has-text('PLAT-1')");

    step("protected passages: admin protects a name; bert reads it veiled, may not change the text, asks; admin grants; bert reads it (ADR-0088)");
    const bossCtx = await browser.newContext();
    const boss = await bossCtx.newPage();
    boss.on("pageerror", (e) => problems.push("admin's page error: " + e.message));
    await boss.goto(base + "/");
    await boss.fill("#login [name=username]", "admin");
    await boss.fill("#login [name=password]", adminPassword);
    await boss.click("#login button[type=submit]");
    await boss.waitForSelector("#nav a");
    const salaries = await boss.evaluate(async () => (await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ space: "PLAT", type: "ticket", title: "Salaries", properties: { priority: "low" }, body: [{ kind: "paragraph", text: "The salary of Paul Muster is 9000." }] }) })).json()).item.key);
    await boss.goto(base + "/#/item/" + salaries);
    await boss.waitForSelector("#body .ProseMirror p");
    await boss.evaluate(() => {
      const text = document.querySelector("#body .ProseMirror p").firstChild;
      const at = text.textContent.indexOf("Paul Muster");
      const range = document.createRange();
      range.setStart(text, at);
      range.setEnd(text, at + "Paul Muster".length);
      getSelection().removeAllRanges();
      getSelection().addRange(range);
    });
    await boss.click("#protect-selection");
    await boss.waitForSelector(".protect-passage blockquote:text-is('Paul Muster')");
    await boss.click("#protect-save");
    await boss.waitForSelector("#body .pm-secret.secret-readable:text-is('Paul Muster')");
    // Editing the text keeps the passage.
    await boss.goto(base + "/#/item/" + salaries + "?edit");
    await boss.waitForSelector("#body .ProseMirror[contenteditable=true] .pm-secret");
    await boss.click("#body .ProseMirror p");
    await boss.keyboard.press("End");
    await boss.keyboard.type(" Due Friday.");
    await boss.click("#edit-done");
    await boss.waitForSelector("#body.reading .ProseMirror p:has-text('Due Friday.')");
    await boss.waitForSelector("#body .pm-secret.secret-readable:text-is('Paul Muster')");
    // Bert reads it veiled, cannot change the text, and asks.
    await page.goto(base + "/#/item/" + salaries);
    await page.waitForSelector("#secrets .secret-request");
    const veiledText = await page.textContent("#body .ProseMirror");
    check(!veiledText.includes("Paul") && veiledText.includes("▒") && veiledText.includes("Due Friday."), "bert reads the passage veiled: " + veiledText);
    check(await page.$("#edit") === null && await page.$("#protect-selection") === null, "bert cannot change the text");
    // A click on the veiled passage asks for access in a dialog (ADR-0161).
    await page.click("#body .pm-secret.secret-veiled");
    await page.waitForSelector("#access-dialog #access-ask");
    await page.click("#access-ask");
    await page.waitForSelector("#access-dialog #access-sent");
    await page.click("#access-close");
    await page.waitForSelector("#secrets .notice");
    // Admin is told, and grants it.
    await boss.goto(base + "/#/notifications");
    await boss.waitForSelector("#notifications li:has-text('bert asked to read a protected passage of " + salaries + "')");
    // The card links the request's task, where admin grants it (ADR-0162).
    await boss.goto(base + "/#/item/" + salaries);
    await boss.click("#secrets .secret-ask-task .secret-task-link");
    await boss.waitForSelector("#access-request #access-grant");
    await boss.click("#access-grant");
    await boss.waitForSelector("#access-request #access-request-state");
    await boss.goto(base + "/#/item/" + salaries);
    await boss.waitForSelector("#secrets .secret-entry");
    check(await boss.$("#secrets .secret-ask") === null, "the granted request has left the card");
    await page.reload();
    await page.waitForSelector("#body .pm-secret.secret-readable:text-is('Paul Muster')");

    step("protected passages: admin erases the passage for good; it is gone from the text (ADR-0089)");
    await boss.click("#secrets .secret-edit summary");
    await boss.click("#secrets .secret-erase");
    await boss.click("dialog.ask-dialog [data-ask=ok]"); // erasing asks first, in the app's own dialog
    await boss.waitForSelector("#secrets", { state: "detached" });
    await bossCtx.close();
    await page.reload();
    await page.waitForSelector("#body .ProseMirror p:has-text('Due Friday.')");
    const erasedText = await page.textContent("#body .ProseMirror");
    check(!erasedText.includes("Paul") && !erasedText.includes("▒") && await page.$("#body .pm-secret") === null, "the erased passage is gone: " + erasedText);

    step("protected blocks: admin protects a section and a picture; bert sees dark bars, no picture anywhere, asks; admin grants; bert reads them (ADR-0160)");
    const ownerCtx = await browser.newContext();
    const owner = await ownerCtx.newPage();
    owner.on("pageerror", (e) => problems.push("admin's page error: " + e.message));
    await owner.goto(base + "/");
    await owner.fill("#login [name=username]", "admin");
    await owner.fill("#login [name=password]", adminPassword);
    await owner.click("#login button[type=submit]");
    await owner.waitForSelector("#nav a");
    // A page with a section, a picture and open text; the picture is drawn
    // in the browser and uploaded as a file of the page.
    const budget = await owner.evaluate(async () => {
      const made = await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "ticket", title: "Budget 2027", properties: { priority: "low" } }) })).json();
      const canvas = document.createElement("canvas");
      canvas.width = 240; canvas.height = 80;
      const g = canvas.getContext("2d");
      g.fillStyle = "#2f6f9f"; g.fillRect(0, 0, 240, 80);
      g.fillStyle = "#ffffff"; g.font = "20px sans-serif"; g.fillText("Salary plan", 60, 48);
      const png = await new Promise((done) => canvas.toBlob(done, "image/png"));
      const up = await (await fetch(`/api/items/${made.item.id}/attachments?name=salary-plan.png`, { method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: png })).json();
      const body = { blocks: [
        { kind: "heading", level: 1, text: "Salaries" }, { kind: "paragraph", text: "Paul Muster earns 9000 a month." },
        { kind: "heading", level: 1, text: "Plan" }, { kind: "image", ref: up.attachment.id, text: "The salary plan" },
        { kind: "heading", level: 1, text: "Office" }, { kind: "paragraph", text: "The office opens at eight." }] };
      const put = await fetch(`/api/items/${made.item.id}/body`, { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
      return { key: made.item.key, id: made.item.id, pic: up.attachment.id, put: put.status };
    });
    check(budget.put === 200, "the page with a picture is written: " + budget.put);
    await owner.goto(base + "/#/item/" + budget.key);
    await owner.waitForSelector("#body .ProseMirror h2:text-is('Salaries')");
    // A click in the heading offers the block and its section.
    await owner.click("#body .ProseMirror h2:text-is('Salaries')");
    await owner.click("#protect-selection");
    await owner.waitForSelector(".protect-passage .protect-choices");
    await owner.click(".protect-passage .protect-choices label:has-text('Protect this section (2 blocks)') input");
    await owner.waitForSelector(".protect-passage .protect-blocks li:has-text('Paul Muster earns 9000')");
    await owner.click("#protect-save");
    await owner.waitForSelector("#body .ProseMirror .pm-block-secret >> text=Paul Muster earns 9000");
    await owner.waitForSelector("#secrets li.secret-entry:has-text('Protected blocks 1')");
    // A click on the picture protects that block, and its file.
    await owner.click("#body .ProseMirror figure.pm-image");
    await owner.click("#protect-selection");
    await owner.waitForSelector(".protect-passage h2:text-is('Protect this block')");
    await owner.waitForSelector(".protect-passage .protect-blocks li:text-is('Picture: The salary plan')");
    await owner.click("#protect-save");
    await owner.waitForSelector("#secrets li.secret-entry:has-text('Protected blocks 2')");
    await owner.waitForSelector("#body .ProseMirror .pm-block-secret figure.pm-image img, #body .ProseMirror figure.pm-image.pm-block-secret img");
    check(await owner.locator("#body .ProseMirror .pm-block-secret").count() === 3, "admin reads the three protected blocks marked");
    if (process.env.PROTECT_OWNER_PNG) await owner.screenshot({ path: process.env.PROTECT_OWNER_PNG, fullPage: true });
    // Bert reads the page: two dark bars, the open text, nothing else.
    await page.goto(base + "/#/item/" + budget.key);
    await page.waitForSelector("#body .ProseMirror h2:text-is('Office')");
    await page.waitForSelector("#body .pm-veiled .secret-request-block");
    check(await page.locator("#body .pm-veiled").count() === 2, "bert sees one bar per protection");
    const veiledBody = await page.textContent("#body .ProseMirror");
    check(!veiledBody.includes("Paul") && !veiledBody.includes("Salaries") && !veiledBody.includes("salary plan") && veiledBody.includes("The office opens at eight.") && veiledBody.includes("Plan"),
      "bert reads the blocks veiled: " + veiledBody);
    check(await page.$("#body img") === null && await page.$("#edit") === null && await page.$("#protect-selection") === null, "bert sees no picture and cannot change the text");
    if (process.env.PROTECT_VEILED_PNG) await page.screenshot({ path: process.env.PROTECT_VEILED_PNG, fullPage: true });
    // Fetched with bert's session from the test, so the expected 404 is no
    // error in the page's console.
    const fileStatus = (await page.request.get(`${base}/api/items/${budget.id}/attachments/${budget.pic}`)).status();
    check(fileStatus === 404, "bert cannot fetch the picture: " + fileStatus);
    const inAlbum = await page.evaluate(async (b) => JSON.stringify(await (await fetch("/api/album?limit=200")).json()).includes(b.pic), budget);
    check(!inAlbum, "the album does not list the picture to bert");
    await page.goto(base + "/#/album");
    // The album has drawn its first page when it says how many it holds.
    await page.waitForFunction(() => (document.querySelector("#album [role=status]")?.textContent || "") !== "");
    check(await page.$(`img[src*="${budget.pic}"]`) === null && !(await page.textContent("#album")).includes("salary-plan"), "the album shows bert no protected picture");
    const onMap = await page.evaluate(async (b) => JSON.stringify(await (await fetch("/api/spaces/PLAT/starmap")).json()).includes(b.pic), budget);
    check(!onMap, "the starmap shows bert no protected picture");
    // He asks for both, from each bar, in the dialog it opens (ADR-0161).
    await page.goto(base + "/#/item/" + budget.key);
    for (const waiting of [1, 2]) {
      await page.click("#body .pm-veiled .secret-request-block:not(.secret-waiting) >> nth=0");
      await page.click("#access-dialog #access-ask");
      await page.waitForSelector("#access-dialog #access-sent");
      await page.click("#access-close");
      await page.waitForFunction((n) => document.querySelectorAll("#body .pm-veiled .secret-request-block.secret-waiting").length === n, waiting);
    }
    // Admin grants both; the page is read again, as its address is the same.
    // Each request is a task the card links; admin grants each there (ADR-0162).
    for (const left of [1, 0]) {
      await owner.goto(base + "/#/item/" + budget.key);
      await owner.reload();
      await owner.waitForSelector("#secrets .secret-ask-task .secret-task-link");
      await owner.click("#secrets .secret-ask-task .secret-task-link >> nth=0");
      await owner.waitForSelector("#access-request #access-grant");
      await owner.click("#access-grant");
      await owner.waitForSelector("#access-request #access-request-state");
      await owner.goto(base + "/#/item/" + budget.key);
      await owner.waitForFunction((n) => document.querySelectorAll("#secrets .secret-ask-task").length === n, left);
    }
    await ownerCtx.close();
    await page.reload();
    await page.waitForSelector("#body .ProseMirror .pm-block-secret >> text=Paul Muster earns 9000");
    await page.waitForSelector("#body .ProseMirror figure.pm-image img");
    check(await page.$("#body .pm-veiled") === null, "granted, bert reads every block");
    const granted = (await page.request.get(`${base}/api/items/${budget.id}/attachments/${budget.pic}`)).status();
    check(granted === 200, "granted, bert fetches the picture: " + granted);

    step("access requests: bert, who only reads a room, clicks a veiled block and one in an embed and asks; each request is a task for the page's owner, found under Planning; admin grants one on its task and closes the other; bert reads the granted one (ADR-0161, ADR-0162)");
    const deciderCtx = await browser.newContext();
    const decider = await deciderCtx.newPage();
    decider.on("pageerror", (e) => problems.push("admin's page error: " + e.message));
    await decider.goto(base + "/");
    await decider.fill("#login [name=username]", "admin");
    await decider.fill("#login [name=password]", adminPassword);
    await decider.click("#login button[type=submit]");
    await decider.waitForSelector("#nav a");
    const bertId = await page.evaluate(async () => (await (await fetch("/api/me")).json()).user.id);
    const vault = await decider.evaluate(async (bert) => {
      const call = async (method, url, body) => {
        const r = await fetch(url, { method, headers: { "Content-Type": "application/json" }, body: body === undefined ? undefined : JSON.stringify(body) });
        if (!r.ok) throw new Error(`${method} ${url}: ${r.status} ${await r.text()}`);
        return r.status === 204 ? {} : r.json();
      };
      await call("POST", "/api/spaces", { key: "VAULT", name: "Vault" });
      await call("PUT", `/api/spaces/VAULT/roles/${bert}`, { role: "viewer" });
      const me = (await call("GET", "/api/me")).user.id;
      // The page type gains the ready-made owner field, if it lacks it.
      const pageType = (await call("GET", "/api/types")).types.find((ty) => ty.name === "page");
      if (!pageType.fields.some((f) => f.name === "owner")) {
        await call("POST", "/api/types", { ...pageType, version: undefined, fields: [...pageType.fields, { name: "owner", kind: "user" }] });
      }
      const edit = (await call("POST", "/api/items", { space: "VAULT", type: "page", title: "Editortest", properties: { owner: me }, body: [
        { kind: "paragraph", text: "Open notes." }, { kind: "heading", level: 2, text: "Door code" }, { kind: "paragraph", text: "The code is 4711." },
        { kind: "paragraph", text: "The safe opens with 0815." }] })).item;
      const first = (await call("POST", `/api/items/${edit.id}/secrets`, { fromBlock: 1, toBlock: 2 })).item.secrets[0].id;
      const second = (await call("POST", `/api/items/${edit.id}/secrets`, { fromBlock: 3, toBlock: 3 })).item.secrets[1].id;
      const host = (await call("POST", "/api/items", { space: "VAULT", type: "page", title: "Overview", body: [
        { kind: "paragraph", text: "The editor test, embedded:" }, { kind: "embed", ref: edit.id }] })).item;
      return { key: edit.key, host: host.key, first, second };
    }, bertId);
    // Admin, the page's owner, reads German: the tasks made for him are
    // worded so (ADR-0162).
    await decider.evaluate(async () => fetch("/api/me/language", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ language: "de" }) }));
    // Bert reads the page in German: a click on the dark bar opens the
    // dialog that says what is protected and who decides.
    await page.evaluate(async () => fetch("/api/me/language", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ language: "de" }) }));
    await page.goto(base + "/#/item/" + vault.key);
    await page.reload();
    await page.waitForSelector(`#body .pm-veiled[data-secret="${vault.first}"] .pm-veiled-bar`);
    check(!(await page.textContent("#body .ProseMirror")).includes("4711"), "bert does not read the protected section");
    await page.click(`#body .pm-veiled[data-secret="${vault.first}"] .pm-veiled-bar`);
    await page.waitForSelector("#access-dialog #access-ask");
    check((await page.textContent("#access-deciders")).includes("admin") && (await page.textContent("#access-dialog")).includes("Editortest"),
      "the dialog names the page and who decides: " + await page.textContent("#access-dialog"));
    if (process.env.REQUEST_DIALOG_PNG) await page.screenshot({ path: process.env.REQUEST_DIALOG_PNG });
    await page.click("#access-ask");
    await page.waitForSelector("#access-dialog #access-sent");
    await page.click("#access-close");
    await page.waitForSelector(`#body .pm-veiled[data-secret="${vault.first}"] .secret-request-block.secret-waiting`);
    // Asked again, the dialog says since when it waits.
    await page.click(`#body .pm-veiled[data-secret="${vault.first}"] .secret-request-block`);
    await page.waitForSelector("#access-dialog #access-pending");
    check(await page.$("#access-dialog #access-ask") === null, "a request already made is not made again");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#access-dialog", { state: "detached" });
    // Inside the embed on another page, the other protection is asked
    // for, by keyboard, at the embedded item.
    await page.goto(base + "/#/item/" + vault.host);
    await page.waitForSelector(`#body .pm-embed-content .pm-veiled[data-secret="${vault.second}"] .secret-request-block:not(.secret-waiting)`);
    await page.focus(`#body .pm-embed-content .pm-veiled[data-secret="${vault.second}"] .secret-request-block`);
    await page.keyboard.press("Enter");
    await page.waitForSelector("#access-dialog #access-ask");
    await page.click("#access-ask");
    await page.waitForSelector("#access-dialog #access-sent");
    await page.click("#access-close");
    await page.waitForSelector(`#body .pm-embed-content .pm-veiled[data-secret="${vault.second}"] .secret-request-block.secret-waiting`);
    // Each request is a task in VAULT below the page, for its owner, admin
    // (ADR-0162): admin finds them under Planning, assigned to him, labelled.
    await decider.goto(base + "/#/planning/mine");
    await decider.reload();
    await decider.waitForFunction(() => document.querySelectorAll("#tasks tbody tr:has(a[href*='VAULT-'])").length === 2);
    const taskRow = await decider.textContent("#tasks tbody tr:has-text('Editortest') >> nth=0");
    check(taskRow.includes("access-request") && taskRow.includes("Freigabe-Anfrage: bert") && !taskRow.includes("4711"),
      "the task is in admin's list, labelled, worded in his language, without the content: " + taskRow);
    // The page's card links the tasks; it holds no buttons.
    await decider.goto(base + "/#/item/" + vault.key);
    await decider.waitForSelector(`#secrets li[data-secret="${vault.first}"] .secret-ask-task .secret-task-link`);
    check(await decider.$("#secrets .secret-grant") === null && (await decider.textContent(`#secrets li[data-secret="${vault.first}"] .secret-ask-task`)).includes("bert"),
      "the card names who asked and links the task, without buttons: " + await decider.textContent("#secrets"));
    if (process.env.PAGE_CARD_PNG) await decider.locator("#secrets").screenshot({ path: process.env.PAGE_CARD_PNG });
    // Admin opens the task of the section and grants it there.
    await decider.click(`#secrets li[data-secret="${vault.first}"] .secret-task-link`);
    await decider.waitForSelector("#access-request #access-grant");
    check((await decider.textContent("#access-request")).includes("bert") && !(await decider.textContent("main")).includes("4711"),
      "the task says who asks, not the content: " + await decider.textContent("#access-request"));
    await decider.setViewportSize({ width: 1280, height: 1000 });
    if (process.env.TASK_PAGE_PNG) await decider.screenshot({ path: process.env.TASK_PAGE_PNG });
    const firstTask = decider.url();
    await decider.click("#access-grant");
    await decider.waitForSelector("#access-request #access-request-state");
    const done = await decider.evaluate(async (u) => {
      const key = decodeURIComponent(u.split("#/item/")[1]);
      const [{ item }, { comments }] = await Promise.all([(await fetch("/api/items/" + key)).json(), (await fetch(`/api/items/${key}/comments`)).json()]);
      return item.state + " / " + comments.map((c) => c.text).join(" ");
    }, firstTask);
    check(done === "closed / Freigegeben von admin.", "granted, the task is finished by its workflow and says so: " + done);
    // The other task, of the block in the embed, admin closes without
    // deciding: the request is declined.
    await decider.goto(base + "/#/item/" + vault.key);
    await decider.click(`#secrets li[data-secret="${vault.second}"] .secret-task-link`);
    await decider.waitForSelector("#access-request #access-grant");
    const second = decodeURIComponent(decider.url().split("#/item/")[1]);
    await decider.evaluate(async (k) => fetch(`/api/items/${k}/transitions`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name: "close" }) }), second);
    await decider.reload();
    await decider.waitForSelector("#access-request #access-request-state");
    await decider.evaluate(async () => fetch("/api/me/language", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ language: "" }) }));
    await deciderCtx.close();
    // Bert reads the granted section; the declined block stays veiled and
    // may be asked for again.
    await page.goto(base + "/#/item/" + vault.key);
    await page.waitForSelector("#body .ProseMirror .pm-block-secret >> text=The code is 4711.");
    await page.waitForSelector(`#body .pm-veiled[data-secret="${vault.second}"] .secret-request-block:not(.secret-waiting)`);
    const told = await page.evaluate(async () => (await (await fetch("/api/notifications")).json()).notifications.map((n) => n.kind));
    check(told.includes("SecretGranted") && told.includes("SecretDeclined"), "bert is told both answers: " + told.join(", "));
    await page.evaluate(async () => fetch("/api/me/language", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ language: "" }) }));
    await page.reload();

    step("editing: Done stores the text at once, also when the server learns late that the editor was left (ADR-0010)");
    const quick = await page.evaluate(async () => (await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ space: "PLAT", type: "task", title: "Quick edit", properties: { priority: "low" }, body: [{ kind: "paragraph", text: "Typed and left at once." }] }) })).json()).item.key);
    const quickCtx = await browser.newContext({ storageState: await page.context().storageState() });
    const quickPage = await quickCtx.newPage();
    quickPage.on("pageerror", (e) => problems.push("bert's second page error: " + e.message));
    await quickPage.goto(base + "/#/item/" + quick + "?edit");
    await quickPage.waitForSelector("#body .ProseMirror[contenteditable=true] p");
    // The editor's stream stays open while Done closes it, as when the
    // close reaches the server only after the page has been read again.
    await quickPage.evaluate(() => { EventSource.prototype.close = () => {}; });
    await quickPage.click("#body .ProseMirror p");
    await quickPage.keyboard.press("End");
    await quickPage.keyboard.type(" Stored.");
    await quickPage.click("#edit-done");
    await quickPage.waitForSelector("#body.reading .ProseMirror p:has-text('Stored.')");
    await quickCtx.close();

    step("whiteboard: bert and admin work on one drawing at once: a note, an agent's notes, a vote with its result as a comment, the timer, a comment on an element, a presentation, a picture and a laser pointer both see, a checkpoint, and the drawing opened alone only once nobody is on it (ADR-0169, ADR-0170, ADR-0171, ADR-0172)");
    const retro = await page.evaluate(async () => (await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ space: "PLAT", type: "task", title: "Retro", properties: { priority: "low" } }) })).json()).item.key);
    await page.goto(base + "/#/item/" + retro);
    await page.click("#new-whiteboard");
    await page.waitForSelector("#whiteboard-frame");
    const boardURL = page.url();
    const boardFile = boardURL.split("/").pop();
    const board = page.frameLocator("#whiteboard-frame");
    await board.locator("body[data-live=on][data-state=open][data-keeper=true] .excalidraw canvas").first().waitFor();
    // A note opens for writing at once.
    await board.locator("#wb-note").click();
    await board.locator("textarea.excalidraw-wysiwyg").waitFor();
    await page.keyboard.type("Keep the daily");
    await page.keyboard.press("Escape");
    const boardView = async () => (await (await page.request.get(base + `/api/items/${retro}/whiteboards/${boardFile}`)).json());
    let noteSeen = null;
    for (let i = 0; i < 50 && !noteSeen; i++) {
      noteSeen = (await boardView()).elements.find((e) => e.kind === "note" && e.text === "Keep the daily");
      if (!noteSeen) await page.waitForTimeout(100);
    }
    check(noteSeen, "the note and its text reach the server");
    // admin joins; an agent writes a frame and a note through the API.
    const boardCtx = await browser.newContext();
    check((await boardCtx.request.post(base + "/api/login", { data: { username: "admin", password: adminPassword } })).ok(), "admin signs in beside bert");
    const boardAdmin = await boardCtx.newPage();
    boardAdmin.on("pageerror", (e) => problems.push("admin's whiteboard error: " + e.message));
    boardAdmin.on("dialog", async (d) => { problems.push("admin's dialog: " + d.message()); await d.dismiss(); });
    await watchDialogs(boardAdmin, (message) => { problems.push("admin's dialog: " + message); return false; });
    await boardAdmin.goto(boardURL);
    const boardOther = boardAdmin.frameLocator("#whiteboard-frame");
    await boardOther.locator("body[data-live=on][data-state=open][data-elements='2']").waitFor();
    await board.locator("#wb-people .wb-face:nth-child(2)").waitFor();
    check((await page.request.post(base + `/api/items/${retro}/whiteboards/${boardFile}/changes`, { data: { changes: [
      { op: "frame", text: "Ideas", x: -600, y: -400, width: 1600, height: 1000 }, { op: "note", text: "From the assistant", colour: "blue", x: 400, y: 200 }] } })).ok(), "an agent changes the whiteboard");
    await boardOther.locator("body[data-elements='5']").waitFor();
    await board.locator("#wb-people .wb-face.agent").waitFor();
    // A vote: admin casts twice, bert ends it; the result is a comment.
    await board.locator("#wb-vote").click();
    await board.locator("#wb-vote-form input[name=title]").fill("What first?");
    await board.locator("#wb-vote-form button[type=submit]").click();
    await boardOther.locator("#wb-vote.on").waitFor();
    await boardOther.locator(".wb-cast").first().click();
    await boardOther.locator(".wb-badge b:has-text('1')").first().waitFor();
    await boardOther.locator(".wb-cast").first().click();
    await board.locator("#wb-panel-vote:has-text('1 person has voted')").waitFor();
    await board.locator("#wb-vote-end").click();
    await board.locator("#wb-results li").first().waitFor();
    await boardOther.locator(".wb-vote-badge.result").first().waitFor();
    let voteComment = null;
    for (let i = 0; i < 50 && !voteComment; i++) {
      voteComment = (await (await page.request.get(base + `/api/items/${retro}/comments`)).json()).comments.find((c) => c.text.startsWith("Result of the vote"));
      if (!voteComment) await page.waitForTimeout(100);
    }
    check(voteComment && /What first\?/.test(voteComment.text), "the vote's result is a comment: " + (voteComment && voteComment.text));
    // The timer runs for everyone.
    await board.locator("#wb-timer").click();
    await board.locator("#wb-timer-form button[type=submit]").click();
    await boardOther.locator(".wb-clock").first().waitFor();
    check(/^[45]:\d\d$/.test(await boardOther.locator(".wb-clock").first().textContent()), "admin sees the time left");
    // A comment on the note bert selects.
    const boardBox = await page.locator("#whiteboard-frame").boundingBox();
    await board.locator("#wb-comments").click();
    await page.mouse.click(boardBox.x + boardBox.width / 2, boardBox.y + boardBox.height / 2);
    await board.locator("#wb-comment-form textarea").fill("Why daily?");
    await board.locator("#wb-comment-form button[type=submit]").click();
    await boardOther.locator(".wb-comment-badge").first().waitFor();
    // A presentation: admin follows bert through the frames.
    await board.locator("#wb-present").click();
    await boardOther.locator("#wb-banner").waitFor();
    check((await board.locator("#wb-slide").textContent()) === "Frame 1 of 1", "bert presents the frame");
    await board.locator("#wb-stop").click();
    await boardOther.locator("#wb-banner").waitFor({ state: "detached" });
    // A picture bert drops in is drawn on admin's canvas too, and admin
    // sees the trail of bert's laser pointer.
    const boardFrameOf = (p) => p.frames().find((f) => f.url().endsWith("/draw"));
    await boardFrameOf(page).evaluate(async () => {
      const c = document.createElement("canvas");
      c.width = c.height = 120;
      const g = c.getContext("2d");
      g.fillStyle = "#ff0000";
      g.fillRect(0, 0, 120, 120);
      const blob = await new Promise((resolve) => c.toBlob(resolve, "image/png"));
      const dt = new DataTransfer();
      dt.items.add(new File([blob], "red.png", { type: "image/png" }));
      const target = document.querySelector("canvas.excalidraw__canvas.interactive");
      const r = target.getBoundingClientRect();
      for (const type of ["dragenter", "dragover", "drop"]) {
        target.dispatchEvent(new DragEvent(type, { bubbles: true, cancelable: true, dataTransfer: dt, clientX: r.left + r.width / 2, clientY: r.top + r.height / 2 }));
      }
    });
    await boardOther.locator("body[data-elements='6']").waitFor();
    const redOn = (p) => boardFrameOf(p).evaluate(() => {
      const c = document.querySelector("canvas.excalidraw__canvas.static");
      const d = c.getContext("2d").getImageData(0, 0, c.width, c.height).data;
      let n = 0;
      for (let i = 0; i < d.length; i += 4) if (d[i] > 200 && d[i + 1] < 60 && d[i + 2] < 60) n++;
      return n;
    });
    let red = 0;
    for (let i = 0; i < 50 && red < 400; i++) {
      red = await redOn(boardAdmin);
      if (red < 400) await boardAdmin.waitForTimeout(100);
    }
    check(red >= 400, "admin sees the picture bert dropped in: " + red + " red pixels");
    const laserAt = { x: boardBox.x + boardBox.width * 0.25, y: boardBox.y + boardBox.height * 0.75 };
    await page.mouse.click(laserAt.x, laserAt.y);
    await page.keyboard.press("k");
    await page.mouse.down();
    let trail = 0;
    for (let i = 0; i < 25 && trail < 50; i++) {
      await page.mouse.move(laserAt.x + i * 12, laserAt.y - i * 4);
      await page.waitForTimeout(40);
      trail = await boardFrameOf(boardAdmin).evaluate(() => Math.max(0, ...[...document.querySelectorAll(".SVGLayer path")].map((p) => (p.getAttribute("d") || "").length)));
    }
    await page.mouse.up();
    check(trail >= 50, "admin sees the trail of bert's laser pointer");
    // A checkpoint: the keeper draws, the server writes its scene; the
    // drawing editor opens the new version with every element.
    await board.locator("#wb-save").click();
    // The version the text shows carries the scene the server held.
    const shownScene = async () => {
      const body = (await (await page.request.get(base + "/api/items/" + retro)).json()).item.body;
      const ref = body.filter((b) => b.kind === "image").pop().ref;
      const png = await (await page.request.get(base + `/api/items/${retro}/attachments/${ref}`)).body();
      for (let at = 8; at + 12 <= png.length;) {
        const len = png.readUInt32BE(at), kind = png.toString("latin1", at + 4, at + 8), data = png.subarray(at + 8, at + 8 + len);
        const key = "application/vnd.excalidraw+json\0";
        if (kind === "tEXt" && data.toString("latin1", 0, key.length) === key) {
          const env = JSON.parse(data.toString("latin1", key.length));
          const raw = Buffer.from(env.encoded, "latin1");
          return { ref, elements: JSON.parse((env.compressed ? require("zlib").inflateSync(raw) : raw).toString("utf8")).elements };
        }
        at += 12 + len;
      }
      return { ref, elements: [] };
    };
    let checkpoint = null;
    for (let i = 0; i < 100 && !(checkpoint && checkpoint.ref !== boardFile && checkpoint.elements.length === 6); i++) {
      checkpoint = await shownScene();
      if (checkpoint.elements.length !== 6) await page.waitForTimeout(200);
    }
    check(checkpoint.ref !== boardFile && checkpoint.elements.length === 6, "the text shows a checkpoint with every element: " + checkpoint.elements.length);
    check(checkpoint.elements.some((e) => e.type === "text" && (e.originalText || e.text) === "Keep the daily"), "the note's text is in the checkpoint");
    // bert leaves while admin stays: the page offers to join, not to edit
    // alone, and the server takes no version from the drawing editor.
    await page.goto(base + "/#/item/" + retro);
    await page.waitForSelector("#comments .comment-element a");
    check(await page.locator("#attachments li:has-text('.drawing.png')").count() === 2, "the checkpoint is a new version of the drawing");
    await page.waitForSelector("#body.reading .pm-drawing-open a.pm-whiteboard");
    await page.waitForFunction(() => document.querySelector(".pm-drawing-open a.pm-whiteboard").textContent.startsWith("Join the whiteboard"));
    check(await page.locator(".pm-drawing-open a.pm-draw-alone").count() === 0, "no editing alone while admin is on the whiteboard");
    const retroItem = (await (await page.request.get(base + "/api/items/" + retro)).json()).item;
    const shownPicture = await (await page.request.get(base + `/api/items/${retro}/attachments/${checkpoint.ref}`)).body();
    const saveAlone = await page.request.post(base + `/api/items/${retro}/attachments?name=Board.drawing.png&sourceItem=${retroItem.id}&sourceAttachment=${checkpoint.ref}`,
      { headers: { "Content-Type": "application/octet-stream" }, data: shownPicture });
    check(saveAlone.status() === 409, "the drawing editor cannot save a version while admin is on the whiteboard: " + saveAlone.status());
    // Once admin left too (the agent does not count), the drawing opens
    // alone in the drawing editor, with every element of the checkpoint.
    await boardCtx.close();
    for (let i = 0; i < 20 && !(await page.locator(".pm-drawing-open a.pm-draw-alone").count()); i++) {
      await page.waitForTimeout(300);
      await page.goto(base + "/#/whiteboards");
      await page.goto(base + "/#/item/" + retro);
      await page.waitForSelector("#body.reading .pm-drawing-open a.pm-whiteboard");
    }
    await page.click(".pm-drawing-open a.pm-draw-alone");
    await page.frameLocator("dialog.drawing iframe").locator("body[data-state=open][data-elements='6']").waitFor();
    check(!page.url().includes("draw="), "the address forgets the drawing it opened");
    await page.click("dialog.drawing button:has-text('Cancel')");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading");

    step("views: a type's items as a table, a gallery and a list, grouped, sorted and changed in place (ADR-0203)");
    const viewAPI = async (method, path, data) => {
      const r = await page.request.fetch(base + path, { method, data });
      check(r.ok(), `${method} ${path}: ${r.status()} ${await r.text()}`);
      return r.status() === 204 ? null : r.json();
    };
    // The steps before leave another person signed in; the administrator
    // makes the room and its type.
    check((await page.request.post(base + "/api/login", { data: { username: "admin", password: adminPassword } })).ok(), "admin signs in again");
    await viewAPI("POST", "/api/spaces", { key: "VIEWS", name: "Views" });
    await viewAPI("POST", "/api/types", { name: "story", body: true, fields: [{ name: "size", kind: "enum", values: ["S", "M", "L"] }, { name: "points", kind: "number" }],
      workflow: { initial: "todo", states: ["todo", "doing", "done"], transitions: [{ name: "begin", from: ["todo"], to: "doing" }, { name: "close", from: ["todo", "doing"], to: "done" }] } });
    const story = async (title, size, points, labels) => {
      const { item } = await viewAPI("POST", "/api/items", { space: "VIEWS", type: "story", title, properties: { size, points } });
      if (labels) await viewAPI("PUT", `/api/items/${item.id}/labels`, { labels });
      return item;
    };
    const signIn = await story("Sign in", "S", 3, ["first-week"]);
    const profile = await story("Profile", "L", 8, ["first-week"]);
    const billing = await story("Billing", "M", 5);
    await page.goto(base + "/#/space/VIEWS");
    await page.click("#space-view");
    await page.waitForSelector("#view .iv-table");
    await page.selectOption("#view-type", "story");
    await page.waitForSelector("#view .iv-table th[data-col='field:size']");
    check(await page.locator("#view .iv-table tbody tr").count() === 3, "the view shows the room's three stories");
    await page.selectOption("#view-group", "field:size");
    await page.waitForSelector("#view details.iv-group[data-group=S] summary:has-text('1 item')");
    check((await page.$$eval("#view details.iv-group", (els) => els.map((e) => e.dataset.group))).join() === "S,M,L", "groups follow the enum's values");
    await page.click("#view details.iv-group[data-group=S] summary");
    check(!(await page.$eval("#view details.iv-group[data-group=S]", (d) => d.open)), "a group folds");
    await page.selectOption("#view-group", "");
    await page.waitForSelector("#view .iv-table:not(details .iv-table)");
    await page.click("#view th[data-col='field:points'] button");
    await page.waitForFunction(() => location.hash.includes("sort=field%3Apoints"));
    await page.click("#view th[data-col='field:points'] button");
    await page.waitForFunction(() => location.hash.includes("sort=-field%3Apoints"));
    await page.waitForSelector("#view th[data-col='field:points'][aria-sort=descending]");
    check((await page.$$eval("#view .iv-table tbody tr", (rows) => rows.map((r) => r.dataset.key))).join() === [profile.key, billing.key, signIn.key].join(),
      "a heading sorts by its column, a second click the other way");
    const pointsCell = `#view tr[data-key='${billing.key}'] td[data-col='field:points']`;
    await page.hover(pointsCell);
    await page.click(pointsCell + " .iv-edit");
    await page.fill(pointsCell + " input", "13");
    await page.press(pointsCell + " input", "Tab");
    await page.waitForSelector(pointsCell + ":has-text('13')");
    check((await viewAPI("GET", "/api/items/" + billing.id)).item.properties.points === 13, "a cell changed in place is saved as a change of the field");
    const stateCell = `#view tr[data-key='${signIn.key}'] td[data-col='state']`;
    await page.hover(stateCell);
    await page.click(stateCell + " .iv-edit");
    await page.selectOption(stateCell + " select", "begin");
    await page.waitForSelector(stateCell + " .chip:text-is('doing')");
    await page.click("#view-layout-gallery");
    await page.waitForSelector("#view .iv-gallery .iv-card");
    check(await page.locator("#view .iv-card").count() === 3, "the gallery shows a card per story");
    const cardTops = await page.locator("#view .iv-card").evaluateAll((cards) => cards.map((c) => Math.round(c.getBoundingClientRect().top)));
    check(new Set(cardTops).size < cardTops.length, "the gallery sets its cards side by side where the width allows: " + JSON.stringify(cardTops));
    const titleField = `#view .iv-card[data-key='${billing.key}'] .iv-field[data-col=title]`;
    await page.hover(titleField);
    await page.click(titleField + " .iv-edit");
    await page.fill(titleField + " input", "Billing and invoices");
    await page.press(titleField + " input", "Tab");
    await page.waitForSelector(`#view .iv-card[data-key='${billing.key}'] .iv-title:text-is('Billing and invoices')`);
    await page.click("#view-layout-list");
    await page.waitForSelector("#view .iv-list .iv-row");
    check(page.url().includes("layout=list"), "the address keeps the layout");
    // A query with a mistake is refused, saying where.
    expectedConsole = /status of 400/;
    await page.fill("#view-query", "points >");
    await page.click("#view-query-apply");
    await page.waitForSelector("#view-error");
    expectedConsole = null;

    step("views: a view placed in a text shows the items each reader may read (ADR-0203)");
    const { item: overview } = await viewAPI("POST", "/api/items", { space: "VIEWS", type: "story", title: "Overview", properties: {} });
    await page.goto(base + `/#/item/${overview.key}?edit`);
    await page.waitForSelector("#body .ProseMirror[contenteditable=true]");
    await page.selectOption("select[aria-label='Insert…']", "itemview");
    await page.waitForSelector("#view-dialog");
    await page.selectOption("#view-pick-type", "story");
    await page.click("#view-pick-layout-gallery");
    await page.selectOption("#view-pick-group", "state");
    await page.click("#view-dialog-ok");
    await page.waitForSelector("#body .pm-itemview .iv-gallery .iv-card");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-itemview details.iv-group[data-group=doing] .iv-card");
    const todoTops = await page.locator("#body.reading .pm-itemview details.iv-group[data-group=todo] .iv-card").evaluateAll((cards) => cards.map((c) => Math.round(c.getBoundingClientRect().top)));
    check(todoTops.length >= 2 && new Set(todoTops).size < todoTops.length, "a gallery in a text sets its cards side by side where the column allows: " + JSON.stringify(todoTops));
    const viewBlock = (await viewAPI("GET", "/api/items/" + overview.id)).item.body.find((b) => b.kind === "view");
    check(viewBlock && viewBlock.layout === "gallery" && viewBlock.itemType === "story" && viewBlock.group === "state", "the text keeps what the view shows: " + JSON.stringify(viewBlock));

    step("starmaps in a text: narrowed at first as the block says, the filters the reader's, a click opens the item (ADR-0252)");
    const { item: chart } = await viewAPI("POST", "/api/items", { space: "VIEWS", type: "story", title: "Chart", properties: {} });
    await page.goto(base + `/#/item/${chart.key}?edit`);
    await page.waitForSelector("#body .ProseMirror[contenteditable=true]");
    await page.selectOption("select[aria-label='Insert…']", "starmap");
    await page.waitForSelector("#starmap-dialog");
    await page.fill("#starmap-pick-label", "First week");
    // What is ticked shows, as in the map's own filters: every type and kind at first.
    check(await page.locator("#starmap-pick-types input:not(:checked), #starmap-pick-kinds input:not(:checked)").count() === 0
      && await page.locator("#starmap-pick-types input:checked").count() > 0, "the dialog ticks every type and kind at first");
    await page.uncheck("#starmap-pick-kinds [data-show=label] input");
    await page.click("#starmap-dialog-ok");
    await page.waitForSelector("#body .pm-starmap .starmap-canvas .star-node:not([hidden])");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-starmap .starmap-canvas .star-node:not([hidden])");
    const chartBlock = (await viewAPI("GET", "/api/items/" + chart.id)).item.body.find((b) => b.kind === "starmap");
    check(chartBlock && chartBlock.label === "first-week" && chartBlock.hideKinds?.join() === "label" && !chartBlock.space, "the text keeps how the map is narrowed, the label as stored: " + JSON.stringify(chartBlock));
    const charted = await page.$$eval("#body .pm-starmap .starmap-canvas .star-node:not([hidden])", (els) => els.map((el) => el.dataset.key).sort());
    check(charted.join() === [signIn.key, profile.key].sort().join(), "the map shows the items carrying the label and leaves the label's star out: " + charted);
    check(/^starmap-\d+-canvas$/.test(await page.getAttribute("#body .pm-starmap .starmap-canvas", "id")), "a map in a text has ids of its own");
    // The reader switches the labels on; nothing is kept.
    await page.click("#body .pm-starmap .starmap-more-filters summary");
    await page.check("#body .pm-starmap [data-filter=label] input");
    await page.waitForSelector("#body .pm-starmap .starmap-canvas .star-node.kind-label:not([hidden])");
    await page.click(`#body .pm-starmap .starmap-canvas .star-node[data-key='${signIn.key}']`, { force: true });
    await page.waitForFunction((key) => location.hash === "#/item/" + key, signIn.key);

    step("search fields in a text: narrowed to a page and the pages below it, the scope the reader's, a click opens the hit (ADR-0264)");
    const zephyr = async (title, parent) => (await viewAPI("POST", "/api/items", { space: "VIEWS", type: "story", title, properties: {}, ...(parent ? { parent } : {}) })).item;
    const zHandbook = await zephyr("Handbook zephyr");
    const zChapter = await zephyr("Chapter zephyr", zHandbook.id);
    await zephyr("Section zephyr", zChapter.id);
    await zephyr("Elsewhere zephyr");
    const { item: finder } = await viewAPI("POST", "/api/items", { space: "VIEWS", type: "story", title: "Finder", properties: {} });
    await page.goto(base + `/#/item/${finder.key}?edit`);
    await page.waitForSelector("#body .ProseMirror[contenteditable=true]");
    await page.selectOption("select[aria-label='Insert…']", "search");
    await page.waitForSelector("#searchblock-dialog");
    check(await page.inputValue("#searchblock-pick-scope") === "" && await page.isVisible("#searchblock-pick-space") && !(await page.isVisible("#searchblock-pick-page")),
      "the dialog starts with the room, which names no page");
    await page.selectOption("#searchblock-pick-scope", "tree");
    check(await page.isVisible("#searchblock-pick-page") && !(await page.isVisible("#searchblock-pick-space")), "a page's scope asks for the page, not the room");
    await page.fill("#searchblock-pick-page", zHandbook.key);
    await page.click("#searchblock-dialog-ok");
    await page.waitForSelector("#body .pm-search .searchblock-q");
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-search .searchblock-q");
    const finderBlock = (await viewAPI("GET", "/api/items/" + finder.id)).item.body.find((b) => b.kind === "search");
    check(finderBlock && finderBlock.scope === "tree" && finderBlock.ref === zHandbook.id && !finderBlock.space, "the text keeps the scope and the page by its ID: " + JSON.stringify(finderBlock));
    await page.waitForFunction((key) => document.querySelector("#body .pm-search-summary")?.textContent.includes(key), zHandbook.key);
    const searchHits = async (n) => {
      await page.waitForFunction((n) => document.querySelectorAll("#body .searchblock-hits li").length === n, n);
      return (await page.$$eval("#body .searchblock-hits li strong", (els) => els.map((el) => el.textContent))).sort().join();
    };
    await page.fill("#body .pm-search .searchblock-q", "zephyr");
    await page.press("#body .pm-search .searchblock-q", "Enter");
    check(await searchHits(3) === "Chapter zephyr,Handbook zephyr,Section zephyr", "the field finds the page and every page below it, and nothing beside it");
    // The reader chooses another scope; nothing is kept.
    await page.selectOption("#body .pm-search .searchblock-scope", "below");
    check(await searchHits(2) === "Chapter zephyr,Section zephyr", "only the pages below it leave the page out");
    await page.selectOption("#body .pm-search .searchblock-scope", "page");
    check(await searchHits(1) === "Handbook zephyr", "the page alone");
    await page.selectOption("#body .pm-search .searchblock-scope", "");
    check(await searchHits(4) === "Chapter zephyr,Elsewhere zephyr,Handbook zephyr,Section zephyr", "the room finds every item of the item's room");
    check((await viewAPI("GET", "/api/items/" + finder.id)).item.body.find((b) => b.kind === "search").scope === "tree", "the reader's choice is not kept");
    await page.click(`#body .searchblock-hits a[href='#/item/${encodeURIComponent(zChapter.key)}']`);
    await page.waitForFunction((key) => location.hash === "#/item/" + key, zChapter.key);
    // A label and a type narrow the field in every scope; the reader does not change them.
    await viewAPI("PUT", `/api/items/${zChapter.id}/labels`, { labels: ["zephyr-guide"] });
    await page.goto(base + `/#/item/${finder.key}?edit`);
    await page.waitForSelector("#body .pm-search .pm-search-edit");
    await page.click("#body .pm-search .pm-search-edit");
    await page.waitForSelector("#searchblock-dialog");
    check(await page.inputValue("#searchblock-pick-scope") === "tree" && await page.inputValue("#searchblock-pick-label") === "" && await page.inputValue("#searchblock-pick-type") === "",
      "changing the field starts from what it keeps, with every label and type");
    await page.fill("#searchblock-pick-label", "Zephyr Guide");
    await page.selectOption("#searchblock-pick-type", "story");
    await page.click("#searchblock-dialog-ok");
    await page.waitForFunction(() => document.querySelector("#body .pm-search-summary")?.textContent.includes("zephyr-guide"));
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-search .searchblock-q");
    const guideBlock = (await viewAPI("GET", "/api/items/" + finder.id)).item.body.find((b) => b.kind === "search");
    check(guideBlock && guideBlock.label === "zephyr-guide" && guideBlock.itemType === "story" && guideBlock.scope === "tree" && guideBlock.ref === zHandbook.id,
      "the text keeps the label as stored and the type beside the scope and the page: " + JSON.stringify(guideBlock));
    await page.fill("#body .pm-search .searchblock-q", "zephyr");
    await page.press("#body .pm-search .searchblock-q", "Enter");
    check(await searchHits(1) === "Chapter zephyr", "the label narrows the hits below the page");
    await page.selectOption("#body .pm-search .searchblock-scope", "");
    check(await searchHits(1) === "Chapter zephyr", "the label narrows the room the reader chooses, too");

    step("label pages: a label is described by a page that shows its items, ordered by hand (ADR-0204)");
    await page.goto(base + "/#/label/first-week");
    await page.click("#label-describe");
    await page.selectOption("#describe-space", "VIEWS");
    await page.fill("#describe-title", "First week");
    await page.click("#describe-dialog-ok");
    await page.waitForFunction(() => location.hash.endsWith("?edit"));
    await page.click("#edit-done");
    await page.waitForSelector("#topic-items .iv-row");
    const topicRows = () => page.$$eval("#topic-items .iv-row", (rows) => rows.map((r) => r.dataset.key));
    check((await topicRows()).join() === [signIn.key, profile.key].join(), "the page lists the items carrying its label");
    await page.click(`#topic-items .iv-row[data-key='${profile.key}'] .iv-up`);
    await page.waitForFunction((key) => document.querySelector("#topic-items .iv-row")?.dataset.key === key, profile.key);
    const topicKey = page.url().split("#/item/")[1].split("?")[0];
    check((await viewAPI("GET", `/api/items/${topicKey}/order`)).order.join() === [profile.id, signIn.id].join(), "the order set by hand is kept on the page");
    await page.goto(base + "/#/label/first-week");
    await page.waitForSelector("#label-topic #label-topic-link:text-is('First week')");
    await page.goto(base + `/#/item/${billing.key}`);
    await page.click("#item-collect");
    await page.selectOption("#collect-label", "first-week");
    await page.click("#collect-dialog-ok");
    await page.waitForSelector("#labels .label:has-text('first-week')");
    await page.goto(base + `/#/item/${topicKey}`);
    await page.waitForSelector(`#topic-items .iv-row[data-key='${billing.key}']`);
    check((await topicRows()).join() === [profile.key, signIn.key, billing.key].join(), "an item added later comes after the ordered ones");
    await page.dragAndDrop(`#topic-items .iv-row[data-key='${billing.key}']`, `#topic-items .iv-row[data-key='${profile.key}']`);
    await page.waitForFunction((key) => document.querySelector("#topic-items .iv-row")?.dataset.key === key, billing.key);
    await page.click("#label-layout-gallery");
    await page.waitForSelector("#topic-items .iv-gallery .iv-card");
    check(page.url().includes("layout=gallery"), "the page's address keeps the layout of its items");


    step("import of notes: a room administrator rehearses a ZIP archive of notes and imports it; links between notes become mentions, a re-run makes nothing twice (ADR-0211)");
    // A ZIP archive of stored files, written here without a library.
    const crcTable = Array.from({ length: 256 }, (_, n) => {
      let c = n;
      for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
      return c >>> 0;
    });
    const crc32 = (buf) => {
      let c = 0xffffffff;
      for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
      return (c ^ 0xffffffff) >>> 0;
    };
    const zipOf = (files) => {
      const parts = [], central = [];
      let offset = 0;
      for (const [name, text] of Object.entries(files)) {
        const nameBuf = Buffer.from(name), data = Buffer.from(text), crc = crc32(data);
        const local = Buffer.alloc(30);
        local.writeUInt32LE(0x04034b50, 0); local.writeUInt16LE(20, 4); local.writeUInt16LE(0x0800, 6);
        local.writeUInt32LE(crc, 14); local.writeUInt32LE(data.length, 18); local.writeUInt32LE(data.length, 22); local.writeUInt16LE(nameBuf.length, 26);
        const entry = Buffer.alloc(46);
        entry.writeUInt32LE(0x02014b50, 0); entry.writeUInt16LE(20, 4); entry.writeUInt16LE(20, 6); entry.writeUInt16LE(0x0800, 8);
        entry.writeUInt32LE(crc, 16); entry.writeUInt32LE(data.length, 20); entry.writeUInt32LE(data.length, 24); entry.writeUInt16LE(nameBuf.length, 28);
        entry.writeUInt32LE(offset, 42);
        parts.push(local, nameBuf, data);
        central.push(entry, nameBuf);
        offset += 30 + nameBuf.length + data.length;
      }
      const dir = Buffer.concat(central), end = Buffer.alloc(22);
      end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(central.length / 2, 8); end.writeUInt16LE(central.length / 2, 10);
      end.writeUInt32LE(dir.length, 12); end.writeUInt32LE(offset, 16);
      return Buffer.concat([...parts, dir, end]);
    };
    const vaultZip = zipOf({
      "Vault/Home.md": "---\ntags: [smoke]\n---\n# Home of the vault\n\nRead [[Other note|the other note]] first. `" + hostile + "`\n",
      "Vault/Notes/Other note.md": "The other note links [[Home]] and [[Nowhere]].\n",
    });
    await page.goto(base + "/#/space/PLAT");
    await page.click("#space-import");
    await page.waitForSelector("#note-import-file");
    await page.setInputFiles("#note-import-file", { name: "Vault.zip", mimeType: "application/zip", buffer: vaultZip });
    check(await page.inputValue("#note-import-name") === "Vault", "the import is named after its archive");
    await page.click("#note-import-dry-run");
    await page.waitForSelector("#note-import-report[data-dry=true]:has-text('3 new')");
    await page.waitForSelector("#note-import-report .note-import-problems li:has-text('[[Nowhere]]')");
    check(!(await (await page.request.get(base + "/api/items?space=PLAT&q=Home%20of%20the%20vault")).json()).items.length, "the dry run wrote nothing");
    await page.click("#note-import-run");
    await page.waitForSelector("#note-import-report[data-dry=false]:has-text('3 new')");
    await page.waitForSelector("#note-import-earlier:has-text('Vault (3)')");
    await page.click("#note-import-report a:has-text('Home of the vault')");
    await page.waitForSelector(".item-main a.pm-mention:has-text('the other note')");
    await page.waitForSelector(".item-main :text('" + hostile.slice(0, 8) + "')");
    await page.click(".item-main a.pm-mention:has-text('the other note')");
    await page.waitForSelector(".item-main a.pm-mention:has-text('Home')");
    // The same archive again makes nothing twice; the form is also in the
    // administration.
    await page.goto(base + "/#/admin");
    await page.waitForSelector("#note-import-space");
    await page.selectOption("#note-import-space", "PLAT");
    await page.setInputFiles("#note-import-file", { name: "Vault.zip", mimeType: "application/zip", buffer: vaultZip });
    await page.click("#note-import-run");
    await page.waitForSelector("#note-import-report[data-dry=false]:has-text('0 new'):has-text('3 unchanged')");

    step("connectors: the highlights of a reading service become items, their quotes above a line people write below (ADR-0212)");
    // The service's export, which the server under test reads with
    // OT_CONNECTOR_READING_TOKEN=e2e-reading-token; without that variable
    // the run fails and names it.
    const reading = require("http").createServer((req, res) => {
      const ok = req.headers.authorization === "Token e2e-reading-token" && req.url.startsWith("/api/v2/export/");
      res.writeHead(ok ? 200 : 401, { "Content-Type": "application/json" });
      res.end(ok ? JSON.stringify({ count: 1, nextPageCursor: null, results: [{ user_book_id: 7, title: "Walden", readable_title: "Walden", author: "H. D. Thoreau",
        book_tags: [{ id: 1, name: "nature" }], source_url: "https://books.example/walden",
        highlights: [{ id: 1, text: "Simplify, simplify.", note: hostile, location: 12, location_type: "page" }] }] }) : '{"detail":"no"}');
    });
    await new Promise((resolve) => reading.listen(0, "127.0.0.1", resolve));
    try {
      await page.goto(base + "/#/admin");
      await page.click("#connector-new-highlights");
      await page.waitForSelector("#connector-settings [name=fullDays]");
      await page.fill("#connector-settings [name=id]", "reading");
      await page.fill("#connector-settings [name=name]", "Reading");
      await page.selectOption("#connector-settings [name=space]", "PLAT");
      await page.fill("#connector-settings [name=url]", `http://127.0.0.1:${reading.address().port}`);
      await page.selectOption("#connector-settings [name=language]", "en");
      await page.click("#connector-settings button[type=submit]");
      await page.waitForSelector("#connector-list tr[data-connector='reading']");
      await page.waitForSelector("#connector-run-full");
      const tokenSet = (await page.textContent("#connector-credential")).includes("OT_CONNECTOR_READING_TOKEN is set");
      await page.click("#connector-dry-run");
      if (tokenSet) {
        await page.waitForSelector("#connector-history .catalog-run:has-text('Dry run'):has-text('1 new')");
        await page.click("#connector-run-now");
        await page.waitForSelector("#connector-history .catalog-run:has-text('Sync'):has-text('1 new') a");
        await page.click("#connector-history .catalog-run a:has-text('Walden')");
        await page.waitForSelector(".item-main blockquote:has-text('Simplify, simplify.')");
        await page.waitForSelector(".item-main :text('" + hostile.slice(0, 8) + "')");
        await page.waitForSelector(".item-main :text('Write your own notes below this line')");
      } else {
        await page.waitForSelector("#connector-history .catalog-run .error:has-text('OT_CONNECTOR_READING_TOKEN')");
      }
    } finally {
      reading.close();
    }
    step("a PDF of an item opens in the reader: pages with their text, contents, search, zoom (ADR-0210)");
    const report = (await (await page.request.post(base + "/api/items", { data: { space: "PLAT", type: "page", title: "Annual report" } })).json()).item;
    const reportPdf = makePdf([
      ["Annual report 2025", "The revenue grew by four percent.", "Costs grew by two percent."],
      ["Outlook", "The revenue grew again in the first quarter.", "We expect a steady year."],
      ["Appendix", "Tables and figures."],
    ]);
    const pdfFile = (await (await page.request.post(base + `/api/items/${report.id}/attachments?name=report.pdf`,
      { headers: { "Content-Type": "application/octet-stream" }, data: reportPdf })).json()).attachment;
    check(pdfFile.type === "application/pdf", "the server tells a PDF by its bytes: " + pdfFile.type);
    // The text links to the PDF; a click on the link reads it.
    check((await page.request.put(base + `/api/items/${report.id}/body`, { data: { blocks: [{ kind: "paragraph", text: "See the report.",
      marks: [{ type: "link", start: 8, end: 14, href: `${base}/api/items/${report.id}/attachments/${pdfFile.id}` }] }] } })).ok(), "a text links to the PDF");
    await page.goto(base + "/#/item/" + report.key);
    await page.click("#body.reading a:has-text('report')");
    await page.waitForSelector("#pdf-pages[data-ready='1']");
    check(page.url().includes(`#/pdf/${report.key}/${pdfFile.id}`), "a link in a text to a PDF of the item opens the reader: " + page.url());
    await page.goto(base + "/#/item/" + report.key);
    await page.click(`#attachments a.pdf-read[aria-label*='report.pdf']`);
    await page.waitForSelector("#pdf-pages[data-ready='1'] .pdf-page[data-page='1'][data-rendered='1'] .textLayer span");
    check((await page.textContent("#pdf-page-count")).includes("3"), "the reader counts the pages");
    check((await page.locator(".pdf-page").count()) === 3, "a frame per page");
    check(await page.getAttribute("#pdf-download", "href") === `/api/items/${report.id}/attachments/${pdfFile.id}`, "the file downloads from its item");
    await page.click("#pdf-tab-outline");
    await page.click(".pdf-outline button:has-text('Chapter 3')");
    await page.waitForFunction(() => document.querySelector("#pdf-page").value === "3");
    check(page.url().endsWith("?page=3"), "the address follows the page: " + page.url());
    await page.click("#pdf-prev");
    await page.waitForFunction(() => document.querySelector("#pdf-page").value === "2");
    await page.fill("#pdf-search", "revenue grew");
    await page.press("#pdf-search", "Enter");
    await page.waitForSelector(".pdf-hit");
    await page.waitForFunction(() => document.querySelector("#pdf-search-count").textContent.includes("2"));
    check((await page.textContent("#pdf-search-count")).trim() === "1 of 2", "the search finds the words on two pages: " + await page.textContent("#pdf-search-count"));
    await page.click("#pdf-search-next");
    await page.waitForFunction(() => document.querySelector("#pdf-search-count").textContent.trim() === "2 of 2");
    await page.click("#pdf-zoom-in");
    check((await page.textContent("#pdf-zoom")).trim() === "125 %", "zoom by steps");
    await page.click("#pdf-fit");
    await page.click("#pdf-tab-pages");
    await page.waitForSelector(".pdf-thumb[data-page='3']");
    await page.click(".pdf-thumb[data-page='1'] button");
    await page.waitForFunction(() => document.querySelector("#pdf-page").value === "1");

    step("highlights in a PDF: a colour, a note, drawn over the page, listed and exported as Markdown (ADR-0210)");
    await selectInPdf(page, 1, "revenue grew");
    await page.click("#pdf-selbar:not([hidden]) [data-color=green]");
    await page.waitForSelector(".pdf-page[data-page='1'] .pdf-mark.hl-green");
    await page.waitForSelector("#pdf-highlights li");
    await selectInPdf(page, 1, "Costs grew");
    await page.click("#pdf-with-note");
    await page.fill("#pdf-note", "Lower than planned? " + hostile);
    await page.click("#pdf-selbar .pdf-colors [aria-label='purple']");
    await page.click("#pdf-note-save");
    await page.waitForSelector(".pdf-page[data-page='1'] .pdf-mark.hl-purple");
    check((await page.locator("#pdf-highlights li").count()) === 2, "both highlights are listed");
    check((await page.textContent("#pdf-highlights")).includes(hostile), "a note is shown as text");
    const [mdFile] = await Promise.all([page.waitForEvent("download"), page.click("#pdf-export")]);
    check(mdFile.suggestedFilename() === "report-highlights.md", "the export is named after the PDF: " + mdFile.suggestedFilename());
    const md = require("fs").readFileSync(await mdFile.path(), "utf8");
    check(md.startsWith("# Highlights in report.pdf") && md.includes("## Page 1") && md.includes("> revenue grew") && md.includes("Lower than planned?"),
      "the Markdown holds quote, page and note: " + md);
    // An agent's highlight names a page and a quote; the reader finds it.
    check((await page.request.post(base + `/api/items/${report.id}/comments`, { data: { text: "", anchor: { file: pdfFile.id, page: 2, quote: "steady year" } } })).status() === 201,
      "a highlight without rectangles and without a note");
    // A new version moves the text to another page; the highlight follows
    // its quote.
    const pdfV2 = (await (await page.request.post(base + `/api/items/${report.id}/attachments?name=report.pdf&sourceItem=${report.id}&sourceAttachment=${pdfFile.id}`,
      { headers: { "Content-Type": "application/octet-stream" }, data: makePdf([["Preface"], ["Annual report 2025", "The revenue grew by four percent.", "Costs grew by two percent."],
        ["Outlook", "We expect a steady year."]]) })).json()).attachment;
    await page.goto(base + "/#/item/" + report.key);
    await page.waitForSelector("#attachments");
    await page.goto(base + `/#/pdf/${report.key}/${pdfFile.id}`);
    // Named by its first version, the reader shows the newest.
    await page.waitForSelector(`#pdf-download[href='/api/items/${report.id}/attachments/${pdfV2.id}']`);
    await page.waitForSelector("#pdf-pages[data-ready='1']");
    await page.click("#pdf-tab-highlights");
    check((await page.locator("#pdf-highlights li").count()) === 3, "three highlights");
    await page.click("#pdf-highlights li:has-text('revenue grew') .pdf-goto");
    await page.waitForSelector(".pdf-page[data-page='2'] .pdf-mark.hl-green");
    await page.waitForSelector("#pdf-highlights li:has-text('revenue grew'):has-text('earlier version')");
    await page.click("#pdf-highlights li:has-text('steady year') .pdf-goto");
    await page.waitForSelector(".pdf-page[data-page='3'] .pdf-mark.hl-yellow");

    step("a highlight is a comment: shown on the item, it leads to its place in the PDF (ADR-0210)");
    await page.click("#pdf-back");
    await page.waitForSelector("#comments .comment-pdf");
    check((await page.locator("#comments .comment-pdf").count()) === 3, "the item's comments show the highlights");
    check((await page.textContent("#comments .comment-pdf >> nth=0")).includes("report.pdf"), "a highlight names its PDF");
    await page.click("#comments .thread:has-text('Lower than planned') a.pdf-show");
    await page.waitForSelector(".pdf-highlight.focus:has-text('Lower than planned')");
    await page.waitForSelector(".pdf-mark.hl-purple.focus");
    // Resolved in the reader, the highlight stays, paler.
    await page.click("#pdf-highlights li:has-text('Lower than planned') button:has-text('Resolve')");
    await page.waitForSelector("#pdf-highlights li.resolved:has-text('Lower than planned')");
    await page.waitForSelector(".pdf-mark.hl-purple.resolved");
    step("web links: a pasted address is saved as a web link item, shown as a card in the text; its page is read again (ADR-0208)");
    // The administrator, in a room of their own, with a page to write in.
    check((await page.request.post(base + "/api/login", { data: { username: "admin", password: adminPassword } })).ok(), "admin signs in again");
    await page.request.post(base + "/api/spaces", { data: { key: "LINKS", name: "Links" } });
    await page.request.post(base + "/api/types", { data: { name: "reading", body: true } });
    const readingMade = await page.request.post(base + "/api/items", { data: { space: "LINKS", type: "reading", title: "Reading list",
      body: [{ kind: "paragraph", text: "To read:" }] } });
    check(readingMade.status() === 201, "the reading list is made: " + readingMade.status() + " " + await readingMade.text());
    const readingList = (await readingMade.json()).item;
    const linkPreviews = (await (await page.request.get(base + "/api/linkpreview")).json()).enabled;
    const storyURL = web.url + "/story";
    await page.goto(base + "/#/item/" + readingList.key + "?edit");
    await page.waitForSelector("#body .ProseMirror[contenteditable=true]");
    // The live session may draw its editor anew once it joined; the
    // cursor is placed after "To read:" in the editor that stays.
    for (let i = 0; i < 20; i++) {
      await page.click("#body .ProseMirror p:has-text('To read:')");
      await page.keyboard.press("End");
      await painted(page);
      if (await page.evaluate(() => getSelection().anchorNode?.textContent === "To read:" && document.activeElement?.classList.contains("ProseMirror"))) break;
      await page.waitForTimeout(200);
    }
    await page.keyboard.press("Enter");
    await painted(page);
    // Pasting an address alone links it and offers to save its page.
    await page.evaluate((url) => {
      const dt = new DataTransfer();
      dt.setData("text/plain", url);
      document.querySelector("#body .ProseMirror").dispatchEvent(new ClipboardEvent("paste", { clipboardData: dt, bubbles: true, cancelable: true }));
    }, storyURL);
    await page.waitForSelector("#pm-link-bubble:not([hidden]) #pm-link-save:not([hidden])");
    await page.dispatchEvent("#pm-link-save", "mousedown");
    await page.waitForSelector("dialog #weblink-dialog-ok");
    check(await page.isChecked("#weblink-below"), "a web link goes below the page by default");
    if (linkPreviews) await page.waitForSelector("#weblink-found:has-text('Example News')");
    await page.click("#weblink-dialog-ok");
    // The paragraph that held the address alone is the link's card now.
    await page.waitForSelector("#body .pm-embed .weblink-card");
    await page.waitForFunction((url) => ![...document.querySelectorAll("#body .ProseMirror p")].some((p) => p.textContent.includes(url)), storyURL)
      .catch(async () => { throw new Error("the address alone became the card: " + await page.textContent("#body .ProseMirror")); });
    await page.click("#edit-done");
    await page.waitForSelector("#body.reading .pm-embed .weblink-card");
    const linkItems = (await (await page.request.get(base + "/api/items?space=LINKS&type=weblink")).json()).items.filter((it) => it.parent === readingList.id);
    check(linkItems.length === 1, "the web link item lives below the page: " + JSON.stringify(linkItems));
    const linkItem = (await (await page.request.get(base + "/api/items/" + linkItems[0].key)).json()).item;
    if (linkPreviews) {
      check(linkItem.title === "The story" && linkItem.properties.site === "Example News" && linkItem.properties.description === "What it is about", "the page named itself: " + JSON.stringify(linkItem));
      await page.waitForSelector("#body.reading .weblink-card img.weblink-picture");
      check(await page.locator("#body.reading .weblink-card .weblink-description:has-text('What it is about')").count() === 1, "the card shows the description");
    } else {
      check(linkItem.properties.url === storyURL, "the link keeps its address");
    }
    // The item itself shows its page as a card; its page is read again.
    await page.goto(base + "/#/item/" + linkItem.key);
    await page.waitForSelector("#weblink-card a.weblink-title[target=_blank]");
    check(await page.getAttribute("#weblink-card a.weblink-title", "href") === storyURL, "the card leads to the page");
    if (linkPreviews) {
      web.description = "Read again";
      await page.click("#weblink-refresh");
      await page.waitForSelector("#weblink-card .weblink-description:has-text('Read again')");
      // The page's text goes below the body, to be annotated; its markup
      // stays text and nothing of it runs.
      await page.click("#weblink-text");
      await page.waitForSelector("#body.reading .ProseMirror h3:has-text('Part one')");
      await page.waitForSelector("#body.reading .ProseMirror p:has-text('Some words.')");
    }

    step("capture: a share to the installed app, the capture view's targets and the bookmarklet (ADR-0209)");
    const appManifest = await (await page.request.get(base + "/manifest.webmanifest")).json();
    check(appManifest.share_target.action === "/capture" && appManifest.display === "standalone" && appManifest.icons.length === 3, "the app's manifest: " + JSON.stringify(appManifest));
    check(await page.locator("link[rel=manifest]").count() === 1, "the page names its manifest");
    // A share to the app arrives as a form; it opens the capture view.
    await page.goto(base + "/");
    await page.evaluate(({ url }) => {
      const f = document.createElement("form");
      f.method = "POST";
      f.action = "/capture";
      for (const [k, v] of Object.entries({ title: "Shared page", text: "A quote worth keeping.\n\nAnd a second one.", url })) {
        const i = document.createElement("textarea"); // an input would drop the line breaks
        i.name = k;
        i.value = v;
        f.append(i);
      }
      document.body.append(f);
      f.submit();
    }, { url: web.url + "/shared" });
    await page.waitForSelector("#capture-form");
    check(page.url().includes("#/capture?") && (await page.inputValue("#capture-title")) === "Shared page", "the share fills the capture view: " + page.url());
    check(await page.isChecked("#capture-target-weblink"), "a share with an address becomes a web link");
    await page.selectOption("#capture-weblink-space", "LINKS");
    await page.click("#capture-save");
    await page.waitForSelector("#capture-saved a#capture-open");
    const sharedLink = (await (await page.request.get(base + "/api/items/" + (await page.textContent("#capture-open")).split(" ")[0])).json()).item;
    check(sharedLink.type === "weblink" && sharedLink.space === "LINKS" && sharedLink.body.filter((b) => b.kind === "quote").length === 2,
      "the shared text became quotes of the web link: " + JSON.stringify(sharedLink.body));
    // Without an address, a thought becomes a new item, or is added to one.
    await page.goto(base + "/#/capture?" + new URLSearchParams({ title: "A thought", text: "Worth remembering." }));
    await page.waitForSelector("#capture-form");
    // Today's daily note comes first then (ADR-0205); a new item is chosen.
    check(await page.locator("#capture-target-weblink").count() === 0 && await page.isChecked("#capture-target-daily"), "no web link without an address, today's note first");
    await page.check("#capture-target-item");
    await page.selectOption("#capture-type", "reading");
    await page.selectOption("#capture-item-space", "LINKS");
    await page.click("#capture-save");
    await page.waitForSelector("#capture-saved");
    await page.goto(base + "/#/capture?" + new URLSearchParams({ text: "Added from elsewhere.", url: web.url + "/elsewhere" }));
    await page.waitForSelector("#capture-form");
    await page.check("#capture-target-append");
    await page.fill("#capture-search", readingList.key);
    await page.check(`#capture-results input[value="${readingList.id}"]`);
    await page.click("#capture-save");
    await page.waitForSelector("#capture-saved");
    const readingAfter = (await (await page.request.get(base + "/api/items/" + readingList.key)).json()).item;
    const lastBlock = readingAfter.body[readingAfter.body.length - 1];
    check(readingAfter.body.some((b) => b.kind === "quote" && b.text === "Added from elsewhere.") && lastBlock.marks?.[0]?.href === web.url + "/elsewhere",
      "the capture was added at the end with its source: " + JSON.stringify(readingAfter.body));
    // The account page offers the bookmarklet; New leads to the capture view.
    await page.goto(base + "/#/account");
    await page.waitForSelector("#capture-bookmarklet #bookmarklet");
    check((await page.getAttribute("#bookmarklet", "href")).startsWith("javascript:") && (await page.inputValue("#bookmarklet-code")).includes(base + "/#/capture?"), "the bookmarklet opens this site's capture view");
    await page.goto(base + "/#/new");
    await page.click("#new-capture-open");
    await page.waitForSelector("#capture-form");

    step("room types and the field kinds item, multi, rating and file: a room's administrator defines a type of the room in the type editor; an item of it refers to another, chooses several values and gives stars; the referenced item lists it as a relation and cannot be trashed (ADR-0201, ADR-0202)");
    {
      // As the administrator, who administers every room, in a window of
      // its own.
      const rtCtx = await browser.newContext({ viewport: { width: 1280, height: 1000 } });
      const rt = await rtCtx.newPage();
      rt.on("dialog", (d) => d.accept());
      await watchDialogs(rt, () => true);
      await rt.goto(base + "/");
      await rt.fill("#login [name=username]", "admin");
      await rt.fill("#login [name=password]", adminPassword);
      await rt.click("#login button[type=submit]");
      await rt.waitForSelector("#nav a");
      const epic = await rt.evaluate(async () => (await (await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ space: "PLAT", type: "task", title: "Epic for room types", properties: { priority: "low" } }) })).json()).item);
      await rt.goto(base + "/#/members/PLAT");
      await rt.waitForSelector("#room-types");
      await rt.click("#room-new-type");
      check(await rt.textContent("#type-belongs") === "Type of the room PLAT", "a room's new type belongs to the room");
      await rt.fill("#type-name", "incident");
      for (const [name, kind] of [["about", "item"], ["platforms", "multi"], ["stars", "rating"], ["cover", "file"]]) {
        await rt.click("#type-add-field");
        const row = rt.locator("#type-editor .type-field").last();
        await row.locator("[name=field-name]").fill(name);
        await row.locator("[name=field-kind]").selectOption(kind);
      }
      await rt.locator("#type-editor .type-field").nth(1).locator("[name=field-values]").fill("web\nios\nandroid");
      // An empty multi field is refused before anything is sent.
      await rt.locator("#type-editor .type-field").nth(1).locator("[name=field-values]").fill("");
      await rt.click("#type-save");
      await rt.waitForSelector("#type-editor .error:has-text('needs at least one value')");
      await rt.locator("#type-editor .type-field").nth(1).locator("[name=field-values]").fill("web\nios\nandroid");
      await rt.check("#type-workflow");
      check(await rt.locator("#type-editor .type-state").count() === 2, "the simple workflow open → done is preset");
      await rt.fill("#type-start", "## Impact\n\nWho is affected?");
      await rt.check("#type-numbered"); // new items begin with numbered headings (ADR-0241)
      await rt.click("#type-save");
      await rt.waitForSelector("#room-type-list:has-text('incident')");
      const types = await rt.evaluate(async () => (await (await fetch("/api/types?space=PLAT")).json()).types);
      const incident = types.find((ty) => ty.name === "incident");
      check(incident && incident.space === "PLAT" && incident.editable && incident.workflow.states.join() === "open,done" && incident.start?.length === 2 && incident.numbered === true,
        "the room type is defined with its fields, workflow and start text: " + JSON.stringify(incident));

      await rt.goto(base + "/#/new?space=PLAT&type=incident");
      await rt.waitForSelector("#new-item fieldset[name='p:platforms']");
      await rt.fill("#new-item [name=title]", "Outage of the login");
      await rt.check("#new-item fieldset[name='p:platforms'] input[value=ios]");
      await rt.check("#new-item fieldset[name='p:platforms'] input[value=web]");
      await rt.click("#new-item fieldset[name='p:stars'] .star >> nth=3");
      await rt.fill("#new-item fieldset[name='p:about'] input[type=search]", "Epic for room");
      await rt.click(`#new-item .item-suggestions li button:has-text('${epic.key}')`);
      await rt.waitForSelector(`#new-item fieldset[name='p:about'] a.field-ref:has-text('${epic.key}')`);
      check((await rt.textContent("#new-item fieldset[name='p:cover']")).includes("once the item has files"), "a file is chosen once the item has files");
      await rt.click("#new-item button[type=submit]");
      await rt.waitForSelector("tr[data-field=stars]");
      const made = await rt.evaluate(async () => (await (await fetch("/api/items/" + location.hash.split("/")[2].split("?")[0])).json()).item);
      check(made.properties.about === epic.id && made.properties.platforms.join() === "web,ios" && made.properties.stars === 4 && made.body.length === 2 && made.numbered === true,
        "the item holds the reference by ID, the values in their order, four stars, the start text and its type's numbering: " + JSON.stringify(made.properties));
      // The stars change on the item page, saved at once.
      await rt.goto(base + "/#/item/" + made.key);
      await rt.waitForSelector("tr[data-field=stars] .star");
      await rt.click("tr[data-field=stars] .star >> nth=1");
      await rt.waitForSelector("tr[data-field=stars] .saved");
      check((await rt.evaluate(async (k) => (await (await fetch("/api/items/" + k)).json()).item.properties.stars, made.key)) === 2, "two stars are saved");
      // The referenced item lists it among its relations and is protected
      // from deletion while it does (D8).
      const incoming = await rt.evaluate(async (id) => (await (await fetch(`/api/items/${id}/relations?direction=incoming`)).json()).relations, epic.id);
      check(incoming.some((r) => r.type === "about" && r.from === made.id && r.derived), "the item field is a relation of its target: " + JSON.stringify(incoming));
      const trash = await rt.evaluate(async (id) => (await fetch(`/api/items/${id}/trash`, { method: "POST" })).status, epic.id);
      check(trash === 409, "a referenced item is not trashed: " + trash);
      const found = await rt.evaluate(async () => (await (await fetch("/api/items?query=" + encodeURIComponent("platforms = ios AND stars >= 2"))).json()).items);
      check(found.length === 1 && found[0].id === made.id, "the query finds the item by one of its values and its stars");
      // The type is not offered in another room.
      const elsewhere = await rt.evaluate(async () => (await (await fetch("/api/types?space=OTHER")).json()).types.map((ty) => ty.name));
      check(!elsewhere.includes("incident"), "a room's type is not offered elsewhere");
      await rtCtx.close();
    }
    step("daily notes: Today opens one's own note for the day, made in the room one chose, written in place (ADR-0205)");
    await page.goto(base + "/#/");
    await page.click("#nav-today");
    await page.waitForSelector("#daily-title");
    if (await page.locator("#daily-note.daily-empty").count()) {
      // The room is chosen once, where the note will be, so that it is
      // seen with the side column folded away too; the note is made then.
      check(await page.locator("#daily-note.daily-empty #daily-room").count() === 1, "the room is chosen in the note's place");
      await page.selectOption("#daily-room", "PLAT");
      await page.waitForSelector("#daily-note.editing .ProseMirror");
    }
    await page.waitForSelector("#daily-note.editing .ProseMirror");
    check(await page.inputValue("#daily-room") === "PLAT", "the room of the daily notes is kept");
    check(await page.locator(".daily-layout .item-side .col-toggle-side").count() === 1, "the side column of a daily note folds away and comes back");
    const dailyKey = (await page.getAttribute("#daily-item", "href")).replace("#/item/", "");
    const dailyNote = (await (await page.request.get(base + "/api/items/" + dailyKey)).json()).item;
    check(dailyNote.labels.includes("daily-note") && dailyNote.restriction.read.length === 1, "the note is labelled and restricted to its author");
    await page.locator("#daily-note .ProseMirror").click();
    await page.keyboard.type("Planned the day. ");
    await page.waitForSelector("#daily-month .daily-day.today.noted.shown");
    // Another day's note is made only when one starts it.
    await page.click("#daily-prev");
    await page.waitForSelector("#daily-note.daily-empty #daily-start");
    check(await page.locator("#daily-today").count() === 1, "a day before today offers to go back to today");
    await page.click("#daily-start");
    await page.waitForSelector("#daily-note.editing .ProseMirror");
    await page.waitForSelector("#daily-month .daily-day.shown.noted");
    await page.click("#daily-next");
    await page.waitForSelector("#daily-note.editing .ProseMirror");
    await page.waitForSelector("#daily-calendar ul, #daily-calendar p.muted");
    await page.waitForSelector("#daily-activity ul, #daily-activity p.muted");
    // One's newest notifications stand in the side column too.
    await page.waitForSelector("#daily-notifications ul, #daily-notifications p.muted");
    check(await page.getAttribute("#daily-notifications-all", "href") === "#/notifications", "the daily note's side column leads to all notifications");

    step("create from a mention: a title that matches nothing is created where it is mentioned (ADR-0206)");
    await page.locator("#daily-note .ProseMirror").click();
    await page.keyboard.press("End");
    await page.keyboard.type(" @Brandnewtopic");
    await page.waitForSelector("#pm-at:not([hidden]) .pm-at-create");
    await page.keyboard.press("ArrowUp"); // the offer to create comes last
    await page.keyboard.press("Enter");
    await page.waitForSelector("dialog#mention-create[open]");
    check(await page.inputValue("#mention-create-title") === "Brandnewtopic", "the title typed is proposed");
    check(await page.inputValue("#mention-create-space") === "PLAT", "the edited item's room is proposed");
    await page.click("#mention-create-ok");
    await page.waitForSelector("dialog#mention-create", { state: "detached" });
    await page.waitForSelector("#daily-note .ProseMirror .pm-mention:has-text('Brandnewtopic')");
    await page.click("#daily-title"); // leaving the editor saves the text
    await page.waitForSelector("#daily-note .live[data-pending='0']");
    const fromMention = (await (await page.request.get(base + "/api/items?q=Brandnewtopic")).json()).items[0];
    check(fromMention && fromMention.space === "PLAT", "the mentioned item was created in the room");
    // The link dialog offers it as well.
    await page.locator("#daily-note .ProseMirror").click();
    await page.keyboard.press("End");
    await page.keyboard.press("Control+k");
    await page.fill("dialog.pm-dialog [name=address]", "Another fresh topic");
    await page.waitForSelector("dialog.pm-dialog #pm-link-create");
    await page.click("dialog.pm-dialog #pm-link-create");
    await page.waitForSelector("dialog#mention-create[open]");
    check(await page.inputValue("#mention-create-title") === "Another fresh topic", "the link dialog proposes the address typed as the title");
    await page.click("dialog#mention-create button:has-text('Cancel')");
    await page.waitForSelector("dialog#mention-create", { state: "detached" });
    check(!(await (await page.request.get(base + "/api/items?q=Another%20fresh%20topic")).json()).items.length, "nothing is created when cancelled");

    step("context: an item names what refers to it, with its sentence, and the daily notes that name it (ADR-0207)");
    await page.goto(base + "/#/item/" + fromMention.key);
    await page.waitForSelector("#context-daily .context-entry");
    check((await page.textContent("#context-daily")).includes(dailyKey), "today's note names the item");
    check((await page.textContent("#context-daily .context-sentence")).includes("Brandnewtopic"), "with the sentence it stands in");

    step("an item beside another: Shift+click opens it in a pane kept in the address; Esc closes it (ADR-0207)");
    await page.click(`#context-daily a[href='#/item/${dailyKey}']`, { modifiers: ["Shift"] });
    await page.waitForSelector("#beside-pane .beside-title");
    check(page.url().includes("beside=" + dailyKey), "the item beside is kept in the address");
    check((await page.textContent("#beside-pane .beside-title")) === dailyNote.title, "the pane shows the item");
    await page.waitForSelector("#beside-pane .beside-text .ProseMirror");
    await page.click("#beside-edit");
    await page.waitForSelector("#beside-pane .beside-text.editing .ProseMirror[contenteditable=true]");
    await page.click("#beside-edit");
    await page.waitForSelector("#beside-pane .beside-text.reading");
    await page.locator("#context h2").click();
    await page.keyboard.press("Escape");
    await page.waitForSelector("#beside-pane", { state: "detached" });
    check(!page.url().includes("beside="), "Esc closes the pane and the address forgets it");
    await page.click(`#context-daily .context-beside`);
    await page.waitForSelector("#beside-pane .beside-title");
    await page.click("#beside-close");
    await page.waitForSelector("#beside-pane", { state: "detached" });

    step("command palette: Ctrl+K outside the editor and Ctrl+Shift+P find items, recent ones and commands (ADR-0207)");
    await page.locator("#context h2").click();
    await page.keyboard.press("Control+k");
    await page.waitForSelector("dialog#palette[open] #palette-input:focus");
    check(await page.getAttribute("#palette-input", "role") === "combobox" && await page.getAttribute("#palette-list", "role") === "listbox", "a combobox and a listbox");
    check(await page.locator("#palette-group-recent").count() === 1, "recently opened items are offered");
    await page.keyboard.type("Brandnew");
    await page.waitForSelector(`#palette-list .palette-option:has-text('${fromMention.key}')`);
    await page.keyboard.press("Escape");
    await page.waitForSelector("dialog#palette", { state: "detached" });
    await page.keyboard.press("Control+Shift+P");
    await page.waitForSelector("dialog#palette[open]");
    await page.keyboard.type("today");
    await page.waitForSelector("#palette-list .palette-command[aria-selected=true]:has-text(\"Today's daily note\")");
    await page.keyboard.press("Enter");
    await page.waitForSelector("#daily-title");
    check(/#\/journal$/.test(page.url()), "the command opened today's note");
    // In a text being edited, Ctrl+K stays the link dialog.
    await page.waitForSelector("#daily-note.editing .ProseMirror");
    await page.locator("#daily-note .ProseMirror").click();
    await page.keyboard.press("Control+k");
    await page.waitForSelector("dialog.pm-dialog[open]");
    check(await page.locator("dialog#palette").count() === 0, "the palette does not open in the editor");
    await page.click("dialog.pm-dialog button:has-text('Cancel')");
    await page.keyboard.press("Alt+Shift+D");
    await page.waitForSelector("#daily-title");

    step("shortcuts for creating: slash commands in a text, type: title in the palette and Alt+Shift+N (ADR-0309)");
    await page.waitForSelector("#daily-note.editing .ProseMirror");
    await page.locator("#daily-note .ProseMirror").click();
    await page.keyboard.press("Control+End");
    await page.keyboard.press("Enter");
    // A slash in prose stays prose; at the start of a line it lists what
    // the toolbar offers, narrowed by the letters typed.
    await page.keyboard.type("and/or");
    await page.waitForTimeout(200);
    check(await page.locator("#pm-slash:not([hidden])").count() === 0, "a slash inside a word lists nothing");
    for (let i = 0; i < 6; i++) await page.keyboard.press("Backspace");
    await page.keyboard.type("/h2"); // heading 2, drawn as h3 below the title
    await page.waitForSelector("#pm-slash:not([hidden]) .pm-slash-option[data-value='heading:2'][aria-selected=true]");
    await page.keyboard.press("Enter");
    await page.waitForSelector("#pm-slash", { state: "hidden" });
    await page.keyboard.type("Made with a slash");
    await page.waitForSelector("#daily-note .ProseMirror h3:has-text('Made with a slash')");
    check((await page.locator("#daily-note .ProseMirror h3:has-text('Made with a slash')").allTextContents()).every((text) => !text.includes("/")), "the slash and its letters are gone");
    // What is inserted takes the place of the empty line the slash was typed into.
    await page.keyboard.press("Enter");
    const dividers = await page.locator("#daily-note .ProseMirror hr").count();
    await page.keyboard.type("/divider");
    await page.waitForSelector("#pm-slash:not([hidden]) .pm-slash-option[data-value=divider][aria-selected=true]");
    await page.keyboard.press("Enter");
    await page.waitForFunction((n) => document.querySelectorAll("#daily-note .ProseMirror hr").length === n + 1, dividers);
    check(await page.evaluate(() => [...document.querySelectorAll("#daily-note .ProseMirror hr")].pop().previousElementSibling?.tagName) === "H3", "the divider took the empty line's place");
    await page.locator("#daily-note .ProseMirror").click();
    await page.keyboard.press("Control+End");
    // Escape leaves the slash as typed.
    await page.keyboard.press("Enter");
    await page.keyboard.type("/");
    await page.waitForSelector("#pm-slash:not([hidden])");
    await page.keyboard.press("Escape");
    await page.waitForSelector("#pm-slash", { state: "hidden" });
    await page.keyboard.press("Backspace");
    // "type: title" in the palette creates the item at once.
    await page.keyboard.press("Control+Shift+P");
    await page.waitForSelector("dialog#palette[open]");
    await page.keyboard.type("ticket: Made from the palette");
    await page.waitForSelector("#palette-group-create");
    await page.waitForSelector("#palette-list .palette-create[aria-selected=true]:has-text('Made from the palette')");
    await page.keyboard.press("Enter");
    await page.waitForFunction((title) => document.querySelector("#title input")?.value === title, "Made from the palette");
    check(/#\/item\/[^?]+\?edit$/.test(page.url()), "an item with a text made from the palette opens for writing");
    // Alt+Shift+N opens the palette for creating, even in a text: one
    // command per type, and a title alone makes a page.
    await page.waitForSelector(".ProseMirror[contenteditable=true]");
    await page.locator(".ProseMirror[contenteditable=true]").first().click();
    await page.keyboard.press("Alt+Shift+N");
    await page.waitForSelector("dialog#palette[open] #palette-input:focus");
    check(await page.getAttribute("#palette-input", "aria-label") === "Create an item", "the palette is the one for creating");
    check(await page.locator("#palette-group-recent").count() === 0, "it offers no recent items");
    // The first commands are shown at once; typing narrows them to a type,
    // below the offer to create what is typed.
    await page.keyboard.type("New ticket");
    await page.waitForSelector("#palette-list .palette-command:has-text('New ticket')");
    await page.fill("#palette-input", "Made with Alt Shift N");
    await page.waitForSelector("#palette-list .palette-create[aria-selected=true]:has-text('Made with Alt Shift N')");
    await page.keyboard.press("Enter");
    await page.waitForFunction((title) => document.querySelector("#title input")?.value === title, "Made with Alt Shift N");
    // The command per type opens its form.
    await page.keyboard.press("Control+Shift+P");
    await page.waitForSelector("dialog#palette[open]");
    await page.keyboard.type("New ticket");
    await page.waitForSelector("#palette-list .palette-command[aria-selected=true]:has-text('New ticket')");
    await page.keyboard.press("Enter");
    await page.waitForSelector("#new-item [name=type]");
    check(await page.inputValue("#new-item [name=type]") === "ticket", "the form is of the type chosen");
    // A type that requires more than a title opens its form, the title filled in.
    await page.keyboard.press("Control+Shift+P");
    await page.waitForSelector("dialog#palette[open]");
    await page.keyboard.type("task: Needs a priority");
    await page.waitForSelector("#palette-list .palette-create[aria-selected=true]:has-text('Needs a priority')");
    await page.keyboard.press("Enter");
    await page.waitForFunction(() => document.querySelector("#new-item [name=title]")?.value === "Needs a priority");
    check(await page.inputValue("#new-item [name=type]") === "task", "the form of the type that requires more is shown");
    await page.keyboard.press("Alt+Shift+D");
    await page.waitForSelector("#daily-title");
    // On a phone, the journal is in the modules and the view fits the screen (ADR-0116).
    const dailyPhoneCtx = await browser.newContext({ viewport: { width: 375, height: 700 }, isMobile: true, hasTouch: true });
    const dailyPhone = await dailyPhoneCtx.newPage();
    dailyPhone.on("pageerror", (e) => problems.push("phone page error: " + e.message));
    await dailyPhone.goto(base + "/");
    await dailyPhone.fill("#login [name=username]", "bert");
    await dailyPhone.fill("#login [name=password]", "bert's password");
    await dailyPhone.press("#login [name=password]", "Enter");
    await dailyPhone.waitForSelector("#account-button");
    check(!(await dailyPhone.isVisible("#nav-today")), "the top bar of a phone keeps its rows: My journal is in the modules");
    await dailyPhone.click("#app-switcher");
    await dailyPhone.click("#drawer-apps a:has-text('My journal')");
    await dailyPhone.waitForSelector("#daily-title");
    // bert chooses the room of the daily notes once, as the administrator did.
    if (await dailyPhone.locator("#daily-note.daily-empty").count()) {
      await dailyPhone.selectOption("#daily-room", "PLAT");
    }
    await dailyPhone.waitForSelector("#daily-note.editing .ProseMirror");
    // A daily note is its author's alone: bert's own stands beside the item.
    const bertDailyKey = (await dailyPhone.getAttribute("#daily-item", "href")).replace("#/item/", "");
    check(bertDailyKey !== dailyKey, "bert has a daily note of their own");
    await dailyPhone.goto(base + "/#/item/" + fromMention.key + "?beside=" + bertDailyKey);
    await dailyPhone.waitForSelector("#beside-pane .beside-title");
    for (const view of ["#/journal", "#/item/" + fromMention.key + "?beside=" + bertDailyKey]) {
      await dailyPhone.goto(base + "/" + view);
      await dailyPhone.waitForTimeout(400);
      const wide = await dailyPhone.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      check(wide <= 0, `${view} is ${wide}px wider than a phone's screen`);
    }
    await dailyPhoneCtx.close();

    step("sound: recorded into an item's files, told as sound, played in the list and kept out of the album (ADR-0219)");
    await page.goto(base + "/#/item/" + dailyKey);
    await page.waitForSelector("#attachments #record-sound");
    const filesBefore = await page.locator("#attachments li").count();
    await page.click("#record-sound");
    await page.waitForSelector("#record-stop");
    await page.waitForSelector(".recorder-clock:not(:text-is('0:00'))");
    await page.click("#record-stop");
    await page.waitForSelector("#attachments li audio.att-audio[controls]");
    check(await page.locator("#attachments li").count() === filesBefore + 1, "the recording is a file of the item");
    const recorded = await page.evaluate(async (key) => (await (await fetch(`/api/items/${encodeURIComponent(key)}/attachments`)).json())
      .attachments.find((a) => /^Recording \d{4}-\d\d-\d\d \d\d-\d\d\.webm$/.test(a.name)), dailyKey);
    check(recorded && recorded.type === "audio/webm", "the recording is told as sound: " + JSON.stringify(recorded));
    const playedFor = await page.evaluate(async () => {
      const a = document.querySelector("#attachments li audio.att-audio");
      await a.play();
      await new Promise((r) => setTimeout(r, 700));
      a.pause();
      return a.currentTime;
    });
    check(playedFor > 0, "the recording plays from the file list");
    const albumVideos = await page.evaluate(async () => (await (await fetch("/api/album?kind=video")).json()).pictures);
    check(!albumVideos.some((p) => p.attachment.id === recorded.id), "a recording is no video of the album");
    await page.click("#record-sound");
    await page.click("#record-discard");
    await page.waitForSelector("#record-sound:not([hidden])");
    check(await page.locator("#attachments li").count() === filesBefore + 1, "a discarded recording is not attached");

    step("sound in the text: recorded into today's note from the editor and played there (ADR-0224)");
    // The old address #/daily still leads to today's note, sent on to #/journal.
    await page.goto(base + "/#/daily");
    await page.waitForFunction(() => location.hash === "#/journal");
    await page.waitForSelector("#daily-note.editing .ProseMirror");
    await page.locator("#daily-note .ProseMirror").click();
    await page.selectOption("#daily-note .pm-toolbar select[aria-label='Insert…']", "record");
    await page.waitForSelector("dialog.pm-record[open] #pm-record-stop");
    await page.waitForSelector("#pm-recorder .recorder-clock:not(:text-is('0:00'))");
    await page.click("#pm-record-stop");
    await page.waitForSelector("#daily-note figure.pm-audio audio[src*='/attachments/']");
    check(await page.locator("dialog.pm-record").count() === 0, "the dialog closes once the recording is in the text");
    let soundSaved = false;
    for (let i = 0; i < 30 && !soundSaved; i++) {
      soundSaved = await page.evaluate(async (key) => (await (await fetch(`/api/items/${encodeURIComponent(key)}`)).json()).item.body.some((b) => b.kind === "audio"), dailyKey);
      if (!soundSaved) await page.waitForTimeout(500);
    }
    check(soundSaved, "today's note keeps the sound in its text");
    const soundPlayed = await page.evaluate(async () => {
      const a = document.querySelector("#daily-note figure.pm-audio audio");
      await a.play();
      await new Promise((r) => setTimeout(r, 700));
      a.pause();
      return a.currentTime;
    });
    check(soundPlayed > 0, "the sound plays in the text");
    // Removing the last block that plays it offers to delete the recording too.
    const soundRef = await page.getAttribute("#daily-note figure.pm-audio", "data-ref");
    await page.click("#daily-note figure.pm-audio .pm-audio-remove");
    await page.click("#daily-note .pm-audio-delete-file");
    await page.waitForSelector("#daily-note figure.pm-audio", { state: "detached" });
    let recordingGone = false;
    for (let i = 0; i < 30 && !recordingGone; i++) {
      recordingGone = await page.evaluate(async ([key, ref]) => {
        const it = (await (await fetch(`/api/items/${encodeURIComponent(key)}`)).json()).item;
        const files = (await (await fetch(`/api/items/${encodeURIComponent(key)}/attachments`)).json()).attachments;
        return !it.body.some((b) => b.kind === "audio") && !files.some((a) => a.id === ref && !a.deleted);
      }, [dailyKey, soundRef]);
      if (!recordingGone) await page.waitForTimeout(500);
    }
    check(recordingGone, "the recording is out of the text and its file is deleted");

    step("file shares: an administrator binds an album folder to a directory; its pictures show as previews that open where they lie (ADR-0197)");
    // The server may bind directories below SHARE_DIR's parent
    // (OT_SHARE_ROOTS); without it, as in a local run, the step is left out.
    if (process.env.SHARE_DIR) {
      const fs = require("fs");
      const path = require("path");
      fs.mkdirSync(path.join(process.env.SHARE_DIR, "2024"), { recursive: true });
      fs.writeFileSync(path.join(process.env.SHARE_DIR, "2024", "lake.png"),
        Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==", "base64"));
      // A phone's HEIC, which the server shows no picture of.
      fs.writeFileSync(path.join(process.env.SHARE_DIR, "phone.heic"), Buffer.concat([Buffer.from("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic", "latin1"), Buffer.alloc(64)]));
      check((await page.request.post(base + "/api/login", { data: { username: "admin", password: adminPassword } })).ok(), "admin signs in for the file shares");
      const nasMade = await page.request.post(base + "/api/album/folders", { data: { space: "PLAT", name: "Share NAS" } });
      check(nasMade.status() === 201, "the folder for the share is made: " + nasMade.status());
      const nasFolder = (await nasMade.json()).item;
      await page.goto(base + "/#/admin");
      await page.waitForSelector("#shares-settings h3");
      check(await page.isVisible("#shares-disclosure"), "the card says that binding a share discloses it");
      await page.fill("#share-id", "nas");
      await page.fill("#share-name", "NAS");
      await page.fill("#share-address", process.env.SHARE_DIR);
      await page.fill("#share-folder", nasFolder.key);
      await page.fill("#share-link", "smb://nas/photos/{path}");
      await page.click("#share-form button[type=submit]");
      await page.waitForSelector(".share-row[data-share=nas]");
      await page.click(".share-row[data-share=nas] .share-run");
      let read = false;
      for (let i = 0; i < 100 && !read; i++) {
        const nas = (await (await page.request.get(base + "/api/shares")).json()).shares.find((s) => s.id === "nas");
        read = nas && !nas.status.running && nas.status.history.length > 0;
        if (read) check(!nas.status.history[0].error && nas.entries === 2, "the run linked the pictures: " + JSON.stringify(nas.status.history[0]));
        else await page.waitForTimeout(100);
      }
      check(read, "the share was read");
      await page.goto(base + "/#/album");
      await page.click("#album .album-trail button:has-text('All pictures')");
      await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('Share NAS'))");
      // The HEIC lies in the bound folder and shows a symbol; the picture
      // of 2024 lies in the folder of its directory.
      const heicCard = page.locator("#album .album-card", { has: page.locator(".album-share-symbol") });
      await heicCard.waitFor();
      check(await heicCard.locator(".album-copy").count() === 0, "a picture without a preview offers nothing to copy");
      await page.click("#album-tree .album-tree-row[data-tree-folder]:has(.album-tree-name:text-is('2024'))");
      // The view of all pictures shows the share's picture too, among
      // others; every check is on its own card.
      const shareCard = page.locator("#album .album-card", { has: page.locator(".album-share-chip") }).filter({ has: page.locator(".album-thumb img") });
      await shareCard.waitFor();
      check(await shareCard.locator(".album-original").getAttribute("href") === "smb://nas/photos/2024/lake.png", "the picture opens where it lies on the share");
      check(await shareCard.locator(".album-rename, .album-delete").count() === 0, "a picture of a share is not renamed or deleted here");
      await shareCard.locator(".album-thumb img").evaluate((img) => img.complete && img.naturalWidth > 0
        ? true : new Promise((resolve, reject) => { img.addEventListener("load", () => resolve(true)); img.addEventListener("error", () => reject(new Error("the preview does not load"))); }));
    }

    step("editor: leaving by the back button keeps what was typed last; back after Done does not open the editor again");
    {
      await page.goto(base + "/");
      const made = await page.evaluate(async () => {
        const send = (path, body) => fetch(path, { method: path.endsWith("/body") ? "PUT" : "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }).then((r) => r.json());
        const it = (await send("/api/items", { space: "PLAT", type: "task", title: "Leaving the editor", properties: { priority: "low" } })).item;
        await send(`/api/items/${it.key}/body`, { blocks: [{ kind: "paragraph", text: "start" }] });
        return it.key;
      });
      await page.goto(base + "/#/item/" + made);
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror[contenteditable=true]");
      await page.click("#body.editing .ProseMirror p");
      await page.keyboard.press("End");
      await page.keyboard.type(" typed-then-back", { delay: 5 });
      await page.goBack();
      await page.waitForFunction(async (key) => {
        const body = (await (await fetch("/api/items/" + key)).json()).item.body || [];
        return body.some((b) => (b.text || "").includes("typed-then-back"));
      }, made, { timeout: 5000 }).catch(() => {});
      check(await page.evaluate(async (key) => ((await (await fetch("/api/items/" + key)).json()).item.body || []).some((b) => (b.text || "").includes("typed-then-back")), made),
        "what was typed right before the back button is stored");
      await page.click("#edit");
      await page.waitForSelector("#body.editing .ProseMirror[contenteditable=true]");
      await page.click("button:has-text('Done')");
      await page.waitForSelector("#edit");
      await page.goBack();
      await page.waitForTimeout(300);
      check(await page.locator("#body.editing").count() === 0, "back after Done does not open the editor again");
    }

    step("trash: an item moved to the trash is found again in its room's trash and restored from there (ADR-0021)");
    {
      await page.goto(base + "/");
      const trashed = await page.evaluate(async () => {
        const post = (path, body) => fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: body ? JSON.stringify(body) : undefined }).then((r) => r.json());
        const it = (await post("/api/items", { space: "PLAT", type: "task", title: "Thrown away by mistake", properties: { priority: "low" } })).item;
        await post(`/api/items/${it.id}/trash`);
        return it.key;
      });
      await page.goto(base + "/#/space/PLAT");
      await page.click("#space-trash-link");
      await page.waitForSelector(`#trash tr[data-trashed="${trashed}"]`);
      check((await page.textContent(`#trash tr[data-trashed="${trashed}"]`)).includes("Thrown away by mistake"), "the room's trash lists the item");
      await page.click("button[aria-label='Restore Thrown away by mistake']");
      await page.waitForSelector(`#trash tr[data-trashed="${trashed}"]`, { state: "detached" });
      check(await page.evaluate(async (key) => (await (await fetch("/api/items/" + key)).json()).item.presence === "live", trashed), "restored from the trash, the item is live again");
    }

    step("trash: administrators set how long it keeps items, and a room's trash says until when (ADR-0270)");
    {
      await page.goto(base + "/");
      const kept = await page.evaluate(async () => {
        const post = (path, body) => fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: body ? JSON.stringify(body) : undefined }).then((r) => r.json());
        const it = (await post("/api/items", { space: "PLAT", type: "task", title: "Kept for a while", properties: { priority: "low" } })).item;
        await post(`/api/items/${it.id}/trash`);
        return it.key;
      });
      await page.goto(base + "/#/trash/PLAT");
      await page.waitForSelector("#trash-keeps.muted");
      check((await page.textContent(`#trash tr[data-trashed="${kept}"] .trash-until`)) === "", "without a period the trash names no day");
      await page.goto(base + "/#/admin");
      await page.waitForSelector("#trash-retention-days");
      await page.fill("#trash-retention-days", "14");
      await page.check("#trash-retention-automatic");
      answer = true; // turning the removal on is confirmed
      await page.click("#trash-retention-save");
      await page.waitForSelector("#trash-retention .notice.success");
      await page.waitForFunction(() => /would be removed now/.test(document.querySelector("#trash-retention-preview")?.textContent || ""));
      await page.goto(base + "/#/trash/PLAT");
      await page.waitForSelector("#trash-keeps.notice");
      check((await page.textContent(`#trash tr[data-trashed="${kept}"] .trash-until`)).startsWith("kept until "), "with a period every entry says until when it is kept");
      const ran = await page.evaluate(async () => (await (await fetch("/api/trash/retention/run", { method: "POST" })).json()));
      check(ran.entries === 0, "nothing trashed today is overdue");
      // Off again: the rest of the run keeps its trash.
      check(await page.evaluate(async () => (await fetch("/api/trash/retention", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ automatic: false, days: 0 }) })).ok), "the period is turned off again");
    }

    step("trash: a room's administrators give its trash a period of its own or none (ADR-0276)");
    {
      await page.goto(base + "/#/space/PLAT"); // the trash is drawn anew, with the site's period off
      await page.click("#space-trash-link");
      await page.waitForSelector("#trash-keeps.muted");
      check(await page.inputValue("#room-trash-mode") === "site", "a room follows the site until its administrators say otherwise");
      check(await page.locator("#room-trash-days").isHidden(), "the days are asked only with a period of its own");
      await page.selectOption("#room-trash-mode", "days");
      await page.fill("#room-trash-days", "8");
      answer = true; // a period that removes for good is confirmed
      await page.click("#room-trash-save");
      await page.waitForFunction(() => /8 days/.test(document.querySelector("#trash-keeps.notice")?.textContent || ""));
      check((await page.textContent("#trash tr[data-trashed] .trash-until")).startsWith("kept until "), "under the room's period every entry says until when it is kept");
      check(await page.locator("#trash-due-soon").count() === 0, "what was trashed today does not go soon");
      const kept = await page.evaluate(async () => (await (await fetch("/api/spaces/PLAT/trash/retention")).json()));
      check(kept.mode === "days" && kept.effective === 8 && kept.warnDays === 4 && kept.dueSoon === 0, "the API tells the room's period and its days of warning");
      await page.selectOption("#room-trash-mode", "keep");
      await page.click("#room-trash-save");
      await page.waitForSelector("#trash-keeps.muted");
      check((await page.textContent("#trash tr[data-trashed] .trash-until")) === "", "a room that keeps everything names no day");
      // As the site again: the rest of the run keeps its trash.
      await page.selectOption("#room-trash-mode", "site");
      await page.click("#room-trash-save");
      await page.waitForFunction(() => document.querySelector("#room-trash-mode")?.value === "site" && document.querySelector("#trash-keeps.muted"));
    }

    step("lists: Tab and Shift+Tab move a list item a level, numbered items count by level, and the export keeps the levels (ADR-0271)");
    {
      await page.goto(base + "/");
      const outline = await page.evaluate(async () => {
        const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ space: "PLAT", type: "task", title: "An outline", properties: { priority: "low" } }) });
        return (await r.json()).item;
      });
      await page.goto(base + "/#/item/" + outline.key + "?edit");
      await page.waitForSelector(".ProseMirror[contenteditable=true]");
      await page.locator(".ProseMirror[contenteditable=true]").click();
      await page.keyboard.type("1. Fruit");
      await page.keyboard.press("Enter");
      await page.keyboard.type("Apples");
      await page.keyboard.press("Tab");
      await page.keyboard.press("Enter");
      await page.keyboard.type("Green");
      await page.keyboard.press("Tab");
      await page.keyboard.press("Tab"); // no deeper than one level below the item before it
      await page.keyboard.press("Enter");
      await page.keyboard.type("Pears");
      await page.keyboard.press("Shift+Tab");
      await page.keyboard.press("Enter");
      await page.keyboard.type("Vegetables");
      await page.click(".pm-toolbar button.pm-indent >> nth=0"); // the button moves it up as Shift+Tab does
      const shown = await page.$$eval(".ProseMirror .pm-li", (els) => els.map((e) => `${e.dataset.indent} ${e.textContent}`).join(" | "));
      check(shown === "0 Fruit | 1 Apples | 2 Green | 1 Pears | 0 Vegetables", "the items stand on their levels: " + shown);
      check(await page.evaluate(() => Boolean(document.activeElement.closest(".ProseMirror"))), "Tab in a list stays in the text");
      await page.waitForFunction(async (id) => {
        const body = (await (await fetch("/api/items/" + id)).json()).item.body;
        return body.length === 5 && body.map((b) => b.indent || 0).join("") === "01210";
      }, outline.id);
      await page.click("#edit-done");
      await page.waitForSelector(".ProseMirror .pm-ordered[data-indent='2']");
      // The export writes the text as it is committed: after Done.
      await page.waitForFunction(async (id) => (await (await fetch(`/api/items/${id}/export/md`)).text())
        .includes("1. Fruit\n    1. Apples\n        1. Green\n    2. Pears\n2. Vegetables"), outline.id);
    }

    step("drafts: what is typed and not yet sent stays when the page is drawn again after a change");
    {
      await page.goto(base + "/");
      const drafted = await page.evaluate(async () => {
        const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ space: "PLAT", type: "task", title: "A comment half written", properties: { priority: "low" } }) });
        return (await r.json()).item.key;
      });
      await page.goto(base + "/#/item/" + drafted);
      await page.waitForSelector("textarea[aria-label='Comment']");
      await page.fill("textarea[aria-label='Comment']", "half written");
      await page.fill(".label-add input[name=label]", "kept-draft");
      await page.press(".label-add input[name=label]", "Enter");
      await page.waitForSelector("#app :text-is('kept-draft')");
      await page.waitForFunction(() => document.querySelector("textarea[aria-label='Comment']")?.value === "half written", null, { timeout: 5000 }).catch(() => {});
      check(await page.inputValue("textarea[aria-label='Comment']") === "half written", "a comment half written stays when a label is added");
      check(await page.inputValue(".label-add input[name=label]") === "", "the field that was sent is empty again");
    }

    step("whiteboard: a process is placed on a live whiteboard through the dialogs around it (ADR-0142, ADR-0169)");
    {
      await page.goto(base + "/");
      const modelled = await page.evaluate(async () => {
        const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ space: "PLAT", type: "task", title: "A process on the whiteboard", properties: { priority: "low" } }) });
        return (await r.json()).item.key;
      });
      await page.goto(base + "/#/item/" + modelled);
      await page.click("#new-whiteboard");
      await page.waitForSelector("#whiteboard-frame");
      const modelledFile = page.url().split("/").pop();
      const live = page.frameLocator("#whiteboard-frame");
      await live.locator("body[data-live=on][data-state=open][data-keeper=true] .excalidraw canvas").first().waitFor();
      await live.locator("select.process:visible").selectOption("edit");
      await page.waitForSelector("#whiteboard-status:has-text('Select one process in the drawing first.')"); // nothing to edit yet
      await live.locator("select.process:visible").selectOption("new");
      await page.waitForSelector("dialog.bpmn-modeler[open] .djs-element[data-element-id^=StartEvent]");
      await page.click("dialog.bpmn-modeler button:has-text('Save diagram')");
      await page.waitForSelector("dialog.bpmn-modeler", { state: "detached" });
      await live.locator("body[data-elements='1']").waitFor(); // the model is a picture on the whiteboard
      let placed = 0;
      for (let i = 0; i < 50 && !placed; i++) {
        placed = (await (await page.request.get(base + `/api/items/${modelled}/whiteboards/${modelledFile}`)).json()).elements?.length || 0;
        if (!placed) await page.waitForTimeout(100);
      }
      check(placed === 1, "the picture of the process reaches the server, for everyone on the whiteboard: " + placed);
      await page.goto(base + "/#/item/" + modelled);
      await page.waitForSelector("#item-title, .item-layout");
    }

    step("create: an item made below a page is shown in its text in the same step (ADR-0020)");
    {
      await page.goto(base + "/");
      const host = await page.evaluate(async () => {
        const r = await fetch("/api/items", { method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ space: "PLAT", type: "page", title: "Meeting notes with a task" }) });
        return (await r.json()).item;
      });
      await page.goto(base + `/#/new?space=PLAT&parent=${host.key}`);
      await page.waitForSelector("#new-item [name=under]:checked");
      check(!(await page.isChecked("#new-item [name=embed]")), "showing it in the text is offered, not chosen beforehand");
      await page.uncheck("#new-item [name=under]");
      check(await page.isDisabled("#new-item [name=embed]"), "only what lies below the page can be shown in its text this way");
      await page.check("#new-item [name=under]");
      await page.check("#new-item [name=embed]");
      await page.fill("#new-item [name=title]", "Shown where it was made");
      await page.click("#new-item button[type=submit]");
      await page.waitForFunction(() => location.hash.startsWith("#/item/") && !location.hash.includes("new"));
      const hosted = await page.evaluate(async (id) => {
        const it = (await (await fetch("/api/items/" + id)).json()).item;
        const kids = (await (await fetch(`/api/spaces/PLAT/tree?parent=${id}`)).json()).items;
        return { embeds: it.body.filter((b) => b.kind === "embed").map((b) => b.ref), kids: kids.map((k) => k.id), titles: kids.map((k) => k.title) };
      }, host.id);
      check(hosted.titles.includes("Shown where it was made") && hosted.embeds.length === 1 && hosted.kids.includes(hosted.embeds[0]),
        "the new item lies below the page and its text embeds it: " + JSON.stringify(hosted));
      if (await page.locator("#edit-done").count()) await page.click("#edit-done");
    }

    step("engines: an administrator replaces the server's signing key on an engine's page (ADR-0152)");
    {
      const keyOf = async () => (await (await page.request.get(base + "/api/engines/client-metadata")).json()).jwks.keys[0].x;
      const before = await keyOf();
      await page.goto(base + "/#/admin");
      await page.click("#engine-new");
      await page.fill("#engine-settings [name=id]", "keyed");
      await page.fill("#engine-settings [name=name]", "Atlas with a new key");
      await page.fill("#engine-settings [name=baseURL]", "https://atlas.invalid");
      await page.click("#engine-settings button[type=submit]");
      await page.waitForSelector("#engine-client-key");
      await page.click("#engine-client-key summary");
      check(await page.getAttribute("#engine-client-key a", "href") === "/api/engines/client-metadata", "the page links the document the server names itself by");
      answer = false;
      await page.click("#engine-key-replace");
      await page.waitForTimeout(300);
      check(await keyOf() === before, "a question declined replaces nothing");
      answer = true;
      await page.click("#engine-key-replace");
      await page.waitForSelector("#engine-client-key .notice.success");
      check(await keyOf() !== before, "the document names a new key");
      answer = null;
    }

    step("direct messages: the paperclip refers to a task, which the sent message shows as a link (ADR-0304)");
    // Last, so the task it makes takes no key a step before expects.
    await page.goto(base + "/#/conversations");
    await page.click("#conv-list .conv-row:has-text('bert')");
    await page.waitForSelector("#conv-composer");
    // The paperclip refers to content: the search finds a task, the
    // reference stands below the field and, once sent, in the message as
    // the task it names (ADR-0304).
    check((await page.request.post(base + "/api/items", { data: { space: "PLAT", type: "task", title: "Referenced task", properties: { priority: "low" } } })).ok(), "a task to refer to");
    await page.click("#conv-attach");
    await page.fill("#conv-ref-q", "Referenced task");
    await page.click("#conv-ref-items button:has-text('Referenced task')");
    check((await page.inputValue("#conv-composer")).startsWith("[[item:"), "the reference is written into the field");
    await page.waitForSelector("#conv-drafted .conv-ref:has-text('Referenced task')");
    await page.press("#conv-composer", "Enter");
    await page.waitForSelector(".conv-message.own a.conv-ref[data-kind=item]:has-text('Referenced task')");
    check(((await page.getAttribute(".conv-message.own a.conv-ref[data-kind=item]", "href")) || "").startsWith("#/item/PLAT-"), "the reference leads to the task");

    check(problems.length === 0, problems.join("; "));
    console.log("ok");
  } catch (err) {
    await page.screenshot({ path: "failure.png", fullPage: true }).catch(() => {});
    console.error(err.message);
    console.error("failed in the step: " + current);
    // What the step left on the page tells an intermittent failure apart.
    const state = await page.evaluate(pageState).catch((e) => ({ unavailable: e.message }));
    console.error("page state: " + JSON.stringify(state, null, 2));
    if (problems.length) console.error(problems.join("\n"));
    process.exitCode = 1;
  } finally {
    await browser.close();
    sink.close();
    ckan.close();
    engine.close();
    feed.close();
    atlassian.close();
    repo.close();
    web.close();
  }
})();
