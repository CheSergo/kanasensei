# Publishing to GitHub

Checklist before `git push` to a **public** repository.

## 1. Rotate secrets (if they were ever in git)

The old `Makefile` and `config.development.yaml` contained real credentials. **Change them on your servers** even after sanitizing the repo:

- PostgreSQL password
- SMTP mailbox password
- SSH/sudo password on the VPS

## 2. Verify no secrets in the working tree

```bash
rg -i 'password|secret|185\.154|admin123' --glob '!*.example' --glob '!SECURITY.md' --glob '!GITHUB_PUBLISH.md'
```

Should return nothing sensitive.

## 3. Create the GitHub repository

1. [New repository](https://github.com/new) — name: `kanasensei` (or your choice)
2. Do **not** add README/license if this folder already has them
3. Public visibility when ready

## 4. Initial push (from repo root)

```bash
git init   # skip if already a repo
git add .
git status   # confirm no api.env, Makefile.local, backup.sql
git commit -m "Initial public release: Kana Sensei monorepo"
git branch -M main
git remote add origin https://github.com/CheSergo/kanasensei.git
git push -u origin main
```

## 5. If git history already contained secrets

Do **not** only delete files in the latest commit — scrub history or create a **fresh repo** without old history:

```bash
# Option A: new orphan branch (loses history)
git checkout --orphan main-clean
git add .
git commit -m "Initial public release"
git branch -D main
git branch -m main
git push -f origin main   # only if you accept rewriting remote
```

Or use [BFG Repo-Cleaner](https://rtyley.github.io/bfg-repo-cleaner/) on a clone.

## 6. GitHub repository settings

- **About:** description + link `https://kanasensei.ru`
- **Topics:** `go`, `vue`, `postgresql`, `japanese`, `rest-api`, `docker`
- Pin the repository on your profile
- Enable **Dependabot** (optional) and **Actions** (workflow in `.github/workflows/api.yml`)

## 7. Resume / portfolio line

> Personal project — Kana Sensei ([GitHub](https://github.com/CheSergo/kanasensei)) — Go REST API, PostgreSQL, Docker; live at kanasensei.ru
