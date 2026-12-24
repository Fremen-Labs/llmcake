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
| `GET /v1/health` | `{"ok":true}`. |
| `GET /` | Front page. |
| `GET /app/` | Claim bench. |

Refusal tokens include `empty`, `too-long`, `no-positive-phrase`, `negated`, `nullified`, `invalid-characters`, and `not-kind`. The bench maps those tokens to sentences. Unknown failures use "The cake did not go through. Try again."

There is no balance, gear, or public feed route. The front page shop does not call this API.
