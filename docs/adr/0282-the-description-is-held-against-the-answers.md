# ADR-0282: The API's description is held against what the tests see

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. The review of release v0.21.6 found that the API's description said what 15 of some 390 routes take and answer; asked on 2026-11-29, the maintainer decided to describe the rest. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the handlers that build their answers member by member should be rewritten to write the types that now describe them — the surest guard, and a change of some 140 handlers; whether members that are themselves built member by member should get types of their own, so the description names their members too; and whether the description should say which members a request needs, which no type shows.
- **Question checked:** 2026-11

## Context and problem statement

The description of the HTTP API is generated from the route table (ADR-0011), so no route is missing from it and each says who may call it. What a route takes and answers is in it only where the route names the Go types of its request and answer. Fifteen did. For the rest, the description gave a summary in words and nothing a client could generate code from or check an answer against.

Naming the types is not enough by itself. Most handlers do not answer with a type: they build a map, member by member. A type written beside such a handler says what its author believed the handler answers, and nothing keeps the two together.

The question: how do some 370 routes get a description that is true, and stays true?

## Decision drivers

- A description that is wrong is worse than none: clients are built on it.
- No handler should change what it answers because it is described.
- What keeps the description true must run where every change runs: in the tests.
- The work must be doable in one piece for the whole API, not route by route over months.

## Considered options

1. Write the types by hand, route by route, from reading each handler.
2. Take the types from the handlers where they have them, write types beside the handlers that build maps, and hold every exchange the tests make against the types.
3. Rewrite every handler to answer with a type, and describe from that.

## Decision outcome

Chosen option: **2**, with the check as its centre.

- **The check.** In the tests of `internal/server`, the handler is wrapped (`fitting`): the request and the answer of every exchange with a described route are decoded strictly into the route's `Request` and `Response` types. A member the type does not know, or a value of another kind, fails the test that made the exchange. An exchange with a route that names no types fails when it takes or answers JSON, unless the route is on a short list of exceptions with their reasons.
- **Answers from the handlers' types.** Where a handler answers with a type — a struct, or a map of a type — the route names that type. These cannot differ from the code.
- **Answers built member by member.** For each such route a type names the members of its answer and their types (`answers.go`), read from what the handler writes in the tests. The handler still builds its map; the check holds the two together for every answer a test sees. A member that is itself built member by member is described as an object, without its members.
- **Requests.** A request that a handler read into a type without a name is read into a named type now (`requests.go`); the handler uses it, so the two are one.
- **Exceptions**, each with its reason in the test: the Model Context Protocol endpoint (ADR-0012) and the OAuth endpoints, which their own specifications describe, and the shop's routes that hand the engine's answers on as they are (ADR-0251).

After this, 260 routes name their answer and 116 their request; the others answer no JSON — files, pictures, redirects, streams, empty answers.

ADR-0011 stays as it is; this record says how its description is kept true.

### Consequences

- Good: a client can read from the description what nearly every route takes and answers.
- Good: a handler that gains a member fails a test until its type has it — where a test sees the member.
- Bad: for the answers built member by member the guard is as good as the tests: a member no test produces is missing from the type, and the description, without anyone noticing. Rewriting those handlers to write their types (option 3) would close this and is left open.
- Bad: nested objects built member by member are described only as objects.
- Bad: the description still does not say which members a request needs.
- Neutral: the answer types were written by a script from what the handlers wrote in the tests, then read; the script is not part of the repository.

## Pros and cons of the options

### 1. By hand

Its strongest form: a person reading a handler sees every branch, also those no test takes, and writes a type that names them all.

- Good: no dependence on test coverage.
- Bad: some 370 handlers; and nothing holds the result to the code once it is written — the next change drifts.

### 2. From the handlers and the tests, held by a check

- Good: whole API at once, and the check stays.
- Bad: as complete as the tests.

### 3. Rewrite every handler

Its strongest form: the type the handler writes is the description; there is nothing to hold together and nothing to miss.

- Good: cannot drift, covers every branch.
- Bad: some 140 handlers change the code that produces their answers — each a chance to change an answer by mistake — for a description; better done handler by handler when each is touched, with the check already in place to catch a slip.
