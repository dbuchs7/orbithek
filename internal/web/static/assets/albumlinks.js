// Links that show an album folder or collection to people without an
// account (ADR-0295): the dialog in which whoever may edit a folder makes
// a link to it, sees the links it has and ends their own, and the card
// under Administration that lists every link. A link's address is shown
// once, when it is made; the server keeps only a hash of its secret.
import { h } from "./dom.js";
import { t } from "./i18n.js";
import { get, post, del } from "./api.js";
import { askConfirm, showDialog } from "./dialogs.js";

const dayText = (iso) => new Date(iso).toLocaleDateString(document.documentElement.lang || undefined, { dateStyle: "medium" });

// facts says what a link is in a line: until when it lives, when it was
// last opened, whether it gives the pictures' files and asks a password.
const facts = (l) => [
  t("links.until", { date: dayText(l.expires) }),
  l.opened ? t("links.opened", { date: dayText(l.opened) }) : t("links.neverOpened"),
  l.originals ? t("links.withOriginals") : t("links.withoutOriginals"),
  l.password ? t("links.withPassword") : "",
].filter(Boolean).join(" · ");

// row is a link in a list, with a button that ends it where one may.
const row = (l, { end, where }) => h("li", { class: "album-link", "data-link": l.id },
  h("div", {}, h("strong", { text: l.name }),
    where && l.target.key ? h("span", { class: "muted", text: ` · ${l.target.key} ${l.target.title}` }) : null,
    h("span", { class: "muted", text: ` · ${t("links.by", { name: l.owner })}` })),
  h("div", { class: "muted", text: facts(l) }),
  end ? h("button", { type: "button", class: "danger album-link-end", text: t("links.end"), onclick: () => end(l) }) : null);

// linksDialog shows the links of a folder or collection and makes one.
export function linksDialog(target) {
  const list = h("ul", { class: "album-link-list", id: "album-link-list" });
  const status = h("div", { class: "status", role: "status" });
  const fail = (err) => status.replaceChildren(h("p", { class: "error", role: "alert", text: err.message }));
  const end = async (l) => {
    if (!(await askConfirm(t("links.endConfirm", { name: l.name }), { ok: t("links.end"), danger: true }))) return;
    try {
      await del(`/api/album/links/${l.id}`);
      status.replaceChildren(h("p", { class: "notice", text: t("links.ended", { name: l.name }) }));
      await show();
    } catch (err) { fail(err); }
  };
  const show = async () => {
    const { links } = await get("/api/album/links?target=" + encodeURIComponent(target.id));
    list.replaceChildren(...(links.length ? links.map((l) => row(l, { end: l.mine ? end : null }))
      : [h("li", { class: "muted", id: "album-links-none", text: t("links.none") })]));
  };
  const name = h("input", { id: "album-link-name", value: target.name, required: true, maxlength: "120" });
  const days = h("input", { type: "number", id: "album-link-days", min: "1", max: "365", step: "1", value: "30", required: true, inputmode: "numeric" });
  const originals = h("input", { type: "checkbox", id: "album-link-originals" });
  const password = h("input", { type: "password", id: "album-link-password", autocomplete: "new-password", minlength: "6" });
  const made = h("div", { class: "album-link-made", id: "album-link-made", hidden: true });
  const field = (label, input, hint) => h("label", { class: "field", for: input.id }, h("span", { text: label }), input, hint ? h("span", { class: "muted", text: hint }) : null);
  const form = h("form", { class: "album-link-form", id: "album-link-form" },
    field(t("links.name"), name, t("links.nameHint")),
    field(t("links.days"), days),
    h("label", { class: "check" }, originals, t("links.originals")),
    field(t("links.password"), password, t("links.passwordHint")),
    h("button", { type: "submit", class: "primary", id: "album-link-make", text: t("links.make") }));
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    status.replaceChildren();
    try {
      const r = await post("/api/album/links", { target: target.id, name: name.value, days: Number(days.value), originals: originals.checked, password: password.value });
      const address = h("input", { id: "album-link-address", readonly: true, value: r.url, "aria-label": t("links.address") });
      const copied = h("span", { class: "muted", role: "status" });
      made.replaceChildren(
        h("p", { class: "notice", text: t("links.made") }), address,
        h("div", { class: "actions-row" },
          h("button", { type: "button", class: "secondary", id: "album-link-copy", text: t("links.copy"), onclick: async () => {
            address.select();
            try {
              await navigator.clipboard.writeText(r.url);
              copied.textContent = t("links.copied");
            } catch { copied.textContent = t("links.copyByHand"); }
          } }), copied));
      made.hidden = false;
      password.value = "";
      address.select();
      await show();
    } catch (err) { fail(err); }
  });
  let leave = () => {};
  const dialog = h("dialog", { class: "album-links-dialog", id: "album-links-dialog", "aria-label": t("links.title", { name: target.name }) },
    h("div", { class: "drawing-bar" }, h("strong", { text: t("links.title", { name: target.name }) }),
      h("button", { type: "button", id: "album-links-close", text: t("common.close"), onclick: () => leave() })),
    h("div", { class: "album-links-body" },
      h("p", { class: "muted", text: t("links.lead") }),
      status, list, made,
      h("h3", { text: t("links.new") }), form));
  leave = showDialog(dialog, { focus: name });
  show().catch(fail);
}

// linksCard lists every link of the installation for administrators, each
// with a button that ends it.
export async function linksCard() {
  const box = h("div", { id: "album-links-admin" });
  const status = h("div", { class: "status", role: "status" });
  const draw = async () => {
    const { enabled, links } = await get("/api/album/links?all=1");
    const end = async (l) => {
      if (!(await askConfirm(t("links.endConfirm", { name: l.name }), { ok: t("links.end"), danger: true }))) return;
      try {
        await del(`/api/album/links/${l.id}`);
        status.replaceChildren(h("p", { class: "notice", text: t("links.ended", { name: l.name }) }));
        await draw();
      } catch (err) { status.replaceChildren(h("p", { class: "error", role: "alert", text: err.message })); }
    };
    box.replaceChildren(
      h("h3", { text: t("links.adminTitle") }),
      h("p", { class: "muted", id: "album-links-state", text: enabled ? t("links.adminOn") : t("links.adminOff") }),
      h("ul", { class: "album-link-list" }, ...(links.length ? links.map((l) => row(l, { end, where: true }))
        : [h("li", { class: "muted", text: t("links.adminNone") })])),
      status);
  };
  await draw();
  return box;
}
