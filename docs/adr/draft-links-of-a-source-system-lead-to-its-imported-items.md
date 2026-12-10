# ADR-DRAFT: Links of a source system lead to its imported items

- **Status:** Proposed
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Requested on 2026-12-10 by a contributor who replaces an Atlassian Data Center wiki site with this product and needs the links people hold to keep working. Drafted by an agent for the maintainer's decision.
- **Open question:** whether title links (`/display/SPACE/Title`) should resolve too, which needs the source's space key and title in the origin; whether the wiki's short links (`/x/…`) should be decoded here or by the web server; whether issue keys (`/browse/KEY`) should resolve by the origin's external key; and whether attachments need a route of their own.
- **Question checked:** 2026-12

## Context and problem statement

ADR-0023 promises that "links keep working" after a move and that provenance "lets old URLs redirect to the new item". Every imported item carries its origin, made of system, instance and external ID. For a page of an Atlassian wiki that is `confluence`, the site's host name and the page ID. Nothing reads that origin from outside, though. The store's lookup `FindByOrigin` serves the import alone.

Once an Atlassian wiki site is switched off, the links into it break. They sit in issues of the tracker, e-mails, documents and bookmarks. Most of them name the page by its ID: `/pages/viewpage.action?pageId=123456` and `/spaces/KEY/pages/123456/Title`.

How does an old link reach the item imported from it, without revealing to anyone an item they may not read?

## Decision drivers

- **D10:** an unreadable item is a non-existent one, and a link must not tell the two apart.
- **Accuracy over time:** pages move and are renamed after the import, and the link must follow.
- **No new state:** the origin is already kept, and a second copy of it would drift.
- **No coupling to the old host:** the old host's URL forms are many and belong to the web server that answers on its name, not to this product.
- **Sign-in:** a person who follows a link while signed out must arrive at the item after signing in.

## Considered options

1. A lookup by origin and a redirect route in this product; the old host's web server maps its URL forms onto the route.
2. A static table of redirects, exported after every import wave and served by the old host's web server.
3. Rewriting the links in the systems that hold them before the switch-off.
4. Recognise the wiki's URL forms in this product itself.

## Decision outcome

Chosen option: **1, "a lookup by origin and a redirect route"**. It answers as of the moment a link is followed, so moves and renames after the import do not break it. It reads only the origin the import already keeps, and it answers as the caller reads (D10).

- **Item model:** `Session.ByOrigin(system, instance, externalID)` resolves the origin as the principal reads it. An origin nobody imported and an unreadable item are refused in the same words, without the item's ID.
- **Lookup:** `GET /api/origins/{system}/{instance}/{id}` answers the item's ID, key, title and space, or 404 alike for both refusals. Each part is bounded and plain; anything else is answered as an unknown origin before the store is asked.
- **Redirect:** `GET /go/{system}/{instance}/{id}` is public.
  - A signed-in person who may read the item goes to `/#/item/{key}`.
  - Everyone else goes to `/#/origin?system=…&instance=…&id=…`. The UI keeps that address through signing in, single sign-on included, then resolves it and replaces it with the item's, or says the link leads to nothing here.
  - The answer is the same for a signed-out person whether or not the origin exists. It is never cached.
- **Old host:** the web server that keeps answering on the old host name maps the old URL forms onto `/go/{system}/{host}/{pageId}`, with the system the import names (ADR-0023). The connectors guide gives a configuration for nginx.

### Consequences

- **Positive:**
  - Links that name a page ID keep working for as long as the old host name answers.
  - They follow the item wherever it moves.
  - A link reveals nothing to someone who may not read the item, and nothing at all to someone signed out.
- **Negative / trade-offs accepted:**
  - Title links and short links are not resolved; the guide sends title links to the search.
  - An Atlassian Cloud site's host name (`*.atlassian.net`) is not the customer's. Once the site is cancelled, nothing answers on it, so for Cloud only option 3 helps.
  - The redirect for a signed-in person costs one store read per link followed.
- **Follow-ups / risks to watch:**
  - The old host name must stay in DNS and be served for as long as links are followed. Its logs show when they stop.
  - The open questions above.

## Pros and cons of the options

### Option 1: lookup and redirect route

Strongest form: the item model already holds the mapping, so the product resolves it live and the web server only rewrites paths.

- Good: always current, D10 holds, no new state, the route serves other systems' origins too (issue IDs, Git files).
- Bad: needs a web server on the old host name; title links are left out.

### Option 2: static redirect table

Strongest form: no change to the product at all; after each wave an administrator exports page ID → item address through the existing API, and the old host's web server reads the table (an nginx `map`), answering without a round trip to this product.

- Good: works today, fast, independent of this product's availability.
- Bad: wrong without notice once an item moves to another space or is deleted, so it must be renewed after every change. It reveals that an item exists, and its key, to anyone who follows a link, since the table answers without asking who the person is, which breaks D10.

### Option 3: rewrite links at their holders

Strongest form: the links that matter most sit in a few systems, such as the issue tracker, that have APIs. Rewriting them removes the old host from the path entirely and works for Cloud too.

- Good: no lasting dependency on the old host name; the only option for Cloud.
- Bad: never reaches e-mails, documents, bookmarks or systems without an API. It complements option 1 rather than replacing it.

### Option 4: the wiki's URL forms in the product

Strongest form: one place knows every form, `viewpage.action`, `/spaces/…/pages/…`, `/display/…` and `/x/…`, so nothing has to be configured on the old host.

- Good: no web server rules to maintain.
- Bad: the old host name must point at this product, which then answers foreign paths beside its own. Each source system's URL forms would become part of the product. It is option 1 with the rewriting moved inward, at a higher cost.

## Links

- relates to ADR-0023 (provenance on every imported item; "links keep working")
- relates to ADR-0128 (the Atlassian import as a connector)
- relates to ADR-0307 (Data Center sites for the Atlassian import)
