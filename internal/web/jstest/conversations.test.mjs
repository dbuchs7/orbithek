// Unit tests of the parts of the direct-messages view (conversationparts.js,
// ADR-0302): the address of a conversation, its name, the
// order of the list, one's own reactions, how messages are grouped and
// which key sends. They run in Node.js without a browser:
//
//   node --test "internal/web/jstest/*.test.mjs"
import { test } from "node:test";
import assert from "node:assert/strict";
import { byActivity, continues, conversationHref, conversationName, countText, hitConversation, insertReference, isUnreadConversation, lastDay, mine, notificationConversation, others, reactionName, referenceTarget, referenceText, referencesIn, sendsOnKey, splitReferences, unreadOf } from "../static/assets/conversationparts.js";

const anna = { id: "u-anna", username: "anna" };
const ben = { id: "u-ben", username: "ben" };
const gone = { id: "u-gone", username: "" };

test("a conversation has an address, on a day when one is given", () => {
  assert.equal(conversationHref("01AB"), "#/conversations/01AB");
  assert.equal(conversationHref("01AB", "2026-12-10"), "#/conversations/01AB?day=2026-12-10");
  assert.equal(conversationHref("01AB", "2026-12-10", "m 7"), "#/conversations/01AB?day=2026-12-10&message=m%207");
  assert.equal(conversationHref("01AB", "", "m7"), "#/conversations/01AB?message=m7");
});

test("a search hit of a message leads to its message in its conversation", () => {
  const hit = { item: { key: "DM-3" }, comment: "m7", conversation: { id: "01AB", people: ["ben", ""], day: "2026-12-10" } };
  assert.deepEqual(hitConversation(hit, { gone: "deleted" }),
    { href: "#/conversations/01AB?day=2026-12-10&message=m7", name: "ben, deleted", day: "2026-12-10" });
  // The conversation itself, found without a message, opens on its newest day.
  assert.deepEqual(hitConversation({ conversation: { id: "01AB", people: [] } }, { alone: "only you" }),
    { href: "#/conversations/01AB", name: "only you", day: "" });
  assert.equal(hitConversation({ item: { key: "DOC-1" } }), null);
  assert.equal(hitConversation(null), null);
});

test("a conversation is named by the other people in it", () => {
  const c = { participants: [anna, ben, gone] };
  assert.deepEqual(others(c, "u-anna"), [ben, gone]);
  assert.equal(conversationName(c, "u-anna", { gone: "deleted" }), "ben, deleted");
  assert.equal(conversationName({ participants: [anna] }, "u-anna", { alone: "only you" }), "only you");
});

test("the list puts the most recently active conversation first", () => {
  const quiet = { id: "a", days: [], created: "2026-12-09T10:00:00Z" };
  const newer = { id: "b", days: [], created: "2026-12-10T10:00:00Z" };
  const old = { id: "c", days: ["2026-11-01", "2026-12-01"], created: "2026-01-01T00:00:00Z" };
  const recent = { id: "d", days: ["2026-12-10"], created: "2026-01-01T00:00:00Z" };
  const list = [quiet, old, newer, recent];
  assert.deepEqual(byActivity(list).map((c) => c.id), ["d", "c", "b", "a"]);
  assert.deepEqual(list.map((c) => c.id), ["a", "c", "b", "d"], "the given list stays as it was");
  assert.equal(lastDay(old), "2026-12-01");
  assert.equal(lastDay(quiet), "");
});

test("a reaction is one's own when one is among its people", () => {
  const m = { reactions: [{ reaction: "👍", people: ["u-anna", "u-ben"] }, { reaction: "🎉", people: ["u-ben"] }] };
  assert.equal(mine(m, "👍", "u-anna"), true);
  assert.equal(mine(m, "🎉", "u-anna"), false);
  assert.equal(mine({}, "👍", "u-anna"), false);
});

test("a reaction travels in the URL by its ASCII name", () => {
  const reactions = ["👍", "\u2764\uFE0F", "✅"];
  const names = ["thumbsup", "heart", "check"];
  assert.equal(reactionName(reactions, names, "👍"), "thumbsup");
  assert.equal(reactionName(reactions, names, "\u2764\uFE0F"), "heart");
  assert.equal(reactionName(reactions, names, "\u2764"), "heart");
  assert.equal(reactionName(reactions, names, "\u2705\uFE0F"), "check");
  assert.equal(reactionName(reactions, [], "👍"), "👍");
  assert.equal(reactionName(reactions, names, "🙈"), "🙈");
});

test("a message by the same author within five minutes continues the one before", () => {
  const a = { author: "u-anna", at: "2026-12-10T10:00:00Z" };
  assert.equal(continues(null, a), false);
  assert.equal(continues(a, { author: "u-anna", at: "2026-12-10T10:04:59Z" }), true);
  assert.equal(continues(a, { author: "u-anna", at: "2026-12-10T10:05:00Z" }), false);
  assert.equal(continues(a, { author: "u-ben", at: "2026-12-10T10:01:00Z" }), false);
  assert.equal(continues(a, { author: "u-anna", at: "2026-12-10T10:01:00Z", deleted: true }), false);
});

test("Enter sends, Shift+Enter and composing do not", () => {
  assert.equal(sendsOnKey({ key: "Enter" }), true);
  assert.equal(sendsOnKey({ key: "Enter", shiftKey: true }), false);
  assert.equal(sendsOnKey({ key: "Enter", isComposing: true }), false);
  assert.equal(sendsOnKey({ key: "a" }), false);
});

test("a conversation's unread messages are counted as the server tells them (ADR-0303)", () => {
  assert.equal(unreadOf({ unread: 3 }), 3);
  assert.equal(unreadOf({ unread: 0 }), 0);
  // Kept unread by hand where nobody else wrote, it is unread without a count.
  assert.equal(isUnreadConversation({ unread: 0, markedUnread: true }), true);
  assert.equal(isUnreadConversation({ unread: 2 }), true);
  assert.equal(isUnreadConversation({ unread: 0 }), false);
  assert.equal(isUnreadConversation(null), false);
  assert.equal(unreadOf({}), 0);
  assert.equal(unreadOf(null), 0);
  assert.equal(unreadOf({ unread: -2 }), 0);
  assert.equal(countText(0), "0");
  assert.equal(countText(7), "7");
  assert.equal(countText(99), "99");
  assert.equal(countText(100), "99+");
});

test("a notification of a message leads to its conversation (ADR-0303)", () => {
  assert.deepEqual(notificationConversation({ conversation: { id: "01AB", people: ["ben", ""] } }, { gone: "deleted" }),
    { href: "#/conversations/01AB", name: "ben, deleted" });
  assert.equal(notificationConversation({ kind: "CommentAdded", key: "DOC-1" }), null);
  assert.equal(notificationConversation(null), null);

});

test("a reference names an item or a file of an item by IDs alone", () => {
  assert.equal(referenceText({ kind: "item", item: "a1" }), "[[item:a1]]");
  assert.equal(referenceText({ kind: "file", item: "a1", file: "f2" }), "[[file:a1/f2]]");
});

test("a message is cut into its text and its references", () => {
  assert.deepEqual(splitReferences("See [[item:a1]] and [[file:a1/f2]]."), [
    "See ", { kind: "item", item: "a1" }, " and ", { kind: "file", item: "a1", file: "f2" }, ".",
  ]);
  assert.deepEqual(splitReferences("[[item:a1]]"), [{ kind: "item", item: "a1" }]);
  assert.deepEqual(splitReferences("plain"), ["plain"]);
  assert.deepEqual(splitReferences(""), []);
});

test("what only looks like a reference stays text", () => {
  for (const text of ["[[item:a1/f2]]", "[[file:a1]]", "[[page:a1]]", "[[item:]]", "[[item:a b]]", "[item:a1]"]) {
    assert.deepEqual(splitReferences(text), [text], text);
  }
});

test("the references of a text are listed once each", () => {
  assert.deepEqual(referencesIn("[[item:a1]] [[file:a1/f2]] [[item:a1]] text"), [
    { kind: "item", item: "a1" }, { kind: "file", item: "a1", file: "f2" },
  ]);
});

test("a reference inserted is set apart from the words around it", () => {
  const ref = { kind: "item", item: "a1" };
  assert.deepEqual(insertReference("", 0, 0, ref), { value: "[[item:a1]] ", caret: 12 });
  assert.deepEqual(insertReference("see", 3, 3, ref), { value: "see [[item:a1]] ", caret: 16 });
  assert.deepEqual(insertReference("see  now", 4, 4, ref), { value: "see [[item:a1]] now", caret: 15 });
  assert.deepEqual(insertReference("see this now", 4, 8, ref), { value: "see [[item:a1]] now", caret: 15 });
});

test("a reference leads to what it names, as the reader reads it", () => {
  const page = { id: "a1", key: "DOC-1", title: "Plan", type: "page" };
  assert.deepEqual(referenceTarget({ kind: "item", item: "a1" }, page),
    { kind: "item", name: "Plan", type: "page", href: "#/item/DOC-1" });
  const folder = { id: "b1", key: "PIC-2", title: "Trip", type: "folder" };
  assert.deepEqual(referenceTarget({ kind: "item", item: "b1" }, folder),
    { kind: "album", name: "Trip", href: "#/album?folder=PIC-2" });
  assert.deepEqual(referenceTarget({ kind: "file", item: "a1", file: "f2" }, page, { name: "Sketch.drawing.png", type: "image/png" }),
    { kind: "whiteboard", name: "Sketch", href: "#/whiteboard/DOC-1/f2" });
  assert.deepEqual(referenceTarget({ kind: "file", item: "a1", file: "f3" }, page, { name: "lake.jpg", type: "image/jpeg" }),
    { kind: "picture", name: "lake.jpg", href: "/api/items/a1/attachments/f3", thumbnail: "/api/items/a1/attachments/f3/thumbnail?edge=400" });
});
