// Editing a picture in the browser (ADR-draft-pictures-edited-as-new-versions):
// cut it, freely or in proportions, turn and mirror it, and change its
// brightness, contrast and saturation, then save it as a new version of
// its stack, the picture edited staying as the older version. The browser
// draws the picture from the file as it is given to the editor; the
// server takes the photo data of the version edited, as the editor sees
// it. The parts that need no browser are in photoeditparts.js.
import { h } from "./dom.js";
import { showDialog } from "./dialogs.js";
import { t } from "./i18n.js";
import { upload } from "./api.js";
import {
  ASPECTS, EDIT_TYPES, NEUTRAL, adjust, dragCut, fitCut, handleAt, matrix, mirrorCut, neutral, ratioOf, savedName, savedSize, turnCut, turnedSize, unchanged, wholeCut,
} from "./photoeditparts.js";

const fileURL = (p) => `/api/items/${p.item.id}/attachments/${p.attachment.id}`;

// PREVIEW is the longest edge of the copy the editor shows while one
// works; BOX the room the preview takes.
const PREVIEW = 1200;
const BOX = { w: 860, h: 520 };

const canvasOf = (w, h) => Object.assign(document.createElement("canvas"), { width: w, height: h });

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
    const reset = () => { e = { quarters: 0, flipH: false, flipV: false, colours: { ...NEUTRAL }, aspect: 0, cut: wholeCut(0, w, hgt) }; };
    reset();
    const size = () => turnedSize(w, hgt, e.quarters);
    const ratio = () => ratioOf(e.aspect, size().w, size().h);
    let scale = 1;
    const view = h("canvas", { class: "photo-edit-canvas", id: "photo-edit-canvas", tabindex: "0", role: "img", "aria-label": t("photos.editCanvas") });
    const scaled = h("p", { class: "muted", id: "photo-edit-scaled", hidden: true });
    const error = h("p", { class: "error", role: "alert", hidden: true });

    // draw shows the picture as edited, with the cut over it.
    let pending = false;
    const draw = () => {
      pending = false;
      const T = size();
      scale = Math.min(BOX.w / T.w, BOX.h / T.h, 4);
      view.width = Math.max(1, Math.round(T.w * scale));
      view.height = Math.max(1, Math.round(T.h * scale));
      const ctx = view.getContext("2d");
      ctx.save();
      ctx.scale(scale, scale);
      ctx.transform(...matrix(e.quarters, e.flipH, e.flipV, w, hgt));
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
      ctx.fillStyle = "#fff";
      for (const [x, y] of [[c.x, c.y], [c.x + c.w, c.y], [c.x, c.y + c.h], [c.x + c.w, c.y + c.h]]) ctx.fillRect(x - 5, y - 5, 10, 10);
      const out = savedSize(e.cut.w, e.cut.h);
      scaled.hidden = out.scale === 1;
      scaled.textContent = t("photos.editScaled", { w: out.w, h: out.h });
      save.disabled = unchanged(e, w, hgt);
    };
    const redraw = () => {
      if (pending) return;
      pending = true;
      requestAnimationFrame(draw);
    };

    // The cut follows the pointer by its inside or a corner.
    const at = (ev) => {
      const r = view.getBoundingClientRect();
      return { x: ((ev.clientX - r.left) * (view.width / r.width)) / scale, y: ((ev.clientY - r.top) * (view.height / r.height)) / scale };
    };
    let drag = null;
    view.addEventListener("pointerdown", (ev) => {
      const p0 = at(ev);
      const handle = handleAt(e.cut, p0.x, p0.y, 14 / scale);
      if (!handle) return;
      drag = { handle, p0, cut: e.cut };
      view.setPointerCapture(ev.pointerId);
      ev.preventDefault();
    });
    view.addEventListener("pointermove", (ev) => {
      const p1 = at(ev);
      if (!drag) {
        const handle = handleAt(e.cut, p1.x, p1.y, 14 / scale);
        view.style.cursor = { move: "move", nw: "nwse-resize", se: "nwse-resize", ne: "nesw-resize", sw: "nesw-resize" }[handle] || "default";
        return;
      }
      const T = size();
      e.cut = dragCut(drag.cut, drag.handle, p1.x - drag.p0.x, p1.y - drag.p0.y, ratio(), T.w, T.h);
      redraw();
    });
    const drop = () => { drag = null; };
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
      e.cut = dragCut(e.cut, ev.shiftKey ? "se" : "move", step[0] * d, step[1] * d, ratio(), T.w, T.h);
      redraw();
    });

    const aspect = h("select", { id: "photo-edit-aspect" },
      ASPECTS.map(([name, v]) => h("option", { value: String(v), text: name === "free" ? t("photos.editAspectFree") : name === "original" ? t("photos.editAspectOriginal") : name })));
    aspect.addEventListener("change", () => {
      e.aspect = Number(aspect.value);
      const T = size();
      e.cut = ratio() ? fitCut(e.cut, ratio(), T.w, T.h) : e.cut;
      redraw();
    });
    const turn = (by) => {
      const T = size();
      e.cut = turnCut(e.cut, by, T.w, T.h);
      e.quarters = (e.quarters + by + 4) % 4;
      const U = size();
      if (ratio()) e.cut = fitCut(e.cut, ratio(), U.w, U.h);
      redraw();
    };
    const mirror = (across) => {
      const T = size();
      e.cut = mirrorCut(e.cut, across, T.w, T.h);
      if (across) e.flipH = !e.flipH;
      else e.flipV = !e.flipV;
      redraw();
    };
    const slider = (key, id, label, min, max) => {
      const value = h("output", { for: id, text: `${e.colours[key]} %` });
      const input = h("input", { type: "range", id, min: String(min), max: String(max), step: "1", value: String(e.colours[key]) });
      input.addEventListener("input", () => {
        e.colours[key] = Number(input.value);
        value.textContent = `${input.value} %`;
        redraw();
      });
      return { element: h("label", { class: "field photo-edit-slider", for: id }, h("span", {}, label, " ", value), input), input, value, key };
    };
    const sliders = [
      slider("brightness", "photo-edit-brightness", t("photos.editBrightness"), 50, 150),
      slider("contrast", "photo-edit-contrast", t("photos.editContrast"), 50, 150),
      slider("saturation", "photo-edit-saturation", t("photos.editSaturation"), 0, 200),
    ];
    const button = (id, text, onclick, title) => h("button", { type: "button", class: "secondary", id, text, title, onclick });

    let leave = () => {};
    const save = h("button", { type: "button", class: "primary", id: "photo-edit-save", text: t("photos.editSave"), disabled: true, onclick: async () => {
      save.disabled = true;
      error.hidden = true;
      save.textContent = t("photos.editSaving");
      try {
        const out = savedSize(e.cut.w, e.cut.h);
        const canvas = canvasOf(out.w, out.h);
        const ctx = canvas.getContext("2d");
        ctx.scale(out.scale, out.scale);
        ctx.translate(-e.cut.x, -e.cut.y);
        ctx.transform(...matrix(e.quarters, e.flipH, e.flipV, w, hgt));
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
          ...sliders.map((s) => s.element),
          button("photo-edit-reset", t("photos.editReset"), () => {
            reset();
            aspect.value = "0";
            for (const s of sliders) {
              s.input.value = String(NEUTRAL[s.key]);
              s.value.textContent = `${NEUTRAL[s.key]} %`;
            }
            redraw();
          }),
          h("p", { class: "muted", text: t("photos.editVersions") }),
          scaled, error,
          h("div", { class: "actions-row" }, save))));
    leave = showDialog(dialog, { onClose: (v) => { bitmap.close?.(); resolve(v ?? null); }, focus: view });
    draw();
  });
}
