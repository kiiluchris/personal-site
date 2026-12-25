// Fails the build if any text marked [DRAFT] would reach the live site.
// Posts with `draft: true` never get built, so they can keep theirs.
import { readdir, readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const dist = fileURLToPath(new URL('../dist/', import.meta.url));
const files = (await readdir(dist, { recursive: true })).filter((f) => /\.(html|xml|txt)$/.test(f));
const found = [];
for (const f of files) {
  if ((await readFile(join(dist, f), 'utf8')).includes('[DRAFT')) found.push(f);
}

if (found.length) {
  console.error(`Draft text found in:\n${found.map((f) => `  ${f}`).join('\n')}\nFinish it, or set \`draft: true\` on the post.`);
  process.exit(1);
}
console.log(`No draft text in ${files.length} built files.`);
