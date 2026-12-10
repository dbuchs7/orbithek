# ADR-0289: The requester hears of the decision about a request for a room

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-30
- **Deciders:** Requested on 2026-11-30 by a contributor who asked that the requester be told when an administrator decides about their request for a room; drafted for the maintainer's decision. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the digest's words, which speak of changes on what one watches, should name the kinds of notification it counts
- **Question checked:** 2026-11

## Context and problem statement

ADR-0286 lets anyone signed in ask for a room and an administrator approve or reject it.
It left open whether the requester is told of the decision by a notification, which then existed only for items (ADR-0046).
The requester saw the outcome only in the overview of rooms, under their own requests, and an approval reached their change feed through the role granted (ADR-0121), which few read.

The notifications are derived from the event log: the bell lists what others changed on what one watches, the comments that name one, the restrictions governance set, and the answer to one's own request to read a protected passage (ADR-0088).
Every one of them names an item; an event without an item was left out.
The decision about a request for a room names no item.

How does the requester hear of the decision, in the product and outside it, without a new store of messages and without telling anyone else?

## Decision drivers

- **The requester has an account:** unlike an account request (ADR-0061), the person to tell can sign in and has the product's own ways of being told.
- **One way of being told:** what the bell lists also reaches a person's channels through the digest (ADR-0064); a second path would tell twice.
- **Derived, not stored (ADR-0046, ADR-0008):** notifications follow from the log, alike live and on replay; no event is added.
- **Unreadable is non-existent (D10):** only the requester hears of their request; nobody else, not even the other administrators.
- **Who decided stays with the administrators:** the requester's list of requests does not name who decided (ADR-0286); the notification does not either.

## Considered options

1. **A notification of the requester, derived from the decision's event; the digest carries it to their channels.**
2. **A message sent at once over the requester's channels**, as the approval of an account request is mailed (ADR-0061, ADR-0064).
3. **Nothing new:** the overview of rooms and the change feed tell enough.

## Decision outcome

Chosen option: **1**, because it tells the requester where they look for what happened to them, reaches their mail, Slack or Teams through the digest they chose, and needs neither a new event nor a second way of delivery.

- **What is told:** `SpaceRequestApproved` and `SpaceRequestRejected` become a notification of the request's requester, unless they decided themselves.
  Withdrawing is the requester's own act, or the end of their account, and is not told.
- **What it says:** the kind, the room created (key and name) for an approval, or the key and name asked for for a rejection.
  It names no item and no actor: the bell says "The administration approved your request for the room DOCS Docs", linking the room, or "… rejected …", linking the overview of rooms, where the reason stands.
- **Where:** in `Session.Notifications` and `Session.Unread` (`spaceRequestAlert` in `internal/item/spacerequests.go`), before events without an item are left out; so the bell, its unread count, the notifications page, the side card of the daily note and the digest carry it.
  The list's filter counts it among the changes.
- **Format:** no event and no field is added; the persisted format is unchanged.

### Consequences

- **Positive:** the requester learns of the decision without looking, in the product and over their channels.
- **Positive:** nothing new is stored; replaying the log tells the same.
- **Negative / trade-offs accepted:** the digest's words speak of changes on what one watches, as they already do for mentions and governance's restrictions; a decision is counted among them (open question).
- **Negative / trade-offs accepted:** a requester without a channel hears of the decision only when they next open the product, as of every notification.
- **Follow-ups / risks to watch:** telling administrators of a new request is decided by ADR-0290.

## Pros and cons of the options

### Option 2: a message sent at once

Strongest form: the requester hears of the decision within seconds, in their mail, without waiting for the digest's round; it is how an approved account request is told, and the texts exist in both languages.

- Good: immediate, and independent of whether the requester opens the product.
- Bad: it tells over a second path what the digest tells anyway, so a person with a channel hears it twice; and nothing is shown in the bell, where the product tells everything else.
- Bad: an account request is mailed because its requester has no account yet; this requester has one.

### Option 3: nothing new

Strongest form: the overview of rooms already shows each request's state and the reason, and the change feed carries the role granted; nothing to build.

- Good: no change.
- Bad: the requester has to come back and look; a rejection reaches no feed at all.

## Links

- answers the second open question of [ADR-0286](0286-room-requests.md)
- relates to [ADR-0046](0046-watching-and-notifications-from-the-log.md) (notifications), [ADR-0064](0064-message-delivery-and-password-reset.md) (digest), [ADR-0088](0088-protected-passages-of-a-body.md) (the answer to one's own request), [ADR-0121](0121-a-change-feed-own-roles-and-watching-with-read-tokens.md) (change feed)
