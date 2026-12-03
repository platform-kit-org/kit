#!/usr/bin/env node
// pk-docs: the checks of a documentation site. Run it in the docs folder of the site
// (the mise tasks docs:* do that).
//
//   pk-docs links [dist]       internal links, anchors and category rules of the built site
//   pk-docs html [dist]        links hidden in SVG images, duplicate ids
//   pk-docs contrast [-v]      WCAG contrast of the theme colors
//   pk-docs lint [paths]       the pages against the STE Vale style (needs vale); the
//                              procedures (howto, tutorial, runbook) also get the 20-word limit
//   pk-docs lint-glossary      the definitions of the glossary against the STE Vale style
//   pk-docs external           write the pinned copies of the ids of other sites again
//   pk-docs shots              screenshots of the pages in `shots` of site.yaml (needs Playwright)
import { spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const pkg = fileURLToPath(new URL('../', import.meta.url));
const [cmd, ...args] = process.argv.slice(2);
const scripts = { links: 'check-xrefs.mjs', html: 'check-html.mjs', contrast: 'check-contrast.mjs', shots: 'shots.mjs' };

/** Runs a program with the terminal of this one, and returns its exit code. */
function run(program, argv, env = {}) {
  const r = spawnSync(program, argv, { stdio: 'inherit', env: { ...process.env, ...env } });
  if (r.error?.code === 'ENOENT') {
    console.error(`pk-docs: ${program} is not on PATH. Install it: mise install`);
    return 127;
  }
  return r.status ?? 1;
}

/** Vale with the STE rules of this package. The word list is in the site (styles/config/vocabularies/Site). */
const vale = (argv) => run('vale', ['--config', '.vale.ini', ...argv], { VALE_STYLES_PATH: join(pkg, 'styles') });

/** The page types of a procedure: STE rule 5.1 gives them the shorter sentence limit. */
const procedureTypes = new Set(['howto', 'tutorial', 'runbook']);

/** The Markdown and MDX files below each path. */
function pages(paths) {
  return paths.flatMap((p) => {
    if (!existsSync(p)) return [];
    if (statSync(p).isDirectory()) return pages(readdirSync(p).map((f) => join(p, f)));
    return /\.mdx?$/.test(p) ? [p] : [];
  });
}

/** The `type` of a page, from its frontmatter. */
function typeOf(file) {
  const front = /^---\r?\n([\s\S]*?)\r?\n---/.exec(readFileSync(file, 'utf8'))?.[1] ?? '';
  return /^type:\s*['"]?([\w-]+)/m.exec(front)?.[1];
}

/**
 * The pages, then the procedures with the rule STE.ProcedureSentenceLength only. The
 * type of a page selects it, not its folder, so a how-to has the limit on each site.
 */
function lint(paths) {
  let status = vale(paths);
  const procedures = pages(paths).filter((f) => procedureTypes.has(typeOf(f)));
  if (procedures.length) {
    const tmp = mkdtempSync(join(tmpdir(), 'pk-docs-'));
    const ini = join(tmp, 'procedures.ini');
    writeFileSync(ini, `StylesPath = ${join(pkg, 'styles')}\nMinAlertLevel = suggestion\n\n[*.{md,mdx}]\nSTE.ProcedureSentenceLength = YES\n`);
    console.log(`pk-docs: ${procedures.length} procedures (${[...procedureTypes].join(', ')}): at most 20 words in a sentence`);
    const r = run('vale', ['--config', ini, ...procedures.map((f) => resolve(f))]);
    rmSync(tmp, { recursive: true });
    status ||= r;
  }
  return status;
}

let code;
if (scripts[cmd]) {
  code = run(process.execPath, [join(pkg, 'scripts', scripts[cmd]), ...args]);
} else if (cmd === 'lint') {
  code = lint(args.length ? args : ['src/content/docs']);
} else if (cmd === 'lint-glossary') {
  // Vale reads Markdown, not YAML: write each definition under its term as a heading
  // into a scratch file, so a finding names the term it is in.
  const { loadGlossary } = await import('../scripts/glossary-data.mjs');
  const own = loadGlossary().terms.filter((t) => !t.site);
  if (!own.length) {
    console.log('pk-docs: the site has no glossary');
    code = 0;
  } else {
    const tmp = mkdtempSync(join(tmpdir(), 'pk-docs-'));
    writeFileSync(join(tmp, 'glossary.md'), own.map((t) => `## ${t.term}\n\n${t.def}\n`).join('\n'));
    code = vale([...args, join(tmp, 'glossary.md')]);
    rmSync(tmp, { recursive: true });
  }
} else if (cmd === 'external') {
  const { updateExternal } = await import('../scripts/external.mjs');
  await updateExternal();
  code = 0;
} else {
  console.error('usage: pk-docs links|html|contrast|lint|lint-glossary|external|shots [arguments]');
  code = 2;
}
process.exit(code);
