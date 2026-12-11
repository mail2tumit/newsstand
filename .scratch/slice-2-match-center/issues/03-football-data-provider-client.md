# 03: football-data.org provider client

**What to build:** A small, testable Go client for the parts of `football-data.org` the sync needs, with the token supplied by configuration and never read outside the worker.

The client wraps `https://api.football-data.org/v4` with an injected `*http.Client`, a per-request timeout, and the `X-Auth-Token` header populated from configuration. It exposes only two operations: list the configured competitions, and list the matches for one competition within a date window. Responses are decoded into provider-shaped structs, not the database models, so the sync owns the mapping.

Errors map to something the caller can act on: a 429 or 403 means the request budget is exhausted and should be reported distinctly from a 5xx or a malformed body. Tests run against an `httptest` server and assert the outgoing request (path, query, header), the decoding of a recorded response, and the error mapping for 429, 5xx, and invalid JSON. No test contacts the real API or needs a token.

**Blocked by:** none.

**Status:** ready-for-agent

- [ ] A client type takes configuration (base URL, token), an `*http.Client`, and a timeout, and sends the auth header on every request.
- [ ] It exposes competition listing and match listing by competition and date window, and nothing else.
- [ ] Provider JSON decodes into provider-shaped structs covering competition code, name and emblem, team identity, name, short name, crest and colours, and match kick-off, status and scores.
- [ ] HTTP errors map to typed errors distinguishing an exhausted request budget from a server error and a decode failure.
- [ ] Every request carries the configured timeout and fails cleanly on a cancelled context.
- [ ] Tests use `httptest` to assert request shape, decoding from fixtures, and the 429, 5xx, and malformed-body paths.
- [ ] A fixture test pins the date-window boundary behaviour (`dateFrom`/`dateTo` inclusivity) rather than assuming it, and the sync's window is documented in UTC dates.
- [ ] No test reads the real API, the network, or `FOOTBALL_DATA_API_TOKEN`.
- [ ] Go tests, `go vet`, and formatting pass.

## Comments
