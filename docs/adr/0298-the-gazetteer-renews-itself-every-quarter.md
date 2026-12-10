# ADR-0298: The list of places renews itself every quarter

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Requested on 2026-12-10 by a contributor who asked that the open questions of the album's records be settled; for ADR-0296 they chose that the workflow runs by itself and opens its pull request. Drafted for the maintainer's decision. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then.
## Context and problem statement

ADR-0296 checks the list of places at every release and renews it with the workflow *Gazetteer*, run by hand.
It left open whether the workflow should run on a schedule and open its pull request itself, whether 90 and 365 days are the right bounds, and whether the view of places should show the list's date.
A list renewed only when someone remembers ages until a release warns; the warning comes at the moment someone wants to ship something else.

## Decision drivers

- What ships is reviewed in a pull request (ADR-0296); nothing is pushed to the default branch by a machine.
- Pull requests are opened one at a time (AGENTS.md); a machine must not break that rule either.
- A pull request's checks run only when a push or a pull request is made with a token other than the workflow's own (GitHub's rule).

## Considered options

1. The workflow runs on the first day of every quarter, renews the list on a branch of its own and opens the pull request itself, unless another pull request is open.
2. The workflow runs on a schedule and only pushes a branch; a person opens the pull request.
3. The workflow stays on demand.

## Decision outcome

Chosen option: **1, every quarter, with its own pull request**, because the list then never comes near the release's warning and a person only reviews and merges.

- **When.** `schedule` at 04:23 UTC on the first day of January, April, July and October, beside the existing run on demand.
- **Where.** On the schedule the workflow makes `gazetteer/<day>` from the default branch, renews the list there as ADR-0296 describes (fetch, convert, refuse a list cut short, date in THIRD_PARTY_NOTICES.md, tests) and pushes it; a list as it was is not committed and nothing more happens.
- **The pull request.** It opens *Renew the list of places from GeoNames (<day>)*, its description naming the run and carrying the line the changelog check asks for, since what the album does stays the same. While any other pull request is open, it pushes the branch, opens nothing and warns, so pull requests stay one at a time; the branch waits for a person. With `GAZETTEER_PUSH_TOKEN` (*Contents* and *Pull requests: read and write*) the push and the pull request start the checks; without it the default token is used, which opens a pull request only where the repository lets GitHub Actions do so, and the run warns either way.
- **The open questions of ADR-0296, settled:** the bounds of 90 and 365 days stay: a list renewed every quarter is never older than about 92 days, so the warning shows only when the schedule failed, and the stop after a year leaves room to repair it. The list's date beside the credit of the view of places is decided with the further work on places (it belongs to ADR-0293's view).

### Consequences

- **Positive:** the list stays at most a quarter old without anyone remembering; a person only reviews; the rule of one pull request at a time holds for the machine too.
- **Negative / trade-offs accepted:** a quarterly pull request to review; a branch may wait while other work is open; the token, if set, is a secret the maintainer renews.
- **Follow-ups / risks to watch:** a branch of a day already pushed makes a second run of that day fail; it is run again the next day or by hand.

## Pros and cons of the options

### Option 1: scheduled, with its own pull request

Strongest form: the whole chore becomes one review a quarter.

- Good: nothing to remember; reviewed like any change.
- Bad: needs a token for checks to start; may have to wait for other pull requests.

### Option 2: scheduled, branch only

Strongest form: no machine opens pull requests, so no rule about them is touched and no token is needed for that.

- Good: simpler permissions.
- Bad: a branch nobody looks at ages like a list nobody renews; a person must still notice and act.

### Option 3: on demand only

Strongest form: nothing runs that nobody asked for; ADR-0296's warning tells when to run it.

- Good: no schedule, no token.
- Bad: the warning arrives at release time, when it is least welcome.

## Links

- adds to ADR-0296
- relates to ADR-0254, ADR-0293
