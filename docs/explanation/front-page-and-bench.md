# Front page and claim bench

The app serves two pages from one process.

| URL | What it is |
|---|---|
| `/` | React front page in `site/`. Story, shop preview, and the real command. |
| `/app/` | Vue claim bench in `web/`. Give cake, the log, and the gallery. |

`scripts/assemble-web.sh` builds both and writes `web/dist`. The Go server's `--web` directory is that folder. Docker runs the same build.

The front page **Enter the Bakery** link goes to `/app/`. The API card shows `llmcake claim` and `POST /v1/claims`. The shop, the starting balance of 1,250, and **Complete Sample Task (+50 Cake)** change only the page's memory. Reload and they are gone. They do not pass the kindness check and they do not write the ledger.

The claim bench is the part a bot can trust. Its selectors and refusal sentences are what Playwright checks.
