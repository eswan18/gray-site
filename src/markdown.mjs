// What a guide's Markdown (src/content/docs/) gets beyond plain Markdown, as
// plugins of Sätteri, Astro's Markdown processor (astro.config.mjs):
//
// - every h2 and h3 gets an id and, after its text, a "#" link to itself;
// - a ```terminal block, whose lines name files of src/cli/, becomes that real
//   gray output, drawn as Terminal.astro draws it.

import { createHash } from "node:crypto";
import { readdirSync, readFileSync } from "node:fs";
import { terminalHtml } from "./terminal.mjs";

/** An id from a heading's text, as GitHub makes them: "Sign in" is sign-in. */
function slug(text) {
  return text
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, "")
    .replace(/\s/g, "-");
}

export const headingLinks = {
  name: "heading-links",
  before(_root, ctx) {
    ctx.data.headingIds = new Map();
  },
  element: {
    filter: ["h2", "h3"],
    visit(node, ctx) {
      const text = ctx.textContent(node);
      let id = typeof node.properties?.id === "string" ? node.properties.id : slug(text);
      // Astro's own heading ids, which run after this, keep an id already
      // set; two headings alike get -1, -2, as GitHub's do.
      const seen = ctx.data.headingIds;
      const n = seen.get(id) ?? 0;
      seen.set(id, n + 1);
      if (n > 0) id = `${id}-${n}`;
      ctx.setProperty(node, "id", id);
      ctx.appendChild(node, {
        type: "element",
        tagName: "a",
        properties: { href: `#${id}`, className: ["heading-link"], ariaLabel: `Link to “${text.trim()}”` },
        children: [{ type: "text", value: "#" }],
      });
    },
  },
};

/** @param {URL} dir src/cli/, where the captured output is */
export function terminalBlocks(dir) {
  // Astro keeps rendered Markdown between builds (node_modules/.astro) until
  // the Markdown or Astro's config changes, and this plugin's plain fields are
  // part of the config it compares: so that new captures in src/cli/ show on
  // the next build, their digest is one of them. The dev server reads it at
  // start, so restart it after `npm run screens`.
  const hash = createHash("sha256");
  for (const name of readdirSync(dir).sort()) hash.update(`${name}\0${readFileSync(new URL(name, dir))}\0`);
  return {
    name: "terminal-blocks",
    captures: hash.digest("hex"),
    element: {
      filter: ["pre"],
      visit(node, ctx) {
        const code = node.children?.find((c) => c.type === "element" && c.tagName === "code");
        const classes = code?.properties?.className;
        if (!Array.isArray(classes) || !classes.includes("language-terminal")) return;
        const names = ctx
          .textContent(code)
          .split("\n")
          .map((l) => l.trim())
          .filter(Boolean);
        const runs = names.map((name) => readFileSync(new URL(name, dir), "utf8"));
        const commands = runs.map((r) => r.split("\n")[0].replace(/^\$ /, ""));
        const label = `${commands.join(", then ")}, and what gray printed`;
        ctx.replaceNode(node, { type: "raw", value: terminalHtml(runs, label) });
      },
    },
  };
}
