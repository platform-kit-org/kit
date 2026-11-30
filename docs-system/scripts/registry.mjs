// The category link registry: every id that `[](<scheme>:<id>)` can name.
//
// Sources, in order of precedence:
//   1. the `xref` frontmatter of the pages in src/content/docs (a page owns its id;
//      `xref.aliases` keeps the old ids of a renamed page working),
//   2. the `anchors` frontmatter of a page: more ids, each at an anchor of that page
//      (`act: [PowerCycle]` on the actions page is `#powercycle` there),
//   3. the glossary (`term:<id>`),
//   4. the ids of the other sites that site.yaml names (scripts/external.mjs). An id
//      that this site and another site both have is an error.
// An id that none of them knows is an error: scripts/xref.mjs stops the build.
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative, sep } from 'node:path';
import { parse } from 'yaml';
import { byId } from '../src/data/categories.mjs';
import { loadExternal } from './external.mjs';
import { loadGlossary, termHref } from './glossary-data.mjs';
import { root } from './root.mjs';
import { config } from './site.mjs';

const contentDir = join(root, 'src/content/docs');

function walk(dir) {
  if (!existsSync(dir)) return [];
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name);
    if (statSync(p).isDirectory()) return walk(p);
    return /\.mdx?$/.test(name) ? [p] : [];
  });
}

function frontmatter(file) {
  const m = /^---\r?\n([\s\S]*?)\r?\n---/.exec(readFileSync(file, 'utf8'));
  return m ? parse(m[1]) ?? {} : {};
}

/** The URL path of a content file, without the base: `reference/kinds/host/`. */
export function slugOf(file) {
  const rel = relative(contentDir, file).split(sep).join('/').replace(/\.mdx?$/, '');
  if (rel === 'index') return '';
  return `${rel.replace(/\/index$/, '').toLowerCase()}/`;
}

/** The anchor of a heading, as Starlight makes it: "Policy loop" is "policy-loop". */
export const slugify = (s) => String(s).toLowerCase().trim().replace(/[^\p{L}\p{N}\s_-]/gu, '').replace(/\s/g, '-');

/** The ids of a page's `anchors` frontmatter, as [cat, id, anchor, title]. */
export function anchorsOf(page) {
  const out = [];
  for (const [cat, v] of Object.entries(page.data.anchors ?? {})) {
    if (!v) throw new Error(`xref: ${page.file} has an empty anchors.${cat}`);
    const entries = Array.isArray(v) ? v.map((id) => [id, undefined]) : Object.entries(v);
    for (const [id, a] of entries) {
      const e = typeof a === 'string' ? { anchor: a } : a ?? {};
      out.push([cat, String(id), e.anchor ?? slugify(id), e.title]);
    }
  }
  return out;
}

/**
 * The redirects, as Astro's `redirects` option: the old paths of renamed pages
 * (`redirectFrom` frontmatter), and the old paths of pages that are now on another
 * site (`moved` in site.yaml). Astro adds the base to the source path, not to the
 * destination.
 */
export function loadRedirects(base, moved = {}) {
  const b = base.replace(/\/$/, '');
  const out = {};
  const pages = loadPages();
  for (const p of pages) {
    for (const from of p.data.redirectFrom ?? []) {
      const key = `/${String(from).replace(/^\/|\/$/g, '')}/`;
      if (out[key]) throw new Error(`redirects: ${key} is in ${p.file} and in another page`);
      out[key] = `${b}/${p.slug}`;
    }
  }
  const slugs = new Set(pages.map((p) => `/${p.slug}`.replace(/\/?$/, '/')));
  for (const [from, to] of Object.entries(moved)) {
    const key = `/${from}`;
    if (out[key]) throw new Error(`redirects: ${key} is in moved of site.yaml and in the redirectFrom of a page`);
    if (slugs.has(key)) throw new Error(`redirects: ${key} is in moved of site.yaml, but the site has a page at this path`);
    out[key] = to;
  }
  return out;
}

/** All pages: slug, frontmatter and file. */
export function loadPages() {
  return walk(contentDir).map((file) => ({ file, slug: slugOf(file), data: frontmatter(file) }));
}

let cache;

/**
 * @param {string} base the site base, for example "" (root) or "/metal"
 * @returns {Map<string, {cat: string, id: string, href: string, title: string, description?: string, file?: string, site?: string, text?: string}>}
 */
export function loadRegistry(base) {
  if (cache) return cache;
  const b = base.replace(/\/$/, '');
  const reg = new Map();
  const aliases = new Map();
  for (const page of loadPages()) {
    const x = page.data.xref;
    if (!x) continue;
    if (!byId.has(x.cat)) throw new Error(`xref: ${page.file} has the unknown category "${x.cat}"`);
    const key = `${x.cat}:${x.id}`;
    if (reg.has(key)) throw new Error(`xref: "${key}" is in ${reg.get(key).file} and in ${page.file}`);
    const entry = {
      cat: x.cat, id: String(x.id), href: `${b}/${page.slug}`, title: page.data.title,
      description: page.data.description, file: page.file,
    };
    reg.set(key, entry);
    // The old ids of a renamed page resolve to the same entry, so a link that still
    // uses one keeps working (and shows the page's current id).
    for (const alias of x.aliases ?? []) {
      const old = `${x.cat}:${alias}`;
      if (reg.has(old)) throw new Error(`xref: "${old}" (an alias in ${page.file}) is also in ${reg.get(old).file}`);
      aliases.set(old, entry);
    }
  }
  for (const [key, entry] of aliases) {
    if (reg.has(key)) throw new Error(`xref: "${key}" is an alias of ${entry.file} and an id of ${reg.get(key).file}`);
    reg.set(key, { ...entry, alias: true });
  }
  for (const page of loadPages()) {
    for (const [cat, id, anchor, title] of anchorsOf(page)) {
      if (!byId.has(cat)) throw new Error(`xref: ${page.file} has anchors of the unknown category "${cat}"`);
      const key = `${cat}:${id}`;
      if (reg.has(key)) throw new Error(`xref: "${key}" is in ${reg.get(key).file} and in the anchors of ${page.file}`);
      reg.set(key, {
        cat, id, href: `${b}/${page.slug}#${anchor}`, title: title ?? id,
        description: page.data.description, file: page.file, anchor: true,
      });
    }
  }
  for (const t of loadGlossary().terms) {
    reg.set(`term:${t.id}`, {
      cat: 'term', id: t.id, href: termHref(t, b), title: t.term, description: t.def, site: t.site,
    });
  }
  // The ids of the other sites. Each has the text that its own site shows for it.
  for (const x of loadExternal()) {
    for (const [key, e] of Object.entries(x.xrefs)) {
      if (reg.has(key)) {
        const own = reg.get(key);
        throw new Error(`xref: "${key}" is in ${own.file ?? `the site ${own.site}`} and on the site ${x.name} (${x.file})`);
      }
      reg.set(key, {
        cat: e.cat, id: key.slice(key.indexOf(':') + 1), href: `${x.url}/${e.href}`, title: e.title,
        description: e.description, text: e.text, prefixed: e.prefixed, site: x.name,
      });
    }
  }
  cache = reg;
  return reg;
}

/**
 * The text of an empty category link: `[](cli:approve)` shows "pk-metal approve".
 * site.yaml gives the prefix of a category (`prefix`), or says that the id is the
 * text (`text: id`). An id of another site has the text of that site.
 */
export function canonicalText(entry) {
  if (entry.text) return entry.text;
  if (config.titleIds.includes(entry.id) || entry.id.startsWith('page/')) return entry.title;
  const cat = config.categories[entry.cat] ?? {};
  if (cat.prefix) return cat.prefix + entry.id;
  if (cat.text === 'id') return entry.id;
  return entry.title;
}

/** Do the links of the entry's category show a prefix that names the category ("pk-metal ")? */
export function hasPrefix(entry) {
  return entry.site ? !!entry.prefixed : !!config.categories[entry.cat]?.prefix;
}
