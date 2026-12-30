# 9. Build and deploy on danma

Status: accepted, 2026-12-30

## Context

GitHub-hosted jobs got stuck in the queue on 2026-12-30 and blocked a deploy. Danma now has a self-hosted Actions runner, but its user has no sudo, no Docker, and no working rootless Podman, so it cannot build a Dockerfile.

## Decision

- **`deploy.yml` runs on danma, `ci.yml` stays on `ubuntu-latest`.** The repository is public, so pull request code must not run on the production host. The runner kills any job that is not a push to `main`.
- **`crane` assembles the image, and there is no Dockerfile.** The image is distroless plus the static binary and `public/`, so one layer and a config are enough. `deploy.yml` is the only recipe.
- **The deploy job ships what the test job tested.** The test job packs the binary Playwright ran against and hands the layer over as an artifact. The job that holds the package token and the deploy key runs no npm or Go code.
- **The base image follows its `nonroot` tag**, so each deploy picks up base updates. `crane` is pinned by version and checksum.
- **The deploy step connects to `127.0.0.1`**, because the runner is on the host it deploys to. The key can only run `deploy-app` with a tag of this image, so the script must stay one line with no exported variables.
- **Go follows the latest 1.27 patch**, as the Dockerfile's `golang:1.27` image did, so the shipped binary gets standard library security fixes. Without `check-latest`, the runner would keep the first 1.27 it downloaded.
- **No `setup-go` or `setup-node` cache.** The runner keeps its module, npm, and browser caches on disk between jobs.

## Consequences

A change to `deploy.yml` cannot be tried on danma from a branch; its first run is the push that deploys it. If danma is down, nothing builds or deploys. Pull request checks can still wait for a GitHub-hosted machine.
