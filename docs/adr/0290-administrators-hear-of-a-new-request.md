# ADR-0290: Administrators hear of a new request for a room

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-30
- **Deciders:** Requested on 2026-11-30 by a contributor who asked that the administration be told when someone asks for a room; drafted for the maintainer's decision. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether a request decided by another administrator should still count as unread for the others
- **Question checked:** 2026-11

## Context and problem statement

ADR-0286 lets anyone signed in ask an administrator for a room; the installation's administrators decide.
They saw a waiting request only as the dot on their account button and in the table under Administration → Rooms, that is, only when they opened the product and looked.
ADR-0289 tells the requester of the decision through the notifications and the digest, and left open whether administrators are told of a new request.

An account request is told to every administrator at once over their channels (ADR-0061, ADR-0064), because the requester has no account and nothing in the product records the request as work.
A request for a room comes from someone who has an account, and it is an event of the item journal from which notifications can be derived as ADR-0289 does.

How do the administrators hear of a new request for a room, in the product and outside it, without telling anyone else?

## Decision drivers

- **The deciders hear of what waits for them:** a request should not wait unseen until an administrator happens to open the administration.
- **One way of being told (ADR-0289):** what the bell lists also reaches a person's channels through the digest; a second path would tell twice.
- **Derived, not stored (ADR-0046):** no event or field is added; replay tells the same.
- **Only the deciders (D10):** a request is shown to administrators only (ADR-0286); the notification too.

## Considered options

1. **A notification of every administrator, derived from `SpaceRequested`; the digest carries it to their channels.**
2. **A message sent at once to every administrator over their channels**, as an account request is told (ADR-0061).
3. **Nothing new:** the dot on the account button and the table in the administration tell enough.

## Decision outcome

Chosen option: **1**, for the reasons of ADR-0289: it tells the administrators where the product tells them everything else, reaches their channels through the digest they chose, and adds no event and no second way of delivery.

- **Who is told:** whoever holds the system role `admin` when the notifications are read, except the requester; not one whose account was made after the request (`Session.Since`), as a mention written before an account existed does not count for it (ADR-0262).
- **What it says:** the requester as actor, the proposed key and the name: "carla asked for a room: DOCS Documentation", linking the administration, where it is decided.
- **Where:** in `spaceRequestAlert` beside the decision of ADR-0289, so the bell, its unread count, the notifications page (counted among *Changes*), the side card of the daily note and the digest carry it.
- **Format:** unchanged.

### Consequences

- **Positive:** a request reaches its deciders without their looking, in the product and over their channels.
- **Positive:** nothing new is stored.
- **Negative / trade-offs accepted:** a request one administrator decided still counts as unread for the others until they look (open question); the dot and the table show only what still waits.
- **Negative / trade-offs accepted:** the digest's words speak of changes on what one watches, as ADR-0289 notes for the decision.

## Pros and cons of the options

### Option 2: a message sent at once

Strongest form: it is exactly how an account request reaches the administrators, within seconds and in their own words; the texts and the sending already exist (`Messenger.tellAdmins`).

- Good: immediate; consistent with account requests.
- Bad: an administrator with a channel would hear of the request twice, once at once and once in the digest, as soon as the request is a notification; without it, the bell would show nothing.
- Bad: an account request is told this way because nothing in the product can hold it as a notification; a request for a room can.

### Option 3: nothing new

Strongest form: the dot on the account button already says that something waits, and rooms are asked for rarely.

- Good: no change.
- Bad: the dot is seen only by an administrator who opens the product; a request may wait for days.

## Links

- follows [ADR-0289](0289-the-requester-hears-of-the-decision.md) (the requester hears of the decision) and answers its follow-up on telling administrators
- relates to [ADR-0286](0286-room-requests.md) (requests for a room), [ADR-0061](0061-account-requests-and-message-channels-on-accounts.md) (account requests told at once), [ADR-0046](0046-watching-and-notifications-from-the-log.md) (notifications), [ADR-0064](0064-message-delivery-and-password-reset.md) (digest)
