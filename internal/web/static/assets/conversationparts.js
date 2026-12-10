// The parts of the direct-messages view (ADR-draft-direct-messages) that
// need no browser: the address of a conversation, its name from its
// people, the order of the list, whether a reaction is one's own and how
// a message is grouped with the one before it. They are tested in
// internal/web/jstest/conversations.test.mjs.

// conversationHref is the address of a conversation, on a day when one is
// given.
export function conversationHref(id, day = "") {
  return "#/conversations/" + encodeURIComponent(id) + (day ? "?day=" + encodeURIComponent(day) : "");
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
