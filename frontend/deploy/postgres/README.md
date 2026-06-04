# Postgres locale (Russian)

Compose uses the **official** image **`postgres:16-bookworm`** and:

```text
POSTGRES_INITDB_ARGS=--encoding=UTF8 --locale-provider=icu --icu-locale=ru-RU
```

That uses PostgreSQL’s **ICU** collation provider (sorting rules for Russian) and does **not** require the OS to have a glibc locale named `ru_RU.UTF-8`. If you saw:

`initdb: error: invalid locale name "ru_RU.UTF-8"`

that comes from **`--locale=ru_RU.UTF-8`** (libc provider) when the image has not run `locale-gen` for that locale.

### Notes

- **ICU `ru-RU` vs libc `ru_RU.UTF-8`**: sorting can differ slightly; ICU is the usual choice in containers.
- **First init only**: these flags apply when the Postgres **data volume is empty**. After a failed init, remove the volume and run `up` again.
- If you **must** match libc `LC_COLLATE='ru_RU.UTF-8'` exactly, extend `postgres:16-bookworm` with `locales` + `locale-gen`, then use `--locale=ru_RU.UTF-8` (no ICU).
