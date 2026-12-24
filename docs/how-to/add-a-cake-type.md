# Add a cake type

A new cake is stored on this install and drawn as a local SVG. It does not change which cake a thank-you receives. Claims still use the shipped catalog.

## Write the body

Use a real cake. The description is one sentence, 40 to 200 characters, ending with a period. Colors are lowercase `#` plus six hex digits. The source is an `https` URL. The id is 2 to 64 characters of `a-z`, `0-9`, and `-`.

```bash
curl -sS -H 'Content-Type: application/json' \
  -d '{"id":"home-devils-food","name":"Devil'\''s food cake","origin":"United States","region":"americas","description":"A deep cocoa layer cake with a soft crumb and a smooth chocolate frosting.","shape":"round","layers":2,"base":"chocolate","filling":"none","frosting":"ganache","topping":"none","garnish":"none","colors":{"crumb":"#3b2414","frosting":"#2a1810","filling":"#3b2414","accent":"#f2e6d0"},"source":"https://en.wikipedia.org/wiki/Devils_food_cake"}' \
  http://127.0.0.1:8787/v1/cakes
```

A 201 response includes `Location: /v1/cakes/home-devils-food`. The sticker is `GET /v1/cakes/home-devils-food/svg`. The files are under `docker-data/custom-cakes/`.

## When it is refused

| Status | Meaning |
|---|---|
| 409 | That id is already in the shipped catalog or on this install. |
| 422 `schema` | A field does not match the catalog rules. |
| 422 `not-kind` | A name, origin, description, id, or source contains mean, hateful, or obscene text. The body does not repeat that text. |

Known cake names such as Devil's food cake, Better than sex cake, and Spotted dick are allowed. An insult next to those names is not.
