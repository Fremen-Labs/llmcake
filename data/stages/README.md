# Interior stages

Empty room plates and cropped furniture sprites for the live avatar stage. They were composed offline from Bitglow's Pixel Interior living room and kitchen tileset (v1.1), bedroom tileset (v1.1), and bathroom tileset (v1.0).

## License

Bitglow Asset License. Personal and commercial use is allowed. The raw tileset sheets are not in this repository and must not be redistributed, resold, or offered as a download.

Credit: Bitglow.

## Plates

`kitchen.png` and `hallway.png` are 512x512 nearest-neighbor scales of a 256x256 wall-and-floor composition. `living_room.png` and `bedroom.png` are 512x464 nearest-neighbor scales of a 256x232 wall-and-floor composition, with the wall-floor seam at 34% of plate height. `bathroom.png` is a 512x464 nearest-neighbor scale of a 256x232 wall-and-floor composition, with the wall-floor seam at 42.5% of plate height. Brightness is reduced by 25% so avatar outlines stay readable.

`none` is the plain stage. It has no PNG.

Furniture sprites live in `furniture/`. Each crop is darkened by 25% and scaled 3x with nearest-neighbor so the objects sit at avatar scale. Each piece has a fixed `x`,`y` slot in the rooms listed in the manifest. Living room pieces also have percent `left`,`top`,`width`,`height` bounds in `living_room/manifest.json`. Bedroom pieces use the same percent bounds in `bedroom/manifest.json`. Bathroom pieces use the same percent bounds in `bathroom/manifest.json`. Rooms and furniture are shop items paid in slices. Buying and equipping a room unlocks the furniture that belongs only to that room.

Rebuild plates and furniture from unzipped packs that stay outside the repo:

```
go run ./cmd/bake-stages -src /path/to/pixelinterior_LRK -br /path/to/pixelinterior_BR -ba /path/to/pixelinterior_BA -out data/stages
```
