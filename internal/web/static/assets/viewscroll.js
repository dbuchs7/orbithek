// Where a view of the UI is scrolled when it is drawn.
//
// Going from one view to another is a navigation within the same document,
// which keeps where the window was scrolled: without this, a page opened
// from far down another page would start far down too. So another view
// starts at its top; Back and Forward return to where the view was, as a
// browser does between documents; a view drawn again after a change on it,
// or whose query alone changed — a filter, a pane beside it, a section a
// view scrolls to itself — stays where it is.
//
// Plain functions over plain data, so node --test runs them
// (internal/web/jstest/viewscroll.test.mjs). The places of the history's
// steps are kept by route() in app.js.

// viewPath is the view an address of the UI shows: its hash without the
// query, the start page by any spelling.
export function viewPath(hash) {
  const path = String(hash || "").replace(/^#/, "").split("?")[0];
  return path || "/";
}

// placeFor says where a view is scrolled when it is drawn: "top", "keep"
// or the place in pixels to return to. from is the address drawn before,
// null for the first view of the page, which the browser places itself;
// to is the address drawn now; known is where the window was scrolled
// when this step of the history was last shown, when it was shown before
// and Back or Forward return to it.
export function placeFor(from, to, known) {
  if (from === null || from === undefined || from === to) return "keep";
  if (Number.isFinite(known) && known >= 0) return known;
  return viewPath(from) === viewPath(to) ? "keep" : "top";
}
