// The color tokens of the theme of the docs system, read from its theme.css at build
// time. The design system page shows these values, so the page cannot show a color
// that the theme does not have. scripts/check-contrast.mjs of the docs system reads
// the same three rules.
import css from '@platform-kit/docs/styles/theme.css?raw';

/** The `--name: #hex` declarations of the first rule that starts with `selector`. */
function block(selector: string): Record<string, string> {
  const i = css.indexOf(selector);
  if (i < 0) throw new Error(`design: theme.css has no rule "${selector}"`);
  const body = css.slice(css.indexOf('{', i) + 1, css.indexOf('}', i));
  return Object.fromEntries([...body.matchAll(/--([\w-]+):\s*(#[0-9a-fA-F]{6})\b/g)].map((m) => [m[1], m[2].toLowerCase()]));
}

// The category colors for a dark background are in a rule of their own: the dark
// theme and the console panels of the light theme share it.
const darkCats = block(':root,\n');
const dark = { ...block(':root {'), ...darkCats };
const light = { ...dark, ...block(":root[data-theme='light'] {") };

export type Mode = 'dark' | 'light';

/** The value of a token (without the leading --) in one theme. */
export function token(name: string, mode: Mode): string {
  const v = (mode === 'dark' ? dark : light)[name];
  if (!v) throw new Error(`design: theme.css has no color token --${name}`);
  return v;
}

/** The names of all color tokens of the theme, without the leading --. */
export const tokenNames = Object.keys(light);
