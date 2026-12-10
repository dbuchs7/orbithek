# ADR-0295: A link shows an album folder or collection to people without an account

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-03
- **Deciders:** Requested on 2026-12-03 by a contributor who asked that the pictures of an album folder can be shown to people outside the installation by a link; drafted for the maintainer's decision. Accepted on 2026-12-10 at their request, with option 1, an optional password per link and a list of every link for administrators; before the acceptance the record was brought in line with what was built (where links are kept, the page's heading, videos, the day a link was opened), as noted under *Decision outcome*.
- **Open question:** whether a link may also let its holders add pictures (a drop box), which this record leaves out; whether the operator's switch should become a setting of the administration, as the place search's is (ADR-0181); whether a video's file can be given once the server removes what its camera wrote.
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

Chosen option: **1, a link that reads as its maker reads**, because it follows the calendar feed already accepted, keeps D9 and D10 as they stand — the link adds no right its maker lacks and reads through its maker's session — and ends by itself.

What is built:

- **Off unless turned on.** `OT_ALBUM_LINKS=on` lets the server offer links; unset or `off`, no link is made (403) and every link address answers 404, as an unknown one does; links made before stay stored and work again once links are on, unless they ended. An unknown value stops the server at start, as `OT_CALENDAR_FEEDS` does.
- **Made by whom.** Whoever may edit an album folder or collection makes a link to it: `POST /api/album/links` with the target, the heading its page shows (the folder's name unless another is given), its life in days (30 by default, at most 365), whether its holders may fetch the pictures' files (no by default) and an optional password of at least six characters. The secret has 256 bits and starts `otalb_`, so secret scanners find it; it is shown once, in the link's address, and kept only as its hash.
- **Kept where.** In the accounts journal, as tokens and calendar feeds are (`AlbumLinkCreated`, `AlbumLinkRevoked`, `AlbumLinkOpened`; `internal/auth/albumlinks.go`): a link is a credential, not content (D1), and a backup holds it with the accounts. A password is kept as a password's hash. The day a link was last opened is recorded once a day, not at every request. At most the budget `AlbumLinks` (50) per person and `AlbumLinksTotal` (2000) in all (ADR-0015). Making and ending a link are audited (`album-link.create`, `album-link.revoke`).
- **What it shows.** The public page `/s/{secret}` shows the pictures of the folder, or what the collection gathers, in the order of its slides, as its maker reads them **at the moment of the request** (`Store.As(maker)`, D10): pictures the maker can no longer read vanish from it, and a link whose maker lost every right, or whose account is suspended or deleted, answers 404. It is narrowed further than its maker (`linkPictures`): only the newest version of a file; never a protected picture (ADR-0160), even where the maker reads it; never a name of a file, a place, a town, a camera, a face, a label, a note, an item's key or title, or the maker's name; of the folder only the heading the maker gave the link. Pictures are served as thumbnails the server makes anew (ADR-0177), which carry no EXIF. Files, where the link allows them, are given for JPEG, PNG and WebP pictures of the server's own, bared of what they tell about themselves (`photo.StripMetadata`: Exif, XMP, IPTC, comments, text chunks), with the time taken and the turn written back; a file that still tells a place or a camera afterwards is refused, and its name is not the file's own. **Videos are shown by their poster and neither played nor given out:** their files carry what the camera wrote, which the server cannot yet remove.
- **A password.** A link with one answers 401 until the password is given (`POST …/unlock`); the browser then keeps a proof, a hash of the secret and the password's hash, as a cookie of that link's addresses alone, for twelve hours, so its pictures need not carry the password. Wrong passwords are counted per client address and link as failed logins are (ADR-0013).
- **Its routes.** `GET /s/{secret}`, `GET /api/public/album/{secret}` (the listing, paged), `POST …/unlock`, `GET …/{file}/thumbnail` and `GET …/{file}/original`, all `Access: Public`, listed in `publicAPI` in the server tests (ADR-0011), answering 404 for an ended, unknown or disabled link alike, sending `Referrer-Policy: no-referrer` and `X-Robots-Tag: noindex, nofollow`. The page (`linkpage.html`, `assets/linkpage.js`) is a small page of its own without the application around it.
- **Ending it.** A link ends on its day, when its maker or an administrator ends it (`DELETE /api/album/links/{id}`), when its folder or collection goes to the trash, also as part of what lies above it, and stays ended when that is restored, and when its maker's account is deleted. Whoever may edit a folder sees its links, whoever made them, with their ends and the day each was last opened (`GET /api/album/links?target=`); administrators list every link under Administration (`?all=1`) and end any.
- **Not offered over MCP:** making a link is a credential route, as the calendar feed's is (ADR-0012).
- **No invariant changes.** A link is no principal: it holds no role and appears in no restriction; it reads through its maker's session and narrows what the session gives. D9 and D10 hold as they are written.

### Consequences

- **Positive:** pictures reach people outside the installation without accounts, rooms made for the purpose or archives sent by mail; what the link shows follows the folder as it changes; nothing new can be read that its maker cannot; the operator decides whether the server offers it at all.
- **Negative / trade-offs accepted:** **the address is a credential**: whoever holds it sees the pictures until it ends, and may pass it on; access logs of proxies may hold it, as with every secret in an address. A first public page beside the sign-in page enlarges what an attacker can reach without an account, so its routes must stay few, read-only and limited. Videos are shown by their picture only. Showing pictures as the maker reads them means a maker's later loss of rights changes what a link shows, which may surprise its holders.
- **Follow-ups / risks to watch:** a drop box for holders and links to single pictures are left to later records; a request for one picture of a collection's link lists the collection anew, which large collections may make slow; the number of links opened per address and day may need a budget once they are used.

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
