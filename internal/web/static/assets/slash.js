// Slash commands of the editor (ADR-draft-shortcuts-for-creating): "/" at
// the start of a text block or after a space lists the block kinds and
// what the editor inserts, as the toolbar's two choices offer them; the
// letters typed after it narrow the list, the arrow keys choose, Enter or
// Tab takes the entry and Escape leaves the slash as typed. Taking an entry
// removes the slash and what follows it, then does what the toolbar does
// for that entry. Nothing is offered in a code block, and nothing when no
// entry matches, so a slash in prose stays prose.
import { Plugin } from "../vendor/prosemirror.js";
import { h } from "./dom.js";
import { t } from "./i18n.js";
import { slashMatches, slashQuery } from "./slashparts.js";

// typedSlash is the slash typed before the cursor with its query and range,
// or null.
function typedSlash(state) {
  const sel = state.selection;
  if (!sel.empty || !sel.$from.parent.isTextblock || sel.$from.parent.type.spec.code) return null;
  const before = sel.$from.parent.textBetween(Math.max(0, sel.$from.parentOffset - 40), sel.$from.parentOffset, null, "￼");
  const query = slashQuery(before);
  return query === null ? null : { query, from: sel.from - query.length - 1, to: sel.from };
}

// slashPlugin makes the plugin. groups() returns the entries offered now as
// [{ label, entries: [{ value, label }] }]; choose(group, entry) does what
// the entry stands for, once the slash and its query are removed.
export function slashPlugin(groups, choose) {
  let keys = () => false;
  return new Plugin({
    view(view) {
      const list = h("ul", { class: "pm-at pm-slash", id: "pm-slash", role: "listbox", hidden: true, "aria-label": t("editor.slash") });
      document.body.append(list);
      let options = [];
      let active = 0;
      let at = null;
      let dismissed = -1;
      const mark = (i) => {
        active = options.length ? (i + options.length) % options.length : 0;
        options.forEach((o, j) => o.el.setAttribute("aria-selected", String(j === active)));
        options[active]?.el.scrollIntoView({ block: "nearest" });
      };
      const hide = () => {
        list.hidden = true;
        options = [];
        at = null;
      };
      const take = (o) => {
        const cur = typedSlash(view.state);
        hide();
        if (!cur) return;
        view.dispatch(view.state.tr.delete(cur.from, cur.to));
        view.focus();
        choose(o.group, o.entry);
      };
      const show = (cur) => {
        options = [];
        const items = [];
        for (const g of groups()) {
          const found = slashMatches(cur.query, g.entries);
          if (!found.length) continue;
          items.push(h("li", { role: "presentation", class: "pm-at-group", text: g.label }));
          for (const entry of found) {
            const o = { group: g, entry };
            o.el = h("li", { role: "option", class: "pm-at-option pm-slash-option", "data-value": entry.value, "aria-selected": "false",
              onmousedown: (ev) => { ev.preventDefault(); take(o); } }, h("span", { text: entry.label }));
            options.push(o);
            items.push(o.el);
          }
        }
        if (!options.length) return hide();
        at = cur;
        list.replaceChildren(...items);
        list.hidden = false;
        mark(0);
        const c = view.coordsAtPos(cur.from);
        list.style.left = Math.max(8, Math.min(c.left, window.innerWidth - list.offsetWidth - 8)) + "px";
        // Below the line where there is room, else above it.
        const below = c.bottom + 4 + list.offsetHeight <= window.innerHeight;
        list.style.top = (below ? c.bottom + 4 : Math.max(8, c.top - 4 - list.offsetHeight)) + "px";
      };
      const update = (v) => {
        const cur = v.editable && v.hasFocus() ? typedSlash(v.state) : null;
        if (!cur || cur.from === dismissed) {
          if (!cur) dismissed = -1;
          hide();
          return;
        }
        if (at && at.from === cur.from && at.query === cur.query) return;
        show(cur);
      };
      keys = (ev) => {
        if (list.hidden || !options.length) return false;
        if (ev.key === "Escape") { dismissed = at?.from ?? -1; hide(); return true; }
        if (ev.key === "ArrowDown") { mark(active + 1); return true; }
        if (ev.key === "ArrowUp") { mark(active - 1); return true; }
        if (ev.key === "Enter" || ev.key === "Tab") { take(options[active]); return true; }
        return false;
      };
      const blur = () => setTimeout(() => { if (!view.hasFocus()) hide(); }, 150);
      view.dom.addEventListener("blur", blur);
      return { update, destroy: () => { view.dom.removeEventListener("blur", blur); list.remove(); } };
    },
    props: {
      handleKeyDown(view, ev) {
        return keys(ev);
      },
    },
  });
}
