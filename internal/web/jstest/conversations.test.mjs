// Unit tests of the parts of the direct-messages view (conversationparts.js,
// ADR-0302): the address of a conversation, its name, the
// order of the list, one's own reactions, how messages are grouped and
// which key sends. They run in Node.js without a browser:
//
//   node --test "internal/web/jstest/*.test.mjs"
import { test } from "node:test";
import assert from "node:assert/strict";
import { byActivity, continues, conversationHref, conversationName, countText, lastDay, mine, notificationConversation, reactionName, others, sendsOnKey, unreadOf } from "../static/assets/conversationparts.js";

const anna = { id: "u-anna", username: "anna" };
const ben = { id: "u-ben", username: "ben" };
const gone = { id: "u-gone", username: "" };

test("a conversation has an address, on a day when one is given", () => {
  assert.equal(conversationHref("01AB"), "#/conversations/01AB");
  assert.equal(conversationHref("01AB", "2026-12-10"), "#/conversations/01AB?day=2026-12-10");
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
