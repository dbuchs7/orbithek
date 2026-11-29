import test from "node:test";
import assert from "node:assert/strict";
import { orderedSpaces } from "../static/assets/spaceorder.js";

const sp = (key, favourite = false) => ({ key, favourite });
const list = [sp("A", true), sp("B", true), sp("C"), sp("D"), sp("E")];
const keys = (l) => l && l.map((x) => x.key).join("");

test("a space moves before another of its kind", () => {
  assert.equal(keys(orderedSpaces(list, "E", "C")), "ABECD");
  assert.equal(keys(orderedSpaces(list, "B", "A")), "BACDE");
  assert.equal(keys(orderedSpaces(list, "C", "E")), "ABDCE");
});

test("to the end of its kind when before is empty or of the other kind", () => {
  assert.equal(keys(orderedSpaces(list, "C", "")), "ABDEC");
  assert.equal(keys(orderedSpaces(list, "A", "")), "BACDE");
  assert.equal(keys(orderedSpaces(list, "A", "C")), "BACDE"); // the first of the others: the end of the favourites
  assert.equal(keys(orderedSpaces(list, "D", "A")), "ABCED"); // a favourite: the end of the others
});

test("favourites stay first", () => {
  for (const [key, before] of [["A", "E"], ["E", "A"], ["C", "B"], ["B", "D"]]) {
    const next = orderedSpaces(list, key, before);
    if (next) assert.match(keys(next), /^[AB]{2}[CDE]{3}$/);
  }
});

test("nothing moves when the place is the one it has, or the space is unknown", () => {
  assert.equal(orderedSpaces(list, "A", "B"), null);
  assert.equal(orderedSpaces(list, "E", ""), null);
  assert.equal(orderedSpaces(list, "C", "C"), null);
  assert.equal(orderedSpaces(list, "X", "A"), null);
});
