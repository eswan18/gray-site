// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import tailwindcss from "@tailwindcss/vite";
import { headingLinks, terminalBlocks } from "./src/markdown.mjs";

export default defineConfig({
  site: "https://graytasks.com",
  markdown: {
    // No highlighter: its colours would not be the app's.
    syntaxHighlight: false,
    // The guides' Markdown (src/content/docs/), through Astro's own processor.
    processor: satteri({
      hastPlugins: [terminalBlocks(new URL("./src/cli/", import.meta.url)), headingLinks],
    }),
  },
  vite: {
    plugins: [tailwindcss()],
  },
});
