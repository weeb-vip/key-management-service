# key-management-service

Public key storage for auth services.

An auth service that signs JWTs with asymmetric keys publishes its public keys
here; consumers fetch them to verify tokens. Keys are removed once they age out
of the retention window.

This is a Go port of [fossapps/key-management-service](https://github.com/fossapps/key-management-service),
rebuilt on the weeb-vip Go service layout (gqlgen federation, cobra, gorm on
Postgres, golang-migrate, zerolog, Prometheus, OpenTelemetry), and is a
drop-in replacement for it: same schema, database, configuration names and
command lines.

## API

The service speaks Apollo-federated GraphQL on `/graphql`. Its schema is,
type for type, the one the .NET service publishes (`graph/sdl_test.go` checks
it against a recording of the live SDL), so it can take that service's place
in the federated graph without consumers noticing:

```graphql
type Key @key(fields: "id") {
    id: String!
    body: String!
}

type Query {
    keys: [Key!]!
}

type Mutation {
    registerPublicKey(publicKey: String!): Key
}
```

Keys are identified by a prefixed ULID, e.g. `key_01KZHWRESFSF4H670Y4W60PFRX`.

`registerPublicKey` returns the key only after the INSERT has committed. Any
failure, including at COMMIT, returns `null` and an error, never an id for a
key that was not stored. Each request uses its own pooled connection.

`keys` only returns keys created within the retention window
(`KEY_RETENTION_HOURS`, default 168 = 7 days). A verifier only ever needs a key
that can still verify an unexpired token, so serving older ones just makes the
response grow without bound. The window must exceed the longest token TTL plus
the longest time a signer keeps signing with one key — including the time it
cannot rotate because registration is failing. Older keys stay in the table
until `archive-keys` removes them; `0` disables the filter.

Errors carry a stable code under `extensions.code`:

| Code                     | Meaning                                       |
|--------------------------|-----------------------------------------------|
| `KEY_NOT_FOUND_EXCEPTION`| the requested key does not exist               |
| `OPERATION_NOT_PERMITTED`| the request failed the operation's security rule |
| `INTERNAL_SERVER_ERROR`  | anything else (e.g. the database); details are logged, not returned |

Other routes: `/livez` (process is up), `/readyz` (database reachable),
`/healthcheck` (alias of `/livez`), `/ui/playground`, `/metrics`.

## Securing operations

Each GraphQL operation is guarded by the `@protected(operation: "...")`
directive, which checks the request against a rule configured for that
operation. Rules use the .NET service's configuration names:

```bash
Security__Rules__registerPublicKey__Header=Origin
Security__Rules__registerPublicKey__Value=http://cosmo-router.weeb.svc.cluster.local
```

The request must carry the header exactly once with exactly that value
(header name case-insensitive, value exact). An operation with no rule is left
unguarded, as in the .NET service; in production `keys` stays public so
verifiers can fetch keys, while `registerPublicKey` only accepts calls through
the in-cluster router. A rule with only a header or only a value is a startup
error rather than an open operation.

## Commands

```bash
go run cmd/main.go serve                          # start the GraphQL server
go run cmd/main.go migrate up                     # run pending migrations
go run cmd/main.go migrate down                   # roll back (drops the index only, never the keys table)
go run cmd/main.go archive-keys --key-ttl-hours 72 # drop keys past the retention window
```

The .NET service's command lines work too, so the existing deployment runs
this image unchanged: `server start` (= `serve`), `db migrate`
(= `migrate up`) and `db archive_keys` (= `archive-keys`). The image installs
the binary as both `./main` and `./key-management-service`.

`archive-keys` hard-deletes every key created more than `--key-ttl-hours`
hours ago (default 72, as in the .NET service). Nothing schedules it today;
if it is scheduled, keep `--key-ttl-hours` at or above `KEY_RETENTION_HOURS`.

## Configuration

Everything is read from the environment. The database settings use the .NET
service's `DatabaseConfig__*` names, so the existing configmap works as is.

**`DBHOST`, `DBNAME`, `DBPORT`, `DBUSERNAME`, `DBPASSWORD`, `DBSSL` are
ignored on purpose.** The shared graphql chart injects them into every
service, key-management included, pointing at an unrelated database.

| Variable                   | Default         | Purpose                        |
|----------------------------|-----------------|--------------------------------|
| `DatabaseConfig__Host`     | `localhost`     | Postgres host                  |
| `DatabaseConfig__Port`     | `5432`          | Postgres port                  |
| `DatabaseConfig__Database` | `keymanagement` | database                       |
| `DatabaseConfig__User`     | `postgres`      | user                           |
| `DatabaseConfig__Password` | *(empty)*       | password                       |
| `DatabaseConfig__SslMode`  | `disable`       | Postgres `sslmode` (the .NET service always disabled TLS) |
| `Security__Rules__<op>__Header` / `__Value` | *(unset)* | operation rules, see above |
| `KEY_RETENTION_HOURS`      | `168`           | how far back `keys` looks; `0` serves every key |
| `PORT`                     | `3000`          | HTTP port                      |
| `ENV`                      | `development`   | environment label on metrics   |
| `VERSION`                  | `x.x.x`         | reported in logs               |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | OTLP trace endpoint        |

`DatabaseConfig__MigrationTableName` (EF Core's history table) is not read;
see below.

## Migrations

`db/migrations` takes over a database the .NET service created with EF Core:

1. `keys` baseline: `CREATE TABLE IF NOT EXISTS` with exactly EF's columns and
   `pk_keys` primary key. A no-op on the existing database; on an empty one it
   creates the table the .NET image expects.
2. `idx_keys_created_at`, built `CONCURRENTLY` so inserts are never blocked.

golang-migrate records its history in `schema_migrations_key_management_go`.
EF Core's `__migrations_key_management` is never read or written, so the .NET
image can be rolled back to and still finds its history as it left it. No
down migration drops a table.

If the index build is interrupted (e.g. the job is killed), golang-migrate
marks version 2 dirty and Postgres may keep an INVALID `idx_keys_created_at`.
To recover: `DROP INDEX CONCURRENTLY IF EXISTS idx_keys_created_at;`, then
`UPDATE schema_migrations_key_management_go SET version = 1, dirty = false;`,
then run the migrations again. The keys table is unaffected either way.

## Development

```bash
docker compose up -d postgres  # local Postgres 15, the production version
export DatabaseConfig__Password=postgres
make migrate                   # create the keys table
go run cmd/main.go serve

make test                      # unit tests
make test-integration          # against that Postgres; each test uses a fresh database
make gql                       # regenerate GraphQL code after a schema change
make mocks                     # regenerate gomock doubles after an interface change
```

The integration tests (`integration-tests/keys`) build a database exactly as
the .NET service's EF migration left production, seed it, run the Go
migrations over it and check nothing was lost, then drive the real router
over HTTP: retention, the `Origin` rule, registration (including concurrent
registrations and a commit that fails) and federated entity lookup.

## Structure

| Path                            | Contains                                            |
|---------------------------------|-----------------------------------------------------|
| `cmd/`, `internal/commands/`    | CLI entry point and cobra commands                  |
| `graph/`                        | GraphQL schema and generated/hand-written resolvers |
| `internal/resolvers/`           | resolver logic, kept out of the generated files     |
| `internal/services/key/`        | business logic, transport agnostic                  |
| `internal/db/repositories/key/` | storage                                             |
| `internal/directives/`          | the `@protected` directive                          |
| `db/migrations/`                | SQL migrations                                      |
