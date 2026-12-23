---
name: containerize-app
description: Package a local project into a clean, rootless Podman Containerfile and compose.yaml.
---

# Containerize App Skill

1. Use minimal official base images (`node:22-alpine`, `python:3.12-slim`, `golang:1.24-alpine`).
2. Never bake `.env` secrets or `node_modules` into the image; use `.containerignore`.
3. Verify the container builds and starts cleanly with `podman build` and `podman compose up`.
