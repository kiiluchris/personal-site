// Reading time in minutes, plus a unit people actually measure time in.
const WORDS_PER_MINUTE = 230;

const UNITS: Array<[maxMinutes: number, label: string]> = [
  [3, 'one cup of chai'],
  [6, 'one kettle, boiled'],
  [9, 'about one matatu stage'],
  [13, 'one long tiebreak'],
  [Infinity, 'a full pit-stop strategy'],
];

export function readingTime(body: string | undefined): { minutes: number; label: string } {
  const words = (body ?? '')
    .replace(/```[\s\S]*?```/g, ' ') // code is skimmed, not read
    .replace(/<[^>]+>/g, ' ')
    .split(/\s+/)
    .filter(Boolean).length;
  const minutes = Math.max(1, Math.round(words / WORDS_PER_MINUTE));
  const label = UNITS.find(([max]) => minutes <= max)![1];
  return { minutes, label: `${minutes} min · ${label}` };
}

export function formatDate(d: Date): string {
  return d.toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'Africa/Nairobi' });
}

export function formatMonth(d: Date): string {
  return d.toLocaleDateString('en-GB', { month: 'long', year: 'numeric', timeZone: 'Africa/Nairobi' });
}
