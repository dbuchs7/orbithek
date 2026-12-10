// The oversight of direct messages (ADR-draft-direct-messages): the view
// #/inspection for holders of the system role inspection, and the card of
// the administration page that sets how long messages are kept.
//
// Administrators read no conversation they take no part in. An inspection
// is a separate role, granted on the administration page; every search and
// every reading needs a reason, which the log and the audit trail keep and
// which this view says before anything is asked. A held conversation is
// kept from the retention rules until it is released.
import { get, post, put, del } from "./api.js";
import { h, mount, when, day as dayText } from "./dom.js";
import { t } from "./i18n.js";
import { askConfirm, askText } from "./dialogs.js";

// inspectionView draws the inspection into show: find a person, list the
// conversations they take part in, read one, hold or release it. Every
// step that reads asks for a reason first.
export async function inspectionView(show, tools) {
  if (!tools.inspection) {
    show(h("h1", { text: t("insp.title") }), h("p", { class: "error", role: "alert", id: "insp-denied", text: t("insp.denied") }));
    return;
  }
  const status = h("div", { class: "status", role: "status" });
  const fail = (err) => status.replaceChildren(h("p", { class: "error", role: "alert", text: err.message }));
  const results = h("div", { id: "insp-results" });
  const reading = h("div", { id: "insp-reading" });
  const found = h("ul", { class: "conv-found", id: "insp-found" });
  const input = h("input", { type: "search", id: "insp-person", autocomplete: "off", placeholder: t("conv.findPerson"), "aria-label": t("conv.findPerson") });
  const reasonField = h("textarea", { id: "insp-reason", rows: 2, maxlength: 500, required: true, "aria-label": t("insp.reason") });

  let asked = 0;
  input.addEventListener("input", async () => {
    const q = input.value.trim();
    const n = ++asked;
    if (!q) { mount(found); return; }
    try {
      const { users } = await get("/api/conversations/people?q=" + encodeURIComponent(q));
      if (n === asked) mount(found, users.map((u) => h("li", {}, h("button", { type: "button", class: "link", "data-id": u.id, onclick: () => search(u) }, u.username))));
    } catch (err) { fail(err); }
  });

  const reason = () => {
    const r = reasonField.value.trim();
    if (!r) {
      fail(new Error(t("insp.reasonNeeded")));
      reasonField.focus();
    }
    return r;
  };

  // search lists the conversations of a person, with the reason given.
  const search = async (person) => {
    const r = reason();
    if (!r) return;
    status.replaceChildren();
    mount(found);
    input.value = person.username;
    try {
      const { conversations } = await post("/api/conversations/search", { person: person.id, reason: r });
      mount(reading);
      mount(results,
        h("h2", { text: t("insp.conversationsOf", { name: person.username }) }),
        conversations.length
          ? h("table", { class: "history", id: "insp-conversations" },
            h("tr", {}, h("th", { text: t("insp.people") }), h("th", { text: t("insp.opened") }), h("th", { text: t("insp.days") }), h("th", { text: t("insp.hold") }), h("th")),
            conversations.map((c) => conversationRow(c)))
          : h("p", { class: "muted", text: t("insp.noConversations") }));
    } catch (err) { fail(err); }
  };

  const peopleOf = (c) => c.participants.map((p) => p.username || t("conv.gone")).join(", ");

  const conversationRow = (c) => h("tr", { "data-id": c.id },
    h("td", { text: peopleOf(c) }),
    h("td", { text: when(c.created) }),
    h("td", { text: String(c.days.length) }),
    h("td", {}, c.held ? h("span", { class: "badge", title: c.holdReason, text: t("insp.held") }) : null),
    h("td", {},
      h("button", { type: "button", class: "link insp-read", onclick: () => inspect(c) }, t("insp.read")),
      " ",
      c.held
        ? h("button", { type: "button", class: "link insp-release", onclick: () => release(c) }, t("insp.release"))
        : h("button", { type: "button", class: "link insp-hold", onclick: () => hold(c) }, t("insp.holdAction"))));

  // inspect reads every message a conversation still holds, with the
  // reason given; the reading is recorded.
  const inspect = async (c) => {
    const r = reason();
    if (!r) return;
    if (!(await askConfirm(t("insp.readConfirm", { people: peopleOf(c) }), { ok: t("insp.read") }))) return;
    try {
      const res = await post(`/api/conversations/${encodeURIComponent(c.id)}/inspection`, { reason: r });
      const name = new Map(res.conversation.participants.map((p) => [p.id, p.username || t("conv.gone")]));
      mount(reading,
        h("h2", { text: t("insp.reading", { people: peopleOf(res.conversation) }) }),
        h("p", { class: "notice", id: "insp-recorded", text: t("insp.recorded") }),
        res.days.length ? res.days.map((d) => h("section", { class: "insp-day" },
          h("h3", { text: dayText(d.day) }),
          h("ol", { class: "conv-messages" }, d.messages.map((m) => h("li", { class: "conv-message" },
            h("div", { class: "conv-meta" }, h("strong", { text: name.get(m.author) ?? m.author }), " ", h("time", { class: "muted", datetime: m.at, text: when(m.at) })),
            m.deleted
              ? h("p", { class: "conv-text muted", text: t("conv.deleted") })
              : h("p", { class: "conv-text" }, m.text, m.edited ? h("span", { class: "muted conv-edited", text: " " + t("conv.edited") }) : null),
            m.reactions?.length ? h("p", { class: "muted" }, m.reactions.map((x) => `${x.reaction} ${x.people.map((p) => name.get(p) ?? p).join(", ")}`).join(" · ")) : null)))))
          : h("p", { class: "muted", text: t("insp.nothingKept") }));
      reading.scrollIntoView({ block: "start" });
    } catch (err) { fail(err); }
  };

  const hold = async (c) => {
    const r = await askText(t("insp.holdReason", { people: peopleOf(c) }), { ok: t("insp.holdAction") });
    if (r === null) return;
    try {
      await put(`/api/conversations/${encodeURIComponent(c.id)}/hold`, { reason: r });
      c.held = true;
      c.holdReason = r;
      redraw(c);
    } catch (err) { fail(err); }
  };

  const release = async (c) => {
    if (!(await askConfirm(t("insp.releaseConfirm", { people: peopleOf(c) }), { ok: t("insp.release"), danger: true }))) return;
    try {
      await del(`/api/conversations/${encodeURIComponent(c.id)}/hold`);
      c.held = false;
      c.holdReason = "";
      redraw(c);
    } catch (err) { fail(err); }
  };

  const redraw = (c) => {
    const old = results.querySelector(`tr[data-id="${CSS.escape(c.id)}"]`);
    old?.replaceWith(conversationRow(c));
  };

  show(
    h("h1", { text: t("insp.title") }),
    h("p", { class: "muted", text: t("insp.lead") }),
    h("section", { class: "card", id: "insp-find" },
      h("label", { class: "field" }, h("span", { text: t("insp.reason") }), reasonField),
      h("p", { class: "muted", text: t("insp.reasonHint") }),
      h("label", { class: "field" }, h("span", { text: t("insp.person") }), input),
      found),
    status,
    results,
    reading);
}

// conversationRetentionCard sets how long direct messages are kept: days
// of messages older than so many days, and conversations none of whose
// people has an account any more, after so many days; 0 keeps them. It
// tells what the rules saved would remove now and removes it on demand.
export async function conversationRetentionCard() {
  const { settings, minDays, maxDays } = await get("/api/conversations/retention");
  const field = (name, value) => h("input", { type: "number", name, id: "conv-retention-" + name, min: 0, max: maxDays, step: 1, value: String(value || 0) });
  const days = field("days", settings.days);
  const orphanDays = field("orphanDays", settings.orphanDays);
  const preview = h("p", { id: "conv-retention-preview", class: "muted", "aria-live": "polite" });
  const status = h("div", { class: "status", role: "status" });
  const fail = (err) => status.replaceChildren(h("p", { class: "error", role: "alert", text: err.message }));
  let saved = settings;
  const removes = (s) => s.days > 0 || s.orphanDays > 0;

  const showPreview = async () => {
    if (!removes(saved)) { preview.textContent = t("convkeep.keepsAll"); return; }
    try {
      const p = await get("/api/conversations/retention/preview");
      preview.textContent = t("convkeep.preview", { days: p.days, conversations: p.conversations });
    } catch (err) { fail(err); }
  };

  const save = h("button", { type: "button", class: "primary", id: "conv-retention-save", text: t("common.save"), onclick: async () => {
    const next = { days: Number(days.value) || 0, orphanDays: Number(orphanDays.value) || 0 };
    try {
      // Shortening the period is a decision to delete for good.
      const shorter = (a, b) => a > 0 && (b === 0 || a < b);
      if ((shorter(next.days, saved.days) || shorter(next.orphanDays, saved.orphanDays)) &&
        !(await askConfirm(t("convkeep.shorterConfirm"), { ok: t("common.save"), danger: true }))) return;
      saved = (await put("/api/conversations/retention", next)).settings;
      status.replaceChildren(h("p", { class: "notice success", text: t("common.saved") }));
      showPreview();
    } catch (err) { fail(err); }
  } });

  const run = h("button", { type: "button", class: "danger", id: "conv-retention-run", text: t("convkeep.runNow"), onclick: async () => {
    if (!removes(saved)) return fail(new Error(t("convkeep.saveFirst")));
    if (!(await askConfirm(t("convkeep.runConfirm"), { ok: t("convkeep.runNow"), danger: true }))) return;
    try {
      const r = await post("/api/conversations/retention/run");
      status.replaceChildren(h("p", { class: "notice", text: t("convkeep.ran", { days: r.days, conversations: r.conversations }) }));
      showPreview();
    } catch (err) { fail(err); }
  } });

  showPreview();
  return h("div", { id: "conv-retention" },
    h("p", { class: "muted", text: t("convkeep.note") }),
    h("label", { class: "field" }, h("span", { text: t("convkeep.days", { min: minDays }) }), days),
    h("label", { class: "field" }, h("span", { text: t("convkeep.orphanDays", { min: minDays }) }), orphanDays),
    h("p", { class: "muted", text: t("convkeep.held") }),
    preview,
    h("div", { class: "actions-row" }, save, run),
    status);
}
