// @ts-check
import { defineConfig } from 'astro/config';
import svelte from '@astrojs/svelte';
import mdx from '@astrojs/mdx';
import sitemap from '@astrojs/sitemap';

export default defineConfig({
  site: 'https://kiilu.dev',
  integrations: [svelte(), mdx(), sitemap()],
  markdown: {
    shikiConfig: {
      // Code blocks follow the site theme: light and dark colours as CSS variables.
      themes: { light: 'github-light', dark: 'github-dark' },
      defaultColor: false,
    },
  },
});
