# ADR-0268: A person puts their rooms in an order of their own

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. Request of 2026-11-29: the tiles of the rooms are to be put in an order by dragging, kept for each user. Accepted by the maintainer on 2026-11-29.
- **Open question:** whether the order should also be set on a touch screen, where the browser's dragging does not work and no keyboard is at hand; whether a button should go back to the order the rooms come in (the API does, with an empty list); and whether a favourite dragged among the others should stop being a favourite instead of being refused.
- **Question checked:** 2026-11

## Context and problem statement

The start page and the overview of rooms show the rooms one holds a role in as tiles or as a list, in the order the server lists them, with one's favourites first (ADR-0145). Every choice of a room — where to create, move, copy, search — follows the same order. A person with many rooms cannot put the ones they use most where they look first, other than by marking favourites, and cannot order the favourites among themselves at all: they come in the order they were marked.

The question: where is an order of one's own kept, what does it order, and how does it sit with the favourites of ADR-0145?

## Decision drivers

- The order is a person's own: it must follow them to every browser and must not change what others see.
- ADR-0145 is accepted: favourites come first.
- D10: an order must not tell of, nor keep, a room one holds no role in.
- One order everywhere a room is chosen, not one per view.
- No new store: the accounts journal already keeps a person's favourites and other preferences.

## Considered options

1. Keep the order in the browser (`localStorage`), as the choice between tiles and list is.
2. Keep the order with the account, as one event holding the whole list, and list rooms in it everywhere.
3. Replace favourites by the order: what is first is what matters.

## Decision outcome

Chosen option: **2, the order is kept with the account**, because it follows the person to every device, changes nothing for anyone else and needs no new store.

- **Kept where.** `SpaceOrderSet` in the accounts journal holds the whole order, the keys of the rooms, each once (`Accounts.SetSpaceOrder`, `Accounts.SpaceOrder`); an empty list goes back to the order the rooms come in. At most `maxOrderedSpaces` keys.
- **Set how.** `PUT /api/me/spaces/order` takes the keys. Keys of rooms the caller holds no role in are left out without a word: such a room does not exist for the caller (D10), and the order keeps nothing of it.
- **What it orders.** `GET /api/spaces` lists the rooms the order names first, as it names them, and the others after them as they came — so a room one joins later appears after those already ordered. Every view that lists rooms reads this route, so every choice of a room follows.
- **Favourites.** They stay first (ADR-0145). The order therefore orders the favourites among themselves and the others among themselves; a tile is dropped among tiles of its own kind only. Marking a favourite moves a room to the favourites, where it stands by the order.
- **In the UI.** On the overview, a tile or a row is dragged before or after another; a line marks the side it would land on. With the keyboard, Ctrl+Shift and an arrow key move the focused room one place. The order is saved at once.
- **Not offered over MCP:** an agent has no start page.

### Consequences

- **Positive:** a person's rooms stand where they put them, on every device and in every choice of a room; nobody else's view changes; nothing new is stored on the server beside one more kind of event in an existing journal.
- **Negative / trade-offs accepted:** the order cannot be set on a touch screen. A favourite cannot be dragged among the others. Keys of rooms deleted or lost stay in the order until it is set again; they order nothing.
- **Follow-ups / risks to watch:** a backup holds the order with the account; restoring single rooms (ADR-0124) does not touch it.

## Pros and cons of the options

### Option 1: in the browser

Strongest form: an order of tiles is a matter of looks, like tiles or list; it needs no server, no event, no route, and it cannot leak anything.

- Good: nothing on the server.
- Bad: the order is lost with the browser's data and differs between a person's devices — the request asks for it to be kept per user, and a person who orders twenty rooms once does not want to do it on the phone again. The server could not list rooms in it, so every other choice of a room would ignore it.

### Option 2: with the account

Strongest form: it is the same kind of preference as favourites, kept the same way, and the one place that lists rooms applies it for every view.

- Good: follows the person; one order everywhere; small.
- Bad: one more event kind; the list holds keys that may go stale.

### Option 3: the order replaces favourites

Strongest form: two mechanisms for "these first" are one too many; with an order, the first few tiles are the favourites.

- Good: one concept.
- Bad: ADR-0145 is accepted and used beyond the order — the filter by favourite, and the star as a one-click act that needs no dragging and works on a phone. Superseding it is not what was asked.

## Links

- adds to ADR-0145
- relates to ADR-0022, ADR-0027
