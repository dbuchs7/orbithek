import test from "node:test";
import assert from "node:assert/strict";
import { isDirectoryField, directoryFields, asTextFields, minSearch, filtersOf, chosenAnswers } from "../static/assets/directoryparts.js";

const source = { minSearchLength: 3, filters: [{ field: "site", property: "office" }, { field: "", property: "x" }] };
const schema = { type: "default", components: [
  { type: "textfield", key: "note", label: "Note" },
  { type: "select", key: "boss", id: "Field_boss", label: "Line manager", description: "Who approves", validate: { required: true, pattern: "x" }, atlasDataSource: source },
  { type: "group", components: [{ type: "textfield", key: "deputy", label: "Deputy", atlasDataSource: {} }] },
  { type: "select", key: "size", values: [{ value: "s", label: "S" }], atlasDataSource: {} },
] };

test("a directory field is a select without options of its own, or a text field, with a data source", () => {
  assert.equal(isDirectoryField(schema.components[1]), true);
  assert.equal(isDirectoryField(schema.components[2].components[0]), true);
  assert.equal(isDirectoryField(schema.components[3]), false, "a select with values is an ordinary select");
  assert.equal(isDirectoryField(schema.components[0]), false);
  assert.equal(isDirectoryField({ type: "select", atlasDataSource: {} }), false, "no key");
  assert.equal(isDirectoryField(null), false);
  assert.deepEqual(directoryFields(schema).map((f) => f.key), ["boss", "deputy"]);
  assert.deepEqual(directoryFields(null), []);
});

test("the stock viewer gets a text field in place of each directory field, and the form given stays", () => {
  const drawn = asTextFields(schema);
  assert.deepEqual(drawn.components[1], { type: "textfield", key: "boss", label: "Line manager", id: "Field_boss", description: "Who approves", validate: { required: true } });
  assert.deepEqual(drawn.components[2].components[0], { type: "textfield", key: "deputy", label: "Deputy" });
  assert.equal(drawn.components[0], schema.components[0], "other fields are as they were");
  assert.equal(drawn.components[3], schema.components[3]);
  assert.equal(schema.components[1].type, "select", "the form given is not changed");
  assert.equal(JSON.stringify(drawn).includes("atlasDataSource"), true, "only the ordinary select keeps its block");
  assert.equal(JSON.stringify(drawn.components.slice(0, 3)).includes("atlasDataSource"), false);
});

test("a search says the values of the fields its source is bound to, and nothing else", () => {
  assert.deepEqual(filtersOf(source, { site: " Bern ", note: "secret" }), { office: "Bern" });
  assert.deepEqual(filtersOf(source, { site: "" }), {});
  assert.deepEqual(filtersOf({}, { site: "Bern" }), {});
  assert.equal(minSearch(source), 3);
  assert.equal(minSearch({}), 2);
  assert.equal(minSearch({ minSearchLength: 0 }), 0);
});

test("the order carries the ID chosen; a text nobody chose from the list is named", () => {
  const fields = directoryFields(schema);
  const chosen = new Map([["boss", { value: "u-17", label: "Anna Müller" }]]);
  assert.deepEqual(chosenAnswers(fields, { boss: "Anna Müller", note: "hi", deputy: "" }, chosen), { data: { boss: "u-17", note: "hi" }, unchosen: [] });
  assert.deepEqual(chosenAnswers(fields, { boss: "Anna Mül", deputy: "typed" }, chosen).unchosen, ["Line manager", "Deputy"], "an edited pick is no pick");
  assert.deepEqual(chosenAnswers(fields, {}, new Map()), { data: {}, unchosen: [] });
});
