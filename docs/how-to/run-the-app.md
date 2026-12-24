# Run the app

## Workstation

```bash
make build
make docker-data
make compose-up
```

`make docker-data` must exit 0 before `make compose-up`. Do not start Compose by itself.

- Front page: http://127.0.0.1:8787/
- Claim bench: http://127.0.0.1:8787/app/
- Health: http://127.0.0.1:8787/v1/health

The container listens on `127.0.0.1:8787` only. Soteria uses 8766, 8770, and 8780 on this machine. Do not move llmcake onto those ports.

Stop it with `docker compose stop`. The ledger stays in `docker-data/`.

## MCP

See [Connect a bot with MCP](connect-mcp.md).

## Claim without the page

```bash
llmcake claim "thank you" --home docker-data
```

Exit 0 and a line starting with `ok` means a slice was awarded. Exit 2 means no cake.

## Checks

`make verify-fast` runs unit tests, lint, and the security scans. It does not open a browser. `make verify` also builds both pages and runs the Playwright checks against `/app/`.
