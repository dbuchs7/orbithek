# ADR-0280: An import brings comments, files and the source's history

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. ADR-0023 names comments, attachments and history as not yet built; asked on 2026-11-29, the maintainer decided to build them against stand-ins for the sources, marked as not verified against a real site. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the readers hold against a real Atlassian Cloud site — they follow the documented shapes of the APIs and were run only against stand-ins; whether a comment by a person who is mapped to a local account should be written as that person; whether inline comments of Confluence and the replies of a thread should come along; whether a file removed in the source should be marked here; and whether labels, the last gap ADR-0023 names, should follow; and whether an issue under a security level of the source should one day arrive restricted to people named in a mapping instead of being left out.
- **Question checked:** 2026-11

## Context and problem statement

An import from Jira and Confluence (ADR-0023) brought issues and pages with their fields, text, links, tree and restrictions. What people said about them, what they attached, and how they had changed stayed behind: an attachment in a description became the word "[attachment]". A team that moves loses the discussion below a decision and the files a ticket refers to — often the part worth keeping.

Three things are asked for, and they are not alike. A comment and a file are content: they can be written as what they are. History is different. The store's own history is its log of events (D1): each says what happened here, when, by whom. An issue's changelog says what happened elsewhere, earlier.

The question: how do comments, files and history arrive, and what does the store say about when they happened?

## Decision drivers

- The log says only what happened here (D1). An import must not write events that claim an earlier time or another actor.
- Nothing said in the source is lost for the reader: who said it and when must be readable.
- A run again changes nothing (ADR-0023); a one-way sync follows what changes in the source.
- An import never deletes (D8).
- A file's content is stored outside the store's lock, as every upload is.
- The credential of the source goes to the source's site and nowhere else.

## Considered options

For comments and history:

1. Write events with the source's time and author, so the item's history reads as if it had always been here.
2. Write comments now, by the import, each naming its author and time in the source in its first line; keep the source's history as a text file with the item.
3. Keep everything in the raw source only.

For files: (a) fetch them with the snapshot; (b) fetch each when it is stored, after the items are written.

## Decision outcome

Chosen: **2 and b**.

- **Comments** of an import (ADR-0023). A comment on an issue, and a footer comment of a page, becomes a comment on the item, written by the import. Its first line says who wrote it in the source — the name the source gives, else the local account the source account is mapped to, else the account —, when, and which comment it is (`Anna · 2026-09-30 07:00 UTC · Jira comment 9001`); the text follows as plain text. By the end of that line a later run finds the comment again: one whose text changed in the source is edited, one that is there is left, one removed in the source stays. A comment the source shows only to a role or a group, and an internal note of a service project, is not imported and is named in the run's report: an item's comments are read by everyone who reads the item. A later run finds a comment again by the mark in its first line, among the comments the import itself wrote: a comment a person wrote with such a line is theirs and is left alone.
- **Files.** An attachment becomes a file of the item, under its name. Files are stored after the run that writes the items (`StoreFiles`), outside the store's lock. A file the item has under the same name and size is not fetched again; one whose size changed becomes a new version of it. A file larger than a file may be is reported and left out, as is a second file of the same name on one item and a file whose address is not on the source's site. One run stores at most 5000 files; the next goes on.
- **History** of an imported item (ADR-0023). An issue's changelog and a page's versions become one text file with the item, `History in Jira.md` or `History in Confluence.md`: a line per change, oldest first, with time, author and what changed. When the source's history grows, the file gets a new version. The item's own history begins with its import. Of an issue's changelog the file tells the earlier and later value of the fields that say where the issue stood — status, resolution, priority, type, assignee, labels, fix version, component, sprint, due date — and of any other field that it changed: a text someone removed, or a field the import does not bring, is not kept for everyone who reads the item.
- **Reading** for the import (ADR-0023). Jira's comments, attachments and changelog are asked for with the issues, and the pages after the first where an issue has more. Confluence's footer comments, attachments and versions are read per page. A site that does not answer one of these lists — a token without the right, an address that changed — is reported once, and the import goes on without it. An issue under a security level of the source is not read: the level says who of the project's readers reads it there, the import cannot tell who that is here, and an item is read by everyone who reads its space. It is named in the run's report with its level; a link or a parent that points at it is reported as one to an issue not imported.
- **A dry run** fetches and writes nothing and counts the files a run would store.
- **Not verified against a real site.** The tests run against stand-ins that answer as the APIs' documentation describes.

Found on the way and fixed with it: an import run again wrote an unchanged issue with a date-and-time field a second time, because the same instant read from the log and from the source compared as different.

ADR-0023 stays as it is; this record builds three of the things it lists as not yet built.

### Consequences

- Good: the discussion and the files move with the content, and a reader sees who said what and when.
- Good: the log stays truthful: it says an import wrote these comments today.
- Bad: an imported comment is not the person's comment here: it cannot be found by its author, and the person cannot edit it. Their name is text.
- Bad: the source's history is a file to read, not a history to browse or to compare versions in.
- Bad: one request per page for each of three lists makes an import (ADR-0023) of a large Confluence space slower — three more requests for every page.
- Bad: "the same name and size" takes a file replaced by one of equal length for unchanged.
- Neutral: files count against the storage like any upload.

## Pros and cons of the options

### 1. Events with the source's time and author

Its strongest form: it is what people expect of a migration — the history tab shows the ticket's life, the comment shows its author's picture, and nothing looks imported. The source's audit data is as trustworthy as the source was.

- Good: seamless for readers.
- Bad: the log would hold events that did not happen here, out of order with those around them, by actors who never acted on this server; every reader of the log — replay, audit, sync, backup — would have to know that some events lie about their time. D1 forbids it.

### 2. Comments now, history as a file

- Good: truthful and simple.
- Bad: visibly imported.

### 3. The raw source only

Its strongest form: nothing is interpreted, so nothing is interpreted wrongly; whoever needs a comment reads the JSON.

- Good: no work.
- Bad: nobody reads JSON to follow a discussion, and files are not in it at all.

### (a) Fetch files with the snapshot

Its strongest form: the snapshot is complete, so a run needs no network.

- Good: one phase.
- Bad: every file is in memory at once, also for a dry run, and fetched again on every run whether the item has it or not.
