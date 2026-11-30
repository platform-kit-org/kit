// The frontmatter that the pages of a site have in addition to Starlight's. A site
// passes it to docsSchema in its src/content.config.ts:
//
//   import { pageSchema } from '@platform-kit/docs/content';
//   schema: docsSchema({ extend: pageSchema })
import { z } from 'astro/zod';
import { categoryIds, pageTypes } from './data/categories.mjs';

export const pageSchema = z.object({
  /**
   * Page type. It sets the eyebrow (PageTitle) and the type in the <title> (Head). It
   * keeps a landing page out of the sidebar, and selects the back-link rule of
   * scripts/check-xrefs.mjs.
   */
  type: z.enum(pageTypes).optional(),
  /**
   * The category link id of this page: `[](kind:Host)` resolves to the page with `{cat: kind, id: Host}`.
   * `aliases` are old ids of a renamed page: links that still use them resolve to this page.
   */
  xref: z.object({ cat: z.enum(categoryIds), id: z.string(), aliases: z.array(z.string()).optional() }).optional(),
  /**
   * Old paths of a renamed page, without the base: `[operate/day-1/old-name/]`.
   * The site config makes a redirect from each to this page.
   */
  redirectFrom: z.array(z.string()).optional(),
  /**
   * More ids that this page owns, each at an anchor of the page: `act: [PowerCycle]`
   * makes `[](act:PowerCycle)` go to `#powercycle`. A map gives the anchor and the
   * title: `ctrl: { rolloutproposer: { anchor: the-proposer, title: Rollout proposer } }`.
   */
  anchors: z
    .record(
      z.string(),
      z.union([
        z.array(z.string()),
        z.record(z.string(), z.union([z.string(), z.object({ anchor: z.string(), title: z.string().optional() })])),
      ]),
    )
    .optional(),
  /** Text above the title. The default comes from the folder (day 1, day 2) or the page type. */
  eyebrow: z.string().optional(),
});
