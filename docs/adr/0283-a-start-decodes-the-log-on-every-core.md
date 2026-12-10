# ADR-0283: A start decodes the log on every core; snapshots and compaction wait for a decision

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. ADR-0008 and ADR-0025 defer snapshots and compaction "until startup time or memory use require them"; asked on 2026-11-29, the maintainer decided to build them directly. This record reports what a measurement found before anything was built, builds what the measurement supports, and puts the rest before the maintainer again. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether a snapshot of the folded state should be built for the share of a start it can save; whether the log should stop being held in memory — the change that would make a snapshot worth it and that compaction needs; and whether anything may ever be removed from the log, given what reads it.
- **Question checked:** 2026-11

## Context and problem statement

The store holds its state in memory and rebuilds it at every start by reading the whole event log (ADR-0025). Snapshots — the folded state saved, so a start reads from there — and compaction — old events removed, so the log stops growing — are the usual answers once a start is slow, and both ADR-0008 and ADR-0025 name them as follow-ups.

Before building either, a start was measured, on four cores, with a log of 100,000 events — 20,000 pages with four versions of their text each, 70 MB:

| Part of the start | Time | Share |
| --- | --- | --- |
| Reading the file | 0.07 s | 2 % |
| Reading the keys | 0.06 s | 2 % |
| Decrypting and decoding the events | 1.94 s | 68 % |
| Folding the events into the state | 0.42 s | 15 % |
| The rest (other journals, healing) | 0.36 s | 13 % |
| The whole start | 2.85 s | |

Two things follow.

**A snapshot of the state saves the fold, and the fold is 15 %.** The events themselves are needed in memory whatever a snapshot holds: the history of an item, the change feed and its cursors, who created an item and when, what a trash entry took along, the versions of a text, governance and the notifications all read the log, by position. So the decoding, 68 %, stays.

**Compaction contradicts what the log is used for.** An event's sequence number is its position in the log, and the state refers to events by it. Removing events would take away the history people read (and D7's promise that an identity always resolves is kept by what the log remembers), move every position, and invalidate every cursor a client holds. What may leave the log today leaves it another way: content that must go is made unreadable by destroying its key (ADR-0026), and the event stays.

The question: what makes a start faster now, without a second form of the state and without touching what the log promises?

## Decision drivers

- Build what the measurement shows to matter.
- The log stays the one truth, complete and in order (ADR-0008); nothing that reads it changes.
- No second representation of the state that must be kept equal to the fold.
- No change of a stored format.

## Considered options

1. A snapshot of the folded state, and compaction of the log, as decided.
2. Decode the records of the log on every core.
3. Stop holding the log in memory: read events from the file when they are asked for.

## Decision outcome

Chosen now: **2**. Options 1 and 3 are put before the maintainer with what was found.

- **Decoding in parallel.** A record of the log holds one command's batch and is decoded by itself, under the keys of its items, which nothing changes while the store opens. The records are shared among the cores in the log's order; the events come out in that order, and the error told is that of the first record that fails, as before. A log of fewer than a few hundred records is decoded by one core.
- **Measured after:** decoding 0.96 s instead of 1.94 s, the whole start 1.91 s instead of 2.85 s — a third less, on four cores, with no format changed and no new state kept.
- **Not built: a snapshot of the state.** It would save at most the 0.42 s of the fold, at the price of a serialised form of every structure the fold builds — items, relations, indexes, types, roles — that must equal the fold exactly and for ever; a difference between the two is a state that depends on how the server started.
- **Not built: compaction.** It conflicts with the history, the change feed and the positions the state refers to, as said above. This is the conflict the maintainer asked to be told of before anything is merged.

### What would change the answer

A log held on disk and read on demand (option 3) would leave only the fold to a start; then a snapshot would save nearly all of it, and a start would no longer grow with the history. It is a redesign of everything that reads the log by position, and should be decided with a measurement of an installation that needs it.

### Consequences

- Good: a start is a third faster on four cores, more on more, for no risk to what is stored.
- Good: the follow-up of ADR-0008 has numbers now.
- Bad: a start still grows with the history: by this measurement about two seconds for every 100,000 events on four cores.
- Bad: the decision to build snapshots and compaction is not carried out; it is reported back instead.
- Neutral: memory is unchanged; the log is in memory as before.

## Pros and cons of the options

### 1. Snapshot and compaction

Its strongest form: every event-sourced system ends up with them; building them before they are urgent means building them calmly, and a start that reads a snapshot is fast however long the history is.

- Good: the textbook answer.
- Bad: here the snapshot saves 15 %, because the log is needed in memory anyway; and compaction removes what the product shows as history.

### 2. Decode on every core

- Good: addresses the 68 %, changes nothing stored.
- Bad: linear growth remains, divided by the cores.

### 3. The log on disk

Its strongest form: it is the real fix — memory stops growing with history, and a snapshot then makes a start constant.

- Good: solves both growth in time and in memory.
- Bad: a large change of the store's core, for a need no installation has shown yet.
