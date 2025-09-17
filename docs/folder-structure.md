# Folder Structure

```
tform-be/
├── cmd/
│   └── server/
│       └── main.go                # app entrypoint
│
├── internal/                      # private app code
│   ├── api/
│   │   └── dependencies.go        # DI container
│   │   ├── router.go              # wires routes from all domains
│   │
│   ├── config/                    # env/config parsing
│   │   ├── config.go
│   │   └── user.go
│   │
│   ├── db/
│   │   ├── query/                 # raw SQL for sqlc (CQRS split if needed)
│   │   │   ├── pg_form_query.sql
│   │   │   ├── pg_form_command.sql
│   │   │   ├── pg_response_query.sql
│   │   │   └── pg_response_command.sql
│   │   ├── generated/             # sqlc generated Go code
│   │   │   ├── form_query.sql.go
│   │   │   ├── form_command.sql.go
│   │   │   ├── response_query.sql.go
│   │   │   └── response_command.sql.go
│   │   └── sql.go                  # db connection setup
│   │
│   ├── form/                      # domain: form
│   │   ├── model.go
│   │   ├── repository.go          # interface (CQRS style: QueryRepo, CommandRepo)
│   │   ├── repository_pg_query.go # Postgres query impl (sqlc)
│   │   ├── repository_pg_cmd.go   # Postgres command impl (sqlc)
│   │   ├── service.go             # business logic, uses repos
│   │   ├── handler.go             # HTTP handler
│   │   └── routes.go              # registers routes
│   │
│   ├── response/                  # domain: response (same CQRS split)
│   │
│   └── middleware/
│       ├── auth.go                # JWT
│       ├── logging.go
│       └── recovery.go
│
├── migrations/                    # SQL migration files
│   ├── 001_init.sql
│   ├── 002_add_user.sql
│   └── 003_add_form.sql
│
├── pkg/                           # reusable libs
│   ├── logger/
│   │   └── logger.go
│   ├── auth/
│   │   └── jwt.go
│   └── utils/
│       └── hash.go
│
├── sqlc.yaml                      # sqlc config
├── go.mod
├── go.sum
└── .env
```
