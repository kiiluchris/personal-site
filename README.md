# kiilu.dev

My personal site: experiments, thoughts, a /now page, and the occasional thing broken on purpose.

```
site/        Astro site (static), Svelte for the interactive bits, content in Markdown
lab/retry/   Go backend for the retry playground, deployed to Fly.io
```

## Run it locally

```sh
cd site
npm install
npm run dev        # http://localhost:4321
```

Drafts (`draft: true`) show in `npm run dev` and never on the live site.

## Writing

**A post:** add `site/src/content/posts/my-post.mdx`:

```mdx
---
title: Where did all the sockets go?
date: 2027-02-01
summary: One line for the list page and the RSS feed.
tags: [c++, debugging]
draft: true
---

Your words. Reading time and its unit ("one kettle, boiled") are worked out automatically.

<MarginNote>A wise-fool aside. Sits in the margin on wide screens, a toggle on phones.</MarginNote>
```

Use `.md` if a post has no margin notes; `.mdx` lets you use `<MarginNote>`.

**An experiment:** add `site/src/content/experiments/name.md` with `title`, `status`
(`playable` | `half-built` | `learning-out-loud`), `stack`, `blurb`, `order`, and optionally `repo`.
A playable one also sets `playground:` to a Svelte component registered in
`site/src/pages/experiments/[...slug].astro`.

**/now:** edit `site/src/content/pages/now.md` and bump `updated`.

**Jokes:** the rotating role lines, footer truths and tennis-ball replies live in `site/src/data/fun.json`.

## Before going live

- [ ] Replace `[YOUR EMAIL]` and `[YOUR GITHUB URL]` in `site/src/lib/site.ts` and `site/src/content/pages/now.md`
- [ ] Add your CV as `site/public/cv.pdf`
- [ ] Rewrite the `[DRAFT]` copy, and any joke that doesn't sound like you
- [ ] Write `lab/retry/internal/core` (see `lab/retry/README.md`)

## Deploy

**Site, on Cloudflare Pages** (the domain is already on Cloudflare):

1. Cloudflare dashboard → Workers & Pages → Create → Pages → connect this GitHub repo.
2. Root directory `site`, build command `npm run build`, output directory `dist`.
3. Environment variable `PUBLIC_LAB_URL` = `https://lab.kiilu.dev` (leave it out until the lab is deployed;
   the playground runs in the browser meanwhile).
4. Custom domains → add `kiilu.dev` (and `www.kiilu.dev` with a redirect).

Every push to `main` then rebuilds the site, and every pull request gets a preview URL.

**Lab, on Fly.io:** see `lab/retry/README.md`.

## Principles

- Accessible by default: real buttons and links, a skip link, landmarks, visible focus, AA contrast in both
  themes, asides announced as asides, nothing that only works on hover, and motion off for anyone who asks.
- Light and dark mode: follows the system, with a "lights off" switch that's remembered.
- No cookies or trackers. Fonts are self-hosted.
- The jokes never cost clarity: a recruiter skimming for ten seconds still gets the facts.
