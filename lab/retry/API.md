# Retry lab API

Base URL: `https://retry-lab.kiilu.dev/retry/v1`. All bodies are JSON. Sessions expire after an hour of inactivity.

| Method & path | Body / headers | Responses |
| --- | --- | --- |
| `POST /sessions` | none | `201 {"session_id": "..."}` |
| `POST /sessions/{id}/payments` | `{"amount": 1000, "chaos": 0.4}`, optional `Idempotency-Key` header (max 128 chars) | `200 {"status":"charged","charge_id":"...","replayed":false}` <br> `503 {"error":"request_lost"}`: dropped before processing, no side effects <br> `504 {"error":"reply_lost"}`: processed (maybe charged), reply "lost" <br> `400`, `404 {"error":"no_session"}`, `429` |
| `GET /sessions/{id}` | none | `200 {"charges": 2, "attempts": 5}` |
| `GET /healthz` | none | `200 {"status":"awake"}` |

`chaos` is the total loss probability, 0 to 0.8. Half is spent losing requests, half losing replies.
The client decides when to retry (the playground tries up to 4 times per payment).
