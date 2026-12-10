# Operating connectors

This guide is for the people who run an Orbithek server.
Connectors keep rooms in step with external sources ([ADR-0077](../adr/0077-connectors-keep-catalogs-in-step-with-their-sources.md)).
Administrators set them up in the UI under **Administration → Connectors**, as the user manual describes in its chapter *Connectors*.
What they cannot set there is decided by the operators, in the server's environment: credentials, access to the server's own network, and the reading of single Markdown files.

## Who decides what

| Decision | Who | Where |
|---|---|---|
| Which connectors exist, their source, room, type, fields, schedule | Administrators | UI, `/api/connectors`; kept in `site.wal` |
| A source's credential | Operators | `OT_CONNECTOR_<ID>_TOKEN`, `OT_CONNECTOR_<ID>_EMAIL` |
| Sources in the server's own network | Operators | `OT_CONNECTOR_ALLOW_PRIVATE=on` |
| Editors showing a Markdown file of a repository in a text | Operators | `OT_GIT_FILES=on` |

A credential never enters the settings, a page or a backup of the settings: the UI shows only the name of its variable and whether it is set.

## Environment variables

| Variable | Default | Effect |
|---|---|---|
| `OT_CONNECTOR_<ID>_TOKEN` | unset | The token a connector sends to its source. Optional for CKAN, JSON, OpenAPI and Git sources; required for the highlights of a reading service and for the Atlassian import. |
| `OT_CONNECTOR_<ID>_EMAIL` | unset | The e-mail address of the account the Atlassian import of a Cloud site signs in with, together with its token ([ADR-0128](../adr/0128-the-atlassian-import-as-a-connector.md)). A Data Center or Server site asks for none ([ADR-0307](../adr/0307-data-center-sites-for-the-atlassian-import.md)). |
| `OT_CONNECTOR_ALLOW_PRIVATE` | off | `on` lets connectors reach addresses that are not on the public internet ([ADR-0127](../adr/0127-connectors-read-any-json-source-into-a-type-of-ones-own.md)). |
| `OT_GIT_FILES` | off | `on` lets editors insert a Markdown file of a public repository into a text; such pages are read every hour ([ADR-0138](../adr/0138-markdown-from-git-repositories.md)). Connectors of the kind Git need no switch. |
| `HTTPS_PROXY`, `HTTP_PROXY`, `NO_PROXY` | unset | Connectors send their requests through the proxy these name, as an organisation's network may require. |

`<ID>` is the connector's ID in capitals, every character other than a letter or a digit written as `_`.
The connector `opendata.swiss` reads `OT_CONNECTOR_OPENDATA_SWISS_TOKEN`; a connector `hr-api.v2` reads `OT_CONNECTOR_HR_API_V2_TOKEN`.
The ID is fixed once the connector exists, so the variable's name does not change either.

The server reads its environment when it starts: a variable set or changed later takes effect after a restart.
With Docker Compose, put the values into the file `.env` next to [`compose.yaml`](../../compose.yaml), never into `compose.yaml` itself.

## Credentials

Each kind sends its token as its source expects:

| Kind | Header sent | Notes |
|---|---|---|
| CKAN | `Authorization: <token>` | as CKAN expects an API token |
| JSON, OpenAPI | `Authorization: Bearer <token>` | |
| Git: GitHub, GitLab, Bitbucket | `Authorization: Bearer <token>` | sent only to the repository's own instance |
| Git: Gitea, Forgejo | `Authorization: token <token>` | sent only to the repository's own instance |
| Highlights of a reading service ([ADR-0212](../adr/0212-highlights-from-a-reading-service-as-a-connector.md)) | `Authorization: Token <token>` | the token of the account whose highlights are read |
| Atlassian import of a Cloud site ([ADR-0128](../adr/0128-the-atlassian-import-as-a-connector.md)) | basic authentication with `_EMAIL` and `_TOKEN` | |
| Atlassian import of a Data Center or Server site ([ADR-0307](../adr/0307-data-center-sites-for-the-atlassian-import.md)) | `Authorization: Bearer <token>` | a personal access token |

- Give a token the least it needs: read access to the one source.
- Without a token a Git connector reads only public repositories; a token also raises the host's request limit.
- While a connector is set up, an administrator can have the server read an address just typed — the formats of a CKAN portal, the lists of an API description. The credential goes along only when that address is on the host of the source as saved, and each such read is in the audit trail as `connector.look`, with the host and whether the credential was sent.
- To renew a token, change the variable and restart the server; to take one away, remove the variable and restart.

## Network

A connector reaches only addresses on the public internet unless `OT_CONNECTOR_ALLOW_PRIVATE=on`.
The check applies to every request, redirects included:

- a name must resolve to public addresses only, and the connection goes to an address that was checked, not to the name again, so a name that answers differently a second time cannot reach the own network;
- an address written in another spelling, such as `127.1` or `0x7f.0.0.1`, is refused;
- through a proxy, a name the server cannot resolve itself is left to the proxy.

A refusal names the host, the address it resolved to and the variable that would allow it.
Before switching the variable on, consider that every administrator can then point a connector at any address of the server's network, and that a source's answers reach them as counts, formats and error messages.
Where only one internal source is wanted, an adapter on a public address, or a proxy that admits only that source, keeps the rest of the network out of reach.

Each request may take at most two minutes, connecting and the TLS handshake at most 30 seconds each.

## Schedule and runs

- The server checks every ten minutes which connectors are switched on and due, and runs them. The interval is 1 to 744 hours; the template of the Git kind syncs every hour, the others every 24 hours.
- Runs on the schedule go one connector after the other; a run on request runs beside them. A connector never runs twice at once.
- When each connector last ran is held in memory: after a restart, every connector that is switched on is due at the first check, about ten minutes after the start. Restarting several times a day therefore runs the scheduled connectors as often.
- A run on request (**Dry run**, **Sync now**, `POST /api/connectors/{id}/run`) works also when the schedule is off.
- The last ten runs of each connector, and what a source read only for its changes was last asked for, are held in memory. After a restart the list is empty, and the first run of such a source reads in full.
- A source read only for what changed is read in full after a restart, after a change of the settings, on request, and at least every so many days as the connector says ([ADR-0140](../adr/0140-a-json-source-is-read-for-what-changed.md)).
- A site keeps at most 20 connectors.

## Safeguards

- **No mass withdrawal.** An entry the source no longer lists gets the label `withdrawn`; it is never deleted. When a source answers no entries, or fewer than half of the active entries the room holds, a run withdraws nothing and names that in its report: a broken source does not empty the room.
- **Removing keeps the content.** Removing a connector removes its settings; its entries stay with their origin. A running connector cannot be removed.
- **Size of an answer.** An answer of a CKAN or JSON source may be at most 64 MB, a Markdown file of a Git source at most 2 MB.
- **Storage running full.** From the critical level of storage on, nothing new is created anywhere, connectors included: a run writes no new entry, while changes to existing entries go on (`GET /api/status` tells the level). The log notes `connector: new entries are not written while the storage is almost full`, and `connector: new entries are written again` once there is room.
- **One connector's entries.** Each entry's origin names its connector; two connectors never touch each other's entries.

## Audit trail

| Event | When |
|---|---|
| `catalog.sync` | a run that writes, not a dry run: with the counts of new, changed and withdrawn entries and an error, if any; a run on request names the administrator who started it, a scheduled run no actor |
| `catalog.sync.change` | a connector added, changed, removed or cut over |
| `connector.look` | an address read while a connector is set up, with its host and whether the credential went along |

Changes a run makes to entries are in each item's history under the actor `sync:<ID>`; the hourly update of single Markdown files is recorded as `sync:git`.

## Backup and moving a server

The connectors' settings are kept in `site.wal` in the data directory and travel with every backup.
Credentials do not: set the variables on the new server before its first run, or its runs report the credential as missing.
The run history is not kept; the first run on the new server is a full one.

## When a run fails

The report of a run names the cause; the table lists the usual ones.

| The report says | Cause | What to do |
|---|---|---|
| … is not public; set OT_CONNECTOR_ALLOW_PRIVATE=on … | the source's name resolves to an address of the own network | correct the address, or allow the own network as described under *Network* |
| … an address in a spelling that is not taken … | the address is written as `127.1`, a single number or hexadecimal | write it as four numbers, or as a name |
| the credential is not set … / … needs the account's token … | the variables of the connector are missing | set `OT_CONNECTOR_<ID>_TOKEN` (and `_EMAIL` for the Atlassian import of a Cloud site), restart |
| HTTP 401 or 403 from the source | the token is wrong, expired or lacks a permission | renew the token, restart |
| the answer of … is larger than 64 MB | a list too large for one answer | read it page by page (*Reading a long list*), or narrow it at the source |
| … answered N entries for the M active ones here; nothing is withdrawn | the source answered far fewer entries than before | check the source; a run once the source answers fully again withdraws what is really gone |
| no data set has a resource in the formats … | the CKAN formats do not match what the portal calls its interfaces | **Show the source's formats** and tick the right ones |
| timeout, connection refused | the source or the way to it is down, or a proxy is needed | check from the server's host; set `HTTPS_PROXY` where the network requires it |

The server's log notes each failed run as `connector failed` with the connector's ID and the error; the reports in the UI are lost on restart, the log and the audit trail are not.

## Old links after a cut-over

Links into an Atlassian wiki site name a page by its ID, and every page the Atlassian import brought keeps that ID in its origin. While something answers on the old site's host name, those links lead to the imported page ([ADR-draft-links-of-a-source-system-lead-to-its-imported-items](../adr/draft-links-of-a-source-system-lead-to-its-imported-items.md)):

- `GET /go/<system>/<host>/<page ID>` sends a signed-in person who may read the page straight to it; `<system>` is the name the import gives the wiki's pages in their origin (ADR-0023). Everyone else goes to the UI's page **An old link**, which signs them in, single sign-on included, and then resolves the link or says it leads to nothing here. A signed-out person gets the same answer whether or not the page exists.
- `<host>` is the old site's host name, without the path it is served at: `wiki.example.com` for `https://wiki.example.com/wiki`.
- `GET /api/origins/<system>/<host>/<page ID>` answers the imported item's ID, key, title and room, for scripts and checks.

Keep the old host name in DNS and point it at a web server that maps the old URL forms onto `/go/…`. For nginx, with this server at `https://orbithek.example.com`:

```nginx
server {
    listen 443 ssl;
    server_name wiki.example.com;
    # ssl_certificate and ssl_certificate_key of the old name

    # Where a page ID goes: this server, the system the import names, the old host.
    set $go https://orbithek.example.com/go/confluence/wiki.example.com;  # ADR-0023

    # /pages/viewpage.action?pageId=123456, with or without a context path
    location ~ ^(?:/[^/]+)?/pages/viewpage\.action$ {
        if ($arg_pageId ~ "^[0-9]+$") {
            return 302 $go/$arg_pageId;
        }
        return 302 https://orbithek.example.com/;
    }

    # /spaces/DOCS/pages/123456/Title (Data Center 8 and later, and Cloud)
    location ~ ^(?:/[^/]+)?/spaces/[^/]+/pages/([0-9]+)(?:/.*)?$ {
        return 302 $go/$1;
    }

    # /display/DOCS/Title names a page by its title: offer the search
    location ~ ^(?:/[^/]+)?/display/[^/]+/(.+)$ {
        return 302 https://orbithek.example.com/#/search/$1;
    }

    location / {
        return 302 https://orbithek.example.com/;
    }
}
```

- Use `302` while pages are still being moved; `301` is kept by browsers and cannot be taken back.
- Title links (`/display/…`) and short links (`/x/…`) carry no page ID; they end at the search or the start page.
- An Atlassian Cloud site's host name (`*.atlassian.net`) is not yours: once the site is cancelled nothing answers on it, so rewrite the links where they are kept, in the issue tracker for example, before the switch-off.
- The web server's access log shows which old links are still followed, and so when the old name can go.

## Automation

Every setting the UI offers is in the API, for administrators:

| Route | Purpose |
|---|---|
| `GET /api/connectors` | the connectors with their settings and last runs, and the templates |
| `POST /api/connectors` | add a connector |
| `PUT /api/connectors/{id}` | change one; the ID stays |
| `DELETE /api/connectors/{id}` | remove one; its entries stay |
| `POST /api/connectors/{id}/run` | run now; `dryRun` reports without writing, `full` reads in full |
| `POST /api/connectors/{id}/release` | cut over from the Atlassian import |
| `GET /api/connectors/{id}/openapi?url=…` | the lists an API description offers |
| `GET /api/connectors/{id}/formats` | the formats a CKAN source uses |

Connectors are not offered over MCP: they are administration.
The full description of the routes is at `/api/openapi.json`.
