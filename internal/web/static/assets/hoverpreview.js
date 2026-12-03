// A larger preview of a picture while the mouse rests on it: after
// PREVIEW_DELAY the picture is shown beside its card, as large as fits,
// and goes when the pointer leaves, a button is pressed, a key is typed
// or the page scrolls. It is for a mouse only: a finger or a pen that
// rests on a picture opens no preview, and neither does the keyboard —
// the viewer shows the picture to everyone.
import { h } from "./dom.js";

// PREVIEW_DELAY is how long the mouse rests on a picture before its
// preview opens, in milliseconds.
export const PREVIEW_DELAY = 2500;

// PREVIEW_GAP is the space kept between the preview, the picture it
// belongs to and the edges of the window, in pixels.
const PREVIEW_GAP = 12;

// placePreview says where the preview of the picture in the box anchor
// stands in a window of the size view: beside the picture, on the side
// with more room, as large as that room allows up to most pixels, and
// kept inside the window. It returns left, top, width and height, the
// largest box the picture may fill, or null when there is no room worth a
// preview.
export function placePreview(anchor, view, most = 900) {
  const right = view.width - anchor.right - 2 * PREVIEW_GAP;
  const left = anchor.left - 2 * PREVIEW_GAP;
  const onRight = right >= left;
  const width = Math.min(most, onRight ? right : left);
  const height = Math.min(most, view.height - 2 * PREVIEW_GAP);
  // A preview no larger than the picture it enlarges tells nothing more.
  if (width < anchor.width * 1.5 || height < anchor.height * 1.5) return null;
  const x = onRight ? anchor.right + PREVIEW_GAP : anchor.left - PREVIEW_GAP - width;
  const middle = anchor.top + anchor.height / 2 - height / 2;
  const y = Math.max(PREVIEW_GAP, Math.min(middle, view.height - PREVIEW_GAP - height));
  return { left: Math.round(x), top: Math.round(y), width: Math.round(width), height: Math.round(height), side: onRight ? "right" : "left" };
}

let shown = null;
let timer = 0;

// closePreview takes the preview away and forgets one that was about to
// open.
export function closePreview() {
  clearTimeout(timer);
  timer = 0;
  shown?.remove();
  shown = null;
}

// hoverPreview shows the picture at url, described by alt, beside el
// while the mouse rests on el. allowed, if given, is asked when the
// preview is about to open and keeps it closed by answering false, as
// while pictures are being chosen or dragged.
export function hoverPreview(el, url, alt, allowed = () => true) {
  el.addEventListener("pointerenter", (e) => {
    if (e.pointerType !== "mouse") return;
    closePreview();
    timer = setTimeout(() => {
      timer = 0;
      if (!el.isConnected || !allowed()) return;
      const box = placePreview(el.getBoundingClientRect(), { width: window.innerWidth, height: window.innerHeight });
      if (!box) return;
      const img = h("img", { src: typeof url === "function" ? url() : url, alt });
      shown = h("div", { class: "hover-preview hover-preview-" + box.side, role: "tooltip" }, img);
      // Set through the style object: the content security policy allows
      // no style attribute.
      for (const side of ["left", "top", "width", "height"]) shown.style[side] = box[side] + "px";
      // A picture that does not load leaves no empty frame behind.
      img.addEventListener("error", closePreview, { once: true });
      document.body.append(shown);
    }, PREVIEW_DELAY);
  });
  for (const type of ["pointerleave", "pointerdown", "dragstart"]) el.addEventListener(type, closePreview);
}

if (typeof window !== "undefined") {
  window.addEventListener("scroll", closePreview, { capture: true, passive: true });
  window.addEventListener("keydown", closePreview, true);
  window.addEventListener("hashchange", closePreview);
  window.addEventListener("blur", closePreview);
}
