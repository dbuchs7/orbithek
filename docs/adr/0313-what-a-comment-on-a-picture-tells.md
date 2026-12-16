# ADR-0313: The album's cards count the open comments of a picture, and a comment on a picture tells whom every comment tells

- **Status:** Proposed
- **Implementation:** Partial
- **Date:** 2026-12-15
- **Deciders:** Project initiators. Request of 2026-12-15 that the album shows which pictures were commented on, and to consider what a comment on a picture sets off, in particular one that names someone with @. The choices below were proposed with the implementation and are open to the requester's decision. On 2026-12-16 the requester decided to keep option B.1: neither commenting nor uploading makes anyone watch an item or be told.
- **Open question:** whether a notification of a comment on a picture should open the picture in the album's viewer instead of the item's page.
- **Question checked:** 2026-12

## Context and problem statement

ADR-0306 lets people comment on a picture of the album, on the whole picture or on an area of it.
The threads are read only in the album's viewer, in the presenter's window and on the item's page.
In the album's grid nothing shows that a picture has comments, so a comment is found only by opening each picture.
ADR-0308 proposed a count of open comments on the album's cards (its option 3.1) but left open what the count costs on a large album.

The requester also asked what such a comment sets off: whether someone named with "@name" in a comment on a picture is told, and whether anyone else, such as the picture's owner, should be.

Two questions follow.
How does the album show that a picture has comments, at a cost that does not grow with the album?
Whom does a comment on a picture tell?

## Decision drivers

- Notifications are type-agnostic (D6) and read from the event log (ADR-0046); a comment on a picture is a comment of its item (ADR-0035).
- A count must honour what the caller may read: comments on a file of a protected block stay with its readers (ADR-0210).
- The album's listing is paged; what a card shows must not make a page noticeably slower.
- People named in a comment learn of it where they learn of every mention: in the notifications (ADR-0084).
- Behaviour that is the same for every comment should not differ for comments on pictures.

## Considered options

### A. The count

1. **Count the open threads of each stack on the page listed**, in `GET /api/album`, and show the number on the card as a small badge.
2. **Count every picture of the album** while the stacks are gathered and sorted.
3. **Count in the browser**, by reading the comments of every item the page shows.

### B. Whom a comment on a picture tells

1. **Whom every comment tells:** the people it names with "@name" who may read it, and those who watch the item — its creator among them, since a creator watches what they create (ADR-0046); the comment boxes of the viewer and the presenter's window suggest people while "@name" is typed, as the comments of an item do.
2. **Also the uploader of the picture**, whether or not they watch the item.
3. **Also everyone who wrote in the thread**, for a reply.

## Decision outcome

Chosen options: **A.1** and **B.1**.

### The count (A.1)

- `GET /api/album` answers, for each stack of the page it lists, `openComments`: the number of threads on the stack's first version whose first comment is neither deleted nor resolved, without the threads on a file of a protected block the caller may not have (`Session.OpenPictureComments`); absent when it is none.
- Only the stacks of the page are counted, at most `albumLimit` per request, each by one pass over its item's comments; the cost of a page grows with the comments of its items, not with the album, which settles the open question of ADR-0308 on the count.
- A card shows the number as a speech bubble with the number at the foot of its picture, absent when it is none; an older version of a stack shows none.
- The viewer opened from the card shows the threads, and a change made there shows on the card when the viewer reports it.
- This implements option 3.1 of ADR-0308.

### Whom a comment tells (B.1)

- A comment on a picture tells whom every comment tells; no rule is added for pictures.
  That it tells the people it names was already so (ADR-0306); it is now held by a test.
- The notification names the item, and its link opens the item's page, where the thread shows as *On the picture …* with a small picture.
- The comment boxes on a picture, for a new thread and for a reply, suggest people while "@name" is typed (`assets/mentionable.js`, shared with the comments of an item).
- Option B.2 was not chosen: it adds a rule that tells someone because they added a file, which would then hold for PDFs and drawings too, and is a change of notifications as a whole rather than of comments on pictures.
- That writing a comment makes its author watch the item was considered as well and not chosen, by the requester's decision of 2026-12-16, for the same reason.
- Option B.3 was not chosen for the same reason: no comment of any kind tells the thread's earlier authors today, and doing so for pictures alone would make two kinds of comments behave differently.

### Consequences

- **Positive:** the album shows at a glance where discussion is open.
- **Positive:** people named on a picture learn of it as they learn of every mention, and names are suggested while typing.
- **Negative / trade-offs accepted:** a page of the album does a little more work per stack.
- **Negative / trade-offs accepted:** someone who uploaded a picture into another person's folder, or started a thread, is not told of later comments unless they watch the item or are named.
- **Negative / trade-offs accepted:** a resolved thread is not counted, so a picture whose discussion is finished shows no bubble.
- **Follow-ups / risks to watch:** the open questions above.

## Pros and cons of the options

### A.1 Counting the page listed

Strongest form: the listing already reads each stack of the page, so the count costs one pass over few comments and one field.

- Good: bounded by the page; no extra requests.
- Bad: the listing does more work than before.

### A.2 Counting every picture

Strongest form: a future filter *with open comments* would need the count of every picture anyway.

- Good: ready for such a filter.
- Bad: the cost grows with the album, for numbers nobody sees.

### A.3 Counting in the browser

Strongest form: the API stays as it is.

- Good: no change of the API.
- Bad: up to one request per item of a page, every time a page is shown.

### B.1 Whom every comment tells

Strongest form: one rule for every comment is the rule people can predict, and the creator of a folder, the usual owner of its pictures, already watches it.

- Good: consistent with ADR-0046 and ADR-0084; no new code in notifications (D6).
- Bad: an uploader who neither created nor watches the folder is not told.

### B.2 Telling the uploader

Strongest form: the person who added a picture is the one most likely to care what is said about it, also in a shared folder.

- Good: reaches the person the comment is most likely about.
- Bad: a new source of notifications for every file, decided here for pictures alone; the uploader may have left the folder to others long ago.

### B.3 Telling the thread's authors

Strongest form: a reply answers someone, and that someone should learn of it.

- Good: conversations do not stall.
- Bad: comments of other kinds do not do it; to be decided for every comment, not for pictures.

## Links

- implements option 3.1 of [ADR-0308](0308-open-questions-of-comments-on-pictures.md) and settles its question on the count's cost
- relates to [ADR-0306](0306-comments-on-pictures-and-slides.md) (comments on pictures), [ADR-0084](0084-a-mention-in-a-comment-is-a-notification.md) (mentions), [ADR-0046](0046-watching-and-notifications-from-the-log.md) (watching and notifications), [ADR-0210](0210-a-pdf-reader-with-highlights-anchored-as-comments.md) (comments on protected files)
