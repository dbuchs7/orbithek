# ADR-0269: A changelog kept in the repository

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. Request of 2026-11-29, from the review of release v0.21.6, which listed a changelog among the gaps. Accepted by the maintainer on 2026-11-29.
- **Open question:** whether the manual check (ADR-0185) should refuse a pull request that changes what people see and adds no entry; whether releases before 0.21.7 should be written up after the fact; and whether the release workflow should take a release's notes from this file instead of GitHub's generated list.
- **Question checked:** 2026-11

## Context and problem statement

A release is cut by a tag (ADR-0024), and its notes on GitHub are generated: the titles of the pull requests merged since the last tag, in the order merged. That list is complete, but it is written for the people who made the changes. It does not say which changes close a security finding, which change an interface an integration depends on, or which a person will notice; and it lives on GitHub alone, not with the code a release is built from.

The review of release v0.21.6 led to ten hardenings and one change of the API's contract (`POST /api/tokens`). Someone who runs an instance had no place to read, before updating, that a script which makes tokens with a token would stop working.

The question: where is it written what a release changes for those who use and run it, who writes it, and when?

## Decision drivers

- An operator reads before updating: security fixes and changes of an interface must stand out.
- It must be written when the change is made, by who made it; a release must not wait for someone to reconstruct it.
- It belongs with the code, in the source archive and at the tag.
- Few rules, checked by a test, so the file keeps its shape without a tool.
- Parallel pull requests must not conflict more than they do in other shared files.

## Considered options

1. Keep GitHub's generated notes only.
2. One file, `CHANGELOG.md`, with a section for what is not yet released, to which each pull request adds its line.
3. One small file per change in a directory, assembled into the changelog at a release.

## Decision outcome

Chosen option: **2, one `CHANGELOG.md`**, because it is the least there is to keep, readable where the code is, and its one risk — two pull requests adding to the same place — is the one the repository already handles for the manuals and the catalogues.

- **The file.** `CHANGELOG.md` at the root. Its first section is `## Unreleased`; below it one section per release, newest first, headed `## 0.21.7 — 2026-11-28`.
- **Entries.** Under `### Security`, `### Added`, `### Changed`, `### Fixed` or `### Removed`, in this order, each entry one line of a list. An entry says what changes for a person or an operator, in the product's own terms, and names the decision record when there is one. It may name its pull request. A change of an interface — the API, MCP, a variable, a stored format — says so in bold (`**API:**`).
- **Who and when.** A pull request that changes what people or operators see or rely on adds its line under *Unreleased*, in the same pull request, on a line of its own (the rule for shared files). Refactoring, tests and decision records without an effect need none.
- **At a release.** The maintainer, who cuts releases (ADR-0024), heads what stands under *Unreleased* with the version and the date and leaves an empty *Unreleased* above it. An agent does not.
- **Kept in shape** by `TestChangelogKeepsItsShape` in `internal/repoconfig`: *Unreleased* first, releases in descending order with a date, only the five headings in their order, none empty, entries one line each.
- **Start.** The file begins with release 0.21.7, written from its pull requests; earlier releases are described on the release pages.

### Consequences

- **Positive:** an operator reads in one place what a release fixes and breaks; the text is written by who knows the change; the file travels with the source.
- **Negative / trade-offs accepted:** one more line to write per pull request, and no check yet that it was written. Two open pull requests that both add under the same heading conflict in one line each; the rule to add lines and not move them keeps that trivial.
- **Follow-ups / risks to watch:** if entries are forgotten often, the manual check can ask for one (open question).

## Pros and cons of the options

### Option 1: generated notes only

Strongest form: nothing to write and nothing to forget; the list cannot drift from what was merged, and every title is already written for a reader, as the guide asks.

- Good: no effort, always complete.
- Bad: no grouping, no word on what breaks, nothing that marks a security fix; on GitHub only.

### Option 2: one file

Strongest form: the convention people know; any editor, no tool; reviewed with the change it describes.

- Good: simple, with the code, grouped for its readers.
- Bad: a shared file; relies on people writing the line.

### Option 3: one file per change

Strongest form: no two pull requests ever touch the same file, so the changelog can never conflict, and a tool assembles it without a typing error.

- Good: no conflicts.
- Bad: a tool and a step at each release, in a project where the maintainer cuts a release by pushing a tag. The repository allows one open pull request at a time as a rule, so the conflict this avoids is rare.

## Amendment (2026-12-11): an agent heads a release on the maintainer's request

Releases 0.22.0 to 0.23.3 were cut without heading *Unreleased*, so their entries stood there together. On 2026-12-11 the maintainer asked that an agent keep the headings from now on. Therefore:

- **At a release**, an agent may, on the maintainer's request, head what stands under *Unreleased* with the version and the date and leave an empty *Unreleased* above it, in a pull request of its own. Cutting the release, by its tag, stays the maintainer's decision (ADR-0024).
- **The date** of a heading is the day the release was published on GitHub.
- **The catch-up** of 2026-12-11 gave every entry under *Unreleased* to the first release whose tag holds the commit that added it, and the entries of pull requests merged after 0.23.3 to 0.24.0. An entry changed in a later release stays with the release that brought it first.

Everything else above stands.

## Links

- relates to ADR-0024, ADR-0185
