# ADR-0279: The shop draws a directory search itself and gives an order an address

- **Status:** Superseded by ADR-draft-the-shop-is-removed
- **Implementation:** Superseded
- **Date:** 2026-11-29
- **Deciders:** Project initiators. The review of release v0.21.6 found two routes of the shop that the UI did not use — one order, and the search behind a field of an order form; asked on 2026-11-29, the maintainer decided to build both and to test them against a stand-in for the engine.
- **Open question:** whether a task's form with a directory field should be drawn the same way — it is still worked in the engine's app; whether a value already chosen should be shown by its label when an order's details are corrected later, which needs the lookup by value the engine offers; and whether the search should be verified against a real engine and directory before the record is accepted.
- **Question checked:** 2026-11

## Context and problem statement

A person shops at a process engine from the wiki with their own grant (ADR-0251). Two things were prepared on the server and missing in the UI.

**A field that searches a directory.** The engine's order forms can hold a field whose choices come from a directory — the people of the organisation, say. The engine marks it with a block of its own (`atlasDataSource`) and draws it with a component of its own. The wiki draws forms with the stock form-js viewer, which knows no such field; so a product with such a form could not be ordered here at all: the dialog said to order it in the engine's shop. The route that hands a search on to the engine existed and was unused.

**One order.** `GET …/shop/orders/{order}` existed, but the UI only listed all orders. An order had no address: nothing to come back to, to bookmark or to send to a colleague who asks what was ordered.

The question: how does the wiki draw a field it has no component for, and where does one order live?

## Decision drivers

- No change to the vendored viewer: it is taken as built (ADR-0144).
- The order must carry the ID the engine's search answered, never a label or a typed text; the engine looks the person up again when the order is placed.
- The engine decides who may search what; the wiki adds no rule of its own (ADR-0251).
- Usable with the keyboard and a screen reader.

## Considered options

For the field: (1) keep sending people to the engine's shop; (2) vendor the engine's own build of form-js with its component; (3) draw the field as a text field and attach a search to its input.

For the order: (a) the list only; (b) the order named in the address of the orders tab.

## Decision outcome

Chosen: **3 and b**.

- **The field.** Before the form is drawn, every directory field — a select without options of its own, or a text field, that carries a data source — is replaced by a text field of the same key, label, description and `required` rule. A search is attached to its input (`directoryfield.js`): after a pause in typing and from the form's least number of letters (two unless it says otherwise), the text and the values of the fields the source is bound to are posted to the engine through `…/form-data/{field}/query`; one page of matches is listed below the field, with **More** while the engine names a next page, up to 200. Choosing a match — with the mouse, or the arrow keys and Enter — shows its label in the field and keeps its ID. When the product is put in the basket, the ID takes the label's place; a field that holds a text not chosen from the list is refused with a message that names it. The input is a `combobox` with a `listbox`, and what happens is said in a status line.
- **Other fields of the engine** — its e-mail view, a type the viewer does not know — still send the person to the engine's shop.
- **The order.** `#/shop?engine=…&tab=orders&order=<id>` shows that order alone, read from the engine with the person's grant, with what the list shows of it; **All my orders** leads back, and in the list an order's heading links to it. An order the engine does not answer to the person is refused in the engine's words.
- **Tested** against a stand-in for the engine in the browser test: a catalogue with one product, a form with a bound directory field, the search, the order placed and read again.

### Consequences

- Good: a product whose form asks for a person can be ordered from the wiki.
- Good: an order can be linked.
- Bad: the wiki now carries its own drawing of a field the engine defines. When the engine changes the block's shape, the wiki falls behind until it follows; the engine's own component remains the reference.
- Bad: the text field shows a label while the order carries an ID; the two are held together by this module, not by the viewer. A text edited after choosing is no choice any more, which is checked when the product is put in the basket.
- Neutral: verified against a stand-in only, not against a real engine with a real directory.

## Pros and cons of the options

### 1. Send people to the engine's shop

Its strongest form: the engine's component is the only one that is certainly right, and a second drawing of it will drift; a link costs nothing.

- Good: nothing to maintain.
- Bad: the shop in the wiki exists so that people need not go there; one field makes a whole product unavailable.

### 2. Vendor the engine's build of the viewer

Its strongest form: the same code draws the field in both places, so there is no drift at all.

- Good: one implementation.
- Bad: the wiki would ship a build made for another product, with its components and their network calls, and would have to follow every one of its releases; the stock viewer is what ADR-0144 vendored.

### 3. A text field with a search attached

- Good: small, in the wiki's own code, testable.
- Bad: a second drawing of the field.

### (a) The list only

Its strongest form: a person has few orders, and the list shows each completely.

- Good: nothing to build.
- Bad: nothing to link to, and a long list is read from the top every time.
