# ADR-0277: Rooms are arranged by touch too, and the order can be dropped

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. ADR-0268 left open whether the order should be set on a touch screen and whether a button should go back to the order the rooms come in; asked on 2026-11-29, the maintainer decided for both. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether a favourite moved among the others should stop being a favourite instead of staying among the favourites (still open from ADR-0268); and whether dragging with a finger should be built on pointer events once the arrows have been in use for a while.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0268 lets a person put their rooms in an order of their own by dragging a tile or a row, or with Ctrl+Shift and an arrow key. On a phone or a tablet neither works: the browser's drag and drop does not start from a finger, and there is no keyboard. And once an order was set, the only way back to the order the rooms come in was the API.

The question: how does a person arrange rooms with a finger, and how do they drop their order?

## Decision drivers

- It must work with a finger, a mouse, a keyboard and a screen reader alike; a target a finger hits is at least 44 pixels.
- The overview stays as it is for who does not arrange: no controls on every tile all the time.
- No second implementation of what an order is: the arrows do what the keys do.

## Considered options

1. Dragging with a finger, built on pointer events, with a long press to start.
2. A mode, **Arrange**, in which every room shows two buttons that move it one place; **Reset order** beside it.
3. Arrows on every tile and row, always.

## Decision outcome

Chosen option: **2, a mode with arrows**, because a button is the one control every input reaches, and a mode keeps the overview calm.

- **Arrange** in the bar above the rooms is a toggle (`aria-pressed`). While on, every tile and row shows two buttons, back and on, named with the room; one that cannot move further is disabled. A room moves among the favourites or among the others, as with the keys (ADR-0268). After a move the same button keeps the focus.
- **Reset order**, shown while arranging, asks once and then sends an empty order, which the server takes as the order the rooms come in; favourites stay first.
- Dragging and the keys work as before, in the mode and outside it.
- The mode is not kept: it ends when the page is left.

ADR-0268 stays as it is; this record answers two of its open questions.

### Consequences

- Good: the order is set on every device, and by people who cannot drag.
- Good: the way back needs no knowledge of the API.
- Bad: moving a room far takes one tap per place. With many rooms that is slow; dragging with a finger would be faster and is left open.
- Neutral: the tiles grow a little while arranging, to make room for the buttons.

## Pros and cons of the options

### 1. Dragging with a finger

Its strongest form: it is what people expect from a home screen, it moves a room any distance in one gesture, and it would make the desktop and the phone behave alike.

- Good: fast over long distances.
- Bad: a long press competes with scrolling and with the browser's own menu on a link; it needs its own handling of scrolling while dragging; and it still leaves people who cannot drag without a way.

### 2. A mode with arrows

- Good: simple, reachable, testable.
- Bad: one place per tap.

### 3. Arrows always

Its strongest form: nothing to discover and no mode to forget.

- Good: one tap less.
- Bad: two more controls on every tile for an action most people do once.
