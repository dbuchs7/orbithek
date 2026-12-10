# ADR-0275: The manual check asks for a line in the changelog

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. ADR-0269 left open whether the manual check should refuse a pull request that adds no entry; asked on 2026-11-29, the maintainer decided to introduce the check. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the rule "what ships" asks too often for a reason — a count of the `Changelog: not needed` lines after some fifty pull requests would tell; and whether the check should also look at where the line was added (under *Unreleased*), which the shape test does not do either.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0269 gave the repository a changelog and a rule: a pull request that changes what people or operators see or rely on adds a line under *Unreleased*. The rule is in `AGENTS.md`; nothing holds a pull request to it. The manuals had the same history: a rule nobody checked was not kept, and Check B of ADR-0185 made it one.

The question: which pull requests does a check ask for a line, when no program can tell what an operator relies on?

## Decision drivers

- The rule must be decidable from the files of a pull request, as Checks B and C are.
- A forgotten line costs more than a line too many asked for: an operator reads the changelog before updating.
- A pull request that needs no line must get by with one sentence, not with a change of the check.
- No new job and no new way of saying "not needed": the description's lines are a known place.

## Considered options

1. Leave the rule to the reviewers.
2. Ask whenever the pull request changes what people see, as Check B defines it: catalogue values, routes, views, UI modules.
3. Ask whenever the pull request changes what ships: the server's code, the UI it serves, the files an operator starts it with.

## Decision outcome

Chosen option: **3, what ships**, because the changes an operator must read about — a security fix, a stored format, a variable, a changed answer of the API — are changes of the server's code that Check B does not see.

- **Check D** runs in the job of Checks B and C (`cmd/manualcheck`, rules in `internal/manualcheck/changelog.go`).
- **What ships:** a Go file under `cmd/orbithek/` or `internal/` that is no test and no test data; any file under `internal/web/static/`; `Dockerfile` and `compose.yaml`. The repository's own checks (`internal/manualcheck`, `internal/repoconfig`, `internal/budget`), the other commands, the documents, the records, the workflows and the end-to-end tests do not ship.
- **It passes** when the pull request changes `CHANGELOG.md` too, or when its description holds a line of its own `Changelog: not needed — <reason>`. A line without a reason does not count.
- **Mode.** It follows the job's mode (`MANUAL_MODE`), which is `enforce`: a missing line fails the job.
- **What it does not check:** that the line says the right thing or stands under the right heading. `TestChangelogKeepsItsShape` keeps the file's shape; the meaning stays with the review.

ADR-0269 stays as it is; this record answers the first of its open questions.

### Consequences

- Good: a change of the server cannot be merged without either a line or a stated reason, and the reason is on record in the pull request.
- Bad: a refactoring needs the line `Changelog: not needed — <reason>`. That is one sentence, but it is asked of every such pull request.
- Bad: the check is satisfied by any change of the file. It guards against forgetting, not against a careless entry.
- Neutral: a run on a developer's machine has no description, so it reports a refactoring as failing; the verdict that counts is CI's.

## Pros and cons of the options

### 1. Leave it to the reviewers

Its strongest form: only a person can tell whether an operator relies on something, so only a person should decide; a mechanical rule either asks too often or misses the cases that matter. And the project has one maintainer who reads every pull request.

- Good: no false alarms, no escape lines.
- Bad: most pull requests are written by agents and merged when green; what no check asks for is forgotten, as the manuals showed before ADR-0185.

### 2. What people see

Its strongest form: the rule exists already, is tested and has few false alarms; a line in the changelog is owed where a line in the manual is owed.

- Good: nothing new to define.
- Bad: it misses what matters most to an operator. None of the ten hardenings of 0.21.7 changed a catalogue value.

### 3. What ships

- Good: no change of the server passes unnoticed.
- Bad: the most false alarms of the three; held down by the one-line reason.
