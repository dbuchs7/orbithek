// The parts of editing a picture in the browser that need no browser
// (ADR-0294): which pictures are edited,
// how a turn and a mirror place the picture, how the cut follows the
// pointer and keeps its proportions, how colours change, and what the
// edited picture is saved as. They are tested with node --test.
import { isVideo, onShare } from "./photoparts.js";

// EDIT_TYPES are the formats a picture is edited and saved in; a GIF may
// move, and a drawing is edited in the drawing editor.
export const EDIT_TYPES = ["image/jpeg", "image/png", "image/webp"];
const DRAWING = ".drawing.png";

// editable says whether one may edit a picture here: one who may change
// it, of a format the browser edits, neither a video, a drawing nor an
// entry of a file share, whose master is the share.
export const editable = (p) => Boolean(p?.editable) && !p.drawing && !isVideo(p) && !onShare(p) &&
  EDIT_TYPES.includes(p?.attachment?.type) && !String(p?.attachment?.name || "").endsWith(DRAWING);

// ASPECTS are the proportions a cut may keep: none, the picture's own, or
// width to height.
export const ASPECTS = [["free", 0], ["original", -1], ["1:1", 1], ["4:3", 4 / 3], ["3:2", 3 / 2], ["16:9", 16 / 9]];

// SIZE_LIMIT bounds the pixels of the picture saved: browsers on phones
// draw no larger canvas.
export const SIZE_LIMIT = 16_000_000;

// MIN_CUT is the smallest edge of a cut, in pixels of the picture.
export const MIN_CUT = 16;

const clamp = (v, lo, hi) => Math.min(hi, Math.max(lo, v));

// turnedSize is the size of a picture of w by h after quarter turns.
export const turnedSize = (w, h, quarters) => (((quarters % 4) + 4) % 2 ? { w: h, h: w } : { w, h });

// matrix is the transform (a, b, c, d, e, f, as a canvas takes it) that
// draws a picture of w by h turned clockwise by quarter turns and then
// mirrored across (flipH) or up and down (flipV), into the box of its
// turned size.
export function matrix(quarters, flipH, flipV, w, h) {
  const q = ((quarters % 4) + 4) % 4;
  const turn = [[1, 0, 0, 1, 0, 0], [0, 1, -1, 0, h, 0], [-1, 0, 0, -1, w, h], [0, -1, 1, 0, 0, w]][q];
  const size = turnedSize(w, h, q);
  const [a, b, c, d, e, f] = turn;
  const sx = flipH ? -1 : 1;
  const sy = flipV ? -1 : 1;
  return [sx * a, sy * b, sx * c, sy * d, sx * e + (flipH ? size.w : 0), sy * f + (flipV ? size.h : 0)];
}

// apply maps a point through a matrix.
export const apply = ([a, b, c, d, e, f], x, y) => ({ x: a * x + c * y + e, y: b * x + d * y + f });

// ratioOf is the proportion a cut keeps for an aspect: 0 for none, the
// picture's own for "original".
export const ratioOf = (aspect, w, h) => (aspect < 0 ? w / h : aspect);

// fitCut is the largest cut of a ratio (width to height, 0 for any)
// within a cut and the picture of w by h, about the same centre.
export function fitCut(cut, ratio, w, h) {
  const c = { x: clamp(cut.x, 0, w), y: clamp(cut.y, 0, h) };
  c.w = clamp(cut.w, 0, w - c.x);
  c.h = clamp(cut.h, 0, h - c.y);
  if (!ratio) return c;
  const cx = c.x + c.w / 2;
  const cy = c.y + c.h / 2;
  let cw = c.w;
  let ch = cw / ratio;
  if (ch > c.h) {
    ch = c.h;
    cw = ch * ratio;
  }
  return { x: cx - cw / 2, y: cy - ch / 2, w: cw, h: ch };
}

// wholeCut is the largest cut of a ratio in the middle of a picture of w
// by h, the whole picture when the ratio is 0.
export const wholeCut = (ratio, w, h) => fitCut({ x: 0, y: 0, w, h }, ratio, w, h);

// dragCut moves a cut by dx, dy (pixels of the picture) as the pointer
// drags it: by its inside ("move") it is moved within the picture, by a
// corner ("nw", "ne", "sw", "se") that corner follows, the opposite one
// staying, keeping a ratio when one is given and never smaller than
// MIN_CUT.
export function dragCut(cut, handle, dx, dy, ratio, w, h) {
  if (handle === "move") {
    return { ...cut, x: clamp(cut.x + dx, 0, w - cut.w), y: clamp(cut.y + dy, 0, h - cut.h) };
  }
  const west = handle.includes("w");
  const north = handle.includes("n");
  // The corner that stays.
  const ax = west ? cut.x + cut.w : cut.x;
  const ay = north ? cut.y + cut.h : cut.y;
  let px = (west ? cut.x : cut.x + cut.w) + dx;
  let py = (north ? cut.y : cut.y + cut.h) + dy;
  px = clamp(px, west ? 0 : ax + MIN_CUT, west ? ax - MIN_CUT : w);
  py = clamp(py, north ? 0 : ay + MIN_CUT, north ? ay - MIN_CUT : h);
  let cw = Math.abs(px - ax);
  let ch = Math.abs(py - ay);
  if (ratio) {
    // The longer pull decides; the other edge follows, within the
    // picture.
    if (cw / ratio > ch) ch = cw / ratio;
    else cw = ch * ratio;
    const roomW = west ? ax : w - ax;
    const roomH = north ? ay : h - ay;
    if (cw > roomW) { cw = roomW; ch = cw / ratio; }
    if (ch > roomH) { ch = roomH; cw = ch * ratio; }
  }
  return { x: west ? ax - cw : ax, y: north ? ay - ch : ay, w: cw, h: ch };
}

// handleAt names the part of a cut a point of the picture is on: a
// corner within reach, the inside, or nothing.
export function handleAt(cut, x, y, reach) {
  const corners = { nw: [cut.x, cut.y], ne: [cut.x + cut.w, cut.y], sw: [cut.x, cut.y + cut.h], se: [cut.x + cut.w, cut.y + cut.h] };
  for (const [name, [cx, cy]] of Object.entries(corners)) {
    if (Math.abs(x - cx) <= reach && Math.abs(y - cy) <= reach) return name;
  }
  return x >= cut.x && x <= cut.x + cut.w && y >= cut.y && y <= cut.y + cut.h ? "move" : "";
}

// turnCut turns a cut with its picture of w by h a quarter clockwise
// (by 1) or counter-clockwise (by -1).
export const turnCut = (cut, by, w, h) => (by > 0
  ? { x: h - (cut.y + cut.h), y: cut.x, w: cut.h, h: cut.w }
  : { x: cut.y, y: w - (cut.x + cut.w), w: cut.h, h: cut.w });

// mirrorCut mirrors a cut with its picture of w by h across (flipH) or
// up and down.
export const mirrorCut = (cut, across, w, h) => (across ? { ...cut, x: w - cut.x - cut.w } : { ...cut, y: h - cut.y - cut.h });

// NEUTRAL are the colours as they are: brightness, contrast and
// saturation in percent, warmth from -50 (cooler) to 50 (warmer), and a
// tone ("" or "sepia") laid over them
// (ADR-draft-the-editor-straightens-and-keeps-faces).
export const NEUTRAL = { brightness: 100, contrast: 100, saturation: 100, warmth: 0, tone: "" };

// neutral says whether colours are left as they are.
export const neutral = (c) => c.brightness === 100 && c.contrast === 100 && c.saturation === 100 && !c.warmth && !c.tone;

// LOOKS are ready-made colours, each a set of the sliders' values.
export const LOOKS = [
  ["none", {}],
  ["warm", { warmth: 30, saturation: 110 }],
  ["cool", { warmth: -30 }],
  ["vivid", { saturation: 140, contrast: 115 }],
  ["faded", { brightness: 108, contrast: 80, saturation: 70 }],
  ["mono", { saturation: 0, contrast: 110 }],
  ["sepia", { tone: "sepia", contrast: 105 }],
];

// lookColours are the colours of a look, from the colours as they are.
export const lookColours = (name) => ({ ...NEUTRAL, ...(LOOKS.find(([n]) => n === name)?.[1] || {}) });

// adjust changes the colours of RGBA pixels in place: brightness scales
// them, contrast spreads them about the middle grey, saturation moves
// them away from or towards their grey. Each is a percentage, 100 leaving
// them as they are; transparency stays. A Uint8ClampedArray keeps every
// value within 0 to 255.
export function adjust(data, { brightness, contrast, saturation, warmth = 0, tone = "" }) {
  const b = brightness / 100;
  const c = contrast / 100;
  const s = saturation / 100;
  // Warmth lifts red and lowers blue, or the other way round.
  const wr = 1 + warmth / 200;
  const wb = 1 - warmth / 200;
  const sepia = tone === "sepia";
  for (let i = 0; i < data.length; i += 4) {
    let r = (data[i] * b - 128) * c + 128;
    let g = (data[i + 1] * b - 128) * c + 128;
    let bl = (data[i + 2] * b - 128) * c + 128;
    const grey = 0.2126 * r + 0.7152 * g + 0.0722 * bl;
    r = (grey + (r - grey) * s) * wr;
    g = grey + (g - grey) * s;
    bl = (grey + (bl - grey) * s) * wb;
    if (sepia) {
      const [r0, g0, b0] = [r, g, bl];
      r = 0.393 * r0 + 0.769 * g0 + 0.189 * b0;
      g = 0.349 * r0 + 0.686 * g0 + 0.168 * b0;
      bl = 0.272 * r0 + 0.534 * g0 + 0.131 * b0;
    }
    data[i] = r;
    data[i + 1] = g;
    data[i + 2] = bl;
  }
  return data;
}

// savedSize is the size a cut of w by h is saved in: as it is, or
// scaled down to SIZE_LIMIT pixels; scale says by how much.
export function savedSize(w, h, limit = SIZE_LIMIT) {
  const scale = Math.min(1, Math.sqrt(limit / (w * h)));
  return scale === 1 ? { w, h, scale } : { w: Math.max(1, Math.floor(w * scale)), h: Math.max(1, Math.floor(h * scale)), scale };
}

const EXTENSIONS = { "image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp" };

// savedName is the name an edited picture is saved under: its own, with
// the extension of the format it was saved in when that is not its own.
export function savedName(name, type) {
  const ext = EXTENSIONS[type];
  if (!ext) return name;
  const m = /\.[^.]*$/.exec(name);
  const own = m ? m[0].toLowerCase() : "";
  if (own === ext || (type === "image/jpeg" && own === ".jpeg")) return name;
  return (m ? name.slice(0, m.index) : name) + ext;
}

// unchanged says whether an edit changes nothing: no turn, no mirror, no
// straightening, the whole picture and its colours as they are.
export const unchanged = (e, w, h) => !e.quarters && !e.flipH && !e.flipV && !e.straighten && neutral(e.colours) &&
  Math.round(e.cut.x) === 0 && Math.round(e.cut.y) === 0 && Math.round(e.cut.w) === turnedSize(w, h, e.quarters).w && Math.round(e.cut.h) === turnedSize(w, h, e.quarters).h;

// compose is the transform of b followed by a, both as a canvas takes
// them (a, b, c, d, e, f).
export function compose([a1, b1, c1, d1, e1, f1], [a2, b2, c2, d2, e2, f2]) {
  return [a1 * a2 + c1 * b2, b1 * a2 + d1 * b2, a1 * c2 + c1 * d2, b1 * c2 + d1 * d2, a1 * e2 + c1 * f2 + e1, b1 * e2 + d1 * f2 + f1];
}

// STRAIGHTEN bounds how far a picture is straightened, in degrees either
// way (ADR-draft-the-editor-straightens-and-keeps-faces).
export const STRAIGHTEN = 45;

// straightenMatrix turns a box of w by h by deg degrees, clockwise for a
// positive angle, about its centre.
export function straightenMatrix(deg, w, h) {
  const t = (deg * Math.PI) / 180;
  const cos = Math.cos(t);
  const sin = Math.sin(t);
  return [cos, sin, -sin, cos, w / 2 - cos * (w / 2) + sin * (h / 2), h / 2 - sin * (w / 2) - cos * (h / 2)];
}

// straightenBounds is the largest box of the proportions of w by h, about
// its centre, that a box of w by h turned by deg degrees covers wholly:
// the cut stays within it, so a straightened picture has no empty
// corners.
export function straightenBounds(deg, w, h) {
  const t = Math.abs((deg * Math.PI) / 180);
  const cos = Math.cos(t);
  const sin = Math.sin(t);
  const k = Math.min(1, w / (w * cos + h * sin), h / (w * sin + h * cos));
  return { x: (w - k * w) / 2, y: (h - k * h) / 2, w: k * w, h: k * h };
}

// within moves a cut into a box's own coordinates, and back with back.
export const within = (cut, box) => ({ x: cut.x - box.x, y: cut.y - box.y, w: cut.w, h: cut.h });
export const back = (cut, box) => ({ x: cut.x + box.x, y: cut.y + box.y, w: cut.w, h: cut.h });

// editMatrix is the transform an edit draws the picture of w by h with,
// into the box of its turned size: turned and mirrored, then
// straightened.
export function editMatrix(e, w, h) {
  const size = turnedSize(w, h, e.quarters);
  return compose(straightenMatrix(e.straighten || 0, size.w, size.h), matrix(e.quarters, e.flipH, e.flipV, w, h));
}

// moveFaces moves the faces found on a picture of w by h with an edit:
// each face's box, in fractions of the picture, is carried through the
// turn, mirror and straightening, given in fractions of the cut, and
// kept when at least half of it lies within the cut, cut to it. Names go
// with their faces; what was computed to recognise a face does not, since
// its pixels changed.
export function moveFaces(faces, e, w, h) {
  const m = editMatrix(e, w, h);
  const out = [];
  for (const f of faces || []) {
    const corners = [[f.x, f.y], [f.x + f.w, f.y], [f.x, f.y + f.h], [f.x + f.w, f.y + f.h]].map(([x, y]) => apply(m, x * w, y * h));
    const xs = corners.map((p) => (p.x - e.cut.x) / e.cut.w);
    const ys = corners.map((p) => (p.y - e.cut.y) / e.cut.h);
    const box = { x: Math.min(...xs), y: Math.min(...ys), x2: Math.max(...xs), y2: Math.max(...ys) };
    const area = (box.x2 - box.x) * (box.y2 - box.y);
    const clip = { x: clamp(box.x, 0, 1), y: clamp(box.y, 0, 1), x2: clamp(box.x2, 0, 1), y2: clamp(box.y2, 0, 1) };
    const inside = Math.max(0, clip.x2 - clip.x) * Math.max(0, clip.y2 - clip.y);
    if (!(area > 0) || inside < area / 2 - 1e-9) continue;
    out.push({ x: clip.x, y: clip.y, w: clip.x2 - clip.x, h: clip.y2 - clip.y, ...(f.person ? { person: f.person } : {}) });
  }
  return out;
}
