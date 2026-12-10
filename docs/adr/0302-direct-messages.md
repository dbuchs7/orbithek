# ADR-0302: Direct messages between people, read by their participants alone

- **Status:** Proposed
- **Implementation:** Not started
- **Date:** 2026-12-10
- **Deciders:** Project initiators (the requester asked for direct messages between people without a room, readable by nobody but the participants, with an inspection that is recorded and with retention rules, 2026-12-10)
- **Open question:** Are the participants told that their conversation was inspected, after the fact or never? Should a conversation with a changing set of people, and the history newcomers see, be possible? Do retention rules need a legal hold beyond the inspector's hold?
- **Question checked:** 2026-12

## Context and problem statement

People want to write to each other directly, one to one or in a small group, without a room that someone has to create and administer.
Every item belongs to a room, and a room's administrators and the installation's administrators read everything in it, restricted items included (ADR-0022).
Messages people take for private would therefore be readable by every administrator, without anyone noticing.
At the same time an organisation of about 1500 people needs a way to read a conversation in an investigation or after its people have left, and needs messages not to be kept for ever.

What is a direct message, who reads it, how is an exceptional reading made accountable, and how long is it kept?

## Decision drivers

- One model for content (D1): messages get search, mentions, notifications and erasure without a second store.
- Only the participants read a conversation in the ordinary course: administrators included.
- An exceptional reading is possible, needs a reason and is recorded where it cannot be removed quietly.
- Messages can be erased for good after a period, also from the event log (ADR-0026).
- The cost of a message stays bounded however long a conversation runs: a measurement showed that adding a comment slows with the number of comments on the same item (about 10 ms at 20,000 comments, against below 1 ms at a few hundred).
- No invariant is broken; access only narrows below the room (D9).

## Considered options

1. **A hidden room of direct messages**, conversations as items restricted to their participants, administrators bound by the restriction there, an inspection role with a recorded reason, and retention by purging a day's item.
2. **A room per conversation**, with its participants as members.
3. **A journal of its own outside the items**, as personal notes are kept (ADR-0107).
4. **Items without a room**, access by a list of participants instead of a room role.

## Decision outcome

Chosen option: **1**, because it keeps messages items with everything items have, binds administrators by a narrow, explicit exception confined to one room, and makes the exceptional reading accountable instead of silent.

### The room

- A room whose purpose is `conversations` (`SpaceCreated` with the field `purpose`, codec version 78) holds every conversation.
  It is made, with the key `DM` or the first free `DM2`, `DM3`, …, in the batch that opens the installation's first conversation, by the actor `conversations`.
- It is in nobody's list of rooms, choice of a room or room key lookup (`Session.Spaces`, `Session.knows`).
- Everyone signed in is an editor there and **nobody is a room administrator, the installation's administrators included** (`Store.spaceRole`).
  This is the exception to ADR-0022's rule that room administrators are not bound by restrictions; it holds in this room only.
- No generic command changes an item of the room (`Store.canEdit` is false there) and nothing is created there but through the commands below (`Session.canCreateIn`).
  Participants, title and place of a conversation stay as opened: no participant removes another.
- The rule that sensitive data restricts an item to its author (ADR-0040) and the data protection hold (ADR-0058) do not act in the room: a conversation is restricted to its participants already, and either would shut a participant out.

### Conversations and messages

- A conversation is an item of the ready-made type `conversation` (a date field `date`, no body), at the top of the room, restricted read and edit to its participants and watched by each of them, all in the batch that opens it (`Session.OpenConversation`).
  The type is defined in the same batch when the installation has none, as the daily note defines its type (ADR-0205), but as a type of the room alone (ADR-0201), so no other room offers it for new items.
- A set of people has one conversation: opening it again returns it; the single writer makes two requests at once open one.
  Two to 20 people (`MaxConversationParticipants`); people, not groups; each must have an account (ADR-0256).
- A message is a comment (ADR-0035) on a child item of the conversation for the day it is written, made in the batch of the day's first message and watched by every participant (`Session.Say`).
  The restriction is inherited from the conversation.
  A message has at most 4000 characters.
- Only participants read a conversation, its days and its messages; for everyone else, administrators included, they do not exist (D10).
  Search finds messages for the participants only.
- The author alone changes or deletes a message (`Session.EditMessage`, `Session.DeleteMessage`); a deleted message keeps its place without its text.
- Each participant gives each of a fixed set of reactions to a message at most once and takes it back (`Session.React`, `MessageReactionAdded`, `MessageReactionRemoved`, the event's field `reaction`); reactions are in neither the change feed nor the history and go with the day when it is purged.
- `GET /api/conversations/live` is a stream of server-sent events: after every write, `server.ConversationHub` reads which conversations changed and tells each participant's stream the conversation's ID, never a message; the client reads the conversation again through the ordinary routes, so the stream discloses nothing the routes would not.
  Streams are bounded per installation and per person (`Budgets.ConversationStreams`, `Budgets.ConversationStreamsPerPerson`).

### Inspection

- The system role `inspection` (`RoleInspection`), granted by administrators like `erasure`, may:
  - list the conversations a person takes part in, without messages, with a reason (`Session.FindConversationsOf`);
  - read a conversation and every message it still holds, with a reason (`Session.InspectConversation`);
  - keep a conversation from the retention rules with a reason, and release it (`Session.HoldConversation`, `Session.ReleaseConversation`).
- Each search and each reading is recorded with its reason as `ConversationInspected` in the event log, before anything is answered, and in the audit trail (`conversation.search`, `conversation.inspect`), whose hash chain witnesses it (ADR-0123).
  Holds are `ConversationHeld` and `ConversationReleased` (`conversation.hold`, `conversation.release`).
- These events are in neither the participants' change feed nor the item's history.
- An inspector reads a conversation only through an inspection, never through the item routes.

### Retention

- Administrators set `site.ConversationRetention{Days, OrphanDays}` (`ConversationRetentionSet` in `site.wal`); 0 keeps everything of its kind, a period is 7 to 3650 days; by default nothing is removed.
- **Days:** a day of a conversation older than `Days` days is removed for good.
- **Orphans:** a whole conversation is removed once none of its people has an account any more and its newest message, or its opening, is older than `OrphanDays` days.
- A held conversation is not touched; nor is what an item outside it references (D8).
- Each removal is one batch that trashes and purges the day or the conversation, so its key is destroyed and its messages cannot be read from the log either (ADR-0026).
- The server runs the rule every day at 05:00 server time, an hour after the trash, at most 500 entries a run, as the actor `conversations`; the audit trail records each run that removed something (`conversation.expire`) and each change of the rule (`conversation.retention.change`).
  Administrators preview what the rule removes now and start a run.

### API

- `GET` and `POST /api/conversations`, `GET /api/conversations/{id}`, `GET` and `POST /api/conversations/{id}/messages`.
- `PUT` and `DELETE /api/conversations/{id}/messages/{message}`, `PUT` and `DELETE .../reactions/{reaction}`, `GET /api/conversations/reactions`, `GET /api/conversations/live`.
  `{reaction}` is a reaction's ASCII name (`thumbsup`, `heart`, `laughing`, `surprised`, `sad`, `party`, `check`, `eyes`), which `GET /api/conversations/reactions` lists as `names` beside the emoji, so an emoji is never altered on its way through a URL; the emoji itself is still taken, without regard to variation selectors, percent-encoded once more, or with its UTF-8 bytes read as Latin-1.
- `GET /api/conversations/people?q=` finds accounts by part of their username for everyone signed in, since writing to someone needs no role in a room; it names usernames only, as `/api/users/names` does, and leaves out suspended accounts.
- `POST /api/conversations/search`, `POST /api/conversations/{id}/inspection`, `PUT` and `DELETE /api/conversations/{id}/hold` (inspection).
- `GET` and `PUT /api/conversations/retention`, `GET /api/conversations/retention/preview`, `POST /api/conversations/retention/run`.
- `/api/me` carries `inspection`; `PUT /api/system-roles/inspection/{principal}` grants the role.
- Not offered over MCP.

### Web UI

- The tile *Conversations* behind the nine dots and on the start page leads to `#/conversations`: one's conversations, the most recently active first, a form that finds people and opens the conversation with them, and the open conversation a day at a time with a field to write in (Enter sends).
  One's own messages offer *Edit* and *Delete*; every message offers the reactions.
  While the view is open it follows the stream; a changed conversation that is not open is marked in the list.
- `#/inspection`, offered to holders of `inspection` only, asks for the reason first and keeps it for every search and reading; it lists a person's conversations, reads one, holds and releases it.
- The administration grants `inspection` beside `admin` and `erasure`, and its section *Direct messages* sets the retention rules, previews them and runs them.

### Consequences

- **Positive:** messages are items, so search, mentions, notifications, codec round trip and erasure hold for them at once; the exception to ADR-0022 is confined to one room and stated in one function; an exceptional reading leaves a trace in two places; retention erases for real, day by day, which bounds both the cost of a message and what a leaked backup reveals.
- **Negative / trade-offs accepted:**
  - Whoever holds the data directory and the keys reads every message: the protection is against reading through the product, not against the operator. End-to-end encryption would give that up only together with search, notifications and turning a message into an item.
  - Threads are not offered: the generic comment routes refuse items of the room, and a message has no replies of its own.
  - Every signed-in person can find every other person's username to write to them; an installation that must hide who exists from whom cannot offer direct messages as they are.
  - Finding a set of people's conversation and listing one's conversations scan the items; acceptable at the size measured, an index when it shows.
  - A deleted message's text stays in the encrypted log until its day is purged: the key is per day, not per message.
  - Each message is a fsynced command, like every other change (ADR-0025).
- **Follow-ups / risks to watch:** unread counts kept on the server, so a conversation is marked unread also after reloading; conversations of rooms (channels) on the same days-as-items model; notification volume of busy conversations; snapshots of the log once startup time grows with messages (ADR-0025).

## Pros and cons of the options

### Option 1: a hidden room of direct messages

Strongest form: the item model already does almost everything a conversation needs; one room with one exception keeps the rest of the permission model untouched.

- Good: no new store, no new key handling; every cross-cutting capability works (D6).
- Good: the exception to ADR-0022 is narrow and testable.
- Bad: the room must be kept out of every listing of rooms, and every new listing must remember it.

### Option 2: a room per conversation

Strongest form: a room's members are exactly the people who read it, so no exception to the permission model is needed at all.

- Good: rights are the room's, no special code in the read check.
- Bad: tens of thousands of rooms for 1500 people; rooms are not made for that and appear in every listing.
- Bad: administrators still read every room (ADR-0022), so the requirement is not met.

### Option 3: a journal of its own outside the items

Strongest form: personal notes already show that content read by its owners alone, administrators included, can be kept apart from the items (ADR-0107).

- Good: true privacy against every role of the product.
- Bad: search, mentions, notifications, history and turning a message into an item would all be built a second time.
- Bad: notes are sealed with their item's key; a message has no item, so it would need key handling of its own.
- Bad: it stands against D1, and the requester wants conversations to become knowledge.

### Option 4: items without a room

Strongest form: a conversation belongs to its people, not to a room; access by a list of participants says exactly that.

- Good: the most faithful model of a direct message.
- Bad: it replaces D9 for some items and touches every permission check; the largest change for the least gain over option 1.

## Links

- relates to ADR-0022 (permission model; the exception to its rule for room administrators)
- relates to ADR-0026 (erasure by destroying the key)
- relates to ADR-0035 (comments), ADR-0046 (watching and notifications)
- relates to ADR-0078 (restrictions), ADR-0205 (the daily note, whose pattern opening follows)
- relates to ADR-0270 (the trash's retention, whose run this follows)
- extended by ADR-0303 (read and unread per person, messages in the bell)
