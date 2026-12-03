# ADR-0296: Every release checks the list of places, and a workflow renews it

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-03
- **Deciders:** Requested on 2026-12-03 by a contributor who asked for a step in the release for the list of GeoNames; of three ways offered, they chose a check in the release with a workflow that renews the list. Accepted on 2026-12-03 at their request, with option 1 as recorded; it landed with dbuchs7/orbithek#502. The open questions below were not settled with the acceptance.
- **Open question:** whether the workflow should run on a schedule and open its pull request by itself, rather than on demand; whether 90 and 365 days are the right bounds; whether the view of places should show the list's date beside its credit.
- **Question checked:** 2026-12

## Context and problem statement

The album names the town of a photo from a list of GeoNames the binary embeds (ADR-0293).
That record left open how the list is brought up to date.
GeoNames changes daily: towns are renamed, merged and added, populations change.
A list nobody renews ages without anyone noticing, and the notice of its source (THIRD_PARTY_NOTICES.md) names a date that must match the data shipped.

The question: what does a release do about the list, and how is the list renewed?

## Decision drivers

- A release is built from its tag (ADR-0024): what ships must be what the tag holds, so a release can be built again and reviewed.
- A release must not depend on a third party's server being up.
- The list's licence (CC BY 4.0) asks to name the data used; the notice and the list must agree.
- Renewing the list is a change like any other: reviewed in a pull request, tested, recorded in the changelog where it matters.

## Considered options

1. The release checks how old the list is, warns and at last stops; a workflow on demand renews the list on a branch for a pull request.
2. The release fetches GeoNames' files and converts them before it builds.
3. The release only warns; the list is renewed by hand with `gen`.

## Decision outcome

Chosen option: **1, checked at every release, renewed by a workflow**, because the release stays exactly its tag and independent of GeoNames, while an ageing list cannot go unnoticed.

- **The list knows its date.** The compact form (version 3) carries the day GeoNames' files were fetched (`List.Date`), written by `gen -date`, by default the day it runs.
- **Every release checks it.** The release workflow's first job, *check the list of places*, runs `go run ./internal/gazetteer/gen -check internal/gazetteer/places.gz` on the tag: it names the date, warns past 90 days in the form GitHub Actions shows, and fails past 365 days, so nothing is built and the release stops until the list is renewed. The build jobs need it.
- **A workflow renews it.** *Gazetteer* (`.github/workflows/gazetteer.yml`), run by hand on a branch, fetches `cities1000.zip` and `admin1CodesASCII.txt` from GeoNames, converts them dated the day of the run, refuses a list of fewer than 90 % of the places of the one it replaces (files cut short), writes the same date into THIRD_PARTY_NOTICES.md, runs the gazetteer's tests, keeps the list as an artifact and commits both to the branch, as *Manual pictures* does (ADR-0254). A pull request from the branch then goes through every check.
- **The notice follows the list.** A test (`TestTheNoticeNamesTheEmbeddedListsDate`) fails when THIRD_PARTY_NOTICES.md does not name the embedded list's date.

### Consequences

- **Positive:** a release holds what its tag holds and needs no outside server; an ageing list shows at every release and stops one after a year; renewing is one click and a reviewed pull request; the notice cannot drift from the data.
- **Negative / trade-offs accepted:** someone must run the workflow; a release a year after the last renewal stops until they do. The binary of an old tag carries an old list, by design.
- **Follow-ups / risks to watch:** should renewing be forgotten often, the workflow can run on a schedule and open its pull request itself.

## Pros and cons of the options

### Option 1: check at release, renew by workflow

Strongest form: the release is the moment people look at what ships; checking there costs seconds and needs nothing outside, and the renewing goes where every change goes, a pull request.

- Good: reproducible releases; no dependency on GeoNames at release time; the age is visible.
- Bad: renewing is a manual step; a stopped release must wait for a pull request.

### Option 2: fetch and convert in the release

Strongest form: every release ships the newest names without anyone remembering anything.

- Good: always current; no manual step.
- Bad: the binary holds data the tag does not, so the same tag builds different binaries and the shipped list was never reviewed or tested; a release fails whenever GeoNames is down; THIRD_PARTY_NOTICES.md in the archive would name a date the tag does not hold.

### Option 3: warn only

Strongest form: the list does not have to be current to be useful; a warning informs without ever blocking a release.

- Good: never blocks; simplest.
- Bad: warnings at every release are easily read past for years; renewing by hand needs GeoNames' files on someone's machine.

## Links

- answers an open question of ADR-0293
- relates to ADR-0024, ADR-0254, ADR-0275
