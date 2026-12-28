# Retry lab

The Go service behind the [retry playground](https://kiilu.dev/experiments/retry-playground/).

## What's inside

- **`internal/core`**: sessions, idempotency keys, chaos, expiry.
- **`internal/ratelimit`**: how many requests each visitor gets.
- **`internal/api`**, **`internal/platform`**: HTTP handlers, CORS, body limits and logging.

Standard library only, no dependencies. I'm writing `core` and `ratelimit` myself; the plumbing around them was
built with an AI agent. The `_test.go` files are the spec, and fail until the code behind them is written.

## Run it

```sh
go test ./...                     # the spec (fails until both packages are done)
go test -race ./...               # once you write the concurrency tests
go test -run Simulation -v ./...  # the seeded simulations, skipped until written
go run .                          # serves on :8080
```

Point the site at it: in `../../site/.env`, set `PUBLIC_LAB_URL=http://localhost:8080`, then `npm run dev`.

## Deploy to Fly.io (first time)

```sh
fly auth login
fly launch --no-deploy --copy-config   # keeps fly.toml; pick a unique app name if asked
fly deploy --ha=false                  # one machine; Fly's default is two
fly scale show                         # check that the count is 1
fly certs add retry-lab.kiilu.dev      # prints the DNS records to add in Cloudflare
fly certs check retry-lab.kiilu.dev    # once the records are in
```

It has to be one machine: sessions live in memory, so a second machine wouldn't know about them.

In Cloudflare DNS, add the records `fly certs add` prints for `retry-lab`, with the proxy **off** (grey cloud). That
lets Fly issue the certificate, and lets the rate limiter see each visitor's own address instead of Cloudflare's.

Each lab gets its own name, one level deep (`<lab>-lab.kiilu.dev`): Cloudflare's free certificate doesn't cover
anything deeper, should a lab ever go behind its proxy.

After that, pushes to `main` that touch `lab/retry/` deploy automatically
(see `.github/workflows/lab-retry.yml`; add a `FLY_API_TOKEN` secret from `fly tokens create deploy`).

Set a spending alert in the Fly dashboard. Machines stop when idle, so a quiet month should cost little or nothing.

## Questions worth being able to answer

- Why is a lost reply worse than a lost request?
- What if two retries with the same key arrive at the same moment?
- Where should the key come from, and how long should the server remember it?
- What changes if the store is Postgres instead of memory, or there are two machines?
- What does a rate limiter in memory stop doing properly once there are two machines?
