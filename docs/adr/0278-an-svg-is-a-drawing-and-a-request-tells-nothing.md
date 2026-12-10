# ADR-0278: A request for an account tells nothing, and an SVG is a drawing

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. The review of release v0.21.6 named both as hardenings left over; asked on 2026-11-29, the maintainer decided to change both. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether a person who asked for a username in use should be told by mail to the address they gave — which would let anyone make the server write to any address; whether SVG pictures stored before this check should be checked once and reported to the administrators; and whether the same check belongs on SVG files attached to items, which are served as downloads today.
- **Question checked:** 2026-11

## Context and problem statement

Two places trusted more than they needed to.

**The request for an account.** Where administrators allow it, anyone can ask for an account at the sign-in page (ADR-0061). A request for a username that an account or a waiting request already had was answered 409 "username taken". The page is public: whoever asks learns which usernames exist, which is the first half of guessing a password.

**SVG pictures.** A logo, a start picture and a room's icon may be SVG (ADR-0052, ADR-0062). An SVG is a document: it can carry scripts, event handlers, HTML, and references that make the reader's browser fetch something. They are served with a sandbox and `nosniff`, so a script does not run in the site's origin — but the file was stored and handed out as it came, and the sandbox was the only guard.

The question: what does the public request answer, and what is an SVG allowed to be?

## Decision drivers

- A public endpoint answers nothing about who has an account, by its text, its status or its timing.
- A person who asks in good faith should not be left without any hint.
- Two guards are better than one where a file is handed to every visitor, signed in or not.
- No new dependency: the check is written with the standard library.

## Considered options

For the request: (1) keep 409; (2) answer as if recorded, keep nothing; (3) record the request anyway and let the administrator see the clash.

For SVG: (a) keep the sandbox alone; (b) refuse what is more than a drawing; (c) rewrite the file, dropping what is not allowed; (d) accept no SVG.

## Decision outcome

Chosen: **2 and b**.

- **The request.** A request for a username in use is answered 202 `pending`, exactly as one that was recorded. Nothing is kept and the administrators are not told; the audit trail notes the address and the username asked for. The password is hashed before the name is looked up, as before, so the two cases take the same time; a full list of requests is told before the name is looked at, so that answer does not depend on the name either. The confirmation on the page says that a request for a username in use is not kept.
- **SVG.** An uploaded SVG is parsed as XML and refused when it is not well-formed, is not UTF-8, has a document type or a processing instruction other than the XML declaration, has a root other than `svg`, or holds: a `script`, `foreignObject`, `iframe`, `embed`, `object`, `audio`, `video`, `link`, `meta`, `handler` or `listener` element; an attribute whose name begins with `on`; a `href` or `src` that is neither a reference inside the file (`#id`) nor, on an `image`, a bitmap carried in it (`data:image/…`, not SVG); a `url()` that is not `url(#id)`; a style with `@import`, `expression(`, `javascript:` or a backslash escape; or an animation of `href`. The refusal says which. Its root is in the SVG namespace, and no element of HTML or MathML stands anywhere in it: a document whose root is called `svg` in another namespace is a page, not a drawing. Elements of other namespaces, such as an editor's metadata, are inert and stay. A style sheet is checked whole, whatever comment or CDATA section divides its text; an escape in an attribute, `image-set(`, `srcset` and `ping` are refused, and an animation of a reference under any prefix.
- **The sandbox stays.** Pictures are served as before; files stored earlier are not touched.

### Consequences

- Good: the sign-in page no longer confirms usernames; an SVG with active content never reaches the store.
- Bad: a person who picks a username in use is told their request was sent and hears nothing more. The text on the page says so, but only for who reads it. This is the price of the decision and was accepted.
- Bad: the check is a list of what is refused within a format that grows; a new way to load or run something from SVG is not refused until it is added. That is why the sandbox stays.
- Bad: some honest SVG files are refused — those exported with a document type, an external font or a linked picture. The message names the cause; saving the file as plain or optimised SVG removes it.
- Neutral: **API:** `POST /api/signup` no longer answers 409.

## Pros and cons of the options

### 1. Keep 409

Its strongest form: usernames are not secrets — they appear beside every comment for who is signed in — and telling an honest person at once that a name is taken is the kindest behaviour; throttling already limits how fast names can be tried.

- Good: clear for the requester.
- Bad: "who is signed in" is not "anyone on the internet"; the throttle is per address.

### 3. Record it anyway

Its strongest form: the administrator sees the clash and can write to the person, so nobody is left waiting.

- Good: no silent loss.
- Bad: anyone can fill the administrators' list with requests for existing names, and approving one would have to be refused anyway.

### (a) The sandbox alone

Its strongest form: the browser enforces it, it covers what no list foresees, and it has held.

- Good: nothing to maintain.
- Bad: one guard; a browser bug or a page that embeds the picture differently removes it.

### (c) Rewrite the file

Its strongest form: nothing honest is refused; the dangerous part is simply dropped.

- Good: fewer refusals.
- Bad: the stored file is no longer the one uploaded, and a sanitiser that drops silently is harder to get right than a check that refuses.

### (d) No SVG

Its strongest form: bitmaps cannot carry code; the simplest rule is the safest.

- Good: no check to maintain.
- Bad: logos are drawn as SVG and stay sharp at every size; installations use them today.
