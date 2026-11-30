// The ids of this site as data: every category link id and every glossary term.
// The hover cards read it (src/components/TermCard.astro), and so does another site
// that links here: it keeps a copy (scripts/external.mjs). `href` is a path below the
// address of the site. An entry with `site` belongs to another site; this site only
// links to it.
import type { APIRoute } from 'astro';
import { canonicalText, hasPrefix, loadRegistry } from '../../scripts/registry.mjs';
import { loadGlossary } from '../../scripts/glossary-data.mjs';
import { config, site } from '../../scripts/site.mjs';
import { categories } from '../data/categories.mjs';

export const GET: APIRoute = () => {
  const base = import.meta.env.BASE_URL.replace(/\/$/, '');
  const rel = (href: string) => href.slice(base.length + 1);
  const xrefs: Record<string, unknown> = {};
  for (const [key, e] of loadRegistry(base)) {
    // A link to an alias carries the current id in data-xref, so the card needs no alias.
    if (e.cat === 'term' || e.alias) continue;
    xrefs[key] = e.site
      ? { cat: e.cat, title: e.title, description: e.description, site: e.site }
      : { cat: e.cat, title: e.title, description: e.description, href: rel(e.href), text: canonicalText(e), prefixed: hasPrefix(e) || undefined };
  }
  const { domains, terms } = loadGlossary();
  const term = (t: any) =>
    t.site
      ? { term: t.term, abbr: t.abbr, kind: t.kind, domain: t.domain, def: t.def, site: t.site }
      : { term: t.term, abbr: t.abbr, kind: t.kind, domain: t.domain, def: t.def, href: `${config.glossary}#${t.id}`, forms: t.forms, guards: t.guards, scope: t.scope };
  return new Response(
    JSON.stringify({
      site: { name: config.name, url: `${site}${base}` },
      categories: Object.fromEntries(categories.map((c) => [c.id, c.label])),
      xrefs,
      domains,
      terms: Object.fromEntries(terms.map((t: any) => [t.id, term(t)])),
    }),
    { headers: { 'content-type': 'application/json' } },
  );
};
