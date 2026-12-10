# ADR-0285: The shop is removed, and Atlas reads its texts from the pages again

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-30
- **Deciders:** the maintainer, who asked for the shop in ADR-0251, decided on 2026-11-30 after reviewing it against the stories of product owner and product manager that the shop is not to be in Orbithek: the module, its types and its functions are removed, and Atlas reads the texts of its shop from the wiki's pages as before (atlas ADR-0491). Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the catalogues an Atlas installation holds as maintained in Orbithek should be handed back there by an administrator at once, and whether atlas should withdraw the person's resource `…/shop` and the mark `maintainedIn` (atlas ADR-0565), which no system uses once Orbithek no longer publishes; and whether a person's grant made for the shop, which reaches more at the engine than the tasks Orbithek still works, should be ended so that it is asked for again for the tasks alone
- **Question checked:** 2026-11

## Context and problem statement

ADR-0251 brought a process engine's shop into Orbithek: catalogues and products maintained as items of the installation types `shop-catalogue` and `shop-product`, published into atlas as its catalogue document, and a shop page on which a person ordered, followed orders and decided approvals with their own grant of the engine's resource `…/shop`.
ADR-0279 added a drawing of the engine's directory field to the shop's order forms, and an address for one order.

Atlas had decided a different split before (its ADR-0491): the shop, its catalogues and every rule of ordering stay in Atlas, and Atlas reads a product's description, pictures and keywords from a page of the wiki the product owner writes, with a read-only account, rechecking the page's protection without anybody acting.
Orbithek provides what that needs (ADR-0120): a principal's own roles, a change feed and watches with a read token.

The two arrangements answer the same question twice.
Reviewed against the stories of product owner and product manager — a product documented completely in the wiki, catalogue texts per language, products shown by role, a shop that works on its own, catalogues easy to maintain — the shop in Orbithek fell short in each and would have needed changes in both products: a field-by-field split of who maintains what, descriptions per language, products hidden by role, and a lock in atlas narrower than the whole catalogue.

The question: does Orbithek keep the shop and grow it, or give it up and leave the shop to Atlas?

## Decision drivers

- One place for the shop: two shops on one catalogue, each with its own idea of what is offered and to whom, drift.
- Atlas's shop must work on its own, also when Orbithek is not reached.
- The product owner writes in Orbithek, with its versions, comments, reviews and protections; that must stay possible.
- Nothing a person wrote is lost by removing a feature (D7, D8).
- What another system stored with Orbithek — a person's connection to an engine — keeps working.

## Considered options

1. **Remove the shop from Orbithek**: the module and its tile, the shop's routes and its client of the engine, the catalogue types' cards, publishing and setup, the directory field; the items and types an installation holds stay as they are. Atlas reads the texts of its shop from the pages (atlas ADR-0491).
2. **Keep the code and hide the module** behind a setting that is off by default.
3. **Keep ordering in Orbithek, remove only the maintenance of catalogues**.
4. **Remove the shop and delete what it left**: the two types and their items, in a migration.
5. **Grow the shop** to meet the stories, in Orbithek and in atlas.

## Decision outcome

Chosen option: **1**, because it leaves one shop, Atlas's, which works without Orbithek, keeps the product owner's pages where they are written, and removes nothing a person wrote.

### What is removed

- The module **Shop** in the module switcher, its tile with the shopping cart on the start page and the page `#/shop` with its catalogues, basket, orders and approvals.
- The routes under `/api/engines/{id}/shop/…`, which handed a person's requests on to the engine with their grant of the shop, and the engine client that made them.
- The cards **Shop catalogue** and **Shop product** on the pages of such items, the document a catalogue would be published as (`GET /api/items/{ref}/shop/document`), publishing it (`POST /api/items/{ref}/shop/publish`) and defining the two types (`POST /api/shop/types`, **Set up the types** on an engine's page).
- The drawing of the engine's directory field in an order form (ADR-0279), which only the shop used.
- The choice of an engine for a text field named `engine`, which existed for the catalogue.
- Asking an engine for a grant of a person's shop (`shop=1` on `/api/engines/{id}/connect`); a person connects for their tasks alone, as before ADR-0251.
- The manual's chapters on the shop and their pictures, the symbols of the module, the catalogue keys of the shop, and the shop's steps in the browser test.

### What stays

- **Items and types.** An installation that defined `shop-catalogue` and `shop-product` keeps both as ordinary installation types, and their items keep their text, fields, relations and history.
  The two names are no longer kept from rooms, and the items are no longer kept from changing their type (ADR-0267): a catalogue's products can be turned into pages, or moved to the trash, by whoever may.
- **Connections.** A connection recorded with `"shop": true` reads as any other; the member is ignored.
  Renewing a grant names no resource, and a grant of the shop reaches the person's tasks as well, so the connection goes on working for tasks.
  Connecting again asks for the tasks alone.
- **What Atlas reads.** The routes atlas ADR-0491 uses — a principal's own roles, the change feed, watches with a read token, search, items and their files — are untouched.

### Consequences

- **Positive:** there is one shop, and it works whether or not Orbithek is reached; a release in Atlas holds the texts it shows.
- **Positive:** the product owner documents a product in Orbithek and the product manager decides in Atlas what is offered, which is the split atlas ADR-0491 records.
- **Positive:** less code to keep: about 1,100 lines of Go besides tests, about 1,200 lines of the UI's scripts, and 141 catalogue keys per language.
- **Negative / trade-offs accepted:** people who ordered in Orbithek order in Atlas's shop again; links to `#/shop` lead to the start page.
- **Negative / trade-offs accepted:** a catalogue already published from Orbithek is marked in atlas as maintained there, and atlas refuses changes to it in its own editor until an administrator takes it back (atlas ADR-0565 §6); nothing publishes it from Orbithek any more.
- **Negative / trade-offs accepted:** a grant made for the shop keeps its wider reach at the engine until the person disconnects or connects again; Orbithek only calls the tasks' routes with it.
- **Follow-ups / risks to watch:** the open question, in atlas and here.

## Pros and cons of the options

### Option 2: hide the module behind a setting

Strongest form: nothing is lost, an installation that wants the shop switches it on, and the work of ADR-0251 and ADR-0279 stays available should the decision turn again.

- Good: reversible with one setting.
- Bad: code nobody runs still has to build, pass its tests, follow the engine's changes and be read by every reviewer and agent; the routes stay an attack surface whether shown or not.
- Bad: the history keeps the code; bringing it back is a revert, not a rewrite.

### Option 3: keep ordering, remove catalogue maintenance

Strongest form: people who live in Orbithek order without leaving it, while catalogues are maintained in one place, Atlas, with the texts from the pages; the order and its rules stay Atlas's either way.

- Good: one place of maintenance, and no lock in atlas.
- Bad: a second shop front on Atlas's catalogue, which follows every change of Atlas's shop — variants, actions, approvals, directory fields — a step behind, as ADR-0279 already showed for one field.
- Bad: the maintainer decided against a shop in Orbithek, not only against maintaining catalogues here.

### Option 4: delete what the shop left

Strongest form: an installation is left with nothing that no feature uses; no type named for a removed feature lingers in the type list.

- Good: tidy.
- Bad: the items are content people wrote — product descriptions, discussions, versions; deleting them by migration breaks D7 and D8 and decides for every installation what only its people can decide.
- Bad: whoever may can turn them into pages or trash them now, since they may change their type.

### Option 5: grow the shop

Strongest form: the stories describe a shop that does what neither system does alone; building it in Orbithek keeps the product owner's and the product manager's work in one tool.

- Good: one tool for writing and offering.
- Bad: it needs, in atlas as well as here, a split of fields between two places of maintenance, descriptions and catalogue texts per language in Orbithek, products hidden by role in both shops, and a shop that keeps working while the other system is away — two products changed for one feature that atlas's own design already covers.

## Links

- supersedes ADR-0251 (a process engine's shop in the wiki) and ADR-0279 (the shop's directory field and an order's address)
- relates to ADR-0120 (what atlas reads with a read token), ADR-0151 and ADR-0152 (people's grants and the system grant), ADR-0267 (an item changes its type), ADR-0282 (the description of the API, whose exceptions for the shop are gone)
- relates to atlas ADR-0491 (a service's content from an external source) and ADR-0565 (a shop and its catalogues from another system)
