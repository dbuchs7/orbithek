# ADR-0303: Conversations are read and unread per person, and their messages reach the bell

- **Status:** Proposed
- **Implementation:** Not started
- **Date:** 2026-12-10
- **Deciders:** Project initiators (the requester found that a new message showed nowhere, neither on the tile *Conversations* nor in the bell, and asked for read and unread conversations, 2026-12-10)
- **Open question:** Should reading the bell's list mark the messages in it read in their conversations too? Should a busy conversation be told in the bell once instead of message by message?
- **Question checked:** 2026-12

## Context and problem statement

Direct messages are comments on a day item of a conversation, and every participant watches the conversation and its days (ADR-0302).
The bell therefore already listed every message, but as a change of an item named like `DM-2 2026-12-10`, leading to the generic item view; the opening of each day was told as a new item below the conversation; and the count in the header was only read again when the page changed.
The view of conversations marked a conversation that changed while it was open, in the browser's memory alone, so a reload, another tab or the start page knew nothing of it.
ADR-0302 left "unread counts kept on the server" as a follow-up.

Where is it kept how far a person has read a conversation, how is a message told in the bell, and how does the page learn of a new one without being reloaded?

## Decision drivers

- One source of truth: what is unread follows from the log and a mark per person, as the notifications do (ADR-0046).
- The mark is the person's own and reveals nothing to anyone else (D10).
- A message read in its conversation is not told again as unread, in the bell or in the digest (ADR-0064).
- No second stream per page: streams are bounded per person (`Budgets.ConversationStreamsPerPerson`).
- No new item event kind, no codec version: the item log stays as it is.

## Considered options

1. **A mark per person and conversation in the accounts journal**, unread counted from the events that added the messages.
2. **A mark as an event of the item store**, beside `Watched`.
3. **Unread kept in the browser only**, as before.

## Decision outcome

Chosen option: **1**, because it follows the mark of the notifications (`NotificationsSeen`), keeps the person's reading out of the item log and needs nothing but the log to count from.

### The mark

- `ConversationRead` in the accounts journal names the user, the conversation by its ID (`conversation`) and the item event up to which it is read (`seen`); unlike `NotificationsSeen` it moves either way (`Accounts.SetConversationRead`, `Accounts.ConversationsRead`), one record per change.
- A message is unread to a participant when someone else wrote it, it is not deleted and the event that added it comes after their mark; a conversation without a mark is unread from its first message (`Session.ReadConversations`, `Session.reading`).
- *Read* sets the mark to the newest message's event; *unread* sets it just before the newest message by someone else, as a mail is marked unread (`Session.ConversationReadMark`).
- Where nobody else wrote, *unread* keeps the mark at the newest message and sets `unread` on the record: the conversation is kept unread by hand, counted among the conversations with unread messages but with no message counted, shown bold and told as `markedUnread`, until it is read again; it tells nothing in the bell, since no message is news there.
  A conversation without any message is still refused.
  The requester found the refusal surprising, as a mail of one's own can be marked unread too (2026-12-10).
- Only a participant marks a conversation; for anyone else it does not exist (D10).

### The bell

- In the room of direct messages only a message is told: the opening of a conversation or of a day is not news to its people (`Session.scan`).
- A notification of a message names its conversation (`Notification.Conversation`), and the API adds its other people (`conversation` of `GET /api/notifications`), so the bell says who wrote and leads to `#/conversations/<id>`.
- A notification counts as seen up to the mark of the notifications or, for a message, up to the mark of its conversation (`Session.IsSeen`); the unread count, the filter *unread* and the digest use the same rule.
- Reading the bell's list does not mark conversations read; the two marks answer different questions (open question).
- The conversation and its days are no longer listed among what one watches (`GET /api/me/watches`): their watches bring messages to the bell, and they are read in the view of conversations.

### API

- `GET /api/conversations` and `GET /api/conversations/{id}` carry `unread` per conversation, and `markedUnread` while it is kept unread by hand.
- `PUT /api/conversations/{id}/read` marks read, `DELETE /api/conversations/{id}/read` marks unread; both answer `unread` and `markedUnread`.
- `GET /api/conversations/unread` counts the conversations with unread messages or kept unread by hand (`conversations`) and those messages (`messages`).
- Not offered over MCP, as direct messages are not.

### Web UI

- Each page keeps one stream of `GET /api/conversations/live` while someone is signed in and passes each change on as the window event `orbithek:conversation`; the view of conversations no longer opens a stream of its own.
  On a change the bell counts again, live.
- The tile *Conversations* on the start page says how many messages are new; the module *Conversations* behind the nine dots shows how many conversations hold unread messages.
- The list of conversations shows each one's unread messages, bold also while it is kept unread by hand, and offers *Read* or *Unread* beside it; the open conversation is marked read while the page is in view, also when a message arrives in it, and offers *Mark as unread*, which returns to the list.

### Consequences

- **Positive:** read and unread survive a reload and hold across devices; the bell tells messages as messages and stops counting what was read; one stream per page instead of one per view.
- **Negative / trade-offs accepted:**
  - Counting unread reads the events of a conversation's days; bounded by the days the retention rules keep, and listing conversations already scans the items (ADR-0302).
  - A mark of a removed conversation stays in the accounts journal: a few bytes per conversation, never shown.
  - Marking read is a fsynced record of the accounts journal each time a message arrives in an open conversation.
  - The bell and the conversation keep two marks: one who reads the bell's list still finds the conversation unread.
- **Follow-ups / risks to watch:** a notification per conversation instead of per message for busy conversations; a desktop notification of the browser for a new message.

## Pros and cons of the options

### Option 1: a mark per person and conversation in the accounts journal

Strongest form: the accounts already keep a person's reading of the notifications; a second mark of the same kind is the smallest change.

- Good: no new item event, no codec version; the item log holds no one's reading.
- Good: one record per change, read back on start like every account setting.
- Bad: the server reads two journals to answer, as it does for the notifications already.

### Option 2: a mark as an event of the item store

Strongest form: watches are events of the item store (ADR-0046), and the mark belongs to the same item; it would be read together with the log under one lock.

- Good: one journal to read.
- Bad: a new event kind and codec version, and every reading of a conversation grows the item log every participant's replay must read.
- Bad: the item log would keep who read what when, which is more than the product needs to keep.

### Option 3: unread kept in the browser only

Strongest form: nothing is stored, so nothing can leak or grow; the browser knows what it has shown.

- Good: no server change.
- Bad: lost on reload, unknown to another tab, device or the start page — the problem the requester reported.

## Links

- extends ADR-0302 (direct messages; its follow-up of unread counts on the server)
- relates to ADR-0046 (watching and notifications), ADR-0064 (the digest), ADR-0112 (the bell)
