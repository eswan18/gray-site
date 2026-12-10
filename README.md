# gray-site

The public landing page for [Gray Tasks](https://graytasks.com): one page and a
404, static HTML built with [Astro](https://astro.build) and Tailwind 4. The app
itself, with its web app, command-line client and MCP server, lives in the
`gray` repository and runs at https://app.graytasks.com.

## Develop

Needs Node 22.12 or newer (`.nvmrc` names the version CI uses).

```bash
npm install
npm run dev        # live reload at http://localhost:4321
npm run build      # static output in dist/
npm run preview
```

## Where things are

| Path | What |
|------|------|
| `src/config.ts` | Every link and address on the site |
| `src/layouts/Layout.astro` | Page shell: metadata, header, footer |
| `src/pages/index.astro` | The home page and its copy |
| `src/screens.ts` | Which screenshots the page shows and how each is cropped |
| `src/components/Screen.astro` | A screenshot, light or dark to match the reader, and closer-cropped on a phone |
| `src/components/Terminal.astro` | Real `gray` output, from `src/cli/`; not on the page until the command-line client is announced, which says only that it is coming |
| `src/styles/global.css` | The app's palette (light and dark), the slab, the fonts |
| `public/` | Favicon, home-screen icon, link-preview image, `screens/` |
| `scripts/` | What makes the screenshots, the command output and the link-preview image |

## Screenshots

Every screenshot is a real capture of the real web app, run locally against a
throwaway database with invented data (a person called Sam, their work, home
and errands). None shows anyone's real tasks or the production site.

They are taken by the app repository's own end-to-end harness, which runs the
built web app in its pinned headless Chrome against a Docker Postgres and a
stand-in identity provider. `scripts/capture/` holds the two test files that do
it; they are not part of the app's repository, so copy them into a checkout of
it to run them:

1. In a checkout of `gray` you can throw away (a separate worktree is best), with
   Docker running:

   ```bash
   cp ../gray-site/scripts/capture/landing_shots_test.go  api/internal/webtest/
   cp ../gray-site/scripts/capture/landing_output_test.go api/internal/clitest/
   make web-install && (cd web && npm run build) && make e2e-browser
   cd api
   GRAY_SHOTS_DIR=/tmp/gray-shots GRAY_REQUIRE_BROWSER=1 GRAY_WEB_DIST="$PWD/../web/dist" \
     go test -count=1 -run '^TestLandingPageScreenshots$' ./internal/webtest/
   GRAY_SHOTS_DIR=/tmp/gray-shots go test -count=1 -run '^TestLandingPageOutput$' ./internal/clitest/
   ```

   The first seeds the data and writes PNGs of each screen, desktop (1280 px
   wide, at 2x) and phone (390 px, at 3x), light and dark. The second makes the
   same kind of data with `gray` itself and writes each command and its output
   as `cli-*.txt`. Neither is committed to the app's repository.

2. Here: `npm run screens -- /tmp/gray-shots`. It crops each capture as
   `src/screens.ts` says, writes WebP at 1x and 2x to `public/screens/`, and
   copies the command output to `src/cli/`.

3. Look at the page. If the app's layout has moved, adjust the crops in
   `src/screens.ts`; if what a screenshot shows has changed, update its alt
   text in `src/pages/index.astro`.

Dates in the data are relative to the day of the capture (in Tokyo's time
zone, the harness's), and times of day are set a few hours ahead of it, so
nothing timed shows as late.

`public/og.png`, the link-preview image, is `scripts/og.html` rendered in a
headless Chrome; the command is in that file.

## Deploy

Hosted on Cloudflare as a Worker that serves only static assets (the project
`gray-site`, under **Workers & Pages**, connected to this repository). Every
push to `main` builds with `npm run build` and deploys `dist/`; `wrangler.jsonc`
tells Cloudflare where the files are and to serve `404.html` for unknown URLs.
