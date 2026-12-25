import { getCollection, type CollectionEntry } from 'astro:content';

// Drafts show while you run `npm run dev`, and never on the built site.
export async function publishedPosts() {
  const posts = await getCollection('posts', ({ data }) => import.meta.env.DEV || !data.draft);
  return posts.sort((a, b) => b.data.date.getTime() - a.data.date.getTime());
}

export async function sortedExperiments() {
  const items = await getCollection('experiments');
  return items.sort((a, b) => a.data.order - b.data.order);
}

type Series = CollectionEntry<'experiments'>['data']['series'];

// "Moving money, part 1", or "Moving money, the finale".
export function seriesLabel(series: Series) {
  return series && `${series.name}, ${series.finale ? 'the finale' : `part ${series.part}`}`;
}

export async function seriesParts(series: Series) {
  if (!series) return [];
  const items = await getCollection('experiments', ({ data }) => data.series?.name === series.name);
  return items.sort((a, b) => a.data.series!.part - b.data.series!.part);
}
