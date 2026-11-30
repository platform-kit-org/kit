// The other sites that this site links to (`external` in site.yaml).
//
// Each site publishes its ids at <site>/xref.json (src/pages/xref.json.ts). A site that
// links to another one keeps a pinned copy of that file in its repository. The build
// reads only the copy, so it needs no network and gives the same result each time, and
// a link to an id that the copy does not have stops the build like a local one.
// `pk-docs external` (mise run docs:external) writes the copies again.
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

import { root } from './root.mjs';
import { config } from './site.mjs';

let cache;

/**
 * The pinned copies, one for each entry of `external`.
 * @returns {{name: string, url: string, glossary: boolean, file: string, xrefs: Record<string, any>, terms: Record<string, any>, domains: Record<string, any>}[]}
 */
export function loadExternal() {
  if (cache) return cache;
  cache = config.external.map((x) => {
    const file = join(root, x.file);
    if (!existsSync(file)) {
      throw new Error(`external: ${file} does not exist. It is the copy of ${x.url}/xref.json. Run mise run docs:external.`);
    }
    const data = JSON.parse(readFileSync(file, 'utf8'));
    return { ...x, url: x.url.replace(/\/$/, ''), file, xrefs: data.xrefs ?? {}, terms: data.terms ?? {}, domains: data.domains ?? {} };
  });
  return cache;
}

/** Keys in a fixed order, so a new copy differs from the old one only where the site changed. */
const sorted = (o) => Object.fromEntries(Object.entries(o).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)));

/**
 * Writes the pinned copies again. The source of a site is its address, or what
 * PK_DOCS_EXTERNAL_<NAME> names: an address or a file, for example the dist/xref.json
 * of a local build. A copy holds only what the other site owns: an id that it took
 * from a third site is not in it.
 */
export async function updateExternal() {
  for (const x of config.external) {
    const from = process.env[`PK_DOCS_EXTERNAL_${x.name.toUpperCase().replaceAll('-', '_')}`] || `${x.url.replace(/\/$/, '')}/xref.json`;
    let data;
    if (/^https?:\/\//.test(from)) {
      const res = await fetch(from);
      if (!res.ok) throw new Error(`external: ${from}: HTTP ${res.status}`);
      data = await res.json();
    } else {
      data = JSON.parse(readFileSync(from, 'utf8'));
    }
    const own = (o) => sorted(Object.fromEntries(Object.entries(o ?? {}).filter(([, v]) => !v.site)));
    const copy = { from: `${x.url.replace(/\/$/, '')}/xref.json`, xrefs: own(data.xrefs), domains: sorted(data.domains ?? {}), terms: own(data.terms) };
    const file = join(root, x.file);
    mkdirSync(dirname(file), { recursive: true });
    writeFileSync(file, `${JSON.stringify(copy, null, 1)}\n`);
    console.log(`external: ${x.name}: ${Object.keys(copy.xrefs).length} ids and ${Object.keys(copy.terms).length} terms from ${from}`);
  }
}
