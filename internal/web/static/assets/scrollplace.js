// Where the window is scrolled when a view is drawn
// (ADR-draft-a-view-starts-at-its-top).
//
// The UI draws every view into one document and routes by the address's
// fragment. A browser keeps the window's scroll position across a change of
// the fragment, so without this a view reached from a scrolled one would
// start as far down as the other was left. A view reached by a link or a
// button starts at the top; one returned to with Back or Forward goes back
// to where it was left; one drawn again at its own path — after a change
// on it, or with ?edit or an item beside it — keeps its place.

// pathOf is the part of an address that names a view: the fragment without
// its parameters.
export function pathOf(hash) {
  return String(hash || "").replace(/^#/, "").split("?")[0] || "/";
}

// arrival tells what a view drawn now does with the window's scroll:
// "keep" leaves it where it is, "top" goes to the top, "restore" goes back
// to where its history entry was left. hash is the address drawn now and
// before the one drawn last, null at the first draw; entry names the
// history entry shown and current the one drawn last; seen tells whether
// entry was left before, so that its place is known.
export function arrival({ hash, before, entry, current, seen }) {
  if (hash === before || (entry && entry === current)) return "keep";
  if (entry && seen) return "restore";
  if (before !== null && before !== undefined && pathOf(hash) === pathOf(before)) return "keep";
  return "top";
}

// places keeps where each history entry was left, the newest limit of
// them; entries beyond are forgotten, and a view returned to there starts
// at the top. from restores what toJSON gave.
export function places(limit = 100, from = null) {
  const at = new Map();
  const set = (entry, y) => {
    if (!entry || typeof entry !== "string" || !Number.isFinite(y)) return;
    at.delete(entry);
    at.set(entry, Math.max(0, Math.round(y)));
    while (at.size > limit) at.delete(at.keys().next().value);
  };
  if (Array.isArray(from)) for (const pair of from) if (Array.isArray(pair)) set(pair[0], pair[1]);
  return {
    has: (entry) => at.has(entry),
    get: (entry) => at.get(entry),
    set,
    toJSON: () => [...at],
  };
}
