# Othra marketing site

A prerendered, bilingual marketing site for Othra: English at `https://altalune.id/othra/`, Indonesian at
`https://altalune.id/othra/id/`. Vue 3 on the Vite+ core, prerendered by vite-ssg, served by Cloudflare Workers static
assets. It is not embedded in the Othra binary and deploys on its own.

## Toolchain

- The package is part of the root pnpm workspace; run `pnpm install` at the repo root.
- `vite` is aliased to `npm:@voidzero-dev/vite-plus-core` and pinned with `vite-plus`, so `vp` and vite-ssg build on
  one core. Raise both together.
- Tests import from `vite-plus/test`. ESLint at the repo root owns lint and format (`pnpm lint`).

## Commands

Run from this folder.

| Command                    | Does                                                  |
| -------------------------- | ----------------------------------------------------- |
| `pnpm run dev`             | dev server                                            |
| `pnpm run build`           | prerenders `dist/index.html` and `dist/id/index.html` |
| `pnpm run preview`         | serves `dist/` at `http://localhost:4173/othra/`      |
| `pnpm run typecheck`       | `vue-tsc`                                             |
| `pnpm run test`            | unit tests                                            |
| `pnpm run test:build`      | build, then check the files in `dist/`                |
| `pnpm run storybook`       | Storybook at `http://localhost:6009`                  |
| `pnpm run build-storybook` | static Storybook in `storybook-static/`               |
| `pnpm exec wrangler dev`   | serves `dist/` through the Worker locally, no deploy  |

Shared, app-agnostic code lives in `src/shared/`. It holds no app name, domain or currency.

## Noindex switch

The site ships with `noindex` on: a `robots` meta tag in both pages, and `X-Robots-Tag: noindex` for `/othra/*` in
`dist/_headers`.

- `VITE_SITE_NOINDEX` unset, or any value except `false`: noindex on.
- `VITE_SITE_NOINDEX=false pnpm run build`: both signals are gone.

Precondition for turning it off: `https://altalune.id/robots.txt` returns 200 or 404. Any other status, such as a 5xx,
makes Google treat the whole host as disallowed.

## Sitemap

The build writes `dist/sitemap.xml` with both pages and their hreflang alternates. There is no `robots.txt` under
`/othra/`: crawlers read it only at the host root.

1. At launch, submit `https://altalune.id/othra/sitemap.xml` in Search Console.
2. When the hub ships, add `Sitemap: https://altalune.id/othra/sitemap.xml` to its `robots.txt`.

## Deploy

`.github/workflows/marketing.yml` runs when a push or pull request touches the site. Its `site` job lints, typechecks,
tests and builds the site. Its `deploy` job then deploys it, on pushes to `main` only. Pull requests never deploy.

Prerequisite: a proxied DNS record for the apex `altalune.id`. Worker routes run only on proxied traffic. The app host
`othra.altalune.id` is not touched.

| Input                            | Kind             | Use                                                      |
| -------------------------------- | ---------------- | -------------------------------------------------------- |
| `CLOUDFLARE_MARKETING_API_TOKEN` | Actions secret   | passed to Wrangler as `CLOUDFLARE_API_TOKEN`             |
| `CLOUDFLARE_ACCOUNT_ID`          | Actions secret   | the Cloudflare account that owns the Worker              |
| `VITE_SITE_NOINDEX`              | Actions variable | unset keeps noindex on; `false` turns it off (see above) |

To turn noindex off at launch: check the `robots.txt` precondition above, set the Actions variable `VITE_SITE_NOINDEX`
to `false`, then re-run the `deploy` job of the latest `marketing` run on `main`.

The owner can still deploy by hand from this folder:

1. `pnpm run build`
2. `pnpm exec wrangler deploy`
