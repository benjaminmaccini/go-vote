# go-vote

A command line application for handling elections.

Protocols are derived mainly from the contents and footnotes of [this series](https://en.wikipedia.org/wiki/Electoral_system) on electoral systems.

**Example:**
```golang
go-vote serve --candidate alice --candidate bob --protocol simpleMajority
```

# Contributing

This repository is hosted on [Github](https://github.com/benjaminmaccini/go-vote).

## Quickstart

Install [mise](https://mise.jdx.dev/getting-started.html), then from the project root:

```bash
mise install        # installs sqlc, staticcheck, sqlite
mise run install    # builds and installs the go-vote binary
```

Run `mise tasks` to list all available dev tasks.

You will also need [go](https://go.dev/dl/) (≥ 1.23) and the system sqlite3 headers (provided by Xcode Command Line Tools on macOS) for CGO.

## Contributing

### Workflows

Different things that need to be developed and how to do them

1. SQL Queries
	a. Edit `db/query.sql` and add it.
	b. Run `mise run db:generate`
2. Database
	a. Edit `db/schema.sql` directly.
	b. Run `mise run db:init` to (re)create the database.
3. API Endpoint
	a. Add API request and response payload to `pkg/web/api.go`
	b. Add a new handler to `pkg/web/handlers.go` and its path under `pkg/web/server.go`
4. Adding a protocol
	a. Follow `pkg/protocol/simple.go` as a template.
	b. Make sure to add tests and add to the `ProtocolCommandMap`.

### Style

- General
	- If possible, don't add new packages. Of course, if it's an extra convienent package, use it.
	- Core library of voting protocols that persist the results to a SQLite database, wrapped by a web service. Additional clients
	can "plug-in" to this via their own library in `/pkg`.
	- Err on the side of global utilities that other parts of the library can use
- Testing
	- Unit tests shouldn't be redundant. Rather than testing like an onion, test like sausage links.
	- HTTP tests are generated from the Open API spec
- DB
	- The core data model should be protocol agnostic and bashed into whatever data structure makes the most
	sense for calculating results.
	- Primary keys should be UUIDs. Based on what you [want](https://web.archive.org/web/20240914010055/https://www.ntietz.com/blog/til-uses-for-the-different-uuid-versions/) to do with them.
	UUID v7 is a good choice.

## TODO

- [ ] Update timestamps in database during election initialization
- [ ] Update API tests for concurrent elections
- [ ] Multi member constituency methods

### TODO Later

- [ ] Add [cryptographic tallying](https://web.archive.org/web/20200331140611/http://security.hsr.ch/msevote/seminar-papers/HS09_Homomorphic_Tallying_with_Paillier.pdf)
- [ ] Digital Signatures (multisignature?)
- [ ] Verifiable server state (version the same between server-client? Non-malicious server accepting votes?)
- [ ] Audit tables for SQLite
