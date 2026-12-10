// The parts of the editor's slash commands (ADR-draft-shortcuts-for-creating)
// that need no browser: whether what stands before the cursor asks for
// them, and which of the editor's block kinds and insertions match what is
// typed after the slash. slash.js shows them; these are plain functions,
// tested by internal/web/jstest/slash.test.mjs.
import { rank } from "./paletteparts.js";

// slashQuery is what is typed after a slash that starts the text before
// the cursor or follows a space, or null when there is none: "a/b" and
// "https://" ask for nothing. A query is letters, digits and hyphens.
export function slashQuery(before) {
  const m = String(before || "").match(/(?:^|\s)\/([\p{L}\p{N}-]{0,30})$/u);
  return m ? m[1] : null;
}

// wordsOf are the words an entry is also found by besides its label: its
// value as the editor names it, so "/table" and "/toc" work in every
// language, and h1 to h3 for the headings.
export function wordsOf(value) {
  const v = String(value || "");
  const heading = v.match(/^heading:(\d)$/);
  return heading ? "h" + heading[1] : v.replace(/[:_]/g, " ");
}

// slashMatches are the entries { value, label } matching the query, best
// first, at most limit of them.
export function slashMatches(query, entries, limit = 12) {
  return rank(query, entries, (e) => `${e.label} ${wordsOf(e.value)}`).slice(0, limit);
}
