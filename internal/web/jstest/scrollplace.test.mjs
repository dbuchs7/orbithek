import test from "node:test";
import assert from "node:assert/strict";
import { arrival, pathOf, places } from "../static/assets/scrollplace.js";

test("the path of an address leaves out its parameters", () => {
  assert.equal(pathOf("#/item/TEAM-1?edit"), "/item/TEAM-1");
  assert.equal(pathOf("#/item/TEAM-1"), "/item/TEAM-1");
  assert.equal(pathOf(""), "/");
  assert.equal(pathOf("#/"), "/");
  assert.equal(pathOf("#/?x=1"), "/");
});

test("a view reached by a link starts at the top", () => {
  assert.equal(arrival({ hash: "#/item/TEAM-1", before: "#/", entry: "b", current: "a", seen: false }), "top");
  assert.equal(arrival({ hash: "#/space/TEAM", before: "#/spaces", entry: "b", current: "a", seen: false }), "top");
  // The first view drawn after the page loads.
  assert.equal(arrival({ hash: "#/item/TEAM-1", before: null, entry: "a", current: null, seen: false }), "top");
});

test("Back and Forward go back to where an entry was left", () => {
  assert.equal(arrival({ hash: "#/", before: "#/item/TEAM-1", entry: "a", current: "b", seen: true }), "restore");
  // Also to an entry of the same view with other parameters.
  assert.equal(arrival({ hash: "#/item/TEAM-1", before: "#/item/TEAM-1?edit", entry: "a", current: "b", seen: true }), "restore");
  // And after a reload, from what was kept.
  assert.equal(arrival({ hash: "#/", before: null, entry: "a", current: null, seen: true }), "restore");
});

test("a view drawn again in place keeps its place", () => {
  // The same address drawn again after a change on the page.
  assert.equal(arrival({ hash: "#/item/TEAM-1", before: "#/item/TEAM-1", entry: "a", current: "a", seen: true }), "keep");
  // ?edit, the item beside, a view's own parameters.
  assert.equal(arrival({ hash: "#/item/TEAM-1?edit", before: "#/item/TEAM-1", entry: "b", current: "a", seen: false }), "keep");
  assert.equal(arrival({ hash: "#/item/TEAM-1?beside=TEAM-2", before: "#/item/TEAM-1", entry: "b", current: "a", seen: false }), "keep");
  assert.equal(arrival({ hash: "#/planning/open?space=TEAM", before: "#/planning/open", entry: "b", current: "a", seen: false }), "keep");
  // An address replaced in the same entry.
  assert.equal(arrival({ hash: "#/journal/2026-11-30", before: "#/daily/2026-11-30", entry: "a", current: "a", seen: true }), "keep");
});

test("without a name for the entry, the paths decide", () => {
  assert.equal(arrival({ hash: "#/item/TEAM-1", before: "#/", entry: null, current: null, seen: false }), "top");
  assert.equal(arrival({ hash: "#/item/TEAM-1?edit", before: "#/item/TEAM-1", entry: null, current: null, seen: false }), "keep");
});

test("places keep the newest entries and survive their JSON", () => {
  const p = places(3);
  p.set("a", 10);
  p.set("b", 20.4);
  p.set("c", -5);
  assert.equal(p.get("b"), 20);
  assert.equal(p.get("c"), 0);
  p.set("a", 11); // a is the newest now
  p.set("d", 40); // b, the oldest, goes
  assert.equal(p.has("b"), false);
  assert.deepEqual(p.toJSON(), [["c", 0], ["a", 11], ["d", 40]]);
  const again = places(3, JSON.parse(JSON.stringify(p)));
  assert.deepEqual(again.toJSON(), p.toJSON());
});

test("places ignore what is no entry or no position", () => {
  const p = places(5, [["a", 1], "junk", [null, 2], ["b", "x"], ["c", Infinity]]);
  assert.deepEqual(p.toJSON(), [["a", 1]]);
  p.set("", 3);
  p.set("d", NaN);
  assert.deepEqual(p.toJSON(), [["a", 1]]);
});
