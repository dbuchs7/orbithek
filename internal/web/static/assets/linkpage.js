// The page of a link to an album folder (ADR-0295): the pictures a link
// shows to people without an account. It reads the link's public routes
// alone, asks for the link's password where it has one, and shows the
// pictures as the server makes them anew, each large on a click, with its
// file to fetch where the link allows it. Nothing of the application is
// loaded but its styles, its catalogue, dom.js and the UI's one dialog.
import { h } from "./dom.js";
import { showDialog } from "./dialogs.js";
import { setLanguage, suggestedLanguage, t } from "./i18n.js";

setLanguage(suggestedLanguage());

// The secret is the last part of the address, /s/<secret>.
const secret = decodeURIComponent(location.pathname.split("/").filter(Boolean).pop() || "");
const base = `/api/public/album/${encodeURIComponent(secret)}`;
const root = document.getElementById("share");

const ask = async (path, init) => {
  const res = await fetch(base + path, { credentials: "same-origin", ...init });
  let data = null;
  try { data = await res.json(); } catch { /* no body */ }
  return { status: res.status, data, wait: Number(res.headers.get("Retry-After")) || 0 };
};

const dayText = (iso) => new Date(iso).toLocaleDateString(document.documentElement.lang || undefined, { dateStyle: "long" });

// gone says the link shows nothing, as for a link that never was.
const gone = () => {
  document.title = t("linkpage.goneTitle");
  root.replaceChildren(h("div", { class: "share-head" }, h("h1", { text: t("linkpage.goneTitle") }), h("p", { class: "muted", text: t("linkpage.gone") })));
};

// passwordForm asks for the link's password; wrong ones are counted.
const passwordForm = (note) => {
  document.title = t("linkpage.passwordTitle");
  const input = h("input", { type: "password", id: "share-password", autocomplete: "off", required: true, "aria-label": t("linkpage.password") });
  const error = h("p", { class: "error", role: "alert", hidden: !note, text: note || "" });
  const form = h("form", { class: "share-password", id: "share-password-form" },
    h("label", { class: "field", for: input.id }, h("span", { text: t("linkpage.password") }), input), error,
    h("button", { type: "submit", class: "primary", id: "share-unlock", text: t("linkpage.unlock") }));
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const r = await ask("/unlock", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ password: input.value }) });
    if (r.status === 204) return load();
    if (r.status === 404) return gone();
    error.textContent = r.status === 429 ? t("linkpage.wait", { n: Math.max(1, Math.ceil(r.wait / 60)) }) : t("linkpage.passwordWrong");
    error.hidden = false;
    input.select();
  });
  root.replaceChildren(h("div", { class: "share-head" }, h("h1", { text: t("linkpage.passwordTitle") }), h("p", { class: "muted", text: t("linkpage.passwordLead") })), form);
  input.focus();
};

// viewer shows one picture large, with the next and the one before.
const viewer = (pictures, index) => {
  let i = index;
  const img = h("img", { alt: "" });
  const pos = h("span", { class: "share-pos" });
  const fetchLink = h("a", { class: "button secondary", id: "share-original", text: t("linkpage.original"), download: "" });
  const prev = h("button", { type: "button", class: "share-nav", "aria-label": t("photos.previous"), text: "‹" });
  const next = h("button", { type: "button", class: "share-nav", "aria-label": t("photos.next"), text: "›" });
  const dialog = h("dialog", { class: "share-viewer", id: "share-viewer", "aria-label": t("linkpage.viewer") },
    h("div", { class: "share-viewer-bar" }, pos, fetchLink,
      h("button", { type: "button", id: "share-viewer-close", text: t("common.close"), onclick: () => dialog.close() })),
    h("div", { class: "share-viewer-stage" }, prev, img, next));
  const show = () => {
    const p = pictures[i];
    img.src = `${base}/${p.id}/thumbnail?edge=1600`;
    img.alt = t("linkpage.pictureOf", { n: i + 1, total: pictures.length });
    pos.textContent = t("photos.position", { n: i + 1, total: pictures.length });
    prev.disabled = i === 0;
    next.disabled = i === pictures.length - 1;
    fetchLink.hidden = !p.original;
    if (p.original) fetchLink.href = `${base}/${p.id}/original`;
  };
  const step = (by) => {
    if (i + by < 0 || i + by >= pictures.length) return;
    i += by;
    show();
  };
  prev.addEventListener("click", () => step(-1));
  next.addEventListener("click", () => step(1));
  dialog.addEventListener("keydown", (e) => {
    if (e.key === "ArrowLeft") step(-1);
    if (e.key === "ArrowRight") step(1);
  });
  show();
  showDialog(dialog);
};

// load shows the link's pictures, or asks for its password.
async function load() {
  const first = await ask("");
  if (first.status === 401 && first.data?.password) return passwordForm();
  if (first.status === 429) return passwordForm(t("linkpage.wait", { n: Math.max(1, Math.ceil(first.wait / 60)) }));
  if (first.status !== 200) return gone();
  const album = first.data;
  const pictures = [...album.pictures];
  document.title = album.name;
  const grid = h("ul", { class: "share-grid", id: "share-grid" });
  const more = h("button", { type: "button", class: "secondary", id: "share-more", text: t("album.more"), hidden: !album.next });
  const tile = (p, n) => {
    const img = h("img", { src: `${base}/${p.id}/thumbnail?edge=400`, alt: t("linkpage.pictureOf", { n: n + 1, total: album.total }), loading: "lazy" });
    return h("li", {}, h("button", { type: "button", class: "share-tile", "data-picture": p.id, onclick: () => viewer(pictures, n) }, img,
      p.video ? h("span", { class: "share-video", text: t("linkpage.video") }) : null));
  };
  grid.append(...pictures.map(tile));
  let next = album.next;
  more.addEventListener("click", async () => {
    const r = await ask(`?offset=${next}`);
    if (r.status !== 200) return gone();
    const from = pictures.length;
    pictures.push(...r.data.pictures);
    grid.append(...r.data.pictures.map((p, k) => tile(p, from + k)));
    next = r.data.next;
    more.hidden = !next;
  });
  root.replaceChildren(
    h("div", { class: "share-head" }, h("h1", { id: "share-name", text: album.name }),
      h("p", { class: "muted", id: "share-count", text: album.total ? t("album.count", { n: album.total }) : t("linkpage.none") }),
      h("p", { class: "muted", id: "share-ends", text: t("linkpage.ends", { date: dayText(album.expires) }) })),
    grid, more);
}

load().catch(gone);
