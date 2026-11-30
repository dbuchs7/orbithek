// Unit tests of where a view of the UI is scrolled when it is drawn
// (viewscroll.js): from its top when another view is gone to, where it
// was when Back or Forward return to it, and unchanged when it is drawn
// again or only its query changes. They run in Node.js without a browser
// and without dependencies:
//
//   node --test "internal/web/jstest/*.test.mjs"
//
// The behaviour in the browser is in e2e/smoke.cjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { placeFor, viewPath } from "../static/assets/viewscroll.js";

test("another view starts at its top", () => {
  assert.equal(placeFor("#/", "#/item/TEAM-1"), "top");
  assert.equal(placeFor("#/item/TEAM-1", "#/item/TEAM-2"), "top");
  assert.equal(placeFor("#/planning", "#/calendar?month=2026-12"), "top");
});

test("a view drawn again stays where it is", () => {
  assert.equal(placeFor("#/item/TEAM-1", "#/item/TEAM-1"), "keep");
  assert.equal(placeFor("#/item/TEAM-1?beside=TEAM-2", "#/item/TEAM-1?beside=TEAM-2"), "keep");
});

test("a change of the query alone keeps the view where it is", () => {
  assert.equal(placeFor("#/planning/all", "#/planning/all?priority=high"), "keep");
  assert.equal(placeFor("#/item/TEAM-1", "#/item/TEAM-1?beside=TEAM-2"), "keep");
  assert.equal(placeFor("#/admin?section=users", "#/admin?section=engines"), "keep");
});

test("Back and Forward return to where the view was", () => {
  assert.equal(placeFor("#/item/TEAM-1", "#/", 640), 640);
  assert.equal(placeFor("#/", "#/item/TEAM-1", 0), 0);
  // Also to a view whose query alone differs.
  assert.equal(placeFor("#/planning/all?priority=high", "#/planning/all", 120), 120);
});

test("the first view of the page is left to the browser", () => {
  assert.equal(placeFor(null, "#/item/TEAM-1"), "keep");
  assert.equal(placeFor(null, "#/item/TEAM-1", 300), "keep");
});

test("a place that is no number is not returned to", () => {
  assert.equal(placeFor("#/item/TEAM-1", "#/", undefined), "top");
  assert.equal(placeFor("#/item/TEAM-1", "#/", Number.NaN), "top");
  assert.equal(placeFor("#/item/TEAM-1", "#/", -5), "top");
});

test("a view's path is its address without the query, the start page by any spelling", () => {
  assert.equal(viewPath("#/item/TEAM-1?beside=TEAM-2"), "/item/TEAM-1");
  assert.equal(viewPath(""), "/");
  assert.equal(viewPath("#"), "/");
  assert.equal(viewPath("#/"), "/");
  assert.equal(viewPath("#/?x=1"), "/");
  assert.equal(placeFor("", "#/"), "keep");
});
