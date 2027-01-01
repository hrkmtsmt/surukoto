# surukoto website

The site at https://surukoto.hrkmtsmt.dev, built with [Astro](https://astro.build/) into static HTML. Japanese is at `/`, English at `/en/`, and all wording is in `src/i18n.ts`.

The terminal in the hero is a small copy of suru in `src/terminal.ts`. When a command's output changes in `internal/view`, change it there too.

The build downloads the fonts from Google Fonts, limited to the letters the site uses, and the site serves them itself, so a visitor's browser never contacts Google. It also draws the share images (`/og.png` and `/en/og.png`) from the same wording and terminal (`src/share-image.ts`).

## Develop

Run these in this folder.

```sh
npm ci
npm run dev     # http://localhost:4321
npm run verify  # type check, tests and build, as in CI
```

`scripts/check` runs `npm run verify` too once `npm ci` has been run.

## Deploy

`.github/workflows/web.yml` verifies every pull request that changes `web/`, and deploys `dist/` to Cloudflare Workers static assets when one is merged into main.

A deploy also sets the domain `surukoto.hrkmtsmt.dev`, with its DNS record and certificate (`wrangler.jsonc`). A person sets up the rest once in the Cloudflare dashboard:

1. Create a Worker named `surukoto-web`. The token below cannot create it.
2. Create an account API token with **Workers Editor** on the account and **Workers Routes Write** on the zone `hrkmtsmt.dev`. A custom domain cannot be set with a token for a single Worker, so this one can also change the other Workers in the account and the routes of `hrkmtsmt.dev`.

Then set two secrets in GitHub, in the repository or in the `website` environment: `CLOUDFLARE_API_TOKEN`, and `CLOUDFLARE_ACCOUNT_ID`. See [Workers authorization](https://developers.cloudflare.com/workers/authorization/workers/) for what each role may do.

The site describes the released suru. Merge a change to it after the release it describes.

To see what a deploy would send without sending it, run `npx wrangler@4.177.0 deploy --dry-run` after a build. To go back to an earlier version, revert the change on main.
