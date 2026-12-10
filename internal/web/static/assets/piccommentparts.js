// The decisions of comments on pictures and slides that need no browser
// (ADR-draft-comments-on-pictures-and-slides), tested in Node
// (jstest/piccomments.test.mjs). A comment on a picture names the
// picture's first version (anchor.file), the version it was made on
// (anchor.version) and at most one area of it (anchor.rects), in
// fractions of the picture as shown from its top left corner; without an
// area it is on the whole picture. Unlike a highlight in a PDF it has no
// page.

// onPicture says whether a comment is on a picture: on a file, without a
// page.
export const onPicture = (c) => Boolean(c?.anchor?.file && !c.anchor.page);

// pictureThreads lists the threads on a picture, named by its first
// version, among an item's comments: each thread's first comment with
// the replies that are not deleted, open threads first, each part in the
// order written.
export function pictureThreads(comments, first) {
  const list = comments || [];
  const roots = list.filter((c) => !c.reply && !c.deleted && onPicture(c) && c.anchor.file === first);
  const threads = roots.map((root) => ({ root, replies: list.filter((c) => c.reply === root.id && !c.deleted) }));
  return [...threads.filter((x) => !x.root.resolved), ...threads.filter((x) => x.root.resolved)];
}

// areaOf is the area a thread marks on the version shown, or null: a
// comment on the whole picture marks none, and an area drawn on another
// version of the picture is not drawn on this one, whose picture may
// differ.
export function areaOf(root, version) {
  const a = root?.anchor;
  if (!a?.rects?.length) return null;
  if ((a.version || a.file) !== version) return null;
  return a.rects[0];
}

// areaNumbers numbers the areas drawn on the version shown, from 1 in the
// order of the threads: the open threads with an area on that version.
// A thread on the whole picture, a resolved one, and one whose area is on
// another version get no number.
export function areaNumbers(threads, version) {
  const out = new Map();
  for (const { root } of threads) if (!root.resolved && areaOf(root, version)) out.set(root.id, out.size + 1);
  return out;
}

// MIN_AREA is the least width and height of an area, as a share of the
// picture: a click without dragging marks nothing.
export const MIN_AREA = 0.01;

const clamp01 = (v) => Math.min(1, Math.max(0, Number.isFinite(v) ? v : 0));
const round = (v) => Math.round(v * 1e4) / 1e4;

// areaFrom makes the area between two points, each in fractions of the
// picture, whichever corner each is: kept on the picture and rounded to
// a ten-thousandth, or null when it is too small to mean anything.
export function areaFrom(a, b) {
  const x0 = clamp01(Math.min(a.x, b.x)), x1 = clamp01(Math.max(a.x, b.x));
  const y0 = clamp01(Math.min(a.y, b.y)), y1 = clamp01(Math.max(a.y, b.y));
  if (x1 - x0 < MIN_AREA || y1 - y0 < MIN_AREA) return null;
  const x = round(x0), y = round(y0);
  return { x, y, w: Math.min(round(x1 - x0), round(1 - x)), h: Math.min(round(y1 - y0), round(1 - y)) };
}

// pointIn is a point of the screen in fractions of a box of the screen,
// such as the picture as it is drawn.
export const pointIn = (box, clientX, clientY) => ({
  x: box.width ? (clientX - box.left) / box.width : 0,
  y: box.height ? (clientY - box.top) / box.height : 0,
});

// fitted is the box a picture of natural size takes when it is drawn
// contained in a box of the screen, relative to the box's parent at
// (parentLeft, parentTop): where its overlay lies.
export function fitted(box, natural, parentLeft = 0, parentTop = 0) {
  if (!natural.width || !natural.height || !box.width || !box.height) return null;
  const scale = Math.min(box.width / natural.width, box.height / natural.height);
  const width = natural.width * scale, height = natural.height * scale;
  return { left: box.left - parentLeft + (box.width - width) / 2, top: box.top - parentTop + (box.height - height) / 2, width, height };
}

// countOpen counts the open threads on a picture, as its badge shows.
export const countOpen = (threads) => threads.filter((x) => !x.root.resolved).length;
