// The parts of the direct-messages view (ADR-0302) that
// need no browser: the address of a conversation, its name from its
// people, the order of the list, whether a reaction is one's own and how
// a message is grouped with the one before it. They are tested in
// internal/web/jstest/conversations.test.mjs.

// conversationHref is the address of a conversation, on a day when one is
// given, and with a message to show when one is given.
export function conversationHref(id, day = "", message = "") {
  const query = [day ? "day=" + encodeURIComponent(day) : "", message ? "message=" + encodeURIComponent(message) : ""].filter(Boolean).join("&");
  return "#/conversations/" + encodeURIComponent(id) + (query ? "?" + query : "");
}

// others are the people of a conversation other than me; a conversation
// with oneself alone has none.
export function others(conversation, me) {
  return (conversation.participants || []).filter((p) => p.id !== me);
}

// conversationName names a conversation by the usernames of its other
// people, in the order given; gone is the word for an account that is no
// more, and alone the name of a conversation with nobody else.
export function conversationName(conversation, me, { gone = "?", alone = "" } = {}) {
  const names = others(conversation, me).map((p) => p.username || gone);
  return names.length ? names.join(", ") : alone;
}

// lastDay is the newest day with messages of a conversation, "" without
// any.
export function lastDay(conversation) {
  const days = conversation.days || [];
  return days.length ? days[days.length - 1] : "";
}

// byActivity orders conversations by their newest day with messages, the
// most recent first; those without messages follow by when they were
// opened, the newest first. It returns a new array.
export function byActivity(conversations) {
  return [...conversations].sort((a, b) => {
    const da = lastDay(a);
    const db = lastDay(b);
    if (da !== db) return da < db ? 1 : -1;
    return String(b.created || "").localeCompare(String(a.created || ""));
  });
}

// mine tells whether I gave a reaction of a message.
export function mine(message, reaction, me) {
  return (message.reactions || []).some((r) => r.reaction === reaction && r.people.includes(me));
}

// reactionName gives the ASCII name the server lists for a reaction, in
// the order of reactions, for the URL; an emoji arriving in another form
// matches without its variation selectors, and one without a name is
// sent as it is.
export function reactionName(reactions, names, reaction) {
  const bare = (s) => s.replace(/[\uFE0E\uFE0F]/g, "");
  const i = reactions.findIndex((r) => bare(r) === bare(reaction));
  return (i >= 0 && names[i]) || reaction;
}

// continues tells whether a message follows the one before it closely
// enough, by the same author within five minutes, to be shown without its
// author and time again.
export function continues(previous, message) {
  if (!previous || previous.author !== message.author || previous.deleted || message.deleted) return false;
  const gap = Date.parse(message.at) - Date.parse(previous.at);
  return gap >= 0 && gap < 5 * 60 * 1000;
}

// sendsOnKey tells whether a key press in the composer sends the message:
// Enter alone does; with Shift it starts a new line, and while a word is
// composed with an input method it does neither.
export function sendsOnKey(ev) {
  return ev.key === "Enter" && !ev.shiftKey && !ev.isComposing && !ev.ctrlKey && !ev.altKey && !ev.metaKey;
}

// unreadOf counts the messages of a conversation I have not read, as the
// server tells it (ADR-0303); 0 when it tells none.
export function unreadOf(conversation) {
  const n = Number(conversation?.unread);
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : 0;
}

// isUnreadConversation says whether a conversation is shown unread: it
// holds messages I have not read, or I keep it unread by hand where
// nobody else wrote (ADR-0303).
export function isUnreadConversation(conversation) {
  return unreadOf(conversation) > 0 || conversation?.markedUnread === true;
}

// countText writes a count for a badge: past 99 it says "99+".
export function countText(n) {
  return n > 99 ? "99+" : String(Math.max(0, Math.floor(n || 0)));
}

// notificationConversation is the conversation a notification of a message
// leads to (ADR-0303): its address and its name from its other people, or
// null for a notification of anything else; gone names an account that is
// no more.
export function notificationConversation(n, { gone = "?" } = {}) {
  const c = n?.conversation;
  if (!c || !c.id) return null;
  const people = (c.people || []).map((p) => p || gone);
  return { href: conversationHref(c.id), name: people.join(", ") };
}

// hitConversation is the conversation a search hit leads to
// (ADR-0305): the address of the message found on
// its day, the name from the other people and the day, or null for a hit
// of anything else; gone names an account that is no more, alone a
// conversation with nobody else.
export function hitConversation(hit, { gone = "?", alone = "" } = {}) {
  const c = hit?.conversation;
  if (!c || !c.id) return null;
  const people = (c.people || []).map((p) => p || gone);
  return { href: conversationHref(c.id, c.day || "", c.day ? hit.comment || "" : ""), name: people.length ? people.join(", ") : alone, day: c.day || "" };
}

// A message refers to content of the installation by a reference written
// into its text (ADR-0304): [[item:<id>]]
// for an item — a page, a task, an album's folder — and
// [[file:<item>/<file>]] for a file of an item — a picture or a drawing,
// which opens as a whiteboard. A reference names IDs only (D2), never a
// title, so every reader's browser asks the server what it may see of it
// (D10).
const ID = "[A-Za-z0-9_-]{1,64}";
const REFERENCE = new RegExp(`\\[\\[(item|file):(${ID})(?:/(${ID}))?\\]\\]`, "g");

// referenceText writes a reference into the text of a message.
export function referenceText(ref) {
  return ref.kind === "file" ? `[[file:${ref.item}/${ref.file}]]` : `[[item:${ref.item}]]`;
}

// splitReferences cuts the text of a message into its plain parts, as
// strings, and its references, as { kind, item, file }. A reference of an
// item that names a file, or of a file that names none, is no reference
// and stays text.
export function splitReferences(text) {
  const out = [];
  let at = 0;
  for (const m of String(text ?? "").matchAll(REFERENCE)) {
    const [whole, kind, item, file] = m;
    if ((kind === "item") === (file !== undefined)) continue;
    if (m.index > at) out.push(text.slice(at, m.index));
    out.push(kind === "file" ? { kind, item, file } : { kind, item });
    at = m.index + whole.length;
  }
  if (at < String(text ?? "").length) out.push(String(text).slice(at));
  return out;
}

// referencesIn lists the references of a text once each, in the order
// they first stand there.
export function referencesIn(text) {
  const seen = new Set();
  return splitReferences(text).filter((p) => typeof p !== "string" && !seen.has(referenceText(p)) && seen.add(referenceText(p)));
}

// insertReference puts a reference into value in place of what is chosen
// from start to end, set apart from the words around it by a space, and
// returns the new value and where the caret goes.
export function insertReference(value, start, end, ref) {
  const before = value.slice(0, start);
  const after = value.slice(end);
  const lead = before && !/\s$/u.test(before) ? " " : "";
  const tail = after && /^\s/u.test(after) ? "" : " ";
  const text = lead + referenceText(ref) + tail;
  return { value: before + text + after, caret: before.length + text.length };
}

// referenceTarget says what a reference shows once its item, and for a
// file the file, are read as the reader may see them: its kind (item,
// album, picture or whiteboard), its name and its address. folderType is
// the type of the album's folders, drawingSuffix the end of a drawing's
// file name (ADR-0053).
export function referenceTarget(ref, item, file = null, { folderType = "folder", drawingSuffix = ".drawing.png" } = {}) {
  const key = encodeURIComponent(item.key || item.id);
  if (ref.kind === "item") {
    const name = item.title || item.key || item.id;
    return item.type === folderType
      ? { kind: "album", name, href: "#/album?folder=" + key }
      : { kind: "item", name, type: item.type, href: "#/item/" + key };
  }
  if (file.name.endsWith(drawingSuffix)) {
    return { kind: "whiteboard", name: file.name.slice(0, -drawingSuffix.length) || file.name, href: `#/whiteboard/${key}/${encodeURIComponent(ref.file)}` };
  }
  const url = `/api/items/${encodeURIComponent(ref.item)}/attachments/${encodeURIComponent(ref.file)}`;
  return { kind: "picture", name: file.name, href: url, thumbnail: file.type?.startsWith("image/") ? url + "/thumbnail?edge=400" : "" };
}
