// A field of an order form that searches a directory at the engine
// (ADR-0279): the
// engine's form marks it with atlasDataSource, and its own app draws it
// as a search. Here the form is drawn by the stock form-js viewer, which
// knows no such field, so the field is drawn as a text field and the
// search is attached to its input: what is typed is searched at the
// engine, one page of matches is shown, and choosing one keeps its ID —
// the order carries the ID, never the label.

import { h } from "./dom.js";
import { t } from "./i18n.js";
import { minSearch, filtersOf, DEBOUNCE_MS, MAX_SHOWN } from "./directoryparts.js";

let lists = 0;

// attachDirectory makes the input of a directory field a search. query
// posts a search — query(body) answers {items, nextCursor} — and readData
// gives the form's values now, for the filters. chosen is told what was
// picked, or null once the text no longer is a pick.
export function attachDirectory(input, field, { query, readData, chosen }) {
  const id = "dirfield-" + (++lists);
  const list = h("ul", { class: "dirfield-list", id, role: "listbox", hidden: true });
  const more = h("button", { type: "button", class: "link dirfield-more", text: t("common.more"), hidden: true });
  const note = h("p", { class: "muted dirfield-note", role: "status", text: t("dirfield.hint", { n: minSearch(field.source) }) });
  const box = h("div", { class: "dirfield" }, list, more, note);
  input.after(box);
  input.setAttribute("role", "combobox");
  input.setAttribute("aria-autocomplete", "list");
  input.setAttribute("aria-controls", id);
  input.setAttribute("aria-expanded", "false");
  input.setAttribute("autocomplete", "off");
  input.dataset.directory = field.key;

  let items = [], cursor = null, active = -1, seq = 0, timer = 0, ctrl = null, picked = null;
  const show = (open) => {
    list.hidden = !open;
    more.hidden = !open || !cursor;
    input.setAttribute("aria-expanded", String(open));
    if (!open) input.removeAttribute("aria-activedescendant");
  };
  const draw = () => {
    list.replaceChildren(...items.map((it, i) => h("li", { role: "option", id: `${id}-${i}`, class: i === active ? "active" : null, "aria-selected": String(i === active), "data-value": it.value,
      // mousedown, not click: the input must not lose the focus first.
      onmousedown: (ev) => { ev.preventDefault(); pick(it); } },
      h("span", { class: "dirfield-label", text: it.label || it.value }),
      it.description ? h("span", { class: "muted dirfield-description", text: " " + it.description }) : "")));
    if (active >= 0) input.setAttribute("aria-activedescendant", `${id}-${active}`);
  };
  // stop ends a search that waits or is on its way: its answer must not
  // open the list again once a match is chosen or the field is left.
  const stop = () => {
    clearTimeout(timer);
    timer = 0;
    seq++;
    ctrl?.abort();
  };
  const pick = (it) => {
    stop();
    picked = { value: String(it.value), label: String(it.label || it.value) };
    chosen(picked);
    input.value = picked.label;
    // form-js learns the text as if it had been typed.
    input.dispatchEvent(new Event("input", { bubbles: true }));
    show(false);
    note.textContent = t("dirfield.chosen", { label: picked.label });
  };
  const run = async (append) => {
    const body = { search: input.value.trim(), filters: filtersOf(field.source, readData()) };
    if (append) {
      if (!cursor) return;
      body.cursor = cursor;
    }
    ctrl?.abort();
    ctrl = new AbortController();
    const mine = ++seq;
    note.textContent = t("dirfield.searching");
    try {
      const res = await query(body, ctrl.signal);
      if (mine !== seq) return; // an answer to a search that is no longer asked
      const fresh = Array.isArray(res?.items) ? res.items : [];
      items = (append ? items.concat(fresh) : fresh).slice(0, MAX_SHOWN);
      cursor = items.length >= MAX_SHOWN ? null : res?.nextCursor || null;
      if (!append) active = items.length ? 0 : -1;
      draw();
      show(items.length > 0);
      note.textContent = items.length ? t("dirfield.found", { n: items.length }) + (cursor ? " " + t("dirfield.narrow") : "") : t("dirfield.none");
    } catch (err) {
      if (err?.name === "AbortError" || mine !== seq) return;
      items = [];
      cursor = null;
      show(false);
      note.textContent = err?.message || t("dirfield.failed");
    }
  };
  input.addEventListener("input", (ev) => {
    if (!ev.isTrusted && picked && input.value === picked.label) return; // the pick itself
    if (picked && input.value !== picked.label) {
      picked = null;
      chosen(null);
    }
    clearTimeout(timer);
    if (input.value.trim().length < minSearch(field.source)) {
      seq++;
      show(false);
      note.textContent = t("dirfield.hint", { n: minSearch(field.source) });
      return;
    }
    timer = setTimeout(() => { timer = 0; run(false); }, DEBOUNCE_MS);
  });
  input.addEventListener("keydown", (ev) => {
    if (list.hidden) return;
    if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
      ev.preventDefault();
      active = (active + (ev.key === "ArrowDown" ? 1 : items.length - 1)) % items.length;
      draw();
      list.children[active]?.scrollIntoView({ block: "nearest" });
    } else if (ev.key === "Enter" && active >= 0) {
      ev.preventDefault();
      ev.stopPropagation();
      pick(items[active]);
    } else if (ev.key === "Escape") {
      ev.preventDefault();
      ev.stopPropagation(); // the list closes, not the dialog around it
      show(false);
    }
  });
  // Leaving the field closes the list and ends its search — unless the
  // focus goes to More, which belongs to the list.
  const leave = (ev) => {
    if (ev.relatedTarget === more || ev.relatedTarget === input) return;
    const searching = timer !== 0 || note.textContent === t("dirfield.searching");
    stop();
    show(false);
    if (searching) note.textContent = picked ? t("dirfield.chosen", { label: picked.label }) : t("dirfield.hint", { n: minSearch(field.source) });
  };
  input.addEventListener("blur", leave);
  more.addEventListener("blur", leave);
  // A press with the mouse leaves the focus in the field; the click that
  // follows, or Enter and Space on the button, loads the next matches.
  more.addEventListener("mousedown", (ev) => ev.preventDefault());
  more.addEventListener("click", async () => {
    const held = document.activeElement === more;
    await run(true);
    if (held && more.hidden) input.focus(); // nothing more to load: back to the field
  });
  more.addEventListener("keydown", (ev) => {
    if (ev.key !== "Escape") return;
    ev.preventDefault();
    ev.stopPropagation();
    show(false);
    input.focus();
  });
  return { destroy() { clearTimeout(timer); ctrl?.abort(); box.remove(); } };
}
