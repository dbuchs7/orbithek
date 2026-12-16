// Comments on pictures and slides (ADR-0306):
// a panel listing the threads on one picture of an item, with their
// replies, and a field to begin one, on the whole picture or on an area
// marked on it by dragging. The threads are the item's comments
// (ADR-0035): replies, resolving, deleting, the comment overview, mentions
// and notifications work as for every comment, and "@name" suggests people
// as there (ADR-0084). Whoever may edit the
// picture's item comments; whoever sees the picture reads them. Text is
// inserted as text (ADR-0014).
//
// The album's viewer shows the panel beside the picture, with the areas
// of the open threads over it; the presenter's window shows it beside the
// slide, without areas, since there a drag points and pans. The decisions
// that need no browser are in piccommentparts.js.
import { h } from "./dom.js";
import { t } from "./i18n.js";
import { get, post, put, del } from "./api.js";
import { askConfirm } from "./dialogs.js";
import { mentionable } from "./mentionable.js";
import { areaFrom, areaNumbers, areaOf, countOpen, fitted, pictureThreads, pointIn } from "./piccommentparts.js";

// readAllComments reads every comment of an item, page by page.
async function readAllComments(item) {
  const out = [];
  let after = "";
  for (;;) {
    const page = await get(`/api/items/${item}/comments?limit=500${after ? "&after=" + encodeURIComponent(after) : ""}`);
    out.push(...page.comments);
    if (!page.next) return out;
    after = page.next;
  }
}

// names are the usernames learnt so far, by ID; me is the signed-in
// person, asked once.
const names = new Map();
let me = null;
const whoAmI = () => (me ??= get("/api/me").then((r) => r.user?.id || "").catch(() => ""));

async function learnNames(ids) {
  const missing = [...new Set(ids.filter((id) => id && !names.has(id)))];
  for (let i = 0; i < missing.length; i += 100) {
    const chunk = missing.slice(i, i + 100);
    const res = await get("/api/users/names?" + chunk.map((id) => "id=" + encodeURIComponent(id)).join("&"));
    const deleted = new Set(res.deleted || []);
    for (const id of chunk) names.set(id, res.names?.[id] ?? (deleted.has(id) ? t("users.deleted") : id));
  }
}

const when = (iso) => (iso ? new Date(iso).toLocaleString() : "");

// pictureComments makes the panel for the picture first (its first
// version) of item, shown in its version version. canComment says
// whether the person may comment. With image and layer, the areas of the
// open threads lie over the picture, and an area is marked by dragging on
// it; layer lies in the image's positioned parent. still says whether the
// picture is still the one shown, so that an answer arriving late is
// dropped. changed is told the number of open threads after every
// change.
export function pictureComments({ item, first, version, canComment, image = null, layer = null, still = () => true, changed = () => {} }) {
  const box = h("section", { class: "pic-comments", id: "pic-comments", "aria-label": t("piccomments.title", { n: 0 }) });
  const status = h("div", { class: "status", role: "status" });
  let threads = [];
  // numbers counts the areas drawn on the picture, which the threads
  // carry beside them: the open threads with an area on this version.
  let numbers = new Map();
  let user = "";
  let area = null; // the area marked for the next comment
  let marking = false;
  let focus = "";

  const fail = (err) => status.replaceChildren(h("p", { class: "error", role: "alert", text: err.message }));
  const act = async (fn) => {
    try {
      status.replaceChildren();
      await fn();
      await load();
    } catch (err) { fail(err); }
  };

  // --- the overlay ------------------------------------------------------
  const placeLayer = () => {
    if (!layer || !image) return;
    layer.replaceChildren();
    const r = image.getBoundingClientRect(), s = layer.parentElement.getBoundingClientRect();
    const fit = image.hidden ? null : fitted(r, { width: image.naturalWidth, height: image.naturalHeight }, s.left, s.top);
    layer.hidden = !fit;
    if (!fit) return;
    Object.assign(layer.style, { left: `${fit.left}px`, top: `${fit.top}px`, width: `${fit.width}px`, height: `${fit.height}px` });
    const mark = (rect, cls, attrs = {}, ...children) => {
      const el = h(attrs.onclick ? "button" : "div", { class: cls, ...attrs }, ...children);
      Object.assign(el.style, { left: `${rect.x * 100}%`, top: `${rect.y * 100}%`, width: `${rect.w * 100}%`, height: `${rect.h * 100}%` });
      layer.append(el);
      return el;
    };
    threads.forEach(({ root }) => {
      const n = numbers.get(root.id);
      if (!n) return;
      mark(areaOf(root, version), "pic-comment-area" + (root.id === focus ? " focus" : ""), {
        type: "button", "data-comment": root.id, title: root.text, "aria-label": t("piccomments.areaOf", { n }),
        onclick: () => showThread(root.id),
      }, h("span", { class: "pic-comment-badge", text: String(n) }));
    });
    if (area) mark(area, "pic-comment-area draft", { id: "pic-comment-draft" });
  };
  const resize = layer && "ResizeObserver" in window ? new ResizeObserver(placeLayer) : null;
  if (layer && image) {
    image.addEventListener("load", placeLayer);
    resize?.observe(layer.parentElement);
  }

  // Marking an area: a drag over the picture, ended by letting go;
  // Escape stops it.
  let from = null;
  const at = (e) => pointIn(layer.getBoundingClientRect(), e.clientX, e.clientY);
  const onDown = (e) => {
    if (!marking || e.button !== 0) return;
    e.preventDefault();
    from = at(e);
    layer.setPointerCapture?.(e.pointerId);
  };
  const onMove = (e) => {
    if (!marking || !from) return;
    area = areaFrom(from, at(e));
    placeLayer();
  };
  const onUp = (e) => {
    if (!marking || !from) return;
    area = areaFrom(from, at(e));
    from = null;
    stopMarking();
    render();
    box.querySelector("#pic-comment-text")?.focus();
  };
  const onKey = (e) => {
    if (e.key !== "Escape" || !marking) return;
    e.preventDefault();
    e.stopPropagation();
    from = null;
    stopMarking();
    render();
  };
  const startMarking = () => {
    if (!layer) return;
    marking = true;
    area = null;
    layer.classList.add("marking");
    layer.addEventListener("pointerdown", onDown);
    layer.addEventListener("pointermove", onMove);
    layer.addEventListener("pointerup", onUp);
    window.addEventListener("keydown", onKey, true);
    placeLayer();
    render();
  };
  const stopMarking = () => {
    marking = false;
    if (!layer) return;
    layer.classList.remove("marking");
    layer.removeEventListener("pointerdown", onDown);
    layer.removeEventListener("pointermove", onMove);
    layer.removeEventListener("pointerup", onUp);
    window.removeEventListener("keydown", onKey, true);
  };

  // --- the list ---------------------------------------------------------
  const showThread = (id) => {
    focus = id;
    placeLayer();
    const el = box.querySelector(`[data-comment="${CSS.escape(id)}"]`);
    if (!el) return;
    el.scrollIntoView({ block: "nearest" });
    el.classList.add("focus");
    setTimeout(() => el.classList.remove("focus"), 1600);
  };
  const who = (id) => (id && id === user ? t("common.you") : names.get(id) || id);
  const place = (root) => {
    if (!root.anchor.rects?.length) return t("piccomments.onWhole");
    return areaOf(root, version) ? t("piccomments.onArea") : t("piccomments.onEarlierArea");
  };
  const thread = ({ root, replies }) => {
    const st = h("div", { class: "status" });
    const run = async (fn) => {
      try {
        await fn();
        await load();
      } catch (err) { st.replaceChildren(h("p", { class: "error", role: "alert", text: err.message })); }
    };
    const replyBox = h("div");
    const reply = () => {
      const text = h("textarea", { rows: 2, required: true, "aria-label": t("comment.replyLabel"), class: "pic-comment-reply-text" });
      replyBox.replaceChildren(h("form", { class: "comment-form", onsubmit: (ev) => {
        ev.preventDefault();
        run(() => post(`/api/items/${item}/comments`, { text: text.value, reply: root.id }));
      } }, mentionable(text), h("p", {}, h("button", { type: "submit", text: t("comment.reply") }),
        h("button", { type: "button", class: "link", text: t("common.cancel"), onclick: () => replyBox.replaceChildren() }))));
      text.focus();
    };
    const marked = numbers.get(root.id);
    return h("li", { class: "pic-thread" + (root.resolved ? " resolved" : ""), "data-comment": root.id,
      onmouseenter: () => layer?.querySelector(`[data-comment="${CSS.escape(root.id)}"]`)?.classList.add("hover"),
      onmouseleave: () => layer?.querySelector(`[data-comment="${CSS.escape(root.id)}"]`)?.classList.remove("hover") },
    h("div", { class: "muted pic-thread-head" },
      marked ? h("button", { type: "button", class: "pic-comment-badge", text: String(marked), title: t("piccomments.showArea"), "aria-label": t("piccomments.showArea"),
        onclick: () => showThread(root.id) }) : null,
      h("span", { text: place(root) }),
      root.resolved ? h("span", { class: "chip resolved", text: t("comments.resolved") }) : null),
    h("p", { class: "comment-text", text: root.text }),
    h("p", { class: "muted pic-thread-by", text: `${who(root.author)} · ${when(root.created)}` }),
    replies.length ? h("ul", { class: "comments replies" }, replies.map((r) => h("li", { class: "comment" },
      h("span", { class: "muted", text: who(r.author) + ": " }), h("span", { text: r.text })))) : null,
    canComment ? h("p", { class: "thread-tools" },
      h("button", { type: "button", class: "link", text: t("comment.reply"), onclick: reply }), " · ",
      root.resolved
        ? h("button", { type: "button", class: "link", text: t("comment.reopen"), onclick: () => run(() => del(`/api/items/${item}/comments/${root.id}/resolved`)) })
        : h("button", { type: "button", class: "link", text: t("comment.resolve"), onclick: () => run(() => put(`/api/items/${item}/comments/${root.id}/resolved`)) }),
      root.author === user ? [" · ", h("button", { type: "button", class: "link danger", text: t("common.delete"),
        onclick: async () => (await askConfirm(t("comment.deleteConfirm"), { ok: t("common.delete"), danger: true })) && run(() => del(`/api/items/${item}/comments/${root.id}`)) })] : null) : null,
    replyBox, st);
  };

  const addForm = () => {
    if (!canComment) return null;
    const text = h("textarea", { id: "pic-comment-text", rows: 3, required: true, placeholder: t("piccomments.placeholder"), "aria-label": t("piccomments.label") });
    const keep = box.querySelector("#pic-comment-text")?.value;
    if (keep) text.value = keep;
    const areaRow = area
      ? h("p", { class: "muted pic-comment-marked", id: "pic-comment-marked" }, t("piccomments.areaMarked"), " ",
        h("button", { type: "button", class: "link", id: "pic-comment-unmark", text: t("piccomments.unmark"), onclick: () => { area = null; placeLayer(); render(); } }))
      : null;
    const markButton = layer
      ? h("button", { type: "button", class: "secondary", id: "pic-comment-mark", "aria-pressed": String(marking),
        text: marking ? t("piccomments.marking") : t("piccomments.mark"), title: t("piccomments.markTitle"),
        onclick: () => (marking ? (stopMarking(), render()) : startMarking()) })
      : null;
    return h("form", { class: "comment-form pic-comment-form", id: "pic-comment-form", onsubmit: (ev) => {
      ev.preventDefault();
      const anchor = { quote: "", file: version };
      if (area) anchor.rects = [area];
      act(async () => {
        await post(`/api/items/${item}/comments`, { text: text.value, anchor });
        area = null;
        text.value = "";
      });
    } }, mentionable(text), areaRow, h("div", { class: "actions-row" }, markButton, h("button", { type: "submit", id: "pic-comment-add", text: t("piccomments.add") })));
  };

  const render = () => {
    const open = countOpen(threads);
    box.setAttribute("aria-label", t("piccomments.title", { n: open }));
    box.replaceChildren(
      h("h3", { class: "pic-comments-title", text: t("piccomments.title", { n: open }) }),
      threads.length
        ? h("ol", { class: "pic-threads", id: "pic-threads" }, threads.map(thread))
        : h("p", { class: "muted", id: "pic-comments-none", text: canComment ? t("piccomments.none") : t("piccomments.noneRead") }),
      addForm() || "",
      status);
    placeLayer();
  };

  async function load() {
    const [comments, who] = await Promise.all([readAllComments(item), whoAmI()]);
    if (!still()) return;
    user = who;
    threads = pictureThreads(comments, first);
    // Without an overlay no area is drawn, so none is numbered.
    numbers = layer ? areaNumbers(threads, version) : new Map();
    await learnNames(threads.flatMap(({ root, replies }) => [root.author, ...replies.map((r) => r.author)])).catch(() => {});
    if (!still()) return;
    render();
    changed(countOpen(threads));
  }

  render();
  load().catch(fail);
  return {
    element: box,
    stop: () => {
      stopMarking();
      resize?.disconnect();
      image?.removeEventListener("load", placeLayer);
      layer?.replaceChildren();
    },
  };
}
