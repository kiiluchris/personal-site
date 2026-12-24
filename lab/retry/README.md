# Retry lab

The Go service behind the [retry playground](https://kiilu.dev/experiments/retry-playground/).

## Who writes what

Follows the [lab rule](../CLAUDE.md): Chris writes anything with a decision in it, the agent writes the plumbing.

- **`internal/core`** (Chris): sessions, idempotency keys, chaos, expiry.
- **`internal/ratelimit`** (Chris): how many requests each visitor gets.
- **Everything else** (agent): HTTP handlers (`internal/api`), CORS, body limits and logging
  (`internal/platform`), `main.go`, Docker, Fly and CI. Standard library only, no dependencies.

The `_test.go` files are the spec. They fail until the code is written.

## Run it

```sh
go test ./...                     # the spec (fails until both packages are done)
go test -race ./...               # once you write the concurrency tests
go run .                          # serves on :8080
```

Point the site at it: in `../../site/.env`, set `PUBLIC_LAB_URL=http://localhost:8080`, then `npm run dev`.

## Deploy to Fly.io (first time)

```sh
fly auth login
fly launch --no-deploy --copy-config   # keeps fly.toml; pick a unique app name if asked
fly deploy
fly certs add lab.kiilu.dev            # then add the DNS records Fly prints, in Cloudflare
```

In Cloudflare DNS, add the CNAME for `lab` that `fly certs` asks for, with the proxy **off** (grey cloud) so
Fly can issue the certificate. After that, pushes to `main` that touch `lab/retry/` deploy automatically
(see `.github/workflows/lab-retry.yml`; add a `FLY_API_TOKEN` secret from `fly tokens create deploy`).

Set a spending alert in the Fly dashboard. Machines stop when idle, so a quiet month should cost little or nothing.

## Questions worth being able to answer

- Why is a lost reply worse than a lost request?
- What if two retries with the same key arrive at the same moment?
- Where should the key come from, and how long should the server remember it?
- What changes if the store is Postgres instead of memory, or there are two machines?
- What does a rate limiter in memory stop doing properly once there are two machines?
