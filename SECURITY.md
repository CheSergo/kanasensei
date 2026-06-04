# Security

## Reporting

If you discover a security issue, please open a [GitHub Security Advisory](https://github.com/CheSergo/kanasensei/security/advisories/new) or contact the maintainer privately. Do not post live exploits in public issues.

## Secrets

Never commit:

- `api/Makefile.local`
- `api/deploy/env/api.env`, `postgres.env`, `frontend.env`, `.env`
- Real database or SMTP passwords in YAML, Makefiles, or shell scripts

Use the tracked `*.example` files and set secrets only on the server or in your local gitignored files.

## Before making this repository public

If the project was previously private or contained real credentials in git history:

1. **Rotate** PostgreSQL, SMTP, and SSH passwords.
2. Review `git log` and history scanning tools for leaked secrets; consider [BFG Repo-Cleaner](https://rtyley.github.io/bfg-repo-cleaner/) if passwords were committed.
3. Confirm `Makefile`, `config.development.yaml`, and deploy examples contain placeholders only.

## Production hardening (operational)

- Run the API behind HTTPS (reverse proxy).
- Set strong `DB_PASSWORD` and restrict Postgres to internal networks.
- Keep rate limiting enabled in production (`-limiter-enabled=true`).
- Use real SMTP only with app-specific mailbox credentials stored in env files, not in the image.
