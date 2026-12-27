export const SITE = {
  name: 'Chris Ndeti',
  title: 'Chris Ndeti: backend engineer in Nairobi',
  description:
    'Chris Ndeti builds Go services and distributed systems that move money and keep their promises. Experiments, notes and the occasional thing broken on purpose.',
  preview: '/preview.png', // 1200x630, shown when a page is shared
  previewAlt: "Hi, I'm Chris. Backend engineer in Nairobi. I take the systems seriously and myself much less so.",
  email: 'chris@kiilu.dev',
  linkedin: 'https://linkedin.com/in/kiilundeti',
  github: 'https://github.com/kiiluchris',
};

export const NAV = [
  { label: 'experiments', href: '/experiments/' },
  { label: 'thoughts', href: '/thoughts/' },
  { label: 'now', href: '/now/' },
  { label: 'me', href: '/me/' },
];

// Where experiment backends live. Empty means "simulate in the browser".
export const LAB_URL: string = import.meta.env.PUBLIC_LAB_URL ?? '';
