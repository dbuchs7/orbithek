# ADR-0286: People ask an administrator for a room

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-11-30
- **Deciders:** Requested on 2026-11-30 by a contributor who asked how a user without administration rights gets a room, and whether such a user can ask an administrator for one. Accepted on 2026-11-30 at their request, with option 1 as recorded; the open questions below were not settled with the acceptance.
- **Open question:** whether others than the installation's administrators — a named group, or the administrators of an existing room — may decide requests; and whether the one who asked should be told of the decision by a notification, which today exists only for items (ADR-0046)
- **Question checked:** 2026-11

## Context and problem statement

Only the installation's administrators create a room.
`POST /api/spaces` checks the system role `admin` (`itemHandlers.isAdmin`) and otherwise answers 403 "administrators only";
a room's own administrators (`space-admin`) manage their room but cannot create another (ADR-0022).
The manual tells people who lack a function to turn to the administration.

The product offers two kinds of request today:
an account request at the sign-in page (ADR-0061),
and a request to read protected content, which becomes a task for the page's owner (ADR-0161, ADR-0162).
There is no way to ask for a room.
People who need one reach an administrator by mail or chat;
the administrator then types key and name from that message, and grants the roles that were asked for.
Nothing in the product records who asked, why, or what became of it.

How does someone without the right to create rooms ask for one, and how does an administrator answer, so that asking is not having, and an approved request yields a room its requester can use at once?

## Decision drivers

- **Asking is not having:** no room comes into being without an administrator, as no account does (ADR-0013, ADR-0061).
- **The installation decides** whether it takes room requests at all; one that does not want them sees no change.
- **Unreadable is non-existent (D10):** a person learns nothing about rooms they hold no role in, not even that a key is taken.
- **One batch, one outcome:** an approval creates the room and the requester's role together, or neither (ADR-0008, ADR-0025).
- **Bounded:** what waits for a decision is bounded and named in one place (ADR-0015).
- **Rooms are system objects:** D1 exempts them from the item model; a request about a room need not be content.
- **Nobody retypes:** what the requester wrote — key, name, purpose — is what the administrator approves, changed only where they choose.

## Considered options

1. **Requests are events of the item journal, decided in Administration; approving creates the room and makes the requester its administrator in one batch.**
2. **A task item per request in a room the administrators choose**, made by the server on the requester's behalf, as the access request of ADR-0162.
3. **Self-service: a system role, or a site setting, that lets an account create rooms itself**, without a request.
4. **Keep asking outside the product.**

## Decision outcome

Chosen option: **1**, because it is the only option that records each request and its outcome, lets an approval create a usable room in one step, and needs neither a room to hold the requests nor a new right to create rooms.

### Opt in

- Administrators allow room requests under Administration → Account requests, beside account requests: `site.Access` gains `SpaceRequests`, in JSON `spaceRequests`, keeping the word space as the API does (ADR-0118) (`AccessSet` in `site.wal`, audited as `access.change`).
- While they are not allowed, the UI offers nothing and the request routes answer 403.

### The request

- Any signed-in account may ask, also one that holds no role in any room yet; an approved account request (ADR-0061) is the common case.
- A request holds a proposed key, a name and a purpose of at most 500 characters (the bound of an account request's note, `auth.MaxReasonLength`).
- The key is checked only for its form (`spaceKeyRE`), never against existing rooms:
  a refusal for a taken key would tell the requester that a room they cannot see exists (D10), and keys of deleted rooms are not used again (ADR-0069).
  The administrator chooses the final key at approval.
- **Bounds:** an account has at most `SpaceRequestsPerAccount` requests waiting (3); the installation at most `SpaceRequests` (100), both in `internal/budget`.
  Beyond them a request is refused with 429 and 503 respectively, and nothing is recorded.
- The requester may withdraw a waiting request.

### The journal

- Room requests are events of the item journal, because rooms are (`SpaceCreated`, `RoleGranted`) and an approval must write all three in one batch:
  `SpaceRequested` (ID, key, name, purpose, requester as actor), `SpaceRequestApproved` (request ID, final key and name, role), `SpaceRequestRejected` (request ID, reason) and `SpaceRequestWithdrawn` (request ID).
- The waiting requests are state folded from these events, alike live and on replay; folding them has no side effect.
- New event kinds change the persisted format: **the codec version rises** (ADR-0025), and earlier versions are still read.
- The purpose and a rejection's reason are kept in the journal as written, as an account request's note is (ADR-0061); they are not item content and are not sealed with an item key (ADR-0026).

### The decision

- The installation's administrators decide.
  They see the waiting requests under Administration → Rooms, the oldest first, and their number as the dot on their account button, beside the waiting account requests.
- **Approve** shows the proposed key and name, which the administrator may change, and the role the requester receives, `space-admin` unless chosen otherwise.
  One batch records `SpaceRequestApproved`, `SpaceCreated` and `RoleGranted`; a taken or invalid key refuses the whole batch with the reason, and the request keeps waiting.
- **Reject** takes an optional reason of at most 500 characters, shown to the requester.
- Every step is audited: `space.request`, `space.approve`, `space.reject`, `space.withdraw`, and the role given at approval as `role.grant`.

### The requester

- The room overview offers **Ask for a room** where requests are allowed;
  below the rooms, the requester's own requests are listed with their state: waiting, approved (with a link to the room), rejected (with the reason), withdrawn.
- An approved room appears among the requester's rooms at once, since they hold a role in it.
- The requester sees only their own requests; others' requests, and the reasons of others' rejections, are shown to administrators only.

### The interface

The shape proposed for the routes, which keep the word `space` (ADR-0118):

- `POST /api/space-requests` — ask (signed in, while allowed);
- `GET /api/space-requests` — one's own requests, or every waiting one for administrators;
- `POST /api/space-requests/{id}/approve`, `POST /api/space-requests/{id}/reject` — administrators;
- `DELETE /api/space-requests/{id}` — withdraw one's own waiting request.

Each route names its request and response types (ADR-0011, ADR-0282).
MCP offers asking and listing one's own requests (`request_space`, `list_space_requests`), acting as its caller (ADR-0012); deciding is not offered over MCP.

### Consequences

- **Positive:** a person without rights gets a room through the product, and the request, its purpose and its outcome are recorded and audited.
- **Positive:** the requester becomes the room's administrator in the same step and grants the roles their team needs themselves; the installation's administrators decide only whether the room should exist.
- **Positive:** an installation that does not allow requests sees no change.
- **Negative / trade-offs accepted:** the requester cannot know whether their proposed key is free; the administrator may change it, and the approved room shows the key it got.
- **Negative / trade-offs accepted:** there is no conversation on a request.
  A question goes outside the product, or the request is rejected with the question as its reason and asked again.
- **Negative / trade-offs accepted:** the journal keeps every request's purpose and reason, as it keeps every event; purging is the retention tooling's concern.
- **Negative / trade-offs accepted:** a format change (codec version) for a function some installations leave switched off.
- **Follow-ups / risks to watch:** a notification of the decision (open question); others who may decide (open question); delivery of the dot's news over a contact channel, decided with message delivery as for account requests (ADR-0061).

## Pros and cons of the options

### Option 2: a task item per request

Strongest form: a request is work, and the product already has everything work needs.
As in ADR-0162, the server makes a task on the requester's behalf, assigned to an administrator, restricted to those it concerns;
it can be discussed in comments, planned, put on a board and found with the other open work, and nothing new has to be built to list or decide requests.

- Good: questions and answers live on the request.
- Bad: the task needs a room, and the common requester holds no role in any; an administrator must configure a room for requests before the first can be made, and a server-made item in a room the requester cannot read is a new kind of trusted write on their behalf.
- Bad: approving must create a room, which no workflow transition does (D3): a transition would gain a side effect outside its item, or the task and the room would be decided separately and could drift apart.
- Bad: it makes a request about a system object into content, which D1 does not ask for.

### Option 3: self-service

Strongest form: nobody waits and nobody decides.
A system role `room-creator`, or a site setting "every account may create rooms", is one check in `createSpace`; the requester becomes the room's administrator, and an installation of trusted people loses nothing.

- Good: the simplest to build and to use.
- Bad: no decision is taken per room; rooms accumulate, keys are taken without anyone deciding, and nothing records why a room exists.
- Bad: it answers a different question: the request was for asking an administrator.
  It does not exclude a later role for installations that want it, which would be its own decision.

### Option 4: keep asking outside the product

Strongest form: nothing to build, secure or bound; mail and chat already reach administrators, and rooms are created rarely.

- Good: no change at all.
- Bad: no record of who asked and why; the administrator retypes key and name and grants roles by hand; the requester cannot see where their request stands.

## Links

- relates to [ADR-0013](0013-authentication-and-security-boundary.md), [ADR-0022](0022-permission-model.md) (who creates rooms)
- follows the pattern of [ADR-0061](0061-account-requests-and-message-channels-on-accounts.md) (account requests)
- considers and does not follow [ADR-0162](0162-an-access-request-becomes-a-task-for-the-pages-owner.md) (a request as a task)
- relates to [ADR-0015](0015-resource-budgets-and-paged-listings.md) (budgets), [ADR-0025](0025-event-log-file-and-in-memory-state.md) (persisted format), [ADR-0029](0029-persisted-security-audit-trail.md) (audit trail), [ADR-0069](0069-deleting-a-space-in-two-steps.md) (keys not used again), [ADR-0118](0118-spaces-are-called-rooms.md) (the word)
