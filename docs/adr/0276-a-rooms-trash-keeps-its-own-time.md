# ADR-0276: A room's trash keeps its own time, and says what goes soon

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. ADR-0270 left open whether a room should have a period of its own and whether people should be told before an item goes; asked on 2026-11-29, the maintainer decided for both. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the site should be able to bound what a room sets — a longest period that no room may exceed, for a site that must not keep deleted content; whether the person who moved an item to the trash should get a message before it goes, which needs a record of what was already announced; and whether the days of warning should be a setting.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0270 gave the trash one period for the whole site, set by administrators. Rooms differ: a room of meeting notes can let go after a month, a room of contracts should keep what was trashed until someone has looked. And a period that removes for good was silent until the day: the trash showed a date beside each entry, but nobody is told who does not open the trash.

The question: who sets how long the trash of a room keeps items, and how do people learn that something is about to go for good?

## Decision drivers

- Removal for good cannot be undone; whoever is responsible for a room's content must be able to say no to it.
- The site's period stays the default: a room that sets nothing behaves as before.
- No new store of state: what is due is computed from when an entry was trashed and the period in effect.
- No one learns of a room they may not read (D10); the room's trash is listed as its readers see it.

## Considered options

1. One period for the site, as it is.
2. A room's administrators override the site's period, in both directions.
3. A room's administrators may only lengthen the site's period, or keep everything.

For the warning: (a) a mark and a notice in the UI, computed when shown; (b) a message to who trashed the item, sent by the nightly run.

## Decision outcome

Chosen option: **2, with (a)**, because a room's administrators already decide who reads and writes there and what its types are, and a rule that needs no state cannot announce twice or forget.

- **Per room.** A room's trash follows the site (`site`), has a period of its own (`days`, seven days to ten years, as the site's) or removes nothing by itself (`keep`). It is kept in the settings journal (`SpaceTrashSet`), set by the room's administrators with `PUT /api/spaces/{space}/trash/retention` and read by everyone who reads the room.
- **In effect.** A room's own setting wins over the site's. A room with a period of its own is emptied by the nightly run whether the site's period is automatic or not: its administrators chose it. A room that follows the site is emptied while the site's period is automatic, and by a run a site administrator starts.
- **What goes soon.** In the last days before its removal — seven, and with a period under two weeks half of it — an entry of the trash is marked, the trash says how many entries are due within those days, and so does the room's page, with a link to the trash. Entries of `GET /api/spaces/{space}/trash` carry `until` and `soon`.
- **The site's card** counts what a period would remove with each room's own setting applied.
- **The audit trail** records a room's change as it records the site's, naming the room.

ADR-0270 stays as it is; this record answers two of its open questions.

### Consequences

- Good: a room that must keep what was trashed is safe from a site-wide period, and one that wants to let go sooner can.
- Good: the warning needs no bookkeeping and is right after a restore, a change of the period or a restart.
- Bad: a room's administrators can keep trashed content for good where the site's administrators wanted it removed. A site that must not keep it has, for now, only the audit trail and the room's settings to check.
- Bad: the warning reaches only who opens the room or its trash. Someone who trashed an item and never returns is not told.
- Neutral: a setting for a room that is later removed stays in the journal and applies to nothing.

## Pros and cons of the options

### 1. One period for the site

Its strongest form: one rule is the only one everybody knows; an operator who must guarantee that deleted content is gone after ninety days can say so truthfully only when no room can decide otherwise.

- Good: simplest to explain and to audit.
- Bad: the period must suit the most careful room, so every other room keeps too long — or the careful room loses what it meant to check.

### 2. Rooms override, in both directions

- Good: responsibility lies where the content is.
- Bad: the site's promise about deletion now depends on the rooms.

### 3. Rooms may only lengthen

Its strongest form: the dangerous direction is removal; letting rooms only keep longer cannot destroy anything, and the site's administrators keep the say over what is destroyed.

- Good: no room removes sooner than the site decided.
- Bad: it answers the opposite of the operator's worry in option 1, and a room that wants to let go while the site keeps everything cannot.

### (b) A message to who trashed it

Its strongest form: the person who trashed an item is the one who knows whether it was a mistake, and a message reaches them without their opening anything.

- Good: reaches people where they are.
- Bad: needs a durable record of what was announced, or it announces again after every restart or misses a day the server was down; not built here, and left open.
