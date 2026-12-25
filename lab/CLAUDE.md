# The lab rule

These labs exist so Chris learns by building. For every lab under `lab/<name>/`:

**Chris writes anything with a decision in it:** algorithms, state, concurrency, consistency,
failure handling, data models, and client logic such as retries and backoff.

**The agent writes the plumbing:** HTTP wiring, config, logging, CORS, Docker, deploys, CI and UI.

If it's unclear which side something is on, it's Chris's. Ask before writing it.

## Choosing a lab

- One at a time. A new lab starts when the current one is live or Chris has decided to drop it.
- Each lab answers one question a visitor can play with, such as "what happens when the reply gets lost?"

## Starting a lab

1. Agree the list of what Chris writes before generating any code.
2. Give each of those its own package: signatures, a one-line contract and `TODO(chris)` bodies that fail safely.
3. Write tests as the spec. Leave the concurrency test as a stub for Chris.
4. Comments state what must be true and ask questions. They never list the steps.

## While Chris writes

- Act as tutor and reviewer: explain concepts, point out bugs and edge cases, give hints. No solution code
  unless he asks for it outright.
- Don't let a browser simulation or example quietly contain the answer. If one has to, say so.
- When a part is done, review it, then run a mock walkthrough on it.

## Finishing

- Break it before polishing it: get it working, make it fail on purpose, then tidy up.
- Done means the tests pass with `-race`, it's deployed, and Chris can explain it without looking at the code.
- Every lab ends with a post of about 200 words on what surprised him, in his words.
