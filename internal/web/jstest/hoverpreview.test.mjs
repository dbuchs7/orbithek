import test from "node:test";
import assert from "node:assert/strict";
import { placePreview, PREVIEW_DELAY } from "../static/assets/hoverpreview.js";

const view = { width: 1280, height: 800 };
const at = (left, top, width = 200, height = 156) => ({ left, top, width, height, right: left + width, bottom: top + height });

test("the preview waits two to three seconds", () => {
  assert.ok(PREVIEW_DELAY >= 2000 && PREVIEW_DELAY <= 3000);
});

test("the preview stands on the side with more room and inside the window", () => {
  const leftCard = placePreview(at(40, 300), view);
  assert.equal(leftCard.side, "right");
  assert.ok(leftCard.left >= 240 && leftCard.left + leftCard.width <= view.width);
  const rightCard = placePreview(at(1040, 300), view);
  assert.equal(rightCard.side, "left");
  assert.ok(rightCard.left >= 0 && rightCard.left + rightCard.width <= 1040);
  for (const box of [leftCard, rightCard, placePreview(at(40, 0), view), placePreview(at(40, 700), view)]) {
    assert.ok(box.top >= 0 && box.top + box.height <= view.height, JSON.stringify(box));
  }
});

test("the preview is never larger than asked for and never covers its picture", () => {
  const box = placePreview(at(40, 300), { width: 4000, height: 3000 }, 900);
  assert.equal(box.width, 900);
  assert.equal(box.height, 900);
  assert.ok(box.left >= 240);
});

test("a window with no room beside the picture shows no preview", () => {
  assert.equal(placePreview(at(20, 100, 350, 156), { width: 390, height: 800 }), null);
  assert.equal(placePreview(at(40, 20), { width: 1280, height: 200 }), null);
});
