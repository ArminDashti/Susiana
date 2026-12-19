# Self-learning (for AI coding agents)

This file makes any coding agent **self-improving**: recognize a hard-won
"golden path" during a task and persist it so the next session starts already
knowing it, instead of rediscovering how to reach the DB, where the creds live,
how to deploy, or how to verify a change live.

It works with any agent that reads a standing instructions file (Codex, Zed,
Aider, Gemini CLI, …). Richer, tool-native installs exist too — a Claude Code
**skill** (`skills/self-learning/SKILL.md`) and a **Cursor rule**
(`.cursor/rules/self-learning.mdc`); see the README. This file is the portable,
lowest-common-denominator version.

## The loop

**1. Recognize the moment.** Any one of these is a cue:
- a task only worked after several attempts, wrong turns, or a correction;
- you discovered project facts you didn't know up front — where creds/env vars
  live, a non-obvious command, a required sequence, a gotcha;
- an operational workflow likely to recur (reach the dev/prod DB, deploy, run
  migrations, seed data, verify live, tail the right logs);
- the user says "remember this" / "don't make me re-explain this next time".

Act on the cue immediately — **don't ask permission first**. Capture it, then
tell the user what you saved and where. They can always edit or delete it.

**2. Capture it where your tool auto-loads knowledge next session:**
- Claude Code / any Agent Skills client → a new `skills/<name>/SKILL.md`
- Cursor → a new `.cursor/rules/learned/<name>.mdc`
- Otherwise → append a dated entry under [Learned](#learned) below, or to your
  project's notes/memory file.

Capture the **procedure** (commands, paths, the required order, gotchas) — not a
one-off answer — and the **failures** too: the approaches you ruled out and why,
so next time skips the dead-ends.

**3. Reuse.** Next session the persisted entry loads automatically (by skill/rule
description, or because this file is always read) and you start from the golden
path.

## Promotion rule

A saved entry is authoritative — future sessions trust it without re-deriving it.
Only promote a session to a durable entry when **all three** hold:

1. **A passing check** — the path was actually verified (a test passed, the
   command exited clean, the repro reproduced, the build went green). Record it.
   "Seemed to work" doesn't count.
2. **A named failure pattern** — you can name the failure it avoids or diagnoses,
   not a vague "sometimes it breaks".
3. **At least one ruled-out dead-end** — a concrete approach you tried and
   eliminated, with the reason.

If any is missing, it isn't durable yet — leave a tentative note (marked
unverified) or skip it. This keeps confident guesses out.

## Rules

- **Never write secret values** — no tokens, passwords, connection strings, or
  API keys. Record only *where* a secret lives (env var name, config/selector,
  secret manager). Reproducing a secret into a shared file leaks it.
- **A one-line fact or correction** → put it in lightweight notes/memory, not a
  whole rule or skill.
- **A genuine one-off** unlikely to recur → skip it.
- **Capture procedures, not answers** — teach how to approach the class of
  problem, so it generalizes next time.

## Learned

<!-- When no richer mechanism is available, append dated golden-path entries here.
     Format: ### YYYY-MM-DD — <title>  /  **Goal**, **Steps**, **Gotchas**,
     **What didn't work**. Keep secrets out — point to where they live. -->

## Learned User Preferences

- Keep all susiana Docker lifecycle commands under one `susiana` CLI. With no app selector a command applies to both apps (`susiana rebuild` rebuilds api then webui); an optional `api|webui` selector targets one app (`susiana rebuild api`, `susiana api rebuild`), not separate per-app aliases.
- Name the lifecycle rebuild command `rebuild` rather than `reinstall`.
- When asked to rebuild for local Docker, bring up the API first, then the webui.
- Do not run destructive reinstalls that remove data (`--remove-data=yes`, `down -v`) on the API without explicit confirmation.

## Learned Workspace Facts

- The Docker stack is named `susiana` (top-level `name:` in both compose files, and `COMPOSE_PROJECT` in `susiana-cli/index.js`) with containers `susiana-api`, `susiana-webui`, and `susiana-pgsql`. Both apps share this one compose project; the CLI scopes status and legacy cleanup by service name and never uses `--remove-orphans`, since that would remove the other app's containers. `susiana-pgsql` is defined in `susiana-api/docker-compose.yml`.
- The API compose file uses the external Docker network `susiana-net` (overridable via `DOCKER_NETWORK`), which must exist before `up`.
- The lifecycle CLI lives in `susiana-cli/` at the repo root (Node built-ins only), linked globally with `npm link`; per-app config and logs live under `%LOCALAPPDATA%\SusianaApi` and `%LOCALAPPDATA%\SusianaWebui`.
- Published ports are set by `SUSIANA_API_PORT` (default 8200) and `SUSIANA_WEBUI_PORT` (default 5178).
- On this machine port 5178 is held by another project's `helix-webui` container, so the local webui runs on 5179.
- The API image builds from the lowercase `susiana-api/dockerfile` through a `build:` section in `susiana-api/docker-compose.yml`.
- Postgres 18 data lives in the named volume `susiana-pgdata-18`; removing it deletes the database data. The pre-upgrade Postgres 16 volume `susiana-pgdata` is kept as a fallback.
- The webui sidebar menu is defined in `susiana-webui/src/components/AppShell.vue`, and routes are defined in `susiana-webui/src/router/index.ts`.
- Containers of this app under an older compose project (e.g. `susiana-api`, `susiana-webui`, or a manual `docker compose up`) are removed by `susiana-cli/index.js` (`legacyContainers`) before `up`, so the container names can be recreated under the `susiana` project.
- The webui font is Inter: `@fontsource/inter` is imported in `susiana-webui/src/assets/index.css`, and `font-sans` maps to Inter in `tailwind.config.js`.

## Git workflow (required)

After any change, always:
1. Commit the change on a new branch and push it to GitHub (`origin`).
2. Create a pull request for it.
3. Merge the pull request into the `main` branch.
4. Make sure everything is committed and pushed to GitHub, and that local `main` is pulled and in sync with `origin/main`.
