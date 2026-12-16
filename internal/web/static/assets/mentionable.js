// Suggestions of people while "@name" is typed in a comment (ADR-0084),
// shared by the comments of an item (app.js) and the comments on a
// picture (piccomments.js, ADR-0306).
import { get } from "./api.js";
import { h } from "./dom.js";

// mentionable suggests people while "@name" is typed in a comment, and a
// choice completes the name; a comment that names someone so tells them
// under Notifications (ADR-0084). Without the right to look people up,
// names are typed in full.
export function mentionable(area) {
  const list = h("ul", { class: "mention-list", hidden: true });
  let timer = 0;
  const typed = () => area.value.slice(0, area.selectionStart).match(/(?:^|\s)@([^\s@]{0,64})$/u)?.[1] ?? null;
  const choose = (name) => {
    const at = area.selectionStart;
    const before = area.value.slice(0, at).replace(/@[^\s@]*$/u, "@" + name + " ");
    area.value = before + area.value.slice(at);
    area.selectionStart = area.selectionEnd = before.length;
    list.hidden = true;
    area.focus();
  };
  area.addEventListener("input", () => {
    clearTimeout(timer);
    const q = typed();
    if (q === null) {
      list.hidden = true;
      return;
    }
    timer = setTimeout(async () => {
      const { users } = await get("/api/users/search?q=" + encodeURIComponent(q)).catch(() => ({ users: [] }));
      list.replaceChildren(...users.slice(0, 8).map((u) =>
        h("li", {}, h("button", { type: "button", class: "link", text: "@" + u.username, onclick: () => choose(u.username) }))));
      list.hidden = !users.length || typed() === null;
    }, 150);
  });
  area.addEventListener("keydown", (ev) => { if (ev.key === "Escape") list.hidden = true; });
  return h("div", { class: "mention-box" }, area, list);
}
