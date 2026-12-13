# CLAUDE.md

Guidance for Claude Code when working in this repository.

## What this is

The public landing page for Gray Tasks, static HTML built with Astro 7 and
Tailwind 4, served at `https://graytasks.com` by Cloudflare (see "Deployment").
The app is the `gray` repository, at `https://app.graytasks.com`; this repo has
no backend, no auth and no tests, and reads nothing from the app at build or run
time.

Pages: `/` and `/404`.

## Commands

```bash
npm run dev        # dev server
npm run build      # the only CI gate (.github/workflows/ci.yaml)
npm run screens -- <captures>   # turn screenshot captures into public/screens/ (README, "Screenshots")
```

There is no linter, formatter or test suite; don't invent commands for them.

## Rules that aren't obvious from the code

- **The tagline is the owner's, word for word**: "Gray Tasks" and "A boring way
  to keep track of everything you need to do." Don't reword it. The rest of the
  copy was drafted for the owner to revise; keep its voice (dry, plain, no
  superlatives, no exclamation marks) and never add a testimonial, a number or a
  claim the app does not support. Check every claim against the app's
  `README.md`, `docs/cli.md` and `docs/mcp.md`.
- **Access is by invitation.** The one call to action is the app's address,
  worded "Sign in or request access", with the line saying Gray is invite-only
  for now. Change both if that changes.
- **Colours come from the app.** The tokens in `src/styles/global.css` are the
  app's (`web/src/index.css` in `gray`), including the slab: the hero is drawn in
  the other theme, dark on the light page and light on the dark page, as the
  app's slab is. Change a colour in the app first, then mirror it here.
- **Light and dark both matter.** The site follows `prefers-color-scheme`; there
  is no toggle. Each screenshot has a light and a dark capture, and the reader
  sees the one that matches. Check any visual change in both.
- **Fonts** are the app's, self-hosted through `@fontsource-variable`: Schibsted
  Grotesk (everything) and JetBrains Mono (SQL and commands, ligatures off so
  `<=` reads as typed).
- **Nothing from other hosts.** No analytics, trackers, third-party scripts,
  fonts or images, and no forms.
- **Screenshots are real captures with invented data**, never the owner's tasks
  or the production site. How they are made, and how to remake them when the app
  changes, is in the README, "Screenshots". The command-line output in `src/cli/`
  is real `gray` output, made the same way. Don't hand-edit either.
- **The mark in the hero's corner** is Gray's icon (`public/favicon.svg`, copied
  from the app's `web/public/icons/icon.svg`) redrawn as an inline SVG in
  `src/pages/index.astro` and again in `scripts/og.html`. If the icon changes,
  update the favicon, `public/favicon-32.png` and `public/apple-touch-icon.png`
  (the app's `icon-32.png` and `icon-180.png`), both drawings, and re-render
  `public/og.png`.
- **All links and addresses live in `src/config.ts`.**

## Deployment

- The Cloudflare project `gray-site` is a **Worker with static assets**, not a
  classic Pages project. A static-assets Worker returns an empty 404 unless
  `wrangler.jsonc` sets `not_found_handling`, which is why that file exists.
- `name` in `wrangler.jsonc` must match the project's name in the Cloudflare
  dashboard. Pushing to `main` deploys; there is no staging.
- Pin every GitHub Action to a full commit SHA with its version in a trailing
  comment.
- `public/_redirects` holds the site's one redirect: `/install.sh` goes to the
  install script in the `gray` repository, which owns it (its
  `docs/deploy-runbook.md`, "Releasing the command-line client"). Keep it a
  302, and never copy the script here.

## Verifying a change

`npm run build`, then look at the page in a browser at phone (390 px) and
desktop widths in both colour schemes. A build passing says nothing about how it
looks.
