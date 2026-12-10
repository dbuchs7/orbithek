# ADR-DRAFT: The Atlassian import reads Data Center sites, spaces only

- **Status:** Proposed
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Requested on 2026-12-10 by a contributor who replaces a Data Center site with this product, one connector per space, run by a process that calls a connector's dry run and its cut-over. Drafted by an agent for the maintainer's decision.
- **Open question:** whether the reader holds against a real Data Center or Server site — it follows the documented shapes of the REST API and was run only against stand-ins; from which version on a site answers the versions of a page (older ones may not, and the import goes on without them); whether accounts should be mapped by user key, which survives a renamed username, instead of by username; and whether the projects of a Data Center site should be read one day.
- **Question checked:** 2026-12

## Context and problem statement

The import of ADR-0023 reads Atlassian Cloud sites only (ADR-0023), through the command `import -from atlassian-cloud` and the connector kind `atlassian` of ADR-0128.
Many organisations run the same products on their own servers, as Data Center or Server, and want to move from there.
Such a site answers a REST API of its own: below `<site>/rest/api`, where `<site>` may carry a context path such as `https://wiki.example.com/confluence` (ADR-0023);
it signs in with a personal access token sent as a bearer token, with no e-mail address;
it names accounts by username and user key, never by an account ID;
and its pages, restrictions, footer comments, attachments and versions come in shapes that differ from the Cloud API's v2 (ADR-0023).
The connector path matters most to the person who asked: each space of the site becomes one connector, set up through `POST /api/connectors` and driven from outside through `POST /api/connectors/{id}/run` and `POST /api/connectors/{id}/release`.

The question: how does the import read a Data Center site, and how does an administrator, or a process acting for one, say that a site is one?

## Decision drivers

- ADR-0023 says readers per source produce one canonical model, so mapping and writing do not care where data came from (ADR-0023).
  What the engine decides — spaces, keys, restrictions read conservatively, roles only added, provenance and re-runs that change nothing — holds unchanged.
- Nothing is lost silently: what a Data Center site cannot give, or gives in another way, is reported.
- The credential travels only over https, or plain http to the local machine, and only to the configured site's host (ADR-0128).
- An administrator, and a process that creates connectors, can tell from the settings alone which credential a connector needs and which variables of the server's environment hold it.
- Connectors and data imported from a Cloud site stay as they are.

## Considered options

For the reader:

1. A reader of its own beside the Cloud reader, producing the same `Snapshot`, sharing the HTTP client, the restriction rules and the problem reporting.
2. One reader for both editions, switching paths and fields by edition inside every request.

For how a connector says the site is a Data Center site:

- (a) A setting `edition`, `cloud` (the default) or `datacenter`.
- (b) The shape of the credential: a token without an e-mail address means a Data Center site.
- (c) A connector kind of its own, `atlassian-datacenter`.

## Decision outcome

Chosen: **1 and (a)**.

- **The reader.** `migrate.ConfluenceDataCenter` reads the Confluence spaces of a Data Center or Server site (ADR-0023): the space by `GET /rest/api/space/{key}`, its pages by `GET /rest/api/content?spaceKey=…&type=page&status=current&expand=body.storage,version,ancestors,history,space`, paged by `start` and `limit` and following `_links.next`, a page's restrictions by `/rest/api/content/{id}/restriction/byOperation/{read|update}`, its footer comments by `/child/comment?location=footer&depth=all`, its attachments by `/child/attachment` and its versions by `/version`.
  A page's parent is its last ancestor.
  It produces the same `Snapshot` as the Cloud reader, with the site's host as the origin's instance, so `migrate.Run`, the files and history of ADR-0280, provenance and re-runs work unchanged.
- **The context path.** The site's address may carry the path it is served below; every request is sent below it.
  The site writes its next and download links relative to its base, which holds the context path, so a link without it gets it;
  an absolute link must name the site's own scheme and host, or it is refused, so the token never reaches another host.
  A file's address is handed to the fetcher as a path on the site's host with the context path included, and `migrate.DataCenterFetcher` reads it with the token, refusing every other host as `CloudFetcher` does.
- **Accounts by username.** The reader takes an account's username as the source account and its display name as its name.
  The account mapping is therefore written as `username local-username`, by the command's `-users` file and the connector's `users` alike.
  A username renamed in the source between runs is no longer mapped: its restrictions then name a placeholder no one holds, which is narrower, never wider.
  A user a restriction names without a username — an anonymised account — restricts the page to a placeholder no one holds, and the report says so.
- **Spaces only.** Jira Data Center is not read (ADR-0023).
  Naming projects for a Data Center site is an error when a connector is saved, when the command starts and when the reader is called, never a silent omission.
- **The edition.** The connector kind `atlassian` gains the setting `edition`: empty or `cloud` for a Cloud site, as every connector saved before, and `datacenter` for a Data Center or Server site.
  A Cloud site's edition is kept empty, so connectors saved before change neither their settings nor what their runs read by.
  For `datacenter` the site may carry a context path of plain path segments, the accounts mapped are usernames, and projects are refused.
  The command takes `-from atlassian-datacenter`.
- **Credentials.** A Data Center connector reads its personal access token from `OT_CONNECTOR_<ID>_TOKEN` and needs no e-mail address; the administration names only that variable for it.
  The command reads it from `OT_IMPORT_TOKEN`.
  Both send it as `Authorization: Bearer <token>`, which Data Center and Server sites take from version 7.9 on.
- **What the editions do differently**, each reported, never dropped silently: a list a site does not answer — the versions of a page, which older sites may lack — is reported once and the import goes on (ADR-0280);
  a restriction that cannot be read or understood restricts the page to no one;
  a page whose last ancestor is not a page is placed at the top of its space.
- **The connector's network.** A Data Center site often lies in the organisation's own network, which a connector reaches only when the operator sets `OT_CONNECTOR_ALLOW_PRIVATE=on` (ADR-0127); nothing changes there.
- **Not verified against a real site.** The endpoints and field names follow Atlassian's public documentation of the Data Center REST API, as ADR-0280 did for Cloud; the tests run against stand-ins that answer as that documentation describes, below a context path.

A Data Center connector set up for one space, as a process would send it to `POST /api/connectors`:

```json
{"id": "docs", "name": "Documentation", "kind": "atlassian", "enabled": false, "intervalHours": 24,
 "atlassian": {"edition": "datacenter", "site": "https://wiki.example.com/wiki", "spaces": ["DOCS"], "projects": [],
   "users": {"j.doe": "jdoe"}, "groups": {"doc-writers": "@writers"}, "grants": ["@writers=editor"]}}
```

ADR-0023 and ADR-0128 stay as they are; this record adds the Data Center reader ADR-0023 lists among its readers (ADR-0023).

### Consequences

- **Positive:** a space of a Data Center site moves the same way as one of a Cloud site, by the command or by a connector per space, with dry runs, reports, managed items and a cut-over.
- **Positive:** one setting tells an administrator, and a process creating connectors, which credential a connector needs before it ever runs.
- **Negative / trade-offs accepted:** accounts are mapped by a username, which a site can rename; a renamed account loses access here until the mapping is corrected, never gains any.
- **Negative / trade-offs accepted:** like the Cloud reader, it asks a site three more lists per page (ADR-0280), so a large space is read slowly.
- **Negative / trade-offs accepted:** the reader is a second implementation to keep in step with the Cloud reader when the engine's canonical model grows.
- **Follow-ups / risks to watch:** the first import from a real Data Center site is the check of this reader; reading the projects of a Data Center site; mapping accounts by user key.

## Pros and cons of the options

### 1. A reader of its own

Strongest form of the alternative it was weighed against: see option 2.

- Good: each reader reads like the API it talks to; a change in one cannot break the other.
- Good: the shared parts — the client that retries and refuses foreign links, restrictions that fail closed, problems — are reused, not copied in spirit.
- Bad: two readers of similar shape.

### 2. One reader for both editions

Strongest form: the two APIs answer the same objects — pages with storage format, restrictions, comments, attachments, versions — so one reader with a table of paths and field names per edition keeps one place where the rules of reading live, and a fix reaches both editions at once.

- Good: one place for the rules.
- Bad: the APIs differ in more than paths: Cloud's v2 lists pages by space ID with a cursor and names parents directly, Data Center's lists by key with an offset and names ancestors; accounts are IDs in one and usernames in the other; the context path exists in one only. One reader would branch on nearly every line, and a change for one edition would put the other at risk.

### (a) A setting `edition`

- Good: explicit; shown and chosen in the form; checked on save — a context path, usernames and refused projects follow from it.
- Good: an administrator sees before the first run which variables to set.
- Bad: one more setting, which a Cloud connector never needs.

### (b) The shape of the credential

Strongest form: nothing to choose, nothing to get wrong in a form; a site that signs in with a token alone is a Data Center site, so the credential already says it, and the settings stay exactly those of ADR-0128.

- Good: no new setting.
- Bad: the edition would change with the server's environment, not with the connector: a Cloud connector whose e-mail variable is lost would quietly send its API token as a bearer token to other paths, and a save could not check a context path, usernames or projects, since the environment is the operator's and unknown when an administrator saves.
- Bad: the administration could not say which variables a new connector needs before they are set.

### (c) A connector kind of its own

Strongest form: the kinds are the place where connectors differ, and a kind of its own keeps the Cloud settings untouched.

- Good: no change to the settings of `atlassian`.
- Bad: the cut-over (`POST /api/connectors/{id}/release`), the reports and the mapping of accounts, groups and roles are those of `atlassian`; a second kind would repeat them or teach every place that two kinds are one import.

## Links

- amends [ADR-0023](0023-import-and-sync-from-jira-and-confluence.md) (a reader for Data Center and Server, of spaces only)
- amends [ADR-0128](0128-the-atlassian-import-as-a-connector.md) (the connector kind `atlassian` takes an edition)
- relates to [ADR-0280](0280-an-import-brings-comments-files-and-history.md) (comments, files and history, read from a Data Center site too), ADR-0127 (connectors reach the own network only when the operator allows it)
