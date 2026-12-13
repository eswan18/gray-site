# CLAUDE.md

Guidance for Claude Code when working in this repository.

## What this is

The public landing page for Gray Tasks and its docs, static HTML built with
Astro 7 and Tailwind 4, served at `https://graytasks.com` by Cloudflare (see
"Deployment"). The app is the `gray` repository, at `https://app.graytasks.com`;
this repo has no backend, no auth and no tests, and reads nothing from the app
at build or run time.

Pages: `/`, `/404`, `/docs/` (the docs' index) and `/docs/<name>/`, a guide
for each Markdown file `src/content/docs/<name>.md` (today only `cli.md`, at
`/docs/cli/`, the guide to `gray`, the command-line client).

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
- **All links and addresses live in `src/config.ts`**, except in a guide's
  Markdown, which cannot import it: there, write them out as `src/config.ts`
  has them.
- **A guide says each thing once, plainly**, in the landing page's voice, and
  covers the common path, not everything: the app's manual (`docs/cli.md`) and
  `gray help` are the full reference, and the guide says so. Check every
  command, flag and behaviour against the manual and against the released
  binary's own help (`gray help <command>`); where they disagree, the binary
  is right. Don't name the app's repository or link to GitHub from a page:
  whether to advertise it is undecided.
- **Command output in a guide is a ```` ```terminal ```` block** whose lines
  name files of `src/cli/` (`src/markdown.mjs` draws them, as `Terminal.astro`
  does, through `src/terminal.mjs`). Never type output into a page; a command
  without a capture is shown in a plain ```` ```sh ```` block, without output.
  Short ids in a guide's other commands are the captures' own, so that the
  page reads as one session.
- **Markdown has no syntax highlighter** (`markdown.syntaxHighlight: false`):
  a highlighter's colours are not the app's. `src/styles/doc.css` styles a
  guide from the palette.
- **Rendered Markdown is cached** between builds in `node_modules/.astro`
  until the Markdown or Astro's config changes. `src/markdown.mjs` puts a
  digest of `src/cli/` into the config, so new captures show on the next
  build; restart `npm run dev` after changing them.

## Deployment

- The Cloudflare project `gray-site` is a **Worker with static assets**, not a
  classic Pages project. A static-assets Worker returns an empty 404 unless
  `wrangler.jsonc` sets `not_found_handling`, which is why that file exists.
- `name` in `wrangler.jsonc` must match the project's name in the Cloudflare
  dashboard. A commit on `main` deploys; there is no staging.
- **Work on a branch; `main` changes only by pull request**, squash-merged by
  the owner, never by a direct push. Cloudflare builds each pull request as a
  preview (its address is in the pull request's checks), which is where a
  change is looked at before it is live. The `main` ruleset refuses a direct
  push, a force-push and a deletion, allows only squash merges, and requires
  the `build` check by that name, so keep the job's name stable: the rule
  would wait for a renamed check that never reports. A merged branch is
  deleted.
- The repository is public, which is what lets the ruleset exist on a free
  plan. No secret, password or private address is ever committed; the site
  needs none.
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
