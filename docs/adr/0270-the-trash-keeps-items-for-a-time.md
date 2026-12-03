# ADR-0270: The trash keeps items for a time administrators set

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. Request of 2026-11-29, from the review of release v0.21.6, which listed the trash's retention period among the larger gaps; it answers the first part of the open question of ADR-0021. Accepted by the maintainer on 2026-11-29.
- **Open question:** whether a room should set a period of its own, shorter or longer than the installation's; whether rooms in the trash (ADR-0069) should be removed after a period too; whether people should be told before an item of theirs is removed; and whether an item on a legal hold must be kept from the automatic removal — there is no such hold yet.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0021 decides that an item is deleted in two steps: into the trash, where it can be restored, and purged, which is final. It says a trash root is purged "after the retention period, or earlier by a permitted user", and leaves open how long that period is. Until now there is none: the trash keeps everything until a room's administrator purges it by hand, entry by entry.

A trash that is never emptied keeps content that people believe deleted — including personal data whose deletion was the reason to trash it — and grows without bound. A trash that empties itself destroys content for good without anyone looking, which cannot be undone (ADR-0026 destroys the keys).

The question: who sets a period, what does it remove and when, and what is the state of an installation that has not decided?

## Decision drivers

- A purge is irreversible; nothing may start removing content that nobody decided to remove.
- Deleted content should not be kept forever by default of attention.
- One rule that a person can read off the trash: until when is this kept?
- D6, D10: nothing type-specific; the automatic run acts as the trusted store, people act through sessions.
- The work must be bounded: a trash filled over years must not hold the store for long.
- ADR-0104 already runs a daily clean-up with a setting in `site.wal`; the same shape is known to administrators.

## Considered options

1. No period: the trash is emptied by hand only, as today.
2. A period for the whole installation that administrators set, off until they do; the server removes overdue entries every day.
3. A fixed period of 30 days, on from the start.
4. A period per room, set by the room's administrators.

## Decision outcome

Chosen option: **2, a period for the installation, off until administrators set it**, because it lets the trash empty itself where that is wanted and changes nothing where nobody decided.

- **The setting.** `site.TrashRetention{Automatic, Days}` in `site.wal` (`TrashRetentionSet`). By default the trash keeps everything. A period is 7 to 3650 days (`MinTrashDays`, `MaxTrashDays`): at least a week, so that what is trashed by mistake before a holiday is still there after it.
- **What is overdue.** A trash root — an item the trash started from — whose trash event is older than the period. It is purged with exactly the items trashed with it, as a purge by hand is (ADR-0021). The period counts from the time it was trashed; restoring and trashing again starts it anew. Items of a room that is itself in the trash are not touched: the room is decided upon as a whole (ADR-0069).
- **The run.** Every day at 04:00 server time, an hour after the album's clean-up, while `Automatic` is set, the server purges overdue roots as the actor `trash`, oldest first, at most 500 a run (`Store.EmptyTrash`, `server.EmptyTrash`); the rest follows the next day. Each root is one batch. The audit trail records each run that removed something (`trash.empty`) and each change of the setting (`trash.retention.change`).
- **By hand.** Administrators see how many entries the trash of all rooms holds and how many a period would remove now (`GET /api/trash/retention/preview`), and start a run at once (`POST /api/trash/retention/run`), which uses the period saved — also while it is not automatic. Turning the automatic removal on asks for confirmation.
- **What people see.** Everyone signed in reads the period (`GET /api/trash/retention`). A room's trash says whether items are removed by themselves and, if so, until when each entry is kept.
- **Rights.** Setting the period, the preview and the run are for the installation's administrators. Purging by hand stays with the room's administrators (ADR-0022).
- **Not offered over MCP.**

### Consequences

- **Positive:** deleted content leaves for good after a time that is written down and shown; an installation that never set a period behaves as before; the run is bounded and audited.
- **Negative / trade-offs accepted:** one period for every room; a room with a duty to keep or to delete sooner cannot differ. An overdue item is removed without anyone looking at it again. An item is removed the night after its period ends, not at that minute.
- **Follow-ups / risks to watch:** a restored backup brings trashed items back with their old trash times; the next run removes those overdue. This must be said where restoring is described.

## Pros and cons of the options

### Option 1: by hand only

Strongest form: purging destroys content for good, so a person should decide each time; nothing is ever lost to a rule nobody remembers setting.

- Good: nothing irreversible happens by itself.
- Bad: nobody empties the trash; "deleted" content, personal data included, stays for years. ADR-0021 names a retention period; this option does not provide one.

### Option 2: one period, off by default

Strongest form: the decision to delete for good later is made once, by those who answer for the installation, and applied the same way everywhere.

- Good: nothing changes until decided; simple to explain and to show.
- Bad: one size for all rooms.

### Option 3: a fixed period, on from the start

Strongest form: thirty days is what people know from other systems; a safe default that needs no decision keeps every installation clean, also those whose administrators never look at the settings.

- Good: no installation keeps deleted content forever.
- Bad: an update would begin to destroy content in installations that have used the trash as an archive, without anyone having decided so. Irreversible by default is the wrong side to err on.

### Option 4: a period per room

Strongest form: rooms differ — a room for personnel matters must delete sooner than a project archive — and the room's administrators already purge by hand.

- Good: fits differing duties.
- Bad: many settings to keep and to explain; "until when is this kept" then depends on where one looks. It can be added on top of this decision as an override, as a picture's own rule overrides the album's default (ADR-0104); listed as an open question.

## Links

- answers part of the open question of ADR-0021
- relates to ADR-0022, ADR-0026, ADR-0029, ADR-0069, ADR-0104
