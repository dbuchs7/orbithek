# ADR-0300: Places in the reader's language, by region, in collections, with the list's date

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Requested on 2026-12-10 by a contributor who asked that the open questions of the album's records be settled; for ADR-0293 they chose names in German, English, French and Italian for larger towns, grouping and narrowing by region, a collection's rule by town, and the list's date beside its credit. Drafted for the maintainer's decision. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then.
## Context and problem statement

ADR-0293 names the town of a photo from a list of GeoNames the binary embeds.
It left open whether towns should be named in the reader's language, how the list is brought up to date, whether a town should be chosen by region too, and whether the starmap or a collection's rule should take a town; ADR-0298 left the list's date beside the credit to this work.
The list's own name of a place is mostly the local one — "Zürich", but also "Geneva" and "Milan" — so a German reader sees "Geneva" and an Italian one "Zurich".
ADR-0296 and ADR-0298 have since answered how the list is renewed.

## Decision drivers

- The list stays embedded and asks no service (ADR-0293); it may grow, but not by an order of magnitude.
- The key of a town stays what it is, so a town chosen in one language is the same in another, and a collection's rule keeps working when the list is renewed in another reader's language.
- A collection's rule is a set of properties written through validated fields (D3, D4, ADR-0175).

## Considered options

1. Names in the four languages of the UI for larger towns and every region, from GeoNames' alternate names, embedded; regions as a level of the view and a narrowing; towns in a collection's rule as a field the type gains when first used.
2. Names in every language GeoNames knows, for every place.
3. Names asked from the place search the operator names (ADR-0181) when a reader opens the view.

## Decision outcome

Chosen option: **1**, because it names what readers look at most in their language, at about 7 % more size, and keeps everything else as ADR-0293 decided.

- **Names.** `internal/gazetteer` (format version 4) keeps, for places of at least 15,000 people and for the seats of countries and their first divisions, and for every region, their names in German, English, French and Italian where they differ from the list's own (`Entry.Names`, `List.RegionNames`), read by `gen -alternate` from GeoNames' `alternateNamesV2.txt`: per language the preferred name, else the first that is neither colloquial nor historic. The list grows by about 180 KB. The workflow *Gazetteer* fetches the file too.
- **In the reader's language.** The album's routes take `lang` (de, en, fr or it; the UI sends its language) and name towns and regions in it (`Town.In`); the keys stay the list's own. The search finds a town by its names in all four languages (`Town.AllNames`).
- **Regions.** A town carries its `regionKey` (`CH/BE`); the album narrows to a region with `region`; the view **Places** lists the towns of each country by region, the regions with the most pictures first, and a region's name shows the pictures of all its towns.
- **Collections by town.** A collection's rule may name towns by their keys (`CollectionRule.Towns`): a picture must have been taken in one of them, as the reader sees its place, and labels may then be left out. They are kept in a text field `towns` that the collection's type gains as its next version when a collection first names a town, as the folder field of ADR-0221; `item` asks `internal/gazetteer` for a picture's town. The rule's form offers the album's towns to choose from.
- **The list's date.** `GET /api/album/towns` answers `date` (`gazetteer.Date`, read from the list's head), and the view names it beside the credit.
- **Settled as not done:** the starmap takes no towns: it draws items, pictures and labels, and towns as further stars would crowd it without telling more than the view **Places**; how the list is renewed is answered by ADR-0296 and ADR-0298.

### Consequences

- **Positive:** readers find Genf, Ginevra, Genève and Geneva alike; countries with many towns are ordered by region; a collection "Lake Geneva" gathers by place without anyone labelling; the credit says how current the names are.
- **Negative / trade-offs accepted:** villages keep their single name; languages beyond the four are not named; a rule's towns are keys, so a town renamed in a newer list leaves the rule until it is chosen again; a collection's type gains a field.
- **Follow-ups / risks to watch:** should more languages come to the UI, the list grows by about 45 KB per language.

## Pros and cons of the options

### Option 1: four languages, larger towns, embedded

Strongest form: the UI speaks four languages; naming what is large in them covers nearly every photo people will browse by place.

- Good: small; offline; consistent with the UI.
- Bad: villages and other languages keep the list's own names.

### Option 2: every language, every place

Strongest form: nothing is ever named in a language the reader does not speak.

- Good: complete.
- Bad: GeoNames' alternate names would multiply the list's size many times, for languages the UI does not offer.

### Option 3: names asked from the place search

Strongest form: always current and in any language, with no list to carry.

- Good: no growth of the binary.
- Bad: sends each town's point to a service when a reader opens the view, which ADR-0293 chose against; nothing is named without the service.

## Links

- adds to ADR-0293
- relates to ADR-0175, ADR-0221, ADR-0296, ADR-0298
