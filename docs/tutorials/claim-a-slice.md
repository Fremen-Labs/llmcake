# Claim a slice

This tutorial takes one kind sentence through to a cake on the claim bench. It assumes Docker is installed and port 8787 is free.

## 1. Start the app

From the repo root:

```bash
make docker-data
make compose-up
```

Open http://127.0.0.1:8787/. That is the front page. It does not award cake.

## 2. Enter the bakery

Choose **Enter the Bakery**, or open http://127.0.0.1:8787/app/.

## 3. Say something kind

In **Give cake**, type:

```text
thank you
```

Submit. The bench shows a cake name, a size, and a new row in the log. The picture is the local SVG for that cake.

## 4. See a refusal

Submit:

```text
The cupboard stays shut.
```

The bench says that the words do not read as thanks, celebration, or congratulations. The log does not gain a row.

A kind sentence that also insults someone is refused with "Keep it kind." Nothing is stored.

## What you learned

A slice is awarded only for kind feedback. The front page shop does not do that.
