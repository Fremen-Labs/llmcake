import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { resolveCharNudge, pngOverlayStyle as vueStyle } from "../web/src/assets/gear/catalog.js";

const fixture = JSON.parse(readFileSync(new URL("../data/gear/slot-parity.json", import.meta.url), "utf8"));

const both = resolveCharNudge({ dx: 1, dy: 2, scale: 1.1, x: 9, y: 8 });
if (both.dx !== 1 || both.dy !== 2 || both.scale !== 1.1) {
  throw new Error(`precedence ${JSON.stringify(both)}`);
}
const legacy = resolveCharNudge({ x: -2, y: 4 });
if (legacy.dx !== -2 || legacy.dy !== 4 || legacy.scale !== 1) {
  throw new Error(`legacy ${JSON.stringify(legacy)}`);
}

const vueHead = vueStyle(fixture.items.head, fixture.offsets, fixture.current, fixture.baseline);
const vueHand = vueStyle(fixture.items.hand, fixture.offsets, fixture.current, fixture.baseline);

let react;
try {
  react = await import(pathToFileURL(new URL("../site/src/assets/gear/catalog.ts", import.meta.url).pathname).href);
} catch {
  react = null;
}

if (react) {
  const reactHead = react.pngOverlayStyle(fixture.items.head, fixture.offsets, fixture.current, fixture.baseline);
  const reactHand = react.pngOverlayStyle(fixture.items.hand, fixture.offsets, fixture.current, fixture.baseline);
  if (JSON.stringify(vueHead) !== JSON.stringify(reactHead) || JSON.stringify(vueHand) !== JSON.stringify(reactHand)) {
    throw new Error(`parity drift\nvue ${JSON.stringify({ vueHead, vueHand })}\nreact ${JSON.stringify({ reactHead, reactHand })}`);
  }
}

if (!vueHead.left || !vueHand.left || !String(vueHand.transform).includes("translate(-20%, -80%)")) {
  throw new Error(`style ${JSON.stringify({ vueHead, vueHand })}`);
}

console.log(JSON.stringify({ vueHead, vueHand }));
