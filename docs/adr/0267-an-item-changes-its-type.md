# ADR-0267: An item changes its type and stays the item

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. Request of 2026-11-29, from the review of release v0.21.6, which listed the change of an item's type among the larger gaps; it answers open question 3 of ADR-0001. Accepted by the maintainer on 2026-11-29.
- **Open question:** whether invariant D3 should name the change of type beside the import as a way a state is set without a transition — this record reads it as kept, since the state is never chosen and is either the one the item has or the one a new item of the type begins with; whether a person should map a field to a field of another name (`estimate` → `effort`); whether many items should change their type at once; and whether the items of the kept types (web links, daily notes, labels' pages, folders, collections, the shop's items) should change under rules of their own.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0001 makes pages, tasks and decisions types of one item and leaves open whether an item may change its type, and by which rules its fields are mapped (open question 3). Until now it may not: an item is of the type it was made as. A note that turns out to be a decision, or a task that is a bug, is made again as an item of the other type — with a new ID and key, without its history, comments, files, watchers and the references other items hold — and the old one is put in the trash, which D8 refuses while something refers to it.

The question: how does an item become an item of another type without ceasing to be the item, and without a caller writing properties or a state that the new type's schema does not allow (D3)?

## Decision drivers

- D2, D7: identity is permanent; references, keys and history must hold across the change.
- D3: properties are written only through schema-validated commands, the state only through transitions.
- D6: nothing type-specific in the cross-cutting capabilities; the rules must read the two type definitions and nothing else.
- D10: a refusal names nothing the caller may not read.
- ADR-0008, ADR-0025: the change is an event, and replaying the log yields the same state.
- A person must know what is lost before it is lost.

## Considered options

1. No change of type; copy the item as the new type and trash the old one.
2. One event that names the new type, with the properties and the state derived by rule from the two definitions.
3. A change that lets the caller map every field and choose the state.
4. Keep the properties the new type does not know, hidden, so a change back restores them.

## Decision outcome

Chosen option: **2, one event with derived properties and state**, because it keeps the identity, stays within the schema of the new type at every moment and can be told in full before it happens.

- **The event.** `ItemRetyped` names the new type and its version (`TypeName`, `TypeVersion`), the type the item was of (`FromType`), every property the item holds from then on (`Props`, sealed content like the properties of `ItemCreated`) and its state (`To`, empty for a type without a workflow). The fold sets them and derives the relations of item fields anew. Codec version 75.
- **What stays.** ID, key, space, parent, children, title, text, files, comments, labels, restriction, protected passages, watchers, relations made by hand or derived from the text, and the history. The key does not name the type, so it stays.
- **Properties.** A value is kept when the new type has a field of the same name and the same kind that takes the value: an enum value the new field lists, an item of a type the new field takes, a file the item still has. Every other value is dropped. The command takes values for fields of the new type, validated as every property is; a field the new type requires that would be empty refuses the change. A unique field is checked against the items of the new type in the room (ADR-0074).
- **State.** The caller never chooses it. A state both workflows have is kept, with the time it was reached; otherwise the item begins at the new workflow's first state, as a new item of that type does; a type without a workflow has no state. No transition is recorded, because none took place.
- **Refusals.** The types whose items the server gives a meaning beyond their fields keep their items and take no others: the album's folders and collections, web links, daily notes, labels' pages and the shop's catalogues and products. An item another system manages (ADR-0128), a task of a process engine (ADR-0151) and a request to read protected content (ADR-0162) keep their type. A text does not go into a type without one. An item that a field of another item refers to, where that field takes only certain types, changes only to one of those; the refusal does not name the other item (D10). A room type is offered in its room only (ADR-0201).
- **Rights.** Whoever may edit the item changes its type. With protected passages, a change that alters the owner field is for those who read them all and the room's administrators, as setting the owner is (ADR-0162).
- **The plan.** `Session.PlanRetype` tells, without changing anything, which fields are kept, which dropped, which required fields are still empty and which state the item would be in. The API offers it at `POST /api/items/{ref}/type/plan` and the change at `PUT /api/items/{ref}/type`; MCP as `plan_type_change` and `change_type`. The item's page offers **Change type…**, which shows the plan for the chosen type and asks for the missing fields.
- **What follows from the log.** The history shows the change with both type names; watchers are told; the item counts as changed. The Word template's version follows the new type (ADR-0167).

### Consequences

- **Positive:** an item keeps its identity, references and history across a change of type; nothing is written that the new type's schema refuses; the loss is told beforehand and recorded in the history as an event that can be read.
- **Negative / trade-offs accepted:** dropped values are gone from the item's current state — they remain in the history, sealed, until the item is purged. A change back does not bring them back. Fields of different names are not mapped. A state the new workflow lacks is replaced by its first state, which may reopen finished work; the plan says so before.
- **Follow-ups / risks to watch:** boards, queries and views that select by type show the item under its new type at once. A connector's or import's items are excluded; if cut-over items should change type in bulk, that is a new decision.

## Pros and cons of the options

### Option 1: copy and trash

Strongest form: nothing new in the model; the copy is a clean item of the new type, and the old one remains in the trash as it was, so nothing is ever lost.

- Good: no new event, no rules for fields and states.
- Bad: a new ID and key; comments, history, watchers and files do not follow; references of other items keep pointing at the old one, which D8 then refuses to trash. It is what people do today and what this record is asked to end.

### Option 2: one event, derived

Strongest form: the two type definitions decide everything, so the outcome can be computed, shown and tested, and the caller cannot write past the schema.

- Good: identity kept; D3 holds; replay is trivial, since the event carries the outcome.
- Bad: no mapping between fields of different names; values are dropped by rule.

### Option 3: the caller maps fields and chooses the state

Strongest form: a person knows that `estimate` is `effort` and that the bug is already fixed; rules cannot know it, and a change that loses less is a better change.

- Good: nothing is dropped that a person wants to keep.
- Bad: choosing the state sets a state without a transition, which D3 allows an import only. Mapping needs conversions between kinds and a larger dialog. Values can be given for the new type's fields already, which covers the common case by hand; mapping can be added later without changing the event.

### Option 4: keep unknown properties, hidden

Strongest form: a change of type becomes reversible, and a mistaken change costs nothing.

- Good: no loss.
- Bad: properties the type does not define are shadow data: not validated, not shown, yet stored and searchable only by accident — what D3 and D4 exclude. The history already holds the old values for whoever needs them.

## Links

- answers open question 3 of ADR-0001
- relates to ADR-0008, ADR-0022, ADR-0025, ADR-0074, ADR-0162, ADR-0167, ADR-0201, ADR-0202
