// Direct messages (ADR-0302): the view #/conversations
// lists one's conversations, the most recently active first, and opens a
// new one with the people chosen; #/conversations/<id> shows one of them,
// a day at a time (?day=YYYY-MM-DD, by default the newest), with a field
// to write in; ?message=<id> marks a message of that day and brings it
// into view, as a search hit leads there (ADR-0305). One changes and deletes one's own messages in place and
// reacts to any. The page's one stream of server-sent events tells which
// conversation changed, never what was written (app.js passes it on as
// the window event "orbithek:conversation"): the open one is read again,
// the list is read again with the unread messages the server counts.
//
// Read and unread are kept on the server (ADR-0303): opening a
// conversation while the page is in view marks it read, and so does a
// message arriving in the open one; a conversation is marked unread from
// the list or from its title, as a mail is.
//
// A conversation is an item in a hidden room that only its people read
// (D9); the server decides that, the view only shows what it is given.
// Messages are plain text, shown as text (ADR-0014).
//
// A message may refer to pages, tasks, album folders, pictures and
// whiteboards (ADR-0304): the paperclip
// beside the field to write in searches the installation and writes a
// reference of IDs into the text, which every reader's browser shows as
// what that reader may see of it, or as not available.
import { get, post, put, del } from "./api.js";
import { h, mount, when, day as dayText } from "./dom.js";
import { t } from "./i18n.js";
import { askConfirm, showDialog } from "./dialogs.js";
import { byActivity, continues, conversationHref, conversationName, countText, insertReference, isUnreadConversation, lastDay, mine, reactionName, referenceTarget, referenceText, referencesIn, sendsOnKey, splitReferences, unreadOf } from "./conversationparts.js";

// maxMessage is the longest message the server takes, in characters
// (item.MaxMessageRunes).
const maxMessage = 4000;

// conversationsView draws the list and, when the address names one, the
// conversation into show. tools carry me, the signed-in person's user ID,
// onLeave(fn), which stops listening when another view replaces this, and
// changed(), which has the header count unread messages again.
export async function conversationsView(show, arg, params, tools) {
  const me = tools.me;
  const openID = arg ? decodeURIComponent(arg) : "";
  const [{ conversations }, { reactions, names: reactionNames = [] }] = await Promise.all([
    get("/api/conversations"),
    get("/api/conversations/reactions"),
  ]);
  const names = { gone: t("conv.gone"), alone: t("conv.alone") };
  const changed = tools.changed || (() => {});
  let list = byActivity(conversations);

  const status = h("p", { class: "status", role: "status", id: "conv-list-status" });
  const reloadList = async () => {
    try {
      list = byActivity((await get("/api/conversations")).conversations);
      drawList();
    } catch { /* the list stays as it was */ }
  };
  // mark marks a conversation read, or with unread unread from the newest
  // message someone else wrote (ADR-0303).
  const mark = async (id, unread) => {
    try {
      await (unread ? del : put)(`/api/conversations/${encodeURIComponent(id)}/read`);
      status.textContent = "";
    } catch (err) {
      status.textContent = err.message;
    }
    await reloadList();
    changed();
  };

  const listBox = h("nav", { class: "conv-list", id: "conv-list", "aria-label": t("conv.list") });
  const drawList = () => {
    mount(listBox,
      list.length
        ? h("ul", {}, list.map((c) => {
          const n = c.id === openID ? 0 : unreadOf(c);
          // Unread is also a conversation kept unread by hand, where
          // nobody else wrote (ADR-0303): shown bold, without a count.
          const isUnread = c.id !== openID && isUnreadConversation(c);
          const name = conversationName(c, me, names);
          return h("li", { class: "conv-item" },
            h("a", {
              href: conversationHref(c.id),
              class: "conv-row" + (c.id === openID ? " active" : "") + (isUnread ? " unread" : ""),
              "aria-current": c.id === openID ? "page" : null,
              "data-id": c.id,
            },
            h("span", { class: "conv-row-name", text: name }),
            h("span", { class: "conv-row-day muted", text: lastDay(c) ? dayText(lastDay(c)) : t("conv.noMessages") }),
            n ? h("span", { class: "conv-badge", title: t("conv.unreadCount", { n }), "aria-label": t("conv.unreadCount", { n }), text: countText(n) }) : null),
            // The open conversation is read as long as it is open.
            c.id === openID || !lastDay(c) ? null : h("button", {
              type: "button",
              class: "link conv-mark",
              "data-id": c.id,
              title: isUnread ? t("conv.markRead") : t("conv.markUnread"),
              "aria-label": (isUnread ? t("conv.markRead") : t("conv.markUnread")) + ": " + name,
              onclick: () => mark(c.id, !isUnread),
            }, isUnread ? t("conv.markReadShort") : t("conv.markUnreadShort")));
        }))
        : h("p", { class: "muted", id: "conv-none", text: t("conv.none") }));
  };
  drawList();

  const main = h("section", { class: "conv-main", id: "conv-main" });
  let current = null;
  if (openID) {
    current = await openConversation(main, openID, params.get("day") || "", { me, found: params.get("message") || "", reactions, reactionNames, names, changed,
      markUnread: async () => {
        await mark(openID, true);
        location.hash = "#/conversations";
      } });
  } else {
    mount(main, h("p", { class: "muted conv-hint", text: t("conv.choose") }));
  }

  show(
    h("div", { class: "conv-head" },
      h("h1", { text: t("conv.title") }),
      h("button", { type: "button", id: "conv-new", class: "primary", onclick: () => newForm.toggle() }, t("conv.new"))),
    newConversationForm(me),
    h("div", { class: "conv-layout" + (openID ? " open" : "") }, h("div", { class: "conv-side" }, listBox, status), main));

  // The page's stream says which conversation changed. The open one is
  // read again, and marked read; the list is read again, so a new
  // conversation someone opened with one appears and the others show
  // their unread messages.
  const onChange = async (ev) => {
    const id = ev.detail?.conversation || "";
    if (current && id === openID) await current.refresh();
    await reloadList();
  };
  window.addEventListener("orbithek:conversation", onChange);
  tools.onLeave(() => window.removeEventListener("orbithek:conversation", onChange));
  if (current) tools.onLeave(current.leave);
}

// newForm is the form that opens a conversation; newConversationForm makes
// it and newForm.toggle shows or hides it.
const newForm = { toggle: () => {} };

// newConversationForm finds people by part of their username and opens
// the conversation with those chosen, or the one there is with them.
function newConversationForm(me) {
  const chosen = new Map();
  const status = h("p", { class: "status", role: "status" });
  const found = h("ul", { class: "conv-found", id: "conv-found" });
  const chips = h("div", { class: "card-chips", id: "conv-chosen" });
  const input = h("input", { type: "search", id: "conv-person", autocomplete: "off", placeholder: t("conv.findPerson"), "aria-label": t("conv.findPerson") });
  const openButton = h("button", { type: "submit", class: "primary", id: "conv-open", disabled: true }, t("conv.open"));
  const form = h("form", { class: "conv-new side-card", id: "conv-new-form", hidden: true },
    h("h2", { text: t("conv.newTitle") }),
    h("p", { class: "muted", text: t("conv.newHint") }),
    input, found, chips,
    h("div", { class: "actions" }, openButton,
      h("button", { type: "button", onclick: () => { form.hidden = true; } }, t("common.cancel"))),
    status);
  newForm.toggle = () => {
    form.hidden = !form.hidden;
    if (!form.hidden) input.focus();
  };

  const drawChips = () => {
    mount(chips, [...chosen].map(([id, name]) => h("span", { class: "card-chip" }, name,
      h("button", { type: "button", class: "link", "aria-label": t("conv.remove", { name }), onclick: () => { chosen.delete(id); drawChips(); } }, "×"))));
    openButton.disabled = chosen.size === 0;
  };

  let asked = 0;
  input.addEventListener("input", async () => {
    const q = input.value.trim();
    const n = ++asked;
    if (!q) { mount(found); return; }
    try {
      const { users } = await get("/api/conversations/people?q=" + encodeURIComponent(q));
      if (n !== asked) return;
      mount(found, users.filter((u) => u.id !== me && !chosen.has(u.id)).map((u) => h("li", {},
        h("button", { type: "button", class: "link", "data-id": u.id, onclick: () => {
          chosen.set(u.id, u.username);
          input.value = "";
          mount(found);
          drawChips();
          input.focus();
        } }, u.username))));
    } catch (err) {
      status.textContent = err.message;
    }
  });

  form.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    openButton.disabled = true;
    try {
      const res = await post("/api/conversations", { people: [...chosen.keys()] });
      location.hash = conversationHref(res.conversation.id);
    } catch (err) {
      status.textContent = err.message;
      openButton.disabled = false;
    }
  });
  return form;
}

// openConversation draws one conversation into box and returns
// { refresh }, which reads the day shown again when it is the newest.
async function openConversation(box, id, wanted, { me, found = "", reactions, reactionNames = [], names, changed, markUnread }) {
  let conversation;
  try {
    conversation = (await get("/api/conversations/" + encodeURIComponent(id))).conversation;
  } catch (err) {
    mount(box, h("p", { class: "error", role: "alert", text: err.message }));
    return null;
  }
  let shown = wanted && conversation.days.includes(wanted) ? wanted : lastDay(conversation);
  const resolve = referenceResolver();
  const people = new Map(conversation.participants.map((p) => [p.id, p.username || names.gone]));
  const who = (id) => (id === me ? t("common.you") : people.get(id) ?? id);

  const status = h("p", { class: "status", role: "status" });
  const messages = h("ol", { class: "conv-messages", id: "conv-messages", "aria-live": "polite" });
  const days = h("select", { id: "conv-day", "aria-label": t("conv.day") });
  const drawDays = () => {
    mount(days, (conversation.days.length ? conversation.days : [""]).map((d) =>
      h("option", { value: d, selected: d === shown }, d ? dayText(d) : t("conv.noMessages"))));
    days.disabled = conversation.days.length < 2;
  };
  days.addEventListener("change", () => { shown = days.value; history.replaceState(history.state, "", conversationHref(id, shown)); load(); });

  // editing holds the message being changed, so a refresh does not undo
  // what is being typed.
  let editing = "";

  const reactionBar = (m) => {
    const given = (m.reactions || []).map((r) => h("button", {
      type: "button",
      class: "conv-reaction" + (r.people.includes(me) ? " mine" : ""),
      "aria-pressed": r.people.includes(me) ? "true" : "false",
      title: r.people.map(who).join(", "),
      onclick: () => react(m, r.reaction),
    }, r.reaction + " " + r.people.length));
    const palette = h("div", { class: "conv-palette", hidden: true, role: "group", "aria-label": t("conv.react") },
      reactions.map((r) => h("button", { type: "button", class: "conv-reaction", "aria-label": r, onclick: () => { palette.hidden = true; react(m, r); } }, r)));
    const add = h("button", { type: "button", class: "conv-add-reaction link", title: t("conv.react"), "aria-label": t("conv.react"), "aria-expanded": "false",
      onclick: () => { palette.hidden = !palette.hidden; add.setAttribute("aria-expanded", String(!palette.hidden)); } }, "+");
    return h("div", { class: "conv-reactions" }, given, m.deleted ? null : add, palette);
  };

  const row = (m, previous) => {
    const own = m.author === me;
    const head = continues(previous, m) ? null : h("div", { class: "conv-meta" },
      h("strong", { text: who(m.author) }), " ", h("time", { class: "muted", datetime: m.at, text: when(m.at) }));
    let body;
    if (m.deleted) {
      body = h("p", { class: "conv-text muted", text: t("conv.deleted") });
    } else if (editing === m.id) {
      const area = h("textarea", { class: "conv-edit", maxlength: maxMessage, rows: 3, "aria-label": t("conv.editMessage") });
      area.value = m.text;
      const save = async () => {
        try {
          await put(`/api/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(m.id)}`, { text: area.value });
          editing = "";
          await load();
        } catch (err) { status.textContent = err.message; }
      };
      area.addEventListener("keydown", (ev) => {
        if (sendsOnKey(ev)) { ev.preventDefault(); save(); }
        if (ev.key === "Escape") { editing = ""; draw(); }
      });
      body = h("div", { class: "conv-editing" }, area,
        h("div", { class: "actions" },
          attachButton(area, "conv-edit-attach"),
          h("button", { type: "button", class: "primary", onclick: save }, t("common.save")),
          h("button", { type: "button", onclick: () => { editing = ""; draw(); } }, t("common.cancel"))));
      queueMicrotask(() => area.focus());
    } else {
      body = h("p", { class: "conv-text" }, messageParts(m.text, resolve), m.edited ? h("span", { class: "muted conv-edited", title: when(m.edited), text: " " + t("conv.edited") }) : null);
    }
    const actions = own && !m.deleted && editing !== m.id ? h("div", { class: "conv-actions" },
      h("button", { type: "button", class: "link conv-edit-button", onclick: () => { editing = m.id; draw(); } }, t("common.edit")),
      h("button", { type: "button", class: "link danger conv-delete-button", onclick: async () => {
        if (!(await askConfirm(t("conv.deleteConfirm"), { ok: t("common.delete"), danger: true }))) return;
        try {
          await del(`/api/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(m.id)}`);
          await load();
        } catch (err) { status.textContent = err.message; }
      } }, t("common.delete"))) : null;
    return h("li", { class: "conv-message" + (own ? " own" : "") + (head ? "" : " continued") + (m.id === found ? " conv-found" : ""), "data-id": m.id }, head, body, actions, reactionBar(m));
  };

  let list = [];
  const draw = () => {
    mount(messages, list.length
      ? list.map((m, i) => row(m, list[i - 1]))
      : h("li", { class: "muted conv-empty", text: t("conv.empty") }));
  };

  const react = async (m, reaction) => {
    const path = `/api/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(m.id)}/reactions/${encodeURIComponent(reactionName(reactions, reactionNames, reaction))}`;
    try {
      const res = mine(m, reaction, me) ? (await del(path), null) : await put(path);
      if (res?.message) Object.assign(m, res.message);
      else await load();
      draw();
    } catch (err) { status.textContent = err.message; }
  };

  const load = async () => {
    if (!shown) { list = []; draw(); return; }
    try {
      const res = await get(`/api/conversations/${encodeURIComponent(id)}/messages?day=${encodeURIComponent(shown)}`);
      list = res.messages;
      status.textContent = "";
      draw();
    } catch (err) { status.textContent = err.message; }
  };

  // The field to write in sends with Enter; a new message lands on today,
  // which is shown afterwards.
  const composer = h("textarea", { id: "conv-composer", class: "conv-composer", maxlength: maxMessage, rows: 2, placeholder: t("conv.write"), "aria-label": t("conv.write") });
  const send = async () => {
    const text = composer.value;
    if (!text.trim()) return;
    composer.disabled = true;
    try {
      await post(`/api/conversations/${encodeURIComponent(id)}/messages`, { text });
      composer.value = "";
      drawDrafted();
      await refreshConversation(true);
    } catch (err) {
      status.textContent = err.message;
    } finally {
      composer.disabled = false;
      composer.focus();
    }
  };
  composer.addEventListener("keydown", (ev) => { if (sendsOnKey(ev)) { ev.preventDefault(); send(); } });
  // The references the draft holds stand below it by what they name, each
  // to take out again.
  const drafted = h("ul", { class: "conv-drafted", id: "conv-drafted", "aria-label": t("conv.refsInDraft") });
  const drawDrafted = () => mount(drafted, referencesIn(composer.value).map((ref) => h("li", { class: "card-chip" },
    referenceView(ref, resolve),
    h("button", { type: "button", class: "link", "aria-label": t("conv.refRemove"), title: t("conv.refRemove"), onclick: () => {
      composer.value = composer.value.split(referenceText(ref)).join("").replace(/ {2,}/g, " ");
      drawDrafted();
      composer.focus();
    } }, "×"))));
  composer.addEventListener("input", drawDrafted);

  // refreshConversation reads the conversation's days again; the newest
  // day is followed when it was shown, or when one has just written.
  const refreshConversation = async (follow = false) => {
    const wasNewest = shown === lastDay(conversation);
    try {
      conversation = (await get("/api/conversations/" + encodeURIComponent(id))).conversation;
    } catch (err) { status.textContent = err.message; return; }
    if (follow || wasNewest) shown = lastDay(conversation);
    drawDays();
    await load();
    messages.lastElementChild?.scrollIntoView({ block: "nearest" });
  };

  // markRead marks the conversation read while the page is in view, so
  // a message that arrives in a tab in the background stays unread
  // (ADR-0303).
  // A conversation kept unread by hand counts too, so reading it counts
  // the badges again.
  let unreadKnown = (conversation.unread || 0) + (conversation.markedUnread ? 1 : 0);
  const markRead = async () => {
    if (document.visibilityState !== "visible") return;
    try {
      const res = await put(`/api/conversations/${encodeURIComponent(id)}/read`);
      if (unreadKnown || res.unread) changed();
      unreadKnown = res.unread;
    } catch { /* it stays unread; nothing else depends on it */ }
  };
  const onVisible = () => { if (document.visibilityState === "visible") markRead(); };
  document.addEventListener("visibilitychange", onVisible);

  drawDays();
  await load();
  mount(box,
    h("div", { class: "conv-title" },
      h("a", { href: "#/conversations", class: "conv-back link", "aria-label": t("conv.back") }, "←"),
      h("h2", { id: "conv-name", text: conversationName(conversation, me, names) }),
      days,
      conversation.days.length ? h("button", { type: "button", class: "link conv-mark-unread", id: "conv-mark-unread", onclick: markUnread }, t("conv.markUnread")) : null),
    messages,
    h("form", { class: "conv-write", onsubmit: (ev) => { ev.preventDefault(); send(); } },
      composer,
      attachButton(composer, "conv-attach"),
      h("button", { type: "submit", class: "primary", id: "conv-send" }, t("conv.send"))),
    drafted,
    status);
  // The message a search found stands in the middle of the view, else
  // the newest at the bottom.
  const target = found && [...messages.children].find((li) => li.dataset.id === found);
  queueMicrotask(() => (target ? target.scrollIntoView({ block: "center" }) : messages.lastElementChild?.scrollIntoView({ block: "nearest" })));
  await markRead();
  return {
    refresh: async () => {
      unreadKnown = Math.max(unreadKnown, 1);
      if (!editing) await refreshConversation();
      await markRead();
    },
    leave: () => document.removeEventListener("visibilitychange", onVisible),
  };
}

// referenceResolver reads what references name, each item and each item's
// list of files once while the conversation is open, as the reader may see
// them. resolve(ref) resolves to what referenceTarget makes of it, or to
// null for what the reader may not read or what is gone (D10: the two are
// told apart nowhere); resolve.known(ref) answers what is already read, or
// undefined.
function referenceResolver() {
  const items = new Map();
  const files = new Map();
  const asked = new Map();
  const known = new Map();
  const once = (cache, key, load) => {
    if (!cache.has(key)) cache.set(key, load());
    return cache.get(key);
  };
  const resolve = (ref) => once(asked, referenceText(ref), async () => {
    let target = null;
    try {
      const item = await once(items, ref.item, () => get("/api/items/" + encodeURIComponent(ref.item)).then((r) => r.item));
      if (ref.kind === "item") {
        target = referenceTarget(ref, item);
      } else {
        const list = await once(files, ref.item, () => get(`/api/items/${encodeURIComponent(ref.item)}/attachments`).then((r) => r.attachments));
        const file = list.find((a) => a.id === ref.file);
        target = file ? referenceTarget(ref, item, file) : null;
      }
    } catch { /* not readable, or gone */ }
    known.set(referenceText(ref), target);
    return target;
  });
  resolve.known = (ref) => known.get(referenceText(ref));
  return resolve;
}

// messageParts shows the text of a message with its references in place.
function messageParts(text, resolve) {
  return splitReferences(text).map((part) => typeof part === "string" ? part : referenceView(part, resolve));
}

// referenceView shows one reference: what it names as a link, a picture
// with its thumbnail, or "not available"; while it is read, a placeholder.
function referenceView(ref, resolve) {
  const known = resolve.known(ref);
  if (known !== undefined) return targetView(known);
  const box = h("span", { class: "conv-ref loading", "aria-busy": "true", text: "…" });
  resolve(ref).then((target) => box.replaceWith(targetView(target)));
  return box;
}

// targetView draws what a reference names once it is read.
function targetView(target) {
  if (!target) return h("span", { class: "conv-ref gone", text: t("conv.refGone") });
  const kind = { album: t("conv.refAlbum"), picture: t("conv.refPicture"), whiteboard: t("conv.refWhiteboard") }[target.kind] ?? target.type;
  if (target.kind === "picture") {
    return h("a", { class: "conv-ref conv-ref-picture", href: target.href, target: "_blank", rel: "noopener", "data-kind": target.kind },
      target.thumbnail ? h("img", { src: target.thumbnail, alt: target.name, loading: "lazy" }) : null,
      h("span", { class: "conv-ref-kind", text: kind }), " ", h("span", { class: "conv-ref-name", text: target.name }));
  }
  return h("a", { class: "conv-ref", href: target.href, "data-kind": target.kind },
    h("span", { class: "conv-ref-kind", text: kind }), " ", h("span", { class: "conv-ref-name", text: target.name }));
}

// attachButton is the paperclip beside a field: it searches the
// installation and puts what is chosen into the field where the caret is.
function attachButton(area, id) {
  return h("button", { type: "button", class: "conv-attach", id, title: t("conv.refAdd"), "aria-label": t("conv.refAdd"), onclick: async () => {
    const start = area.selectionStart ?? area.value.length;
    const end = area.selectionEnd ?? start;
    const ref = await chooseReference();
    if (!ref) { area.focus(); return; }
    const next = insertReference(area.value, start, end, ref);
    if (next.value.length > maxMessage) return;
    area.value = next.value;
    area.focus();
    area.selectionStart = area.selectionEnd = next.caret;
    area.dispatchEvent(new Event("input"));
  } }, paperclip());
}

// paperclip is the symbol of the button that adds a reference.
function paperclip() {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  for (const [k, v] of Object.entries({ viewBox: "0 0 24 24", width: "18", height: "18", "aria-hidden": "true", fill: "none", stroke: "currentColor", "stroke-width": "2", "stroke-linecap": "round", "stroke-linejoin": "round" })) svg.setAttribute(k, v);
  const path = document.createElementNS(ns, "path");
  path.setAttribute("d", "M21 11.5l-8.6 8.6a5 5 0 0 1-7.1-7.1l8.6-8.6a3.3 3.3 0 0 1 4.7 4.7l-8.6 8.6a1.7 1.7 0 0 1-2.4-2.4l7.9-7.9");
  svg.append(path);
  return svg;
}

// chooseReference searches pages and tasks, album folders, pictures and
// whiteboards the reader may read, through the routes every view uses,
// and resolves to the reference chosen, or to null.
function chooseReference() {
  return new Promise((resolve) => {
    const input = h("input", { type: "search", id: "conv-ref-q", autocomplete: "off", placeholder: t("conv.refSearch"), "aria-label": t("conv.refSearch") });
    const results = h("div", { class: "conv-ref-results", id: "conv-ref-results", "aria-live": "polite" },
      h("p", { class: "muted", text: t("conv.refHint") }));
    const dialog = h("dialog", { class: "note-dialog conv-ref-dialog", id: "conv-ref-dialog", "aria-labelledby": "conv-ref-title" },
      h("div", { class: "note-form" },
        h("h2", { id: "conv-ref-title", text: t("conv.refTitle") }),
        input, results,
        h("div", { class: "actions-row" },
          h("button", { type: "button", class: "link", text: t("common.cancel"), onclick: () => close(null) }))));
    const close = showDialog(dialog, { onClose: (ref) => resolve(ref ?? null), focus: input });

    const choice = (ref, attrs, ...content) => h("li", {},
      h("button", { type: "button", class: "conv-ref-choice", ...attrs, onclick: () => close(ref) }, ...content));
    const section = (title, id, rows) => rows.length
      ? h("section", { class: "conv-ref-section", id }, h("h3", { text: title }), h("ul", {}, rows))
      : null;
    const picture = (p) => `/api/items/${encodeURIComponent(p.item.id)}/attachments/${encodeURIComponent(p.attachment.id)}/thumbnail?edge=400`;

    let asked = 0;
    let timer = 0;
    const search = async () => {
      const q = input.value.trim();
      const n = ++asked;
      if (!q) { mount(results, h("p", { class: "muted", text: t("conv.refHint") })); return; }
      const query = encodeURIComponent(q);
      const none = (key) => () => ({ [key]: [] });
      const [items, folders, pictures, drawings] = await Promise.all([
        get("/api/search?limit=8&q=" + query).catch(none("hits")),
        get("/api/search?limit=5&type=folder&q=" + query).catch(none("hits")),
        get("/api/album?limit=8&kind=image&q=" + query).catch(none("pictures")),
        get("/api/album?limit=5&kind=drawing&q=" + query).catch(none("pictures")),
      ]);
      if (n !== asked) return;
      // Conversations and their days are no content to refer to; folders
      // stand under albums.
      const found = [
        section(t("conv.refItems"), "conv-ref-items", items.hits.filter((x) => !["conversation", "folder"].includes(x.item.type)).map((x) =>
          choice({ kind: "item", item: x.item.id }, { "data-key": x.item.key },
            h("span", { class: "conv-ref-kind", text: x.item.type }), " ", h("span", { text: x.item.title || x.item.key }), " ", h("span", { class: "muted", text: x.item.key })))),
        section(t("conv.refAlbums"), "conv-ref-albums", folders.hits.filter((x) => x.item.type === "folder").map((x) =>
          choice({ kind: "item", item: x.item.id }, { "data-key": x.item.key }, h("span", { text: x.item.title || x.item.key })))),
        section(t("conv.refPictures"), "conv-ref-pictures", pictures.pictures.filter((p) => !p.drawing && !p.video).map((p) =>
          choice({ kind: "file", item: p.item.id, file: p.attachment.id }, { "data-file": p.attachment.id },
            h("img", { src: picture(p), alt: "", loading: "lazy" }), h("span", { text: p.attachment.name })))),
        section(t("conv.refWhiteboards"), "conv-ref-whiteboards", drawings.pictures.filter((p) => p.drawing).map((p) =>
          choice({ kind: "file", item: p.item.id, file: p.first || p.attachment.id }, { "data-file": p.first || p.attachment.id },
            h("span", { text: p.attachment.name.replace(/\.drawing\.png$/, "") }), " ", h("span", { class: "muted", text: p.item.title || p.item.key || "" })))),
      ].filter(Boolean);
      mount(results, found.length ? found : h("p", { class: "muted", id: "conv-ref-none", text: t("conv.refNone") }));
    };
    input.addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(search, 200); });
    input.addEventListener("keydown", (ev) => { if (ev.key === "Enter") { ev.preventDefault(); clearTimeout(timer); search(); } });
  });
}
