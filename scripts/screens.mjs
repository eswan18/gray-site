// Turns the raw captures (scripts/capture/, see README "Screenshots") into
// the site's images and command output:
//
//   npm run screens -- /abs/path/to/captures
//
// Each screenshot src/screens.ts lists is cropped to the part the page shows
// (and, where it has one, to its narrow crop for phones) and written to
// public/screens/ as WebP at two widths, for srcset; each
// cli-*.txt is copied to src/cli/.

import { copyFile, mkdir, readdir } from "node:fs/promises";
import path from "node:path";
import sharp from "sharp";

import { SCREENS } from "../src/screens.ts";

const from = process.argv[2];
if (!from) {
  console.error("usage: npm run screens -- <directory of captures>");
  process.exit(2);
}
const root = path.dirname(path.dirname(new URL(import.meta.url).pathname));
const out = path.join(root, "public", "screens");
await mkdir(out, { recursive: true });

for (const s of Object.values(SCREENS)) {
  const crops = [[s.name, s]];
  if (s.narrow) crops.push([`${s.name}-narrow`, s.narrow]);
  for (const scheme of ["light", "dark"]) {
    const src = path.join(from, `${s.capture}-${scheme}.png`);
    const meta = await sharp(src).metadata();
    // The captures are at the device's pixel ratio: 2 on the desktop, 3 on
    // the phone. Crop in CSS pixels, then scale.
    const ratio = meta.width / s.viewport;
    const px = (n) => Math.round(n * ratio);
    for (const [name, c] of crops) {
      const crop = { left: px(c.left ?? 0), top: px(c.top ?? 0), width: px(c.width), height: px(c.height) };
      for (const scale of [1, 2]) {
        const file = path.join(out, `${name}-${scheme}-${scale}x.webp`);
        await sharp(src)
          .extract(crop)
          .resize({ width: c.width * scale })
          .webp({ quality: 82 })
          .toFile(file);
        console.log(path.relative(root, file));
      }
    }
  }
}

const cli = path.join(root, "src", "cli");
await mkdir(cli, { recursive: true });
for (const f of await readdir(from)) {
  if (f.startsWith("cli-") && f.endsWith(".txt")) {
    await copyFile(path.join(from, f), path.join(cli, f.slice(4)));
    console.log(path.relative(root, path.join(cli, f.slice(4))));
  }
}
