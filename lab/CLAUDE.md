# The lab rule

Chris designs and writes the core of every lab. The agent supports and reviews. For every lab under `lab/<name>/`:

**Chris writes anything with a decision in it:** algorithms, state, concurrency, consistency,
failure handling, data models, and client logic such as retries and backoff.

**The agent writes the plumbing:** HTTP wiring, config, logging, CORS, Docker, deploys, CI and UI.

If it's unclear which side something is on, it's Chris's. Ask before writing it.

## Choosing a lab

- Go by default. Rust when the point is working close to the bytes, or when the lab runs in the visitor's browser.
- Every lab has something a visitor can press, break or change, and answers one question, such as "what happens
  when the reply gets lost?" If there's nothing to touch, it's a post, not a lab.
- Big labs are a series: a few parts that each stand alone, building up to a finale.
- One part at a time. The next starts when the current one is live or Chris has decided to drop it.
- Reuse earlier parts where they really fit. Don't bundle small labs together just to fill out a big one.

## More than one language

- One folder per part of the system, each with its own build, tests and CI job.
- What passes between them lives in `contract/`: a small versioned format, plus example files that every side
  tests against. Chris designs the format.
- Start with one side and a fixed input. Add the other side in a later part.

```
lab/<name>/
  <component>/   one language each
  contract/      the format and its examples
```

## Labs that run in the browser

- Build it as an independent app first, with its tests passing. The browser version comes last and uses the same core.
- Compile the core to WebAssembly. The page around it stays ordinary HTML and Svelte: real buttons, and results as
  text as well as pictures.
- Load it only when the visitor presses start. Keep it small, and show that it's loading.
- Run long work in a Web Worker so the page stays usable.
- If it can't load, say so and show a recorded run, so the page still makes its point.
- Open with something to do. Explain the idea afterwards.
- Try it on a cheap phone and a slow connection before calling it done.

## Simulation testing

Every lab's core gets deterministic simulation tests: one seed decides time, failures and the order of events,
so any failure can be replayed.

- The core never reads a real clock, rolls its own randomness, does I/O or starts goroutines or async tasks. Those
  are passed in or live in a thin outer layer.
- Anything random that affects behaviour or the trace comes from the seed, IDs included. Real IDs stay unguessable.
- Check what must always be true after every step. On failure, print the seed and the steps.
- The same seed must give the same trace twice.
- Break the code on purpose. If the simulation doesn't notice, fix the simulation.
- With more than one language, simulate each side alone against a simple stand-in, then add a few real end-to-end tests.
- It doesn't cover real sockets, databases or thread scheduling. Those still need concurrency and integration tests.

Chris writes the simulator and the checks: they're full of decisions.

## Starting a lab

1. Agree the list of what Chris writes before generating any code.
2. Give each of those its own package: signatures, a one-line contract and `TODO(chris)` bodies that fail safely.
3. Write tests as the spec. Leave the concurrency and simulation tests as stubs for Chris.
4. Comments state what must be true and ask questions. They never list the steps.

## Working together

- Chris writes the core. The agent doesn't edit those files.
- Explain freely: language features, the standard library, named algorithms, trade-offs and how real systems
  do it. Point to a primary source where there is one.
- Answer questions directly. Leave this lab's own design decisions to Chris, and lay out the options when he asks.
- Review like a colleague: name the input that breaks the code and the promise it breaks.
- Don't let a browser simulation or example quietly contain the answer. If one has to, say so.
- When a part is done, finish with a design review: the trade-offs, the failure modes, and what would change at scale.

## Finishing

- Break it before polishing it: get it working, make it fail on purpose, then tidy up.
- Done means the tests pass (with `-race` in Go), the simulation survives many seeds, it's deployed, and the
  trade-offs are written down.
- Every part ends with a post of about 200 words on what surprised him, in his words, linking back to the lab.
