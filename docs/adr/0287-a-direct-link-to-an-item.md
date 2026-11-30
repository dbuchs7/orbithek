# ADR-0287: A direct link to an item

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-11-30
- **Deciders:** Requested on 2026-11-30 by a contributor who needs direct links to items, to copy them and pass them on by chat or e-mail. Accepted on 2026-11-30 at their request, with option 1 as recorded; the open questions below were not settled with the acceptance.
- **Open question:** whether an item may also be shared with people who hold no account, by a link that carries its own grant; and whether a link may point to a comment or a heading within an item
- **Question checked:** 2026-11

## Context and problem statement

Every item already has an address in the UI, `#/item/{key}`, and the address bar shows it.
Passing an item on therefore meant copying the address bar, which a phone hides and which holds whatever else the view put there (`?edit`, a pane beside, a login error).
Nothing on the item's page offered its link.

A link sent to a colleague also failed where it mattered most: whoever opens it without a session signs in first, and single sign-on returns to the start page (`/`), so the item was lost.
The address of an assistant's consent page (ADR-0068) and of a capture (ADR-0209) were kept through signing in; an item's was not.

How does a person get an item's link to pass on, and does the link reach the item for the one who receives it?

## Decision drivers

- A link grants nothing: whoever opens it reads the item only where its room and restrictions let them (D9), and learns nothing of an item they may not read (D10).
- A link sent once keeps opening the item when its key changes.
- It works in a mail and in a chat, on a desktop and on a phone, and where the browser may not write the clipboard (plain HTTP, no permission).
- Nothing new on the server unless it is needed.

## Considered options

1. **The item's existing address by its key, offered by a menu on the item's page, and kept through signing in.**
2. The address by the item's ID.
3. A route on the server, such as `/i/{key}`, that redirects to the UI.
4. A public link with a token of its own, readable without an account.

## Decision outcome

Chosen option: **"The item's existing address by its key, offered by a menu on the item's page, and kept through signing in"**, because it is the address the UI already answers and shows, it is readable in a mail, and it needs no change on the server.

- **The menu:** an item's page, while it is read, has **Share** beside **Export**.
  It shows the link in a field that selects it, **Copy link** writes it to the clipboard, **Send by e-mail** is a `mailto:` address without a recipient that carries the title as subject and the title and link as text, and **Share…**, where the browser offers the Web Share interface, hands the link to the device.
  Where the clipboard cannot be written, the link stays selected and the menu says how to copy it.
  It says that the link opens the item only for those who may read it.
- **The link:** the UI's own address without its query, then `#/item/` and the item's key, encoded as one part (`itemAddress` in `assets/share.js`).
  A key changes when an item moves to another room; its former keys keep resolving (`Session.ByKey`, D2), so a link sent before a move still opens the item.
  An item that may not be read is answered as a key nobody has (D10).
- **Signing in:** an `#/item/…` address opened without a session is kept in the tab's session storage, as those of the consent page and of a capture are, and opened once the person has signed in, with a password or by single sign-on (`KEPT_AFTER_LOGIN` in `assets/share.js`).
- Nothing changes on the server, in the API or over MCP.

### Consequences

- **Positive:** an item is passed on in two presses, by chat or by mail, and the link reaches the item after any way of signing in.
- **Positive:** what a link reveals is what the sender chose to send: the key in the address and, in a mail, the title.
- **Negative / trade-offs accepted:** the address is a fragment (`#/item/…`) that never reaches the server; a mail program or a chat that cuts an address at `#` would lose the item. The common ones keep it.
- **Negative / trade-offs accepted:** the address kept through signing in lives in the tab; a sign-in completed in another tab does not take it along.
- **Follow-ups / risks to watch:** links to a comment or a heading, and sharing with people who hold no account, are not part of this decision.

## Pros and cons of the options

### 1. The existing address by its key

Strongest form: the address the UI already answers, the one the address bar shows and bookmarks hold, readable by a person, and stable because former keys keep resolving.

- Good: no new route, no new state on the server.
- Good: a person recognises the item by its key in the link.
- Bad: it depends on the browser keeping the fragment through signing in, done in session storage.

### 2. The address by the item's ID

Strongest form: the ID never changes (D2, D7), so the link depends on no table of former keys, and it says nothing about the room.

- Good: as stable as anything in the store.
- Bad: an opaque string in a mail tells the receiver nothing, and it differs from the address the UI shows for the same item.
- Bad: former keys already resolve, so the ID adds no stability that a person would notice.

### 3. A route on the server

Strongest form: `/i/{key}` reaches the server, which may carry it through single sign-on without the browser's help, and an address without a fragment survives every mail program and chat.

- Good: robust where a fragment might be cut.
- Bad: a new route, and a new place where the server redirects after signing in, which must be guarded against leading elsewhere.
- Bad: two addresses for one item, the one shared and the one shown.

### 4. A public link with a token

Strongest form: it reaches people outside the installation, which a mail to a partner often needs.

- Good: no account needed.
- Bad: a grant that bypasses rooms and restrictions (D9) and must be issued, listed, limited in time and withdrawn; it is a permission model of its own and needs its own decision.

## Links

- relates to ADR-0022 (permission model: D9, D10)
- relates to ADR-0068 (an assistant's consent page survives signing in)
- relates to ADR-0071 (the export menu beside which the menu stands)
- relates to ADR-0209 (a capture survives signing in)
