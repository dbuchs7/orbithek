# ADR-DRAFT: A link shows an album folder or collection to people without an account

- **Status:** Proposed
- **Implementation:** Not started
- **Date:** 2026-12-03
- **Deciders:** Requested on 2026-12-03 by a contributor who asked that the pictures of an album folder can be shown to people outside the installation by a link; drafted for the maintainer's decision. Nothing is built before the decision.
- **Open question:** whether a link should carry a password besides its secret; whether a link may also let its holders add pictures (a drop box), which this record leaves out; whether administrators should see and end every link of the installation, not only their own; whether the operator's switch should become a setting of the administration, as the place search's is (ADR-0181).
- **Question checked:** 2026-12

## Context and problem statement

Pictures of a room are shown only to those who hold a role in it (ADR-0022).
People want to show the photos of an event, a building site or a trip to someone outside the installation: a client, a family, a partner organisation.
Today they give that person an account and a role in a room made for the purpose, or download a ZIP archive (ADR-0177) and send it.
ADR-0287 left a public link with a token of its own aside as "a permission model of its own" that "needs its own decision"; this record is that decision for the album.

The question: may a link show an album folder or collection to whoever holds it, and if so, how without weakening the permission model (D9, D10) or giving away what a picture's uploader keeps to themselves (ADR-0178) and what a protection keeps (ADR-0160)?

## Decision drivers

- D9 and D10 are settled (ADR-0001, ADR-0022): access only narrows below the room, and nothing a caller receives tells of what it may not read. A link must not become a way around either.
- A precedent exists: a calendar feed (ADR-0168) is an address with a secret that reads, without signing in, **as its owner reads**, kept only as a hash, made and ended by its owner, audited, and offered only when the operator turns feeds on.
- What a link shows can be passed on by whoever holds it; it must end, by itself and on demand.
- Places kept private (ADR-0178), places set by hand (ADR-0181), protected pictures (ADR-0160) and the photo data in files (EXIF) must not leave with the pictures.
- Every route is authenticated unless it says otherwise (ADR-0011, ADR-0027); public routes are few and tested as such.

## Considered options

1. A link with a secret that shows one folder or collection as its maker reads it, narrowed further, read-only, ending by itself, offered only when the operator turns links on.
2. A new kind of principal, "link", that holds a viewer role in a room or on a folder, checked by the permission model like any principal.
3. People outside get accounts: a room per audience with a viewer role, as today, made easier by account requests (ADR-0061) and room requests (ADR-0286).
4. A gallery exported as a file: a ZIP archive or a self-contained HTML page of the chosen pictures, sent by the person.
5. Signed links per picture, as an S3 share's originals have (ADR-0223).

## Decision outcome

Proposed: **option 1, a link that reads as its maker reads**, because it follows the calendar feed already accepted, keeps D9 and D10 as they stand — the link adds no right its maker lacks and reads through its maker's session — and ends by itself.

What would be built, should the maintainer accept it:

- **Off unless turned on.** `OT_ALBUM_LINKS=on` lets the server offer links; unset or `off`, no link is made (403) and every link address answers 404, as an unknown one does; links made before stay stored and work again once links are on, unless they ended. An unknown value stops the server at start, as `OT_CALENDAR_FEEDS` does.
- **Made by whom.** Whoever may edit an album folder or collection makes a link to it: `POST /api/album/links` with the folder or collection, an end (a day, at most a year ahead; 30 days by default) and whether its holders may download originals (no by default). The secret has 256 bits and starts `otalb_`, so secret scanners find it; it is shown once and kept only as its hash, beside the link's maker, folder, end, choice of originals, the time it was made and when it was last opened. Links are a store of their own, not items (D1 holds content; a link is a credential, as a token is, ADR-0027). At most the budget `AlbumLinks` per person and `AlbumLinksTotal` in all (ADR-0015). Making and ending a link are audited (`album-link.create`, `album-link.revoke`).
- **What it shows.** The public page `/s/{secret}` shows the pictures of the folder, or what the collection gathers, as its maker reads them **at the moment of the request** (`Store.As(maker)`, D10): pictures the maker can no longer read vanish from it, and a link whose maker lost every right, or whose account is deleted, shows nothing and answers 404. It is narrowed further than its maker: never a protected picture (ADR-0160), even where the maker reads it; never a place, a name of a place or a town, a camera, a face, a label, a note, a version but the newest, an item's key or title, or the maker's name. Pictures are served as thumbnails the server makes anew (ADR-0177), which carry no EXIF; originals, where allowed, are given out without any place and without EXIF but the time and the turn (ADR-0178, ADR-0198, ADR-0231). Videos play from their poster and file within the budgets of ADR-0189.
- **Its routes.** `GET /s/{secret}`, `GET /api/public/album/{secret}` (the listing), `GET /api/public/album/{secret}/{file}/thumbnail` and, where allowed, `/original`, all `Access: Public`, listed in `publicAPI` in the server tests (ADR-0011), answering 404 for an ended, unknown or disabled link alike, sending `Referrer-Policy: no-referrer`, `X-Robots-Tag: noindex` and the album's content security policy, and limited per address as sign-in is (ADR-0027). The page is a small page of its own without the application around it, so nothing of the installation shows beyond the pictures.
- **Ending it.** A link ends on its day, when its maker or an administrator ends it (`DELETE /api/album/links/{id}`), when its folder or collection goes to the trash, and when its maker's account is deleted or suspended. The folder's page lists its links with their ends and when each was last opened.
- **Not offered over MCP:** making a link is a credential route, as the calendar feed's is (ADR-0012).
- **No invariant changes.** A link is no principal: it holds no role and appears in no restriction; it reads through its maker's session and narrows what the session gives. D9 and D10 hold as they are written. Should the maintainer rather see links as a widening of D9, this record needs a superseding record of ADR-0022 instead, and option 2 becomes the one to weigh.

### Consequences

- **Positive:** pictures reach people outside the installation without accounts, rooms made for the purpose or archives sent by mail; what the link shows follows the folder as it changes; nothing new can be read that its maker cannot; the operator decides whether the server offers it at all.
- **Negative / trade-offs accepted:** **the address is a credential**: whoever holds it sees the pictures until it ends, and may pass it on; access logs of proxies may hold it, as with every secret in an address. A first public page beside the sign-in page enlarges what an attacker can reach without an account, so its routes must stay few, read-only and limited. A store of links and its backup and restore are new (ADR-0016). Showing pictures as the maker reads them means a maker's later loss of rights changes what a link shows, which may surprise its holders.
- **Follow-ups / risks to watch:** a password per link, a drop box for holders, links to single pictures, and an administration of every link are left to later records; the number of links opened per address and day may need a budget once they are used.

## Pros and cons of the options

### Option 1: a link that reads as its maker reads

Strongest form: it reuses the one capability address the installation already trusts, the calendar feed, with its secret, hash, audit and operator switch; it grants nothing the maker lacks, so the permission model stays the single source of who reads what, and the narrowing it adds (no places, no protected pictures, no names) only takes away.

- Good: no invariant changes; ends by itself; revocable; off by default; small surface.
- Bad: a credential in an address; a public page; what it shows depends on its maker's rights at the time.

### Option 2: a principal of the kind "link"

Strongest form: if outsiders read pictures, the honest model is that they are principals: give the link a viewer role on a folder, and every check, every listing, every test of D9 and D10 applies to it unchanged; no second path of access exists.

- Good: one permission model for everyone; restrictions apply to links too.
- Bad: a role on a folder is exactly the widening below the room that D9 forbids, so ADR-0022 would have to be superseded; principals come with accounts, groups, sessions and history entries that a link has none of; a viewer role reads labels, notes, places and versions, which a link must not show, so the narrowing of option 1 would be needed anyway.

### Option 3: accounts for people outside

Strongest form: nothing new is needed and nothing is exposed: account requests (ADR-0061) and room requests (ADR-0286) already let people come in, and a room with a viewer role is the model's own way of sharing outside the team (ADR-0022).

- Good: no public page; full audit by person; every rule applies.
- Bad: a client or a family must sign up, remember a password and be approved; a room per audience fills the installation; and the folder must be moved or copied into that room, losing its place among the others.

### Option 4: a gallery exported as a file

Strongest form: the ZIP archive exists (ADR-0177); a self-contained HTML page of thumbnails could be made in the browser like the other exports (ADR-0173), and nothing on the server is reachable without signing in.

- Good: no public surface at all; works offline for its recipient.
- Bad: large files to send; no update when the folder changes; no way to end it once sent; places and EXIF must be stripped in the browser for every export.

### Option 5: signed links per picture

Strongest form: the installation already signs links to an S3 share's originals (ADR-0223); a signature with an end needs no store.

- Good: no store; ends by itself.
- Bad: one link per picture, no gallery; works only for files an S3 store holds; a signature cannot be ended before its time; seven days at most for S3.

## Links

- answers the question ADR-0287 left open (option 4 there)
- follows ADR-0168 (the calendar feed)
- relates to ADR-0011, ADR-0012, ADR-0015, ADR-0022 (D9, D10), ADR-0027, ADR-0160, ADR-0177, ADR-0178, ADR-0181, ADR-0198, ADR-0223, ADR-0231
