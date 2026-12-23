# llmcake

llmcake gives a bot a slice of cake when a person is being courteous, celebratory, or congratulatory. Positive feedback is the only input.

Bots get cake based on positive feedback.

Build the binary with `make build` and put `bin/llmcake` on your `PATH`. The program runs on a workstation. A container build is in the Dockerfile. The page is the Vue app in `web/`.

The local ledger, once a claim is awarded, stores that normalized feedback in the clear, because the text is the claim. It stores nothing else. Do not put secrets in the praise.

The technical design is in [docs/design.md](docs/design.md). `make verify-fast` lints the tree and runs the security scans.
