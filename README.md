# key-management-service

Public key storage for auth services.

An auth service that signs JWTs with asymmetric keys publishes its public keys
here; consumers fetch them to verify tokens. Keys are removed once they age out
of the retention window.

This is a Go port of [fossapps/key-management-service](https://github.com/fossapps/key-management-service),
rebuilt on the weeb-vip Go service layout (gqlgen federation, cobra, gorm,
golang-migrate, zerolog, Prometheus, OpenTelemetry).

## API

The service speaks Apollo-federated GraphQL on `/graphql`.

```graphql
type Key @key(fields: "id") {
    id: ID!
    body: String!
}

type Query {
    keys: [Key!]!
}

type Mutation {
    registerPublicKey(publicKey: String!): Key!
}
```

Keys are identified by a prefixed ULID, e.g. `key_01KZHWRESFSF4H670Y4W60PFRX`.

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

Other routes: `/ui/playground` (GraphQL playground), `/healthcheck`, `/metrics`.

## Securing operations

Each GraphQL operation is guarded by the `@protected(operation: "...")`
directive, which checks the request against a rule configured for that
operation. Rules are supplied as JSON in `SECURITY_RULES`:

```json
{
  "registerPublicKey": {"header": "x-api-key", "value": "some-shared-secret"}
}
```

An operation with no rule is left unguarded — matching the behaviour of the
service this was ported from. In the example above `keys` stays public (so
verifiers can fetch public keys freely) while `registerPublicKey` requires the
shared secret.

## Commands

```bash
go run cmd/main.go serve                          # start the GraphQL server
go run cmd/main.go migrate up                     # run pending migrations
go run cmd/main.go migrate down                   # roll migrations back
go run cmd/main.go archive-keys --key-ttl-hours 72 # drop keys past the retention window
```

`archive-keys` is intended to run on a schedule; it deletes every key created
more than `--key-ttl-hours` hours ago (default 72).

## Configuration

Everything is read from the environment, with the defaults below.

| Variable           | Default                                | Purpose                        |
|--------------------|----------------------------------------|--------------------------------|
| `PORT`             | `3000`                                 | HTTP port                      |
| `ENV`              | `development`                          | environment label on metrics   |
| `VERSION`          | `x.x.x`                                | reported by `ApiInfo`          |
| `DBHOST`           | `localhost`                            | MySQL host                     |
| `DBPORT`           | `3306`                                 | MySQL port                     |
| `DBNAME`           | `weeb`                                 | database                       |
| `DBUSERNAME`       | `weeb`                                 | user                           |
| `DBPASSWORD`       | `mysecretpassword`                     | password                       |
| `DBSSL`            | `false`                                | TLS mode passed to the driver  |
| `DBMIGRATIONTABLE` | `__migrations_key-management-service`  | migration bookkeeping table    |
| `SECURITY_RULES`   | *(unset)*                              | JSON operation rules, see above |
| `KEY_RETENTION_HOURS` | `168`                               | how far back `keys` looks; `0` serves every key |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317`            | OTLP trace endpoint            |

## Development

```bash
docker compose up -d mysql   # local database
make migrate                 # create the keys table
go run cmd/main.go serve

make test                    # unit tests
make gql                     # regenerate GraphQL code after a schema change
make mocks                   # regenerate gomock doubles after an interface change
```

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
