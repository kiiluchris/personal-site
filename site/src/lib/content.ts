import { getCollection } from 'astro:content';

// Drafts show while you run `npm run dev`, and never on the built site.
export async function publishedPosts() {
  const posts = await getCollection('posts', ({ data }) => import.meta.env.DEV || !data.draft);
  return posts.sort((a, b) => b.data.date.getTime() - a.data.date.getTime());
}

export async function sortedExperiments() {
  const items = await getCollection('experiments');
  return items.sort((a, b) => a.data.order - b.data.order);
}
