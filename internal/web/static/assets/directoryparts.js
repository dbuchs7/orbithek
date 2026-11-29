// The parts of a directory field that work without a browser
// (ADR-draft-the-shop-shows-one-order-and-searches-directories): which
// fields of a form search a directory, the form as the stock viewer draws
// it, what a search says about the other fields, and how the IDs chosen
// take the place of the labels the form submitted.

// The search waits this long after the last key, and for so many letters,
// unless the form says otherwise.
export const DEBOUNCE_MS = 300;
const MIN_SEARCH = 2;
// MAX_SHOWN bounds what "more" gathers before a narrower search is asked for.
export const MAX_SHOWN = 200;

// isDirectoryField reports whether a component of a form searches a
// directory: a select without options of its own, or a text field, that
// names a data source.
export function isDirectoryField(c) {
  if (!c || typeof c !== "object" || typeof c.key !== "string" || !c.key) return false;
  if (!c.atlasDataSource || typeof c.atlasDataSource !== "object") return false;
  if (c.type === "textfield") return true;
  return c.type === "select" && c.values === undefined && c.valuesKey === undefined && c.valuesExpression === undefined;
}

// directoryFields lists a form's directory fields, those in groups too:
// key, id, label and the data source.
export function directoryFields(schema) {
  const out = [];
  const walk = (components) => {
    for (const c of Array.isArray(components) ? components : []) {
      if (!c || typeof c !== "object") continue;
      if (isDirectoryField(c)) out.push({ key: c.key, id: c.id || "", label: c.label || c.key, source: c.atlasDataSource });
      walk(c.components);
    }
  };
  walk(schema?.components);
  return out;
}

// asTextFields is the form with every directory field as a plain text
// field of the same key, label, description and rules, which the stock
// viewer draws; everything else is as it was. The form given is not
// changed.
export function asTextFields(schema) {
  const walk = (components) => (Array.isArray(components) ? components : []).map((c) => {
    if (!c || typeof c !== "object") return c;
    if (isDirectoryField(c)) {
      const field = { type: "textfield", key: c.key, label: c.label || c.key };
      for (const k of ["id", "description", "layout", "conditional", "readonly", "disabled"]) if (c[k] !== undefined) field[k] = c[k];
      if (c.validate?.required) field.validate = { required: true };
      return field;
    }
    return Array.isArray(c.components) ? { ...c, components: walk(c.components) } : c;
  });
  return schema && typeof schema === "object" ? { ...schema, components: walk(schema.components) } : schema;
}

// minSearch is how many letters a search needs.
export function minSearch(source) {
  const m = source?.minSearchLength;
  return Number.isInteger(m) && m >= 0 ? m : MIN_SEARCH;
}

// filtersOf is what a search says about the other fields of the form: the
// value of each field the source is bound to, by the property it filters,
// and nothing else.
export function filtersOf(source, data) {
  const out = {};
  for (const f of Array.isArray(source?.filters) ? source.filters : []) {
    if (!f || !f.field || !f.property) continue;
    const v = data?.[f.field];
    if (v !== null && v !== undefined && String(v).trim() !== "") out[f.property] = String(v).trim();
  }
  return out;
}

// chosenAnswers puts the IDs chosen in place of the labels the form
// submitted, and names the fields that hold a text nobody chose from the
// list: {data, unchosen}. chosen maps a field's key to {value, label}.
export function chosenAnswers(fields, data, chosen) {
  const out = { ...(data || {}) };
  const unchosen = [];
  for (const f of fields) {
    const text = String(out[f.key] ?? "").trim();
    const pick = chosen.get(f.key);
    if (!text) {
      delete out[f.key];
    } else if (pick && pick.label === text) {
      out[f.key] = pick.value;
    } else {
      unchosen.push(f.label);
    }
  }
  return { data: out, unchosen };
}
