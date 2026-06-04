# SQL migrations (`golang-migrate`)

Put versioned migrations here (`*.sql` or subfolders depending on migrate layout — see [`golang-migrate` docs](https://github.com/golang-migrate/migrate)).

Example filenames:

```
000001_init.up.sql
000001_init.down.sql
```

Run from the **`deploy/`** directory (Compose resolves **`./db/migrations`** relative to these compose files):

```bash
docker compose --profile migrate run --rm db-migrate
```

Rollback one revision (Compose reads **`.env`** for DB credentials):

```bash
docker compose --profile migrate-down run --rm db-migrate-down
```

Override how many revisions to rollback:

```bash
MIGRATE_DOWN_STEPS=3 docker compose --profile migrate-down run --rm db-migrate-down
```

Passwords containing `@`, `:`, `%`, `#` must be URL-encoded inside the connection URL or migrations will fail to connect.
