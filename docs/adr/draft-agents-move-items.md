# ADR-DRAFT: Agents move items, with exactly their caller's rights

- **Status:** Proposed
- **Implementation:** Partial
- **Date:** 2026-12-14
- **Deciders:** Project initiators (the maintainer asked that content can be moved over MCP too, for example from a room into a daily note, after an agent could not move a task into the day's note, 2026-12-14)
- **Open question:** whether an agent's move should be refused where it makes the item readable to more people than before — out from under a restricted page, or into a space whose roles reach further — as a copy is refused when it sheds a restriction inherited from above (ADR-0067); the API cannot tell an agent's request from a person's today, as the adapter only forwards the caller's credential (ADR-0012).
- **Question checked:** 2026-12

## Context and problem statement

The MCP adapter offers agents the routes of the public API, each with its caller's credential (ADR-0012).
Its implementation notes listed what is not offered, on purpose: moving, trashing, restoring, purging and redacting items, restrictions, removing relations, administration and credentials, because "they change who sees what or destroy content, which stays a person's decision"; ADR-0068 repeats it for the hosted assistants, and the manual tells people that moving is not available to assistants.

Agents now keep a person's daily notes (ADR-0205): they open the day's note and write into it.
A task written into a room earlier, which belongs below that day's note, cannot be put there: the agent can only make a second item and leave the first, or ask the person to move it by hand.
The maintainer asked that agents can move content, for example from a room into the daily notes.
The question is whether moving joins the tools, and on what terms.

## Decision drivers

- Agents must not be able to do anything their caller could not do (ADR-0012); there is one permission model, enforced in the API.
- What destroys content, or decides who may read it, stays a person's decision.
- Agents that file what a person wrote — into a daily note, below a project page — need to put an item where it belongs, without duplicating it.
- Nothing an agent does should be hard to undo.

## Considered options

1. **Keep moving out of the tools**
2. **Offer moving with exactly the browser's rights**
3. **Offer only moves that narrow who reads the item**

## Decision outcome

Chosen option: **2, offer moving with exactly the browser's rights**, because a move destroys nothing and is undone by moving back, and the API already holds every caller, a person's browser or an agent, to the same checks.

- **The tool.** `move_item` posts to `POST /api/items/{ref}/move`: `ref` is the item, `parent` the new parent's ID or key, or absent for the top of a space, and `space` the space to move to. It moves the item with its subtree and answers the item as it is after the move.
- **The rights are the browser's.** The move needs the right to edit the item and every item below it, and to create where it goes: to edit the new parent, or to be an editor of the space for its top (`Session.Move`). A linked task stays in its space (ADR-0151), nothing moves into or out of a file share's folders (ADR-0197), an item of a room type stays in its room (ADR-0201). A read token is refused as for every write (ADR-0013); a token or approval needs the full scope.
- **Unreadable is non-existent (D10).** A parent the caller may not read is answered as one that does not exist, in the same words.
- **The API names the parent by key too.** `parent` of `POST /api/items/{ref}/move` takes an ID or a key, as `ref` does, since agents know items by their keys; and `space` may be left out: it is then the new parent's space, or the item's own when it goes to the top. Requests that name both keep their meaning.
- **Who reads may change, and the tool says so.** The restrictions of the new parent and the pages above it, and the roles of the new space, apply to the moved items; those of the old place no longer do. The tool's description tells the agent, and that it moves only what its caller asked for. The history records the move as the caller's (ADR-0012).
- **Still not offered:** placing an item among its siblings by hand (`before`), copying (ADR-0067), moving files between items (ADR-0188), and trashing, restoring, purging, redacting, restrictions and administration, for the reasons ADR-0012 gives.

This amends the list of ADR-0012's implementation notes and the sentence of ADR-0068 that leaves moving to people; everything else there stands.

### Consequences

- **Positive:** an agent files a task into the day's note, or a page below its project, without a copy left behind; no second permission model; the move is the caller's in the history, and moving back undoes it.
- **Negative / trade-offs accepted:** an agent can, with its caller's rights, move an item out from under a restricted page or into a space with more readers, and so show it to more people than before. The browser allows the same move without a warning; an agent may misjudge where an item belongs where a person would not.
- **Follow-ups / risks to watch:** the open question above; whether copying and placing among siblings should follow.

## Pros and cons of the options

### Option 1: keep moving out of the tools

Strongest form: a move can widen who reads an item, which ADR-0012 deliberately left to people; an agent that misreads a request could expose a private note to a whole room, and nobody would be asked. Keeping agents to creating and editing in place means every change of readership has a person behind it.

- Good: no agent ever changes who reads an item.
- Bad: agents duplicate items instead of filing them, which leaves stale copies behind; the person moves by hand what they asked an agent to do; the caller could make the same move in the browser with the same credential, so the line protects against the agent's judgement only, not against any right.

### Option 2: offer moving with exactly the browser's rights

Strongest form: the API is the one enforcement point (ADR-0012); a move destroys nothing, keeps the item's identity and old keys (D2, D7), and is undone by moving it back.

- Good: one permission model; files items where they belong; small.
- Bad: as option 1 says, an agent's misjudgement can widen who reads an item.

### Option 3: offer only moves that narrow who reads the item

Strongest form: the move a daily note needs narrows — the note is restricted to its owner — so allowing only narrowing moves serves the request and keeps the original reason of ADR-0012 whole.

- Good: an agent never shows an item to more people.
- Bad: the API cannot tell an agent's request from a person's, as the adapter forwards only the caller's credential; a guard would need a mark the adapter sets, or a flag any caller may leave out. Comparing who reads before and after a move across spaces compares role sets, groups and restrictions, more than this change can settle. It stays the open question.

## Links

- amends ADR-0012 (moving is offered as a tool) and ADR-0068
- relates to ADR-0041, ADR-0067, ADR-0151, ADR-0188, ADR-0197, ADR-0201, ADR-0205
