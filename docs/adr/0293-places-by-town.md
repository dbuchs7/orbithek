# ADR-0293: The album groups pictures by the town they were taken in

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-03
- **Deciders:** Requested on 2026-12-03 by a contributor who asked that the album show its pictures grouped by the place they were taken, by town and country; accepted on 2026-12-03 at their request, as recorded; it landed with dbuchs7/orbithek#499, and ADR-0296 answered how the list is brought up to date. The open questions below were not settled with the acceptance.
- **Open question:** whether the towns should be named in the reader's language (the list holds one name per place, mostly the local one, and alternate names would multiply its size); whether a town should be chosen by region too, and whether the starmap or a collection's rule should take a town.
- **Question checked:** 2026-12

## Context and problem statement

The album records where a photo was taken as a point (ADR-0177) and shows the points on a map; a place set by hand may carry a name (ADR-0181).
What it cannot do is answer the question people ask of their photos most often after *when*: *where*, as a name — all pictures from Interlaken, from Paris, from Japan.
A map answers it only by looking; the name set by hand is missing on nearly every photo, and differs between those who type it.

The question: where does the name of the town of a photo come from, and how is the album grouped by it, without giving away a place its uploader keeps to themselves (ADR-0178)?

## Decision drivers

- A photo's place is personal. ADR-0178 lets the uploader keep it to themselves; ADR-0179 and ADR-0181 send points out only on a person's own action, to the tile and place services the operator names.
- The product is one binary that runs where no outside service is reachable (ADR-0009, ADR-0024).
- D4: what the album sorts and filters by is recorded, not read from the file on every listing; and D10: nothing tells of a place one may not see.
- Thousands of photos are imported at once; naming them must not wait on, nor be rate-limited by, a service.

## Considered options

1. Name the town from a list of the world's towns embedded in the binary, derived from the point whenever it is needed.
2. Ask the place search the operator names in `OT_GEOCODER` (ADR-0181) for every photo with a place, and record the answer with the photo.
3. Group by the name set by hand only.

## Decision outcome

Chosen option: **1, a list embedded in the binary**, because no place leaves the server, it works without any service, and a name derived from the recorded point is no second record that could disagree with it.

- **The list.** `internal/gazetteer` embeds `places.gz`: every place of GeoNames' `cities1000` (populated places of at least 1000 people, and seats of administrative divisions), without sections of towns (PPLX) and places abandoned, historical or destroyed, about 162,000 places, each with its name, point, country, first administrative division and population, in a compact form of its own (about 2.5 MB). `internal/gazetteer/gen` makes it from GeoNames' files; THIRD_PARTY_NOTICES.md names the source, its date and the changes. GeoNames is licensed under CC BY 4.0, which the FSF lists as compatible with the GPL; the view of places credits it beside the names.
- **Which town.** A town reaches from its point by a radius that grows with the square root of its population (`spreadKm`, 0.007 km per root of a person: Paris about 10 km, New York 21 km, a village of 1000 a quarter of a kilometre). Of the towns whose radius reaches a point, the one with the most people names it, so a photo in a city is named by the city rather than by a suburb whose point lies nearer; otherwise the nearest place within 50 km does. A point farther from every place names none. A town is told apart by its key: country, region code and name.
- **Derived, not recorded.** The town is a pure function of the point, as the day is of the time (ADR-0177), and is computed on each request from the point as the caller sees it (`item.seenBy`). A place its uploader keeps to themselves therefore names no town for anyone else (ADR-0178), and a place set by hand names its town at once. Nothing is added to the event log, and no codec version changes.
- **Where it shows.** `GET /api/album/towns`, narrowed as the album is, lists the towns with their pictures counted and the newest as cover; `town=<key>` narrows the album to one town; the album's search finds pictures by the name of their town and region; a listed picture carries its `town`. The UI's view **Places** groups the towns by country, named in the reader's language by the browser, and shows a town's pictures on a timeline. Hidden pictures (ADR-0292) are left out as on the timeline. Not offered over MCP, as the album's other views are not.

### Consequences

- **Positive:** every photo with a place is named and grouped, the old ones included, without an import, a service or a request leaving the server; a place kept private stays private; the operator configures nothing.
- **Negative / trade-offs accepted:** the binary grows by about 2.5 MB, and the server holds the decoded list, a few MB, from the first request that names a town. Names are GeoNames' single name per place, mostly the local one ("Zürich", but "Geneva"), not the reader's language. The list ages: towns renamed or grown after its date are named as they were. A rule of thumb decides between a city and its suburbs and may name a photo at a town's edge by its neighbour.
- **Follow-ups / risks to watch:** naming every picture on each request costs a lookup per picture with a place; should large albums make `GET /api/album/towns` slow, the names can be kept in memory by point. Bringing the list up to date is a pull request that runs `gen` on newer files.

## Pros and cons of the options

### Option 1: a list embedded in the binary

Strongest form: the question is answered by a fixed list of towns, which changes slowly and is small enough to carry; carrying it keeps every photo's place on the server and makes naming a function of data the album already records.

- Good: private; works offline; no rate limit; no new record; private places stay private by construction.
- Bad: a larger binary; names in one language; the list must be renewed by hand.

### Option 2: the place search the operator names

Strongest form: the place search is already there (ADR-0181), names places precisely in the reader's language, knows streets and sights, and an operator can run their own; recording its answer with the photo satisfies D4 and makes the name part of the picture, moved and backed up with it.

- Good: precise, localised names; nothing to carry; an operator's own search keeps points in-house.
- Bad: by default it sends the point of every photo to a third party without anyone asking — exactly what ADR-0178 and ADR-0181 avoid; imports of thousands of photos meet the service's fair-use limits; without a service nothing is named; a recorded name of a private place must be hidden as the point is, and a new codec version records it.

### Option 3: the name set by hand only

Strongest form: a name a person chose is the name they will look for, and grouping by it needs no list and no service.

- Good: nothing new; names are what people call the place.
- Bad: nearly no photo carries one; two people name one town differently; grouping would show almost nothing.

## Links

- adds to ADR-0177
- relates to ADR-0178, ADR-0179, ADR-0181, ADR-0292
