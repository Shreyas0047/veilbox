---
name: secret-audit
description: Audit staged git changes for leaked API keys, tokens, or .env files before pushing.
---

# Secret Audit Skill

1. Inspect `git status` and `git diff --cached` before any commit or push.
2. Ensure `.env`, `*.pem`, `*.key`, and credentials files are listed in `.gitignore`.
3. Never hardcode API keys (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GH_TOKEN`, database URLs) in source files.
