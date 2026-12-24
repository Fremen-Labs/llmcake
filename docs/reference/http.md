# HTTP

The server binds loopback unless `LLMCAKE_BIND` names an exact opt-in host. Requests are served only when `Host` is `127.0.0.1`, `::1`, or `localhost`. The field list is the OpenAPI file [api/openapi.yaml](../../api/openapi.yaml).

| Method and path | Result |
|---|---|
| `POST /v1/claims` | Body `{"feedback":"..."}`. 201 awards a slice. 422 `no-cake` refuses. |
| `GET /v1/claims` | Local awards, newest first when `order=desc`. |
| `GET /v1/cakes` | Shipped catalog plus cakes added on this install. |
| `POST /v1/cakes` | Add one cake type. See [Add a cake type](../how-to/add-a-cake-type.md). |
| `GET /v1/cakes/{id}` | One cake. |
| `GET /v1/cakes/{id}/svg` | Local SVG. No cake name in the markup. |
| `GET /v1/balance` | Awarded slices minus gear spend. |
| `GET /v1/gear` | Shop items with owned and equipped flags. |
| `POST /v1/gear/{id}` | Body `{"equip":true\|false}`. 201 on purchase or toggle. 422 if the install cannot pay. |
| `GET /v1/feed` | The local claim log. Same body as `GET /v1/claims`. |
| `GET /v1/health` | `{"ok":true}`. |
| `GET /` | Front page. |
| `GET /app/` | Claim bench. |

Refusal tokens include `empty`, `too-long`, `no-positive-phrase`, `negated`, `nullified`, `invalid-characters`, and `not-kind`. The bench maps those tokens to sentences. Unknown failures use "The cake did not go through. Try again."

The front page reads balance, gear, and feed from these routes. A failed fetch does not invent a balance.
