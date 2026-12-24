# Retry lab

The Go service behind the [retry playground](https://kiilu.dev/experiments/retry-playground/).

## Who wrote what

- **`internal/core`**: the interesting part, yours to write: sessions, idempotency keys, chaos, expiry.
  The tests in `core_test.go` are the spec. They fail until you implement `core.go`.
- **Everything else**: plumbing. HTTP handlers (`internal/api`), rate limiting, CORS, body limits and
  logging (`internal/platform`), and `main.go`. Standard library only, no dependencies.

## Run it

```sh
go test ./...                     # the spec (fails until core is done)
go test -race ./internal/core     # once you write the concurrency test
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

## Ideas for the interview walkthrough

- Why is a lost reply worse than a lost request?
- What if two retries with the same key arrive at the same moment?
- Where should the key come from, and how long should the server remember it?
- What changes if the store is Postgres instead of memory, or there are two machines?
