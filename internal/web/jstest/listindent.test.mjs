// Unit tests of the levels of list items in the editor
// (editor.js, ADR-draft-list-items-are-indented).
import { test } from "node:test";
import assert from "node:assert/strict";
import { docFromBlocks, blocksFromDoc, indentList, indentedBy, MAX_LIST_INDENT } from "../static/assets/editor.js";
import { EditorState, TextSelection } from "../static/vendor/prosemirror.js";

const li = (text, indent = 0, kind = "bullet") => (indent ? { kind, text, indent } : { kind, text });
const stateOf = (blocks) => EditorState.create({ doc: docFromBlocks(blocks) });
// at puts the selection from block i to block j, inside their text.
const at = (state, i, j = i) => {
  let pos = 0;
  const starts = [];
  state.doc.forEach((node, offset) => starts.push(offset + 1));
  pos = starts[i];
  return state.apply(state.tr.setSelection(TextSelection.create(state.doc, pos, starts[j])));
};
const run = (cmd, state) => {
  let next = state;
  const handled = cmd(state, (tr) => { next = state.apply(tr); });
  return { handled, levels: blocksFromDoc(next.doc).map((b) => b.indent || 0), state: next };
};

test("the level of an item goes to the model and comes back", () => {
  const blocks = [li("a"), li("b", 1), li("c", 2, "ordered"), { kind: "task", text: "d", indent: 5, checked: true }, { kind: "paragraph", text: "p" }];
  assert.deepEqual(blocksFromDoc(docFromBlocks(blocks)), blocks);
  // What the model would refuse does not reach the editor.
  assert.deepEqual(blocksFromDoc(docFromBlocks([{ kind: "bullet", text: "x", indent: 9 }, { kind: "bullet", text: "y", indent: -2 }])).map((b) => b.indent || 0), [MAX_LIST_INDENT, 0]);
});

test("an item moves a level below the one before it, and no further", () => {
  const s = stateOf([li("a"), li("b"), li("c")]);
  assert.deepEqual(run(indentList(1), at(s, 1)).levels, [0, 1, 0]);
  // The first item of a list has nothing to stand below.
  const first = run(indentList(1), at(s, 0));
  assert.deepEqual(first.levels, [0, 0, 0]);
  assert.equal(first.handled, true, "Tab in a list never leaves the text");
  // Twice: once below b, then no deeper than one below it.
  const once = run(indentList(1), at(s, 2));
  assert.deepEqual(once.levels, [0, 0, 1]);
  assert.deepEqual(run(indentList(1), at(once.state, 2)).levels, [0, 0, 1]);
});

test("several chosen items move together and keep their shape", () => {
  const s = stateOf([li("a"), li("b"), li("c", 1), li("d")]);
  assert.deepEqual(run(indentList(1), at(s, 1, 3)).levels, [0, 1, 2, 1]);
  const deep = stateOf([li("a"), li("b", 1), li("c", 2), li("d", 1)]);
  assert.deepEqual(run(indentList(-1), at(deep, 1, 3)).levels, [0, 0, 1, 0]);
  assert.deepEqual(run(indentList(-1), at(deep, 0)).levels, [0, 1, 2, 1], "the first level is the highest");
});

test("outside a list the keys are left to the browser", () => {
  const s = stateOf([{ kind: "paragraph", text: "p" }, li("a")]);
  assert.equal(run(indentList(1), at(s, 0)).handled, false);
  // After a paragraph a list begins anew: its first item stays at the first level.
  assert.deepEqual(run(indentList(1), at(s, 1)).levels, [0, 0]);
});

test("the bounds of a level", () => {
  assert.equal(indentedBy(0, 1, 0), 1);
  assert.equal(indentedBy(0, 1, -1), 0);
  assert.equal(indentedBy(MAX_LIST_INDENT, 1, MAX_LIST_INDENT), MAX_LIST_INDENT);
  assert.equal(indentedBy(0, -1, 3), 0);
  assert.equal(indentedBy(3, -1, 0), 2);
});
