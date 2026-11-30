// Unit tests of sharing an item by its address (share.js,
// ADR-draft-a-direct-link-to-an-item): the link, the mail that carries it
// and the addresses kept through signing in. They run in Node.js without a
// browser and without dependencies:
//
//   node --test "internal/web/jstest/*.test.mjs"
//
// The menu itself is in e2e/smoke.cjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { KEPT_AFTER_LOGIN, itemAddress, mailHref } from "../static/assets/share.js";

test("an item's link is the UI's address and the item's route, without the query", () => {
  const at = new URL("https://wiki.example.org/?login_error=x#/item/DOC-1?edit");
  assert.equal(itemAddress(at, "DOC-1"), "https://wiki.example.org/#/item/DOC-1");
  assert.equal(itemAddress(new URL("http://localhost:8080/"), "OPS-12"), "http://localhost:8080/#/item/OPS-12");
});

test("a key or ID is written so it stays one part of the address", () => {
  const at = new URL("https://wiki.example.org/");
  assert.equal(itemAddress(at, "A B/C?d#e"), "https://wiki.example.org/#/item/A%20B%2FC%3Fd%23e");
  // What the route reads back is the ref as given.
  const hash = new URL(itemAddress(at, "A B/C?d#e")).hash;
  assert.equal(decodeURIComponent(hash.split("/")[2]), "A B/C?d#e");
});

test("the mail carries the title as subject and the title and link as body", () => {
  const href = mailHref("Plan & budget 2027", "https://wiki.example.org/#/item/DOC-1");
  assert.ok(href.startsWith("mailto:?"), "no recipient");
  assert.ok(!href.includes("+"), "spaces are not written as +");
  const q = new URLSearchParams(href.slice("mailto:?".length));
  assert.equal(q.get("subject"), "Plan & budget 2027");
  assert.equal(q.get("body"), "Plan & budget 2027\r\nhttps://wiki.example.org/#/item/DOC-1");
  assert.deepEqual([...q.keys()], ["subject", "body"], "an ampersand of the title stays in the subject");
});

test("an item without a title is sent by its link alone", () => {
  const q = new URLSearchParams(mailHref("", "https://wiki.example.org/#/item/DOC-2").slice(8));
  assert.equal(q.get("subject"), "https://wiki.example.org/#/item/DOC-2");
  assert.equal(q.get("body"), "https://wiki.example.org/#/item/DOC-2");
});

test("an item's address is kept through signing in, besides consent and capture", () => {
  for (const s of ["oauth", "capture", "item"]) assert.ok(KEPT_AFTER_LOGIN.has(s), s);
  for (const s of ["", "reset", "admin", "search"]) assert.ok(!KEPT_AFTER_LOGIN.has(s), s);
});
