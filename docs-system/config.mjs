// The Astro config of a documentation site of platform-kit. The astro.config.mjs of a
// site is two lines:
//
//   import { defineSite } from '@platform-kit/docs/config';
//   export default defineSite();
//
// The values of the site are in its site.yaml (scripts/site.mjs). The theme, the link
// plugins, the page types and the checks are in this package, so each site has them
// at the same version: the version of the package in its package.json.
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import { satteri } from '@astrojs/markdown-satteri';
import baseLinks from './scripts/base-links.mjs';
import xref from './scripts/xref.mjs';
import glossary from './scripts/glossary.mjs';
import { loadRedirects } from './scripts/registry.mjs';
import { sidebar } from './scripts/sidebar.mjs';
import { config, site, base, repoUrl, branch } from './scripts/site.mjs';

/** The absolute path of a file of this package. */
const here = (path) => fileURLToPath(new URL(path, import.meta.url));

// The "Control room" theme. fonts.css loads Inter for text and IBM Plex Mono for code
// and names.
const styles = ['fonts.css', 'tokens.css', 'components.css', 'theme.css'].map((f) => here(`./src/styles/${f}`));

const components = Object.fromEntries(
  Object.entries({ Head: 'Head', PageTitle: 'PageTitle', Hero: 'Hero', Footer: 'Footer', Header: 'HeaderTabs', Sidebar: 'SidebarTabs' }).map(
    ([slot, file]) => [slot, here(`./src/components/overrides/${file}.astro`)],
  ),
);

/** Serves the ids of the site at /xref.json: for the hover cards, and for other sites. */
const ids = {
  name: 'pk-docs',
  hooks: {
    'astro:config:setup': ({ injectRoute }) => {
      injectRoute({ pattern: '/xref.json', entrypoint: here('./src/pages/xref.json.ts') });
    },
  },
};

/**
 * @param {object} [options]
 * @param {Record<string, string>} [options.overrides] Starlight components of the site that replace the ones of this package, for example `{ Hero: './src/components/Hero.astro' }`.
 * @param {string[]} [options.css] more style sheets of the site, after the theme.
 * @param {object} [options.starlight] more Starlight options.
 * @param {object} [options.astro] more Astro options.
 */
export function defineSite({ overrides = {}, css = [], starlight: more = {}, astro = {} } = {}) {
  return defineConfig({
    site,
    base: base || '/',
    // Old paths of renamed pages (`redirectFrom` frontmatter) and of pages that are now
    // on another site (`moved` in site.yaml), so old links and bookmarks work.
    redirects: loadRedirects(base, config.moved),
    markdown: {
      processor: satteri({
        hastPlugins: [xref({ base }), glossary({ base }), baseLinks({ base })],
        // Keep -- and ... as typed: flags like --yes and quoted output must stay exact.
        features: { smartPunctuation: false },
      }),
    },
    // The package has .astro and .ts files: Vite must build them, not load them as they are.
    vite: { ssr: { noExternal: ['@platform-kit/docs'] } },
    ...astro,
    integrations: [
      starlight({
        title: config.name,
        description: config.description,
        favicon: '/favicon.svg',
        social: [{ icon: 'github', label: 'GitHub', href: repoUrl }],
        editLink: { baseUrl: `${repoUrl}/edit/${branch}/docs/` },
        lastUpdated: true,
        customCss: [...styles, ...css],
        expressiveCode: { themes: ['github-dark-default', 'github-light-default'] },
        components: { ...components, ...overrides },
        sidebar: sidebar(),
        ...more,
      }),
      ids,
      ...(astro.integrations ?? []),
    ],
  });
}
