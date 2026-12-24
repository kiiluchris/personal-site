// @ts-check
import { defineConfig } from 'astro/config';
import svelte from '@astrojs/svelte';
import mdx from '@astrojs/mdx';
import sitemap from '@astrojs/sitemap';
import { loadEnv } from 'vite';

// Read from the environment or site/.env, so changing domain never touches code.
const { SITE_URL } = loadEnv(process.env.NODE_ENV ?? 'production', process.cwd(), 'SITE_');

export default defineConfig({
  site: SITE_URL || 'https://kiilu.dev',
  integrations: [svelte(), mdx(), sitemap()],
  markdown: {
    shikiConfig: {
      // Code blocks follow the site theme: light and dark colours as CSS variables.
      themes: { light: 'github-light', dark: 'github-dark' },
      defaultColor: false,
    },
  },
});
