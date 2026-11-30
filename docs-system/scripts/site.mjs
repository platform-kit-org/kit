// The values of one site: docs/site.yaml in the repository that uses this package.
//
// The package has the theme, the plugins and the checks. The site file has what
// differs from site to site: the name, the address, the sidebar, the tabs, the texts
// of its link categories and page types, and the other sites that it links to.
// The loader checks the shape of the file and stops with every problem it finds.
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { z } from 'astro/zod';
import { parse } from 'yaml';

import { byId, pageTypes } from '../src/data/categories.mjs';
import { root } from './root.mjs';

const file = join(root, 'site.yaml');

const dir = z.string().regex(/^[a-z0-9-]+(\/[a-z0-9-]+)*$/, 'a folder below src/content/docs, without slashes at the ends');
const page = z.string().regex(/^([a-z0-9-]+\/)*$/, 'the path of a page, with a slash at the end');
const group = z.object({ label: z.string(), dir, ordered: z.boolean().optional(), flat: z.boolean().optional() }).strict();
const catId = z.string().refine((id) => byId.has(id), 'not a link category');
const typeId = z.string().refine((t) => pageTypes.includes(t), 'not a page type');

const schema = z
  .object({
    /** The name of the component: the title of the site. */
    name: z.string().min(1),
    description: z.string().min(1),
    /** The address of the site, without the base path. */
    url: z.string().url(),
    /** The repository on GitHub, as "owner/name". */
    repo: z.string().regex(/^[\w.-]+\/[\w.-]+$/),
    /** The entry of the component list (src/data/components.mjs) that is this site. */
    component: z.string().optional(),
    /** The line above the title of the landing page. */
    kicker: z.string().optional(),
    /** The path of the glossary page. The terms are in src/data/glossary.yaml. */
    glossary: page.default('reference/glossary/'),
    /**
     * The link categories that this site owns. `prefix` goes before the id in the text
     * of an empty link; `text: id` shows the id and not the page title; `example` is
     * the sample in the legend.
     */
    categories: z
      .record(catId, z.object({ prefix: z.string().optional(), text: z.enum(['id', 'title']).optional(), example: z.string().optional() }).strict())
      .default({}),
    /** Ids that show the page title in every category, for example the index page of a group. */
    titleIds: z.array(z.string()).default(['index']),
    /** The text above the title of each page type, and the type in the <title> of the page. */
    types: z.record(typeId, z.object({ eyebrow: z.string().optional(), title: z.string().optional() }).strict()).default({}),
    /** The sidebar: top-level groups in reading order; `groups` nest one level. */
    sidebar: z.array(z.union([group, z.object({ label: z.string(), groups: z.array(group).min(1) }).strict()])).min(1),
    /** The tabs of the header. Each tab shows the sidebar groups that it names. */
    tabs: z.array(z.object({ label: z.string(), groups: z.array(z.string()).min(1), href: page }).strict()).min(1),
    /** Link rules for scripts/check-xrefs.mjs: a page of the type must link one of the categories. */
    backlinks: z.record(typeId, z.object({ needs: z.array(catId).min(1), what: z.string() }).strict()).default({}),
    /** Does a page with an id need a link from another page of this site? */
    orphans: z.boolean().default(true),
    /**
     * Other sites that pages here link to with category links. `file` is the pinned copy
     * of that site's xref.json (mise run docs:external writes it). With `glossary`, the
     * terms of that site link here too.
     */
    external: z
      .array(z.object({ name: z.string().regex(/^[a-z0-9-]+$/), url: z.string().url(), file: z.string(), glossary: z.boolean().default(false) }).strict())
      .default([]),
    /**
     * Old paths of pages that are now on another site, each with the new address.
     * The site makes a redirect from each. A page of this site that was renamed
     * uses `redirectFrom` in its frontmatter.
     */
    moved: z.record(page, z.string().url()).default({}),
    /** The pages of mise run docs:shots. */
    shots: z.array(page.or(z.literal(''))).default(['']),
  })
  .strict();

function load() {
  if (!existsSync(file)) throw new Error(`docs: ${file} does not exist. It names the site, its sidebar and its tabs.`);
  const parsed = schema.safeParse(parse(readFileSync(file, 'utf8')));
  if (!parsed.success) {
    throw new Error(`docs: ${file}:\n  ${parsed.error.issues.map((x) => `${x.path.join('.')}: ${x.message}`).join('\n  ')}`);
  }
  return parsed.data;
}

/** The checked content of site.yaml. */
export const config = load();

// GitHub Actions sets GITHUB_REPOSITORY, so a build in a fork links to the fork.
const slug = process.env.GITHUB_REPOSITORY || config.repo;

/** The repository on GitHub, for example "https://github.com/platform-kit-org/metal". */
export const repoUrl = `https://github.com/${slug}`;
/**
 * The host of the site: the custom domain in the Pages settings of the repository.
 * A fork without a custom domain sets PK_DOCS_SITE=https://<owner>.github.io and
 * PK_DOCS_BASE=/<repo>.
 */
export const site = (process.env.PK_DOCS_SITE || config.url).replace(/\/$/, '');
/** The path of the site on the host, without a trailing slash: "" for the root. */
export const base = (process.env.PK_DOCS_BASE || '').replace(/\/$/, '');
/** The branch that the site documents and deploys from. */
export const branch = 'main';

/** The text of a page type above the title, for example "Kind". */
export const eyebrowOf = (type) => config.types[type]?.eyebrow ?? byType.get(type) ?? '';
const byType = new Map([
  ['start', 'Start'], ['kind', 'Kind'], ['controller', 'Controller'], ['cli', 'Command'], ['lab', 'Lab'],
  ['concept', 'Concept'], ['howto', 'How-to'], ['runbook', 'Runbook'], ['tutorial', 'Tutorial'],
  ['reference', 'Reference'], ['project', 'Project'],
]);
