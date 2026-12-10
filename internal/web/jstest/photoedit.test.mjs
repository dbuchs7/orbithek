// Unit tests of editing a picture in the browser that need no browser
// (photoeditparts.js, ADR-0294): which
// pictures are edited, turns and mirrors, the cut and its proportions,
// colours and what an edited picture is saved as. They run in Node.js
// without a browser and without dependencies:
//
//   node --test "internal/web/jstest/*.test.mjs"
//
// The editor itself is in e2e/smoke.cjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import {
  editable, turnedSize, matrix, apply, ratioOf, fitCut, wholeCut, dragCut, handleAt, turnCut, mirrorCut, adjust, neutral, NEUTRAL, savedSize, savedName, unchanged, MIN_CUT, SIZE_LIMIT,
  compose, straightenMatrix, straightenBounds, within, back, editMatrix, moveFaces, LOOKS, lookColours,
} from "../static/assets/photoeditparts.js";

const near = (a, b, eps = 1e-9) => assert.ok(Math.abs(a - b) < eps, `${a} ≉ ${b}`);
const pic = (over = {}) => ({ editable: true, item: { id: "i" }, attachment: { id: "a", name: "lake.jpg", type: "image/jpeg" }, ...over });

test("a picture one may change, of a format the browser edits, is edited", () => {
  assert.equal(editable(pic()), true);
  assert.equal(editable(pic({ attachment: { name: "x.webp", type: "image/webp" } })), true);
  assert.equal(editable(pic({ editable: false })), false);
  assert.equal(editable(pic({ attachment: { name: "a.gif", type: "image/gif" } })), false);
  assert.equal(editable(pic({ drawing: true })), false);
  assert.equal(editable(pic({ attachment: { name: "s.drawing.png", type: "image/png" } })), false);
  assert.equal(editable(pic({ video: true })), false);
  assert.equal(editable(pic({ attachment: { name: "a.jpg", type: "image/jpeg", share: { path: "x" } } })), false);
  assert.equal(editable(null), false);
});

test("a turn and a mirror place every corner of the picture in the turned box", () => {
  const w = 40;
  const h = 30;
  assert.deepEqual(turnedSize(w, h, 1), { w: 30, h: 40 });
  assert.deepEqual(turnedSize(w, h, -2), { w: 40, h: 30 });
  assert.deepEqual(turnedSize(w, h, 3), { w: 30, h: 40 });
  const corner = (q, fh, fv, x, y) => apply(matrix(q, fh, fv, w, h), x, y);
  // Upper left goes, turned clockwise, to the upper right.
  assert.deepEqual(corner(1, false, false, 0, 0), { x: 30, y: 0 });
  assert.deepEqual(corner(1, false, false, w, h), { x: 0, y: 40 });
  assert.deepEqual(corner(2, false, false, 0, 0), { x: 40, y: 30 });
  assert.deepEqual(corner(3, false, false, 0, 0), { x: 0, y: 40 });
  assert.deepEqual(corner(-1, false, false, 0, 0), { x: 0, y: 40 });
  assert.deepEqual(corner(0, true, false, 0, 0), { x: 40, y: 0 });
  assert.deepEqual(corner(0, false, true, 0, 0), { x: 0, y: 30 });
  // Turned, then mirrored across: upper left back at the upper left.
  assert.deepEqual(corner(1, true, false, 0, 0), { x: 0, y: 0 });
  // Every corner stays within the turned box.
  for (const q of [0, 1, 2, 3]) {
    for (const fh of [false, true]) {
      for (const fv of [false, true]) {
        const size = turnedSize(w, h, q);
        for (const [x, y] of [[0, 0], [w, 0], [0, h], [w, h]]) {
          const p = corner(q, fh, fv, x, y);
          assert.ok(p.x >= 0 && p.x <= size.w && p.y >= 0 && p.y <= size.h, `${q} ${fh} ${fv}: ${JSON.stringify(p)}`);
        }
      }
    }
  }
});

test("a cut keeps its proportions about its centre and within the picture", () => {
  assert.equal(ratioOf(0, 40, 30), 0);
  assert.equal(ratioOf(-1, 40, 30), 4 / 3);
  assert.equal(ratioOf(16 / 9, 40, 30), 16 / 9);
  assert.deepEqual(wholeCut(0, 400, 300), { x: 0, y: 0, w: 400, h: 300 });
  assert.deepEqual(wholeCut(1, 400, 300), { x: 50, y: 0, w: 300, h: 300 });
  const tall = wholeCut(1, 300, 400);
  assert.deepEqual(tall, { x: 0, y: 50, w: 300, h: 300 });
  // A cut beyond the picture is brought within it first.
  assert.deepEqual(fitCut({ x: -10, y: 280, w: 500, h: 50 }, 0, 400, 300), { x: 0, y: 280, w: 400, h: 20 });
  const c = fitCut({ x: 100, y: 100, w: 200, h: 100 }, 16 / 9, 400, 300);
  near(c.w / c.h, 16 / 9);
  near(c.x + c.w / 2, 200);
  near(c.y + c.h / 2, 150);
});

test("a cut follows the pointer by its inside or a corner", () => {
  const cut = { x: 100, y: 100, w: 100, h: 50 };
  assert.deepEqual(dragCut(cut, "move", 20, -10, 0, 400, 300), { x: 120, y: 90, w: 100, h: 50 });
  // Moved, it stays within the picture.
  assert.deepEqual(dragCut(cut, "move", 1000, 1000, 0, 400, 300), { x: 300, y: 250, w: 100, h: 50 });
  // A corner follows; the opposite one stays.
  assert.deepEqual(dragCut(cut, "se", 50, 25, 0, 400, 300), { x: 100, y: 100, w: 150, h: 75 });
  assert.deepEqual(dragCut(cut, "nw", -50, -25, 0, 400, 300), { x: 50, y: 75, w: 150, h: 75 });
  assert.deepEqual(dragCut(cut, "ne", 10, 10, 0, 400, 300), { x: 100, y: 110, w: 110, h: 40 });
  // Never smaller than the smallest cut, never beyond the picture.
  assert.deepEqual(dragCut(cut, "se", -500, -500, 0, 400, 300), { x: 100, y: 100, w: MIN_CUT, h: MIN_CUT });
  assert.deepEqual(dragCut(cut, "nw", -500, -500, 0, 400, 300), { x: 0, y: 0, w: 200, h: 150 });
  // With a ratio, the longer pull decides, within the picture.
  const sq = dragCut({ x: 100, y: 100, w: 50, h: 50 }, "se", 100, 10, 1, 400, 300);
  assert.deepEqual(sq, { x: 100, y: 100, w: 150, h: 150 });
  const edge = dragCut({ x: 300, y: 100, w: 50, h: 50 }, "se", 300, 300, 1, 400, 300);
  assert.deepEqual(edge, { x: 300, y: 100, w: 100, h: 100 });
  const tallPull = dragCut({ x: 100, y: 100, w: 50, h: 50 }, "sw", 0, 100, 1, 400, 300);
  assert.deepEqual(tallPull, { x: 0, y: 100, w: 150, h: 150 });
  const north = dragCut({ x: 100, y: 100, w: 50, h: 50 }, "ne", 0, -300, 1, 400, 300);
  assert.deepEqual(north, { x: 100, y: 0, w: 150, h: 150 });
});

test("a point names the corner, the inside or nothing of a cut", () => {
  const cut = { x: 100, y: 100, w: 100, h: 50 };
  assert.equal(handleAt(cut, 103, 98, 8), "nw");
  assert.equal(handleAt(cut, 200, 100, 8), "ne");
  assert.equal(handleAt(cut, 100, 150, 8), "sw");
  assert.equal(handleAt(cut, 205, 152, 8), "se");
  assert.equal(handleAt(cut, 150, 120, 8), "move");
  assert.equal(handleAt(cut, 10, 10, 8), "");
});

test("a cut turns and mirrors with its picture", () => {
  const cut = { x: 10, y: 20, w: 100, h: 50 };
  const cw = turnCut(cut, 1, 400, 300);
  assert.deepEqual(cw, { x: 230, y: 10, w: 50, h: 100 });
  // Turned back, it is where it was.
  assert.deepEqual(turnCut(cw, -1, 300, 400), cut);
  // It agrees with the picture's own turn: its corners go where the
  // picture's go.
  const m = matrix(1, false, false, 400, 300);
  const a = apply(m, cut.x, cut.y);
  const b = apply(m, cut.x + cut.w, cut.y + cut.h);
  assert.deepEqual({ x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) }, cw);
  assert.deepEqual(mirrorCut(cut, true, 400, 300), { x: 290, y: 20, w: 100, h: 50 });
  assert.deepEqual(mirrorCut(cut, false, 400, 300), { x: 10, y: 230, w: 100, h: 50 });
});

test("colours change by brightness, contrast and saturation, transparency staying", () => {
  const px = () => new Uint8ClampedArray([200, 100, 50, 128, 0, 0, 0, 255]);
  assert.equal(neutral(NEUTRAL), true);
  assert.deepEqual([...adjust(px(), NEUTRAL)], [...px()]);
  assert.deepEqual([...adjust(px(), { ...NEUTRAL, brightness: 50 })], [100, 50, 25, 128, 0, 0, 0, 255]);
  // Contrast spreads about the middle grey and is kept within 0 to 255.
  assert.deepEqual([...adjust(px(), { ...NEUTRAL, contrast: 200 })], [255, 72, 0, 128, 0, 0, 0, 255]);
  // Without saturation, a pixel becomes its grey.
  const grey = adjust(px(), { ...NEUTRAL, saturation: 0 });
  assert.equal(grey[0], grey[1]);
  assert.equal(grey[1], grey[2]);
  assert.equal(grey[3], 128);
  assert.equal(neutral({ ...NEUTRAL, saturation: 120 }), false);
});

test("an edited picture is saved within the size phones draw, under its own name", () => {
  assert.deepEqual(savedSize(4000, 3000), { w: 4000, h: 3000, scale: 1 });
  const big = savedSize(8000, 6000);
  assert.ok(big.w * big.h <= SIZE_LIMIT && big.w * big.h > SIZE_LIMIT * 0.99, JSON.stringify(big));
  near(big.w / big.h, 4 / 3, 1e-3);
  assert.deepEqual(savedSize(10, 10, 4), { w: 2, h: 2, scale: 0.2 });
  assert.equal(savedName("lake.jpg", "image/jpeg"), "lake.jpg");
  assert.equal(savedName("lake.JPEG", "image/jpeg"), "lake.JPEG");
  assert.equal(savedName("lake.webp", "image/png"), "lake.png");
  assert.equal(savedName("lake", "image/png"), "lake.png");
  assert.equal(savedName("lake.png", "image/gif"), "lake.png");
});

test("an edit that changes nothing is told apart", () => {
  const e = { quarters: 0, flipH: false, flipV: false, colours: { ...NEUTRAL }, cut: { x: 0, y: 0, w: 400, h: 300 } };
  assert.equal(unchanged(e, 400, 300), true);
  assert.equal(unchanged({ ...e, flipH: true }, 400, 300), false);
  assert.equal(unchanged({ ...e, cut: { x: 0, y: 0, w: 300, h: 300 } }, 400, 300), false);
  assert.equal(unchanged({ ...e, colours: { ...NEUTRAL, contrast: 90 } }, 400, 300), false);
  assert.equal(unchanged({ ...e, quarters: 1, cut: { x: 0, y: 0, w: 300, h: 400 } }, 400, 300), false);
});

test("a straightened picture covers the bounds of its cut wholly", () => {
  assert.deepEqual(straightenBounds(0, 400, 300), { x: 0, y: 0, w: 400, h: 300 });
  for (const deg of [-45, -10, 3.5, 30, 45]) {
    const b = straightenBounds(deg, 400, 300);
    near(b.w / b.h, 4 / 3);
    near(b.x + b.w / 2, 200);
    // Each corner of the bounds lies within the turned picture: turned
    // back, it falls inside the picture.
    const inverse = straightenMatrix(-deg, 400, 300);
    for (const [x, y] of [[b.x, b.y], [b.x + b.w, b.y], [b.x, b.y + b.h], [b.x + b.w, b.y + b.h]]) {
      const q = apply(inverse, x, y);
      assert.ok(q.x >= -1e-6 && q.x <= 400 + 1e-6 && q.y >= -1e-6 && q.y <= 300 + 1e-6, `${deg}: ${JSON.stringify(q)}`);
    }
  }
  // The more it is turned, the less remains.
  assert.ok(straightenBounds(20, 400, 300).w < straightenBounds(5, 400, 300).w);
  // The centre stays where it is.
  const c = apply(straightenMatrix(17, 400, 300), 200, 150);
  near(c.x, 200);
  near(c.y, 150);
  const cut = { x: 30, y: 40, w: 100, h: 50 };
  const box = { x: 10, y: 20, w: 300, h: 200 };
  assert.deepEqual(back(within(cut, box), box), cut);
});

test("transforms compose as the canvas applies them", () => {
  const turn = matrix(1, false, false, 40, 30);
  const shift = [1, 0, 0, 1, 5, 7];
  const both = compose(shift, turn);
  const p = apply(turn, 3, 4);
  assert.deepEqual(apply(both, 3, 4), { x: p.x + 5, y: p.y + 7 });
  const e = { quarters: 1, flipH: true, flipV: false, straighten: 0 };
  assert.deepEqual(editMatrix(e, 40, 30), compose(straightenMatrix(0, 30, 40), matrix(1, true, false, 40, 30)));
});

test("faces move with the edit, those cut away are left, names go along", () => {
  const faces = [
    { x: 0.1, y: 0.1, w: 0.2, h: 0.2, person: "Anna", vector: [1, 2, 3] },
    { x: 0.7, y: 0.7, w: 0.2, h: 0.2 },
  ];
  const whole = { quarters: 0, flipH: false, flipV: false, straighten: 0, cut: { x: 0, y: 0, w: 400, h: 300 } };
  const same = moveFaces(faces, whole, 400, 300);
  assert.equal(same.length, 2);
  near(same[0].x, 0.1); near(same[0].w, 0.2);
  assert.equal(same[0].person, "Anna");
  assert.equal(same[0].vector, undefined);
  // The left half: the second face is cut away, the first doubles in width.
  const left = moveFaces(faces, { ...whole, cut: { x: 0, y: 0, w: 200, h: 300 } }, 400, 300);
  assert.equal(left.length, 1);
  near(left[0].x, 0.2); near(left[0].w, 0.4); near(left[0].y, 0.1);
  // Mirrored across, a face on the left goes to the right.
  const mirrored = moveFaces(faces, { ...whole, flipH: true }, 400, 300);
  near(mirrored[0].x, 0.7);
  // Turned clockwise, the upper left goes to the upper right.
  const turned = moveFaces(faces, { ...whole, quarters: 1, cut: { x: 0, y: 0, w: 300, h: 400 } }, 400, 300);
  near(turned[0].x, 0.7); near(turned[0].y, 0.1);
  // A face mostly outside the cut is left; one half inside stays, cut to it.
  const edge = moveFaces([{ x: 0.45, y: 0.1, w: 0.1, h: 0.1 }], { ...whole, cut: { x: 0, y: 0, w: 200, h: 300 } }, 400, 300);
  assert.equal(edge.length, 1);
  near(edge[0].x + edge[0].w, 1);
  assert.deepEqual(moveFaces(undefined, whole, 400, 300), []);
});

test("looks set the sliders, warmth and sepia tint the colours", () => {
  assert.deepEqual(lookColours("none"), NEUTRAL);
  assert.equal(lookColours("mono").saturation, 0);
  assert.equal(lookColours("unknown").contrast, 100);
  assert.ok(LOOKS.every(([, c]) => Object.keys(c).every((k) => k in NEUTRAL)));
  const grey = () => new Uint8ClampedArray([100, 100, 100, 255]);
  const warm = adjust(grey(), { ...NEUTRAL, warmth: 40 });
  assert.ok(warm[0] > 100 && warm[2] < 100 && warm[1] === 100, String([...warm]));
  const cool = adjust(grey(), { ...NEUTRAL, warmth: -40 });
  assert.ok(cool[0] < 100 && cool[2] > 100);
  const sepia = adjust(grey(), { ...NEUTRAL, tone: "sepia" });
  assert.ok(sepia[0] > sepia[1] && sepia[1] > sepia[2], String([...sepia]));
  assert.equal(neutral({ ...NEUTRAL, warmth: 5 }), false);
  assert.equal(neutral({ ...NEUTRAL, tone: "sepia" }), false);
  const e = { quarters: 0, flipH: false, flipV: false, straighten: 2, colours: { ...NEUTRAL }, cut: { x: 0, y: 0, w: 400, h: 300 } };
  assert.equal(unchanged(e, 400, 300), false);
});
