// Unit tests of how the live editor compares a block with the server's
// (live.js, ADR-0010): a block it did not change is no operation. Before,
// a block the comparison misread (an indented list item, a protected
// block, a task list, ...) was sent as changed with every edit elsewhere,
// locking it for everyone else.
import { test } from "node:test";
import assert from "node:assert/strict";
import { serverForm } from "../static/assets/live.js";
import { nodeFromBlock, blockFromNode } from "../static/assets/editor.js";

// blocks as the server sends them, one of every kind the editor keeps.
const blocks = [
  { kind: "paragraph", text: "Ablauf" },
  { kind: "heading", level: 2, text: "Schritte" },
  { kind: "ordered", text: "Antrag prüfen" },
  { kind: "ordered", text: "Unterlagen vollständig?", indent: 1 },
  { kind: "bullet", text: "Formular A", indent: 2 },
  { kind: "task", text: "Freigeben", checked: true, indent: 1 },
  { kind: "paragraph", text: "geschützt", secret: "s1" },
  { kind: "paragraph", text: "fett", marks: [{ type: "bold", start: 0, end: 4 }] },
  { kind: "quote", text: "Zitat" },
  { kind: "code", text: "x := 1" },
  { kind: "panel", tone: "info", text: "Hinweis" },
  { kind: "tasklist", query: "state:open" },
  { kind: "tasklist", text: "Offene Aufgaben" },
  { kind: "children", depth: 1 },
  { kind: "children", depth: 2, hideTypes: ["task", "page"] },
  { kind: "search", scope: "tree" },
  { kind: "starmap", depth: 2 },
  { kind: "view", layout: "table", query: "type:task" },
  { kind: "slides", text: "Deck", files: ["f1", "f2"] },
  { kind: "process", text: "", engine: "atlas", process: "antrag" },
  { kind: "table", text: "", cells: [[{ text: "a" }]] },
  { kind: "divider" },
  { kind: "toc", level: 2 },
];

for (const b of blocks) {
  test(`an unchanged ${b.kind} block${b.indent ? " at level " + b.indent : ""}${b.secret ? ", protected" : ""} compares equal`, () => {
    const inEditor = JSON.stringify(blockFromNode(nodeFromBlock({ ...b, id: "x" }, [])));
    assert.equal(serverForm(b, []), inEditor);
  });
}

test("a changed block compares unequal", () => {
  const b = { kind: "ordered", text: "Antrag prüfen", indent: 1 };
  const moved = JSON.stringify(blockFromNode(nodeFromBlock({ ...b, indent: 2, id: "x" }, [])));
  assert.notEqual(serverForm(b, []), moved);
});
