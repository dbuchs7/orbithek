// Unit tests of the parts of the command palette (paletteparts.js,
// ADR-0207): how what is typed matches names, their order, the recently
// opened items and the keys that open it. They run in Node.js without a
// browser and without dependencies:
//
//   node --test "internal/web/jstest/*.test.mjs"
//
// The palette itself is in e2e/smoke.cjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { RECENT, opens, opensNew, rank, remember, score, typedType } from "../static/assets/paletteparts.js";

test("the letters typed match in their order", () => {
  assert.ok(score("tdn", "Today's daily note") > 0);
  assert.equal(score("ndt", "Today's daily note"), -1);
  assert.equal(score("x", "Calendar"), -1);
  assert.equal(score("", "anything"), 0);
  // Accents and case do not matter.
  assert.ok(score("ubersicht", "Übersicht") > 0);
  // Word starts and a prefix count more than letters inside words.
  assert.ok(score("cal", "Calendar") > score("cal", "Local alarm"));
  assert.ok(score("rm", "Reading mode") > score("rm", "Platform"));
});

test("matches come best first, ties in their order", () => {
  const entries = ["Light or dark look", "Calendar", "Query", "Go to Calendar room"];
  assert.deepEqual(rank("cal", entries, (e) => e), ["Calendar", "Go to Calendar room"]);
  assert.deepEqual(rank("", entries, (e) => e), entries);
  assert.deepEqual(rank("zzz", entries, (e) => e), []);
});

test("recently opened items are remembered once, newest first, bounded", () => {
  let list = [];
  list = remember(list, { key: "PLAT-1", title: "One" });
  list = remember(list, { key: "PLAT-2", title: "Two" });
  list = remember(list, { key: "PLAT-1", title: "One, renamed" });
  assert.deepEqual(list, [{ key: "PLAT-1", title: "One, renamed" }, { key: "PLAT-2", title: "Two" }]);
  for (let i = 0; i < 30; i++) list = remember(list, { key: "K-" + i, title: "" });
  assert.equal(list.length, RECENT);
  assert.equal(list[0].key, "K-29");
  // What a browser kept that is not a list, or broken entries, is dropped.
  assert.deepEqual(remember("junk", { key: "A", title: 1 }), [{ key: "A", title: "1" }]);
  assert.deepEqual(remember([null, { title: "x" }], { key: "A" }), [{ key: "A", title: "" }]);
});

test("Ctrl+Shift+P opens the palette anywhere, Ctrl+K outside a text being edited", () => {
  assert.equal(opens({ ctrlKey: true, shiftKey: true, key: "P" }, true), true);
  assert.equal(opens({ metaKey: true, shiftKey: true, key: "p" }, false), true);
  assert.equal(opens({ ctrlKey: true, key: "k" }, false), true);
  assert.equal(opens({ ctrlKey: true, key: "k" }, true), false);
  assert.equal(opens({ ctrlKey: true, shiftKey: true, key: "k" }, false), false);
  assert.equal(opens({ ctrlKey: true, altKey: true, key: "k" }, false), false);
  assert.equal(opens({ key: "k" }, false), false);
  assert.equal(opens({ ctrlKey: true, key: "p" }, false), false);
});

test("Alt+Shift+N opens the palette for creating, by the key's place", () => {
  const ev = (o) => ({ ctrlKey: false, metaKey: false, altKey: false, shiftKey: false, code: "", ...o });
  assert.equal(opensNew(ev({ altKey: true, shiftKey: true, code: "KeyN" })), true);
  // A Mac's Option key types a character, but the key's place stays.
  assert.equal(opensNew(ev({ altKey: true, shiftKey: true, code: "KeyN", key: "˜" })), true);
  assert.equal(opensNew(ev({ altKey: true, code: "KeyN" })), false);
  assert.equal(opensNew(ev({ altKey: true, shiftKey: true, ctrlKey: true, code: "KeyN" })), false);
  assert.equal(opensNew(ev({ altKey: true, shiftKey: true, code: "KeyD" })), false);
});

test("type: title names a type and the title of the new item", () => {
  const names = ["page", "task", "topic", "daily-note", "Meeting"];
  assert.deepEqual(typedType("task: Buy milk", names), { type: "task", title: "Buy milk" });
  assert.deepEqual(typedType("  Task :  Buy milk  ", names), { type: "task", title: "Buy milk" });
  // A beginning that only one name has is enough; an exact name wins.
  assert.deepEqual(typedType("me: Weekly", names), { type: "Meeting", title: "Weekly" });
  assert.deepEqual(typedType("ta: x", names), { type: "task", title: "x" });
  assert.equal(typedType("t: x", names), null, "task and topic both begin with t");
  // Accents and case aside; a colon in the title stays.
  assert.deepEqual(typedType("méeting: 10:30 review", names), { type: "Meeting", title: "10:30 review" });
  // Nothing typed after the colon is an empty title.
  assert.deepEqual(typedType("page:", names), { type: "page", title: "" });
  assert.equal(typedType("Buy milk", names), null);
  assert.equal(typedType("note: x", names), null);
  assert.equal(typedType(": x", names), null);
});
