// Editing a picture in the browser (ADR-0294,
// ADR-draft-the-editor-straightens-and-keeps-faces): cut it, freely or in
// proportions, turn, mirror and straighten it, and change its brightness,
// contrast, saturation and warmth or choose a look, then save it as a new
// version of its stack, the picture edited staying as the older version.
// The faces found on it move with it. The browser draws the picture from
// the file as it is given to the editor; the server takes the photo data
// of the version edited, as the editor sees it. The parts that need no
// browser are in photoeditparts.js.
import { h } from "./dom.js";
import { showDialog } from "./dialogs.js";
import { t } from "./i18n.js";
import { put, upload } from "./api.js";
import { facesBody } from "./faceparts.js";
import {
  ASPECTS, EDIT_TYPES, LOOKS, NEUTRAL, SIZE_LIMIT, STRAIGHTEN, adjust, back, dragCut, editMatrix, fitCut, handleAt, lookColours, mirrorCut, moveFaces, neutral, ratioOf,
  savedName, savedSize, straightenBounds, turnCut, turnedSize, unchanged, wholeCut, within,
} from "./photoeditparts.js";

const fileURL = (p) => `/api/items/${p.item.id}/attachments/${p.attachment.id}`;

// PREVIEW is the longest edge of the copy the editor shows while one
// works; BOX the room the preview takes.
const PREVIEW = 1200;
const BOX = { w: 860, h: 520 };

// lookNames are the names of the looks, in the reader's language.
const lookNames = () => ({ none: t("photos.editLookNone"), warm: t("photos.editLookWarm"), cool: t("photos.editLookCool"), vivid: t("photos.editLookVivid"),
  faded: t("photos.editLookFaded"), mono: t("photos.editLookMono"), sepia: t("photos.editLookSepia") });

const canvasOf = (w, h) => Object.assign(document.createElement("canvas"), { width: w, height: h });

// canDraw says whether this browser draws a canvas of w by h: a browser
// refuses one too large without saying so, leaving it empty, so a pixel
// is drawn in its far corner and read back.
function canDraw(w, h) {
  try {
    const c = canvasOf(w, h);
    const ctx = c.getContext("2d");
    if (!ctx) return false;
    ctx.fillStyle = "#000";
    ctx.fillRect(w - 1, h - 1, 1, 1);
    const ok = ctx.getImageData(w - 1, h - 1, 1, 1).data[3] === 255;
    c.width = c.height = 0;
    return ok;
  } catch {
    return false;
  }
}

// editPicture opens the editor on a picture one may edit. It resolves to
// the new version once saved, or to null.
export async function editPicture(p) {
  const res = await fetch(fileURL(p), { credentials: "same-origin" });
  if (!res.ok) throw new Error(res.statusText || String(res.status));
  // The file as given carries its turn, by hand too (ADR-0231), which
  // the browser applies: the bitmap stands upright as the album shows it.
  const bitmap = await createImageBitmap(await res.blob());
  const w = bitmap.width;
  const hgt = bitmap.height;
  const k = Math.min(1, PREVIEW / Math.max(w, hgt));
  const small = canvasOf(Math.max(1, Math.round(w * k)), Math.max(1, Math.round(hgt * k)));
  small.getContext("2d").drawImage(bitmap, 0, 0, small.width, small.height);
  return new Promise((resolve) => {
    let e;
    const reset = () => { e = { quarters: 0, flipH: false, flipV: false, straighten: 0, colours: { ...NEUTRAL }, aspect: 0, cut: wholeCut(0, w, hgt) }; };
    reset();
    const size = () => turnedSize(w, hgt, e.quarters);
    const ratio = () => ratioOf(e.aspect, size().w, size().h);
    // bounds is where the cut may lie: the turned picture, narrowed when
    // it is straightened so no empty corner shows.
    const bounds = () => straightenBounds(e.straighten, size().w, size().h);
    // fit brings the cut within the bounds, in its proportions.
    const fit = () => {
      const b = bounds();
      e.cut = back(fitCut(within(e.cut, b), ratio(), b.w, b.h), b);
    };
    // The size the picture is saved in: whole where this browser draws it,
    // else at most what the browsers of phones draw.
    const outSize = () => {
      const whole = e.cut.w * e.cut.h > SIZE_LIMIT && canDraw(Math.round(e.cut.w), Math.round(e.cut.h));
      return savedSize(e.cut.w, e.cut.h, whole ? Infinity : SIZE_LIMIT);
    };
    let scale = 1;
    const view = h("canvas", { class: "photo-edit-canvas", id: "photo-edit-canvas", tabindex: "0", role: "img", "aria-label": t("photos.editCanvas") });
    const scaled = h("p", { class: "muted", id: "photo-edit-scaled", hidden: true });
    const error = h("p", { class: "error", role: "alert", hidden: true });
    const faces = (p.attachment.faces || []).length;
    const facesNote = faces ? h("p", { class: "muted", id: "photo-edit-faces", text: t("photos.editFaces", { n: faces }) }) : null;

    // draw shows the picture as edited, with the cut over it.
    let pending = false;
    let lastOut = null;
    const draw = () => {
      pending = false;
      const T = size();
      scale = Math.min(BOX.w / T.w, BOX.h / T.h, 4);
      view.width = Math.max(1, Math.round(T.w * scale));
      view.height = Math.max(1, Math.round(T.h * scale));
      const ctx = view.getContext("2d");
      ctx.fillStyle = "#111";
      ctx.fillRect(0, 0, view.width, view.height);
      ctx.save();
      ctx.scale(scale, scale);
      ctx.transform(...editMatrix(e, w, hgt));
      ctx.drawImage(small, 0, 0, w, hgt);
      ctx.restore();
      if (!neutral(e.colours)) {
        const img = ctx.getImageData(0, 0, view.width, view.height);
        adjust(img.data, e.colours);
        ctx.putImageData(img, 0, 0);
      }
      const c = { x: e.cut.x * scale, y: e.cut.y * scale, w: e.cut.w * scale, h: e.cut.h * scale };
      ctx.fillStyle = "rgba(0, 0, 0, 0.55)";
      ctx.fillRect(0, 0, view.width, c.y);
      ctx.fillRect(0, c.y + c.h, view.width, view.height - c.y - c.h);
      ctx.fillRect(0, c.y, c.x, c.h);
      ctx.fillRect(c.x + c.w, c.y, view.width - c.x - c.w, c.h);
      ctx.strokeStyle = "#fff";
      ctx.lineWidth = 2;
      ctx.strokeRect(c.x, c.y, c.w, c.h);
      // While straightening, thirds help to set a line level.
      if (e.straighten) {
        ctx.lineWidth = 1;
        ctx.strokeStyle = "rgba(255, 255, 255, 0.5)";
        for (const f of [1 / 3, 2 / 3]) {
          ctx.beginPath(); ctx.moveTo(c.x + c.w * f, c.y); ctx.lineTo(c.x + c.w * f, c.y + c.h); ctx.stroke();
          ctx.beginPath(); ctx.moveTo(c.x, c.y + c.h * f); ctx.lineTo(c.x + c.w, c.y + c.h * f); ctx.stroke();
        }
      }
      ctx.fillStyle = "#fff";
      for (const [x, y] of [[c.x, c.y], [c.x + c.w, c.y], [c.x, c.y + c.h], [c.x + c.w, c.y + c.h]]) ctx.fillRect(x - 5, y - 5, 10, 10);
      // Whether the picture is saved smaller is told once the cut stays.
      const key = `${Math.round(e.cut.w)}x${Math.round(e.cut.h)}`;
      if (lastOut?.key !== key) lastOut = { key, out: outSize() };
      scaled.hidden = lastOut.out.scale === 1;
      scaled.textContent = t("photos.editScaled", { w: lastOut.out.w, h: lastOut.out.h });
      save.disabled = unchanged(e, w, hgt);
    };
    const redraw = () => {
      if (pending) return;
      pending = true;
      requestAnimationFrame(draw);
    };

    // The cut follows the pointer by its inside or a corner, within the
    // bounds.
    const at = (ev) => {
      const r = view.getBoundingClientRect();
      return { x: ((ev.clientX - r.left) * (view.width / r.width)) / scale, y: ((ev.clientY - r.top) * (view.height / r.height)) / scale };
    };
    const drag = (cut, handle, dx, dy) => {
      const b = bounds();
      return back(dragCut(within(cut, b), handle, dx, dy, ratio(), b.w, b.h), b);
    };
    let held = null;
    view.addEventListener("pointerdown", (ev) => {
      const p0 = at(ev);
      const handle = handleAt(e.cut, p0.x, p0.y, 14 / scale);
      if (!handle) return;
      held = { handle, p0, cut: e.cut };
      view.setPointerCapture(ev.pointerId);
      ev.preventDefault();
    });
    view.addEventListener("pointermove", (ev) => {
      const p1 = at(ev);
      if (!held) {
        const handle = handleAt(e.cut, p1.x, p1.y, 14 / scale);
        view.style.cursor = { move: "move", nw: "nwse-resize", se: "nwse-resize", ne: "nesw-resize", sw: "nesw-resize" }[handle] || "default";
        return;
      }
      e.cut = drag(held.cut, held.handle, p1.x - held.p0.x, p1.y - held.p0.y);
      redraw();
    });
    const drop = () => { held = null; };
    view.addEventListener("pointerup", drop);
    view.addEventListener("pointercancel", drop);
    // With the keyboard, the arrow keys move the cut, and with Shift
    // change its size by its lower right corner.
    view.addEventListener("keydown", (ev) => {
      const step = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[ev.key];
      if (!step) return;
      ev.preventDefault();
      const T = size();
      const d = Math.max(1, Math.round(Math.max(T.w, T.h) / 100));
      e.cut = drag(e.cut, ev.shiftKey ? "se" : "move", step[0] * d, step[1] * d);
      redraw();
    });

    const aspect = h("select", { id: "photo-edit-aspect" },
      ASPECTS.map(([name, v]) => h("option", { value: String(v), text: name === "free" ? t("photos.editAspectFree") : name === "original" ? t("photos.editAspectOriginal") : name })));
    aspect.addEventListener("change", () => {
      e.aspect = Number(aspect.value);
      fit();
      redraw();
    });
    const turn = (by) => {
      const T = size();
      e.cut = turnCut(e.cut, by, T.w, T.h);
      e.quarters = (e.quarters + by + 4) % 4;
      fit();
      redraw();
    };
    // A mirror turns a straightening the other way, so a line set level
    // stays level.
    const mirror = (across) => {
      const T = size();
      e.cut = mirrorCut(e.cut, across, T.w, T.h);
      if (across) e.flipH = !e.flipH;
      else e.flipV = !e.flipV;
      e.straighten = -e.straighten;
      straighten.input.value = String(e.straighten);
      straighten.value.textContent = `${e.straighten}°`;
      fit();
      redraw();
    };
    const slider = (id, label, min, max, stepSize, value, unit, change) => {
      const out = h("output", { for: id, text: `${value}${unit}` });
      const input = h("input", { type: "range", id, min: String(min), max: String(max), step: String(stepSize), value: String(value) });
      input.addEventListener("input", () => {
        out.textContent = `${input.value}${unit}`;
        change(Number(input.value));
        redraw();
      });
      return { element: h("label", { class: "field photo-edit-slider", for: id }, h("span", {}, label, " ", out), input), input, value: out, unit };
    };
    const straighten = slider("photo-edit-straighten", t("photos.editStraighten"), -STRAIGHTEN, STRAIGHTEN, 0.5, 0, "°", (v) => {
      e.straighten = v;
      fit();
    });
    const colour = (key, id, label, min, max) => ({ key, ...slider(id, label, min, max, 1, e.colours[key], key === "warmth" ? "" : " %", (v) => {
      e.colours[key] = v;
      look.value = "";
    }) });
    const sliders = [
      colour("brightness", "photo-edit-brightness", t("photos.editBrightness"), 50, 150),
      colour("contrast", "photo-edit-contrast", t("photos.editContrast"), 50, 150),
      colour("saturation", "photo-edit-saturation", t("photos.editSaturation"), 0, 200),
      colour("warmth", "photo-edit-warmth", t("photos.editWarmth"), -50, 50),
    ];
    const showColours = () => {
      for (const s of sliders) {
        s.input.value = String(e.colours[s.key]);
        s.value.textContent = `${e.colours[s.key]}${s.unit}`;
      }
    };
    // A look sets the sliders; moving one leaves the look.
    const look = h("select", { id: "photo-edit-look" },
      h("option", { value: "", text: t("photos.editLookOwn"), hidden: true }),
      LOOKS.map(([name]) => h("option", { value: name, text: lookNames()[name] || name })));
    look.value = "none";
    look.addEventListener("change", () => {
      if (!look.value) return;
      e.colours = lookColours(look.value);
      showColours();
      redraw();
    });
    const button = (id, text, onclick, title) => h("button", { type: "button", class: "secondary", id, text, title, onclick });

    let leave = () => {};
    const save = h("button", { type: "button", class: "primary", id: "photo-edit-save", text: t("photos.editSave"), disabled: true, onclick: async () => {
      save.disabled = true;
      error.hidden = true;
      save.textContent = t("photos.editSaving");
      try {
        const out = outSize();
        const canvas = canvasOf(out.w, out.h);
        const ctx = canvas.getContext("2d");
        ctx.scale(out.scale, out.scale);
        ctx.translate(-e.cut.x, -e.cut.y);
        ctx.transform(...editMatrix(e, w, hgt));
        ctx.drawImage(bitmap, 0, 0);
        if (!neutral(e.colours)) {
          ctx.setTransform(1, 0, 0, 1, 0, 0);
          const img = ctx.getImageData(0, 0, out.w, out.h);
          adjust(img.data, e.colours);
          ctx.putImageData(img, 0, 0);
        }
        const wanted = EDIT_TYPES.includes(p.attachment.type) ? p.attachment.type : "image/jpeg";
        const blob = await new Promise((done, fail) => canvas.toBlob((b) => (b ? done(b) : fail(new Error(t("photos.editFailedCanvas")))), wanted, 0.92));
        // A browser that writes no WebP gives PNG.
        const file = new File([blob], savedName(p.attachment.name, blob.type), { type: blob.type });
        const got = await upload(`/api/items/${p.item.id}`, file, { item: p.item.id, attachment: p.attachment.id }, { edit: "1" });
        // The faces move with the edit; those it cut away are left.
        const moved = moveFaces(p.attachment.faces, e, w, hgt);
        if (moved.length) {
          try {
            await put(`/api/items/${p.item.id}/attachments/${got.id}/faces`, facesBody(moved));
          } catch { /* the new version stands; its faces are searched again */ }
        }
        leave(got);
      } catch (err) {
        error.textContent = t("photos.editFailed", { reason: err.message });
        error.hidden = false;
        save.textContent = t("photos.editSave");
        save.disabled = false;
      }
    } });
    const dialog = h("dialog", { class: "photo-edit-dialog", id: "photo-edit-dialog", "aria-label": t("photos.editTitle") },
      h("div", { class: "drawing-bar" }, h("strong", { text: t("photos.editTitle") }),
        h("button", { type: "button", id: "photo-edit-cancel", text: t("common.cancel"), onclick: () => leave(null) })),
      h("div", { class: "photo-edit-body" },
        h("div", { class: "photo-edit-stage" }, view),
        h("div", { class: "photo-edit-tools" },
          h("p", { class: "muted", text: t("photos.editHint") }),
          h("label", { class: "field", for: aspect.id }, h("span", { text: t("photos.editAspect") }), aspect),
          h("div", { class: "actions-row" },
            button("photo-edit-turn-left", t("photos.turnLeft"), () => turn(-1), t("photos.turnLeftTitle")),
            button("photo-edit-turn-right", t("photos.turnRight"), () => turn(1), t("photos.turnRightTitle"))),
          h("div", { class: "actions-row" },
            button("photo-edit-mirror-across", t("photos.editMirrorAcross"), () => mirror(true)),
            button("photo-edit-mirror-updown", t("photos.editMirrorUpDown"), () => mirror(false))),
          straighten.element,
          h("label", { class: "field", for: look.id }, h("span", { text: t("photos.editLook") }), look),
          ...sliders.map((s) => s.element),
          button("photo-edit-reset", t("photos.editReset"), () => {
            reset();
            aspect.value = "0";
            look.value = "none";
            straighten.input.value = "0";
            straighten.value.textContent = "0°";
            showColours();
            redraw();
          }),
          h("p", { class: "muted", text: t("photos.editVersions") }),
          facesNote, scaled, error,
          h("div", { class: "actions-row" }, save))));
    leave = showDialog(dialog, { onClose: (v) => { bitmap.close?.(); resolve(v ?? null); }, focus: view });
    draw();
  });
}
