export const SITE = {
  name: 'Chris Ndeti',
  title: 'Chris Ndeti: backend engineer in Nairobi',
  description:
    'Chris Ndeti builds Go services and distributed systems that move money and keep their promises. Experiments, notes and the occasional thing broken on purpose.',
  email: 'chris@kiilu.dev',
  linkedin: 'https://linkedin.com/in/kiilundeti',
  github: 'https://github.com/kiiluchris',
  cv: '/cv.pdf',
};

export const NAV = [
  { label: 'experiments', href: '/experiments/' },
  { label: 'thoughts', href: '/thoughts/' },
  { label: 'now', href: '/now/' },
  { label: 'me', href: '/#about' },
];

// Where experiment backends live. Empty means "simulate in the browser".
export const LAB_URL: string = import.meta.env.PUBLIC_LAB_URL ?? '';
