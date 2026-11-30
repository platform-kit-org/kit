#!/usr/bin/env node
// pk-docs: the checks of a documentation site. Run it in the docs folder of the site
// (the mise tasks docs:* do that).
//
//   pk-docs links [dist]       internal links, anchors and category rules of the built site
//   pk-docs html [dist]        links hidden in SVG images, duplicate ids
//   pk-docs contrast [-v]      WCAG contrast of the theme colors
//   pk-docs lint [paths]       the pages against the STE Vale style (needs vale)
//   pk-docs lint-glossary      the definitions of the glossary against the STE Vale style
//   pk-docs external           write the pinned copies of the ids of other sites again
//   pk-docs shots              screenshots of the pages in `shots` of site.yaml (needs Playwright)
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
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

let code;
if (scripts[cmd]) {
  code = run(process.execPath, [join(pkg, 'scripts', scripts[cmd]), ...args]);
} else if (cmd === 'lint') {
  code = vale(args.length ? args : ['src/content/docs']);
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
