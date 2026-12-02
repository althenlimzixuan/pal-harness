#!/usr/bin/env node
// The report command for a Node-only repo (testing.md, **One report command**).
// Copy it to scripts/reports.mjs, add "reports": "node scripts/reports.mjs" to
// package.json, and fill in STEPS for the project. Run it as
//   npm run reports -- --out <dir>
// It runs a preflight, then each step one after another (never two test runs at
// once), each writing its report into <dir>. A step with no tooling yet writes
// its report as "n/a: <reason>", which the review records as a skip. Any failed
// step makes the command exit 1, after the remaining steps have run.

import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

// Each step: the report file it writes, and the command that writes it
// ({OUT} is replaced by the output folder), or na: the reason it does not apply.
const STEPS = [
  {
    file: 'unit_test.html',
    // Vitest: npx vitest run --reporter=default --reporter=html --outputFile.html={OUT}/unit_test.html
    // Jest: npx jest --ci --maxWorkers=2 (with jest-html-reporter's outputPath set to {OUT}/unit_test.html)
    run: null,
    na: 'no unit tests yet: the first task with logic adds them',
  },
  {
    file: 'test_coverage.html',
    // Vitest: npx vitest run --coverage --coverage.reporter=html --coverage.reportsDirectory={OUT}/coverage
    run: null,
    na: 'no unit tests yet',
  },
  {
    file: 'profiling.html',
    // A static site: Lighthouse on the built preview, for example
    // npx lighthouse http://127.0.0.1:4321/ --output=html --output-path={OUT}/profiling.html --chrome-flags=--headless=new
    run: null,
    na: 'no performance run yet',
  },
];

function arg(name) {
  const i = process.argv.indexOf(name);
  return i > 0 ? process.argv[i + 1] : undefined;
}

function fail(msg) {
  console.error(`reports: ${msg}`);
  process.exit(2);
}

// Preflight: fails in seconds, with the fix in one line.
const outArg = arg('--out');
if (!outArg) fail('needs --out <dir>: npm run reports -- --out _test_reports/<component>/<YYYY-MM-DD-HH>-<NNN-slug>');
const [major] = process.versions.node.split('.').map(Number);
if (major < 18) fail(`Node ${process.versions.node} is too old: install Node 18 or later`);
if (!existsSync('node_modules')) fail('dependencies are not installed: run npm ci first');
const out = resolve(outArg);
mkdirSync(out, { recursive: true });

let failed = 0;
for (const step of STEPS) {
  const target = join(out, step.file);
  if (!step.run) {
    writeFileSync(target, `<!doctype html><title>${step.file}</title><p>n/a: ${step.na}</p>\n`);
    console.log(`${step.file}: n/a: ${step.na}`);
    continue;
  }
  const cmd = step.run.replaceAll('{OUT}', out);
  console.log(`${step.file}: ${cmd}`);
  const r = spawnSync(cmd, { shell: true, stdio: 'inherit' });
  if (r.status !== 0) {
    console.error(`${step.file}: failed (exit ${r.status ?? r.signal})`);
    failed++;
  }
}
console.log(failed ? `reports: ${failed} step(s) failed` : `reports: written to ${out}`);
process.exit(failed ? 1 : 0);
