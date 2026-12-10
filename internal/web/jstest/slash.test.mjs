// Unit tests of the parts of the editor's slash commands (slashparts.js,
// ADR-draft-shortcuts-for-creating): when a slash asks for them, and which
// entries match what follows it. They run in Node.js without a browser and
// without dependencies:
//
//   node --test "internal/web/jstest/*.test.mjs"
//
// The slash commands themselves are in e2e/smoke.cjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { slashMatches, slashQuery, wordsOf } from "../static/assets/slashparts.js";

test("a slash at the start or after a space asks for the commands", () => {
  assert.equal(slashQuery("/"), "");
  assert.equal(slashQuery("/tab"), "tab");
  assert.equal(slashQuery("Some text /h2"), "h2");
  assert.equal(slashQuery("(/x"), null);
  assert.equal(slashQuery("and/or"), null);
  assert.equal(slashQuery("see https://"), null);
  assert.equal(slashQuery("/two words"), null);
  assert.equal(slashQuery("/übersicht"), "übersicht");
  assert.equal(slashQuery("/" + "a".repeat(31)), null);
  assert.equal(slashQuery(""), null);
});

test("entries are found by their label and by the editor's name for them", () => {
  assert.equal(wordsOf("heading:2"), "h2");
  assert.equal(wordsOf("code_block"), "code block");
  assert.equal(wordsOf("panel:info"), "panel info");
  const entries = [
    { value: "paragraph", label: "Absatz" },
    { value: "heading:1", label: "Überschrift 1" },
    { value: "heading:2", label: "Überschrift 2" },
    { value: "table", label: "Tabelle" },
    { value: "toc", label: "Inhaltsverzeichnis" },
    { value: "divider", label: "Trennlinie" },
  ];
  assert.deepEqual(slashMatches("tab", entries).map((e) => e.value), ["table"]);
  assert.deepEqual(slashMatches("table", entries).map((e) => e.value), ["table"]);
  assert.deepEqual(slashMatches("h2", entries).map((e) => e.value)[0], "heading:2");
  assert.deepEqual(slashMatches("uber", entries).map((e) => e.value), ["heading:1", "heading:2"]);
  assert.deepEqual(slashMatches("toc", entries).map((e) => e.value), ["toc"]);
  assert.deepEqual(slashMatches("zzz", entries), []);
  // Nothing typed offers every entry in its order, up to the limit.
  assert.deepEqual(slashMatches("", entries, 3).map((e) => e.value), ["paragraph", "heading:1", "heading:2"]);
});
