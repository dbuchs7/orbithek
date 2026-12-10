// Unit tests of the parts of comments on pictures and slides
// (piccommentparts.js, ADR-draft-comments-on-pictures-and-slides): which
// comments are on a picture, the threads of one picture, the area a thread
// marks on the version shown, the area drawn between two points and where
// the overlay of a picture lies. They run in Node.js without a browser and
// without dependencies:
//
//   node --test "internal/web/jstest/*.test.mjs"
//
// The panel itself is in e2e/smoke.cjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { onPicture, pictureThreads, areaOf, areaNumbers, areaFrom, pointIn, fitted, countOpen, MIN_AREA } from "../static/assets/piccommentparts.js";
import { onPdf } from "../static/assets/pdfparts.js";

const c = (id, anchor, more = {}) => ({ id, anchor, text: id, ...more });

test("a comment on a picture names a file and no page; a highlight names a page", () => {
  const pic = c("a", { quote: "", file: "f1", version: "f2" });
  const pdf = c("b", { quote: "x", file: "p1", version: "p1", page: 2 });
  assert.equal(onPicture(pic), true);
  assert.equal(onPdf(pic), false, "a comment on a picture is no highlight");
  assert.equal(onPicture(pdf), false);
  assert.equal(onPdf(pdf), true);
  assert.equal(onPicture(c("c", { quote: "passage" })), false);
  assert.equal(onPicture(c("d", null)), false);
  assert.equal(onPicture(null), false);
});

test("the threads of a picture are its first comments with their replies, open ones first", () => {
  const list = [
    c("a", { file: "f1", version: "f1" }, { resolved: true }),
    c("b", { file: "f1", version: "f2", rects: [{ x: 0, y: 0, w: 0.5, h: 0.5 }] }),
    c("x", { file: "other", version: "other" }),
    c("p", { file: "f1", version: "f1", page: 1, quote: "q" }),
    c("r1", null, { reply: "b" }),
    c("r2", null, { reply: "b", deleted: true }),
    c("r3", null, { reply: "a" }),
    c("gone", null, { deleted: true }),
    c("t", { quote: "text" }),
  ];
  const threads = pictureThreads(list, "f1");
  assert.deepEqual(threads.map((x) => x.root.id), ["b", "a"]);
  assert.deepEqual(threads[0].replies.map((r) => r.id), ["r1"]);
  assert.deepEqual(threads[1].replies.map((r) => r.id), ["r3"]);
  assert.equal(countOpen(threads), 1);
  assert.deepEqual(pictureThreads(undefined, "f1"), []);
});

test("an area is drawn on the version it was marked on only", () => {
  const rect = { x: 0.1, y: 0.2, w: 0.3, h: 0.4 };
  const root = c("a", { file: "f1", version: "f2", rects: [rect] });
  assert.deepEqual(areaOf(root, "f2"), rect);
  assert.equal(areaOf(root, "f3"), null, "another version may show another picture");
  assert.equal(areaOf(c("b", { file: "f1", version: "f1" }), "f1"), null, "the whole picture marks no area");
  assert.deepEqual(areaOf(c("c", { file: "f1", rects: [rect] }), "f1"), rect, "without a version the first is meant");
  assert.equal(areaOf(null, "f1"), null);
});

test("only the open areas drawn on the version shown are numbered", () => {
  const rect = { x: 0.1, y: 0.1, w: 0.2, h: 0.2 };
  const threads = [
    c("whole", { file: "f1", version: "f2" }),
    c("a", { file: "f1", version: "f2", rects: [rect] }),
    c("old", { file: "f1", version: "f1", rects: [rect] }),
    c("done", { file: "f1", version: "f2", rects: [rect] }, { resolved: true }),
    c("b", { file: "f1", version: "f2", rects: [rect] }),
  ].map((root) => ({ root, replies: [] }));
  assert.deepEqual([...areaNumbers(threads, "f2")], [["a", 1], ["b", 2]]);
  assert.deepEqual([...areaNumbers(threads, "f1")], [["old", 1]]);
});

test("an area is drawn between two points from any corner, kept on the picture", () => {
  assert.deepEqual(areaFrom({ x: 0.6, y: 0.8 }, { x: 0.2, y: 0.3 }), { x: 0.2, y: 0.3, w: 0.4, h: 0.5 });
  assert.deepEqual(areaFrom({ x: -0.5, y: 0.5 }, { x: 0.5, y: 1.7 }), { x: 0, y: 0.5, w: 0.5, h: 0.5 });
  assert.deepEqual(areaFrom({ x: 0.123456, y: 0 }, { x: 1, y: 1 }), { x: 0.1235, y: 0, w: 0.8765, h: 1 });
  assert.equal(areaFrom({ x: 0.5, y: 0.5 }, { x: 0.5 + MIN_AREA / 2, y: 0.9 }), null, "a click marks nothing");
  assert.equal(areaFrom({ x: NaN, y: 0 }, { x: NaN, y: 1 }), null);
  const r = areaFrom({ x: 0.33333, y: 0.66667 }, { x: 0.99999, y: 0.99999 });
  assert.ok(r.x + r.w <= 1 && r.y + r.h <= 1, "rounding never leaves the picture");
});

test("a point of the screen is placed in a box, and a picture is fitted into its box", () => {
  assert.deepEqual(pointIn({ left: 100, top: 50, width: 200, height: 100 }, 150, 100), { x: 0.25, y: 0.5 });
  assert.deepEqual(pointIn({ left: 0, top: 0, width: 0, height: 0 }, 5, 5), { x: 0, y: 0 });
  // A wide picture in a tall box lies across its middle.
  assert.deepEqual(fitted({ left: 10, top: 20, width: 400, height: 400 }, { width: 800, height: 400 }, 10, 0), { left: 0, top: 120, width: 400, height: 200 });
  assert.equal(fitted({ left: 0, top: 0, width: 400, height: 400 }, { width: 0, height: 0 }), null);
});
