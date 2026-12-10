// @ts-check
import { defineConfig } from "astro/config";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  site: "https://graytasks.com",
  vite: {
    plugins: [tailwindcss()],
  },
});
