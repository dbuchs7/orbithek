// Sharing an item by its address (ADR-0287):
// the link that opens an item, the mail that carries it, and which
// addresses survive signing in.
//
// The link names the item by its key, as the address bar does. A key
// changes when an item moves to another room, and its former keys keep
// resolving (D2), so a link sent once keeps opening the item.
// A link grants nothing: whoever opens it reads the item only where the
// item's room and restrictions let them (D9, D10).
//
// Plain functions over plain data, so node --test runs them
// (internal/web/jstest/share.test.mjs). The menu is shareMenu in app.js.

// itemAddress is the address of an item for a person to open: the UI's own
// address, without a query, and the item's route. ref is the item's key,
// or its ID when it has none.
export function itemAddress(location, ref) {
  return location.origin + location.pathname + "#/item/" + encodeURIComponent(ref);
}

// mailHref is a mailto: address with no recipient that carries an item's
// title as the subject and its title and link as the body. Spaces are
// written %20, never +, which mail programs show as it stands, and the
// line break CRLF, as RFC 6068 asks.
export function mailHref(title, link) {
  const subject = title || link;
  const body = title ? title + "\r\n" + link : link;
  return "mailto:?subject=" + encodeURIComponent(subject) + "&body=" + encodeURIComponent(body);
}

// KEPT_AFTER_LOGIN are the sections of the UI whose address is kept
// through signing in, single sign-on included, which returns to the start
// page: an assistant's consent page (ADR-0068), a capture (ADR-0209) and
// an item someone sent a link to, and an old link of a source system that
// leads to an imported item
// (ADR-draft-links-of-a-source-system-lead-to-its-imported-items).
export const KEPT_AFTER_LOGIN = new Set(["oauth", "capture", "item", "origin"]);
