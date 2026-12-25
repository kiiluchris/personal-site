import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';

// Posts: one Markdown or MDX file each in src/content/posts.
const posts = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/posts' }),
  schema: z.object({
    title: z.string(),
    date: z.coerce.date(),
    summary: z.string(),
    tags: z.array(z.string()).default([]),
    // Drafts build locally but never appear on the live site.
    draft: z.boolean().default(false),
  }),
});

// Experiments: the write-up is the Markdown body; `playground` names an interactive component.
const experiments = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/experiments' }),
  schema: z.object({
    title: z.string(),
    status: z.enum(['playable', 'half-built', 'learning-out-loud']),
    stack: z.string(),
    blurb: z.string(),
    order: z.number().default(100),
    playground: z.enum(['retry']).optional(),
    repo: z.url().optional(),
    // Parts of the same series share a name. The last one is the finale.
    series: z.object({ name: z.string(), part: z.number().int().positive(), finale: z.boolean().default(false) }).optional(),
  }),
});

// Standalone pages written in Markdown, like /now.
const pages = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/pages' }),
  schema: z.object({
    title: z.string(),
    updated: z.coerce.date(),
    lede: z.string().optional(),
  }),
});

export const collections = { posts, experiments, pages };
