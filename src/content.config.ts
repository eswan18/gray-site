// The docs: each Markdown file in src/content/docs/ is a guide, at
// /docs/<its file name>/, listed on /docs/ by its title and description.
import { defineCollection } from "astro:content";
import { glob } from "astro/loaders";
import { z } from "astro/zod";

const docs = defineCollection({
  loader: glob({ pattern: "*.md", base: "./src/content/docs" }),
  schema: z.object({
    title: z.string(),
    /** One line: what the guide is for, on /docs/ and under the guide's title. */
    description: z.string(),
  }),
});

export const collections = { docs };
