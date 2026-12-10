// Direct messages (ADR-0302): the view #/conversations
// lists one's conversations, the most recently active first, and opens a
// new one with the people chosen; #/conversations/<id> shows one of them,
// a day at a time (?day=YYYY-MM-DD, by default the newest), with a field
// to write in. One changes and deletes one's own messages in place and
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
import { get, post, put, del } from "./api.js";
import { h, mount, when, day as dayText } from "./dom.js";
import { t } from "./i18n.js";
import { askConfirm } from "./dialogs.js";
import { byActivity, continues, conversationHref, conversationName, countText, lastDay, mine, reactionName, sendsOnKey, unreadOf } from "./conversationparts.js";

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
          const name = conversationName(c, me, names);
          return h("li", { class: "conv-item" },
            h("a", {
              href: conversationHref(c.id),
              class: "conv-row" + (c.id === openID ? " active" : "") + (n ? " unread" : ""),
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
              title: n ? t("conv.markRead") : t("conv.markUnread"),
              "aria-label": (n ? t("conv.markRead") : t("conv.markUnread")) + ": " + name,
              onclick: () => mark(c.id, !n),
            }, n ? t("conv.markReadShort") : t("conv.markUnreadShort")));
        }))
        : h("p", { class: "muted", id: "conv-none", text: t("conv.none") }));
  };
  drawList();

  const main = h("section", { class: "conv-main", id: "conv-main" });
  let current = null;
  if (openID) {
    current = await openConversation(main, openID, params.get("day") || "", { me, reactions, reactionNames, names, changed,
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
async function openConversation(box, id, wanted, { me, reactions, reactionNames = [], names, changed, markUnread }) {
  let conversation;
  try {
    conversation = (await get("/api/conversations/" + encodeURIComponent(id))).conversation;
  } catch (err) {
    mount(box, h("p", { class: "error", role: "alert", text: err.message }));
    return null;
  }
  let shown = wanted && conversation.days.includes(wanted) ? wanted : lastDay(conversation);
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
          h("button", { type: "button", class: "primary", onclick: save }, t("common.save")),
          h("button", { type: "button", onclick: () => { editing = ""; draw(); } }, t("common.cancel"))));
      queueMicrotask(() => area.focus());
    } else {
      body = h("p", { class: "conv-text" }, m.text, m.edited ? h("span", { class: "muted conv-edited", title: when(m.edited), text: " " + t("conv.edited") }) : null);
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
    return h("li", { class: "conv-message" + (own ? " own" : "") + (head ? "" : " continued"), "data-id": m.id }, head, body, actions, reactionBar(m));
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
      await refreshConversation(true);
    } catch (err) {
      status.textContent = err.message;
    } finally {
      composer.disabled = false;
      composer.focus();
    }
  };
  composer.addEventListener("keydown", (ev) => { if (sendsOnKey(ev)) { ev.preventDefault(); send(); } });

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
  let unreadKnown = conversation.unread || 0;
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
      h("button", { type: "submit", class: "primary", id: "conv-send" }, t("conv.send"))),
    status);
  queueMicrotask(() => messages.lastElementChild?.scrollIntoView({ block: "nearest" }));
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
