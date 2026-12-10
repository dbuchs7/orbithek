# ADR-0305: Messages found by the search lead into their conversation

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-10
- **Deciders:** Project initiators (the requester asked that the search on the start page also find the content of conversations, 2026-12-10); it landed with dbuchs7/orbithek#522. Accepted on 2026-12-10 at their request, as recorded. The open questions below were not settled with the acceptance; the requester decides them later.
- **Open question:** Should a search by a username keep finding every conversation day that person wrote on, or should conversations answer only to the words of their messages? Should the search results show a reference in a message (ADR-0304) by what it names instead of its text?
- **Question checked:** 2026-12

## Context and problem statement

Direct messages are comments on a child item per day of a conversation, in a room set apart that only the participants read (ADR-0302).
The full-text search scans every readable item with its comments (ADR-0033, ADR-0035), so it already finds a message for the people of its conversation, and for nobody else (D10).
But a hit names the item of the day — a key of the hidden room, the title of a date, the type `conversation` — and leads to that item's page, not to the conversation where the message is read and answered.
To the person searching, the content of their conversations is therefore not findable in any useful way.

How does a message found by the search lead to where it is read, without making the search itself aware of conversations?

## Decision drivers

- The search stays the same for every item (D6): no type- or room-specific scoring, filtering or index.
- Nothing is revealed beyond what the search already returns to the caller (D10): the participants alone find a message.
- A hit leads to the conversation, the day and the message, as a notification of a message does (ADR-0303).
- The search keeps its one route and its paging; the search suggestions, the results page and the command palette show the same.

## Considered options

1. **The hit names its conversation**: `GET /api/search` adds to a hit of the room of direct messages its conversation's ID, the other people and the day; the web UI leads there.
2. **A search route of its own** for conversations, beside `GET /api/search`.
3. **Leave the hit as it is** and make the item page of a conversation day redirect to the conversation.

## Decision outcome

Chosen option: **1**, because it keeps the search one and the same for every item and adds, in the answer only, where a message is read, as the notifications already do (ADR-0303).

- A hit of `GET /api/search` whose item is in the room of direct messages carries `conversation`: the conversation's `id`, its `people` other than the reader by username, and, for a day's messages, the `day` (`hitConversation` in `internal/server`).
  The day item resolves to its conversation with `Store.ConversationOf`; the reader takes part in it, else the search would not have found it.
  A hit of any other room carries no `conversation`.
- The comment the snippet comes from (`comment`) is the message found.
- In the web UI the search suggestions list such hits under **Conversations**, the results page as *Conversation with …* with the day and the snippet *In a message: …*, and the command palette under **Conversations**; each leads to `#/conversations/{id}?day=…&message=…` (`hitConversation` in `assets/conversationparts.js`).
- The conversation view shows that day, marks the message (`conv-found`) and brings it into view.
- Not offered over MCP: conversations are not (ADR-0302).

### Consequences

- **Positive:** the content of one's conversations is found where everything else is found; no search code changes, so ranking, folding (ADR-0265) and the permission check stay as they are.
- **Negative / trade-offs accepted:**
  - The server's answer of the search knows the room of direct messages, as the notifications' does; a further room with a purpose of its own would need the same in the answer.
  - A conversation itself, titled *Conversation*, is found by that word and by the usernames of its people, as every item is by its title and contributors (ADR-0291); its hit opens the conversation on its newest day.
  - The CSV export of the search (`/api/search.csv`) lists such hits as items, without the conversation.
- **Follow-ups / risks to watch:** whether people want a search within one conversation; whether the results page should group several hits of the same conversation.

## Pros and cons of the options

### Option 1: the hit names its conversation

Strongest form: the search already finds the right messages for the right people; only the answer lacks where they are read.

- Good: one route, one ranking, one paging; the same answer serves the suggestions, the results and the palette.
- Bad: the answer of the search depends on a room's purpose.

### Option 2: a search route of its own

Strongest form: conversations are a module of their own, and their search could rank by recency and show messages in their thread.

- Good: the general search stays entirely unaware of conversations.
- Bad: the start page's search would have to ask two routes and merge two rankings that do not compare.
- Bad: messages would still be found by the general search, as items with comments, twice.

### Option 3: redirect the item page

Strongest form: no change to the API at all; whatever links to a day item lands in the conversation.

- Good: the smallest change on the server.
- Bad: the hit still shows a key and a date instead of who the conversation is with.
- Bad: the item page would carry a special case for one room, and the message found would not be marked.

## Links

- relates to ADR-0033, ADR-0035, ADR-0302, ADR-0303, ADR-0304
