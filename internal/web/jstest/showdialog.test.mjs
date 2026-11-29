// A guard over the UI modules (ADR-0281):
// a dialog is opened by showDialog or by one of the questions of
// dialogs.js, which take it off the page and return the focus once it
// closes. A module that calls showModal itself would have to remember
// both. The check reads the sources; it runs in Node without a browser.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const assets = fileURLToPath(new URL("../static/assets/", import.meta.url));

// The one dialog that is part of its view: the settings of a kanban stand
// in the page and are opened and closed again and again, so they are
// neither put on the page nor taken off it.
const partOfItsView = new Set(["app.js:settings.showModal()"]);

test("no UI module opens a dialog by itself", () => {
  const found = [];
  for (const name of readdirSync(assets).filter((f) => f.endsWith(".js") && f !== "dialogs.js")) {
    const src = readFileSync(join(assets, name), "utf8");
    for (const m of src.matchAll(/([\w.]+)\.showModal\(\)/g)) {
      const call = `${name}:${m[1]}.showModal()`;
      if (!partOfItsView.has(call)) found.push(call);
    }
  }
  assert.deepEqual(found, [], "open it with showDialog from dialogs.js: " + found.join(", "));
});

test("no UI module puts a dialog on the page by itself", () => {
  const found = [];
  for (const name of readdirSync(assets).filter((f) => f.endsWith(".js") && f !== "dialogs.js")) {
    const src = readFileSync(join(assets, name), "utf8");
    if (/document\.body\.append\((dialog|el|d)\)/.test(src)) found.push(name);
  }
  assert.deepEqual(found, [], "showDialog puts it there");
});
