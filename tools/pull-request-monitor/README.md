# Pull request monitor

This repository contains a small Go service that monitors explicitly configured
GitHub.com repositories for Dependabot pull requests whose branches are behind
their base branch. It asks Dependabot to rebase by posting `@dependabot rebase`
to the pull request.

## Configuration

Copy [`config.example.toml`](config.example.toml) and configure the repositories
to monitor. The default polling interval is one hour and the default rebase
request cooldown is 24 hours.

Add one `[[repositories]]` block for every repository to monitor:

```toml
poll_interval = "1h"
rebase_request_cooldown = "24h"
dry_run = true
database_path = "./data/monitor.sqlite"
dashboard_address = ":8080"

[[repositories]]
owner = "phpDocumentor"
name = "phpdocumentor"

[[repositories]]
owner = "phpDocumentor"
name = "guides"

[[repositories]]
owner = "phpDocumentor"
name = "pull-request-monitor"
```

Repositories can be temporarily disabled without removing them:

```toml
[[repositories]]
owner = "phpDocumentor"
name = "old-project"
enabled = false
```

The configured repositories are used by both the Dependabot monitor and the
dashboard.

Set `dry_run = true` while validating the configuration. Dry-run mode reads
GitHub but never creates comments.

The service reads its token from `GITHUB_TOKEN_FILE`, or from `GITHUB_TOKEN` as
a fallback. A fine-grained PAT should be restricted to the configured
repositories and have:

- Contents: read-only
- Pull requests: read and write
- Issues: read and write

## Docker Compose

The example deployment in
[`docker-compose.example.yml`](docker-compose.example.yml) uses Docker secrets
for the PAT and persists SQLite under `./data`.

```sh
mkdir -p config data secrets
cp config.example.toml config/config.toml
printf '%s' 'github_pat_here' > secrets/github_token
docker compose -f docker-compose.example.yml up -d
```

Change `dry_run` to `false` after checking the logs:

```sh
docker compose -f docker-compose.example.yml logs -f
```

The dashboard is available at [http://localhost:8080](http://localhost:8080).
It shows the latest open Dependabot pull requests from every configured
repository and refreshes every 60 seconds. The health endpoint is available at
`/healthz`.

The dashboard also shows the GitHub Actions check status for each Dependabot
pull request: passing, failing, pending, no checks, or unknown when GitHub
cannot be queried.

## Local development

The included `Makefile` provides the common local commands:

```sh
make check
make build
make docker-build
```

Run one scan with:

```sh
GITHUB_TOKEN=github_pat_here make run-once
```

The `run-once` target uses `config.toml` by default. Create it from the example
before running the target:

```sh
cp config.example.toml config.toml
```

Run only the tests with:

```sh
make test
```
