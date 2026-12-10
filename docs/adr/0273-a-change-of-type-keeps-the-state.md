# ADR-0273: A change of type keeps the state, and is refused when it cannot

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. The maintainer decided on 2026-11-29, asked how invariant D3 should treat the change of an item's type (the open question of ADR-0267): change the behaviour, not the invariant. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether a change to a type without a workflow, where the state goes, should also be refused or confirmed apart; this record leaves it as ADR-0267 decided.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0267 lets an item change its type. It keeps a state both workflows have; where the new workflow lacks the item's state, the item began at the new workflow's first state — a state set without a transition. D3 says a state changes only through workflow transitions, with the import as the one exception. ADR-0267 read this as within D3, since the caller never chooses the state, and listed as open whether D3 should name the change of type beside the import.

The maintainer was asked and decided against widening the invariant: a change of type must not change a state.

## Decision drivers

- D3 holds as written; no second exception.
- Finished work must not be reopened by a change of type, nor open work finished.
- A person must be told what to do instead.

## Considered options

1. Name the change of type in D3 as a second exception.
2. Keep D3 as written and let ADR-0267's reading stand.
3. Refuse a change of type when the new workflow lacks the item's state.

## Decision outcome

Chosen option: **3, refuse the change**, because it leaves D3 as it is and leaves the decision about the state where it belongs — with a transition a person makes.

- An item in a state the new type's workflow lacks does not change its type. The plan says which state is missing (`RetypePlan.StateMissing`, `stateMissing` in the API and for agents), and the command refuses with what to do: move the item to a state both types have first.
- An item in a state both workflows have keeps it, with the time it was reached, as before.
- An item without a state — of a type without a workflow — begins the new workflow at its first state, as a new item of that type does: it had no state that could change.
- An item that changes to a type without a workflow has no state afterwards, as before.
- This changes ADR-0267 in this one point; everything else in it stands.

### Consequences

- **Positive:** D3 holds without a new exception; a change of type never reopens or finishes work.
- **Negative / trade-offs accepted:** two types whose workflows share no state cannot be changed into one another directly; a person first moves the item to a shared state, which may need a transition that does not exist. Such types need a state in common, or the item is made anew.
- **Follow-ups / risks to watch:** if this proves too strict, a mapping of states chosen by the type's definition, not by the caller, would be a further decision.

## Pros and cons of the options

### Option 1: a second exception in D3

Strongest form: it is honest — the change of type does set a state, as the import does, and saying so keeps the invariant true to the code.

- Good: nothing is refused.
- Bad: every exception weakens what the invariant promises; the import has a reason (history that is data), a change of type does not.

### Option 2: let the reading stand

Strongest form: the first state is what a new item gets; no caller chose it, so nothing D3 guards against happens.

- Good: no change.
- Bad: a finished task that becomes a bug without a "done" is open again without anyone having reopened it. That is a change of state in every sense a person cares about.

### Option 3: refuse

Strongest form: the only way that needs no interpretation of D3.

- Good: simple, strict, explainable.
- Bad: less convenient where workflows differ.

## Links

- changes ADR-0267 in how a state is treated
- relates to ADR-0001 (D3)
