import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { evaluatePraiseText } from '../src/positive.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');
const fixturesPath = path.join(__dirname, 'fixtures.json');

// 1. Ensure registry/src/phrases.json is byte-identical to data/phrases.json.
const canonicalPhrases = fs.readFileSync(path.join(repoRoot, 'data/phrases.json'), 'utf8');
const workerPhrases = fs.readFileSync(path.join(repoRoot, 'registry/src/phrases.json'), 'utf8');
assert.equal(workerPhrases, canonicalPhrases, 'registry/src/phrases.json must match data/phrases.json');

// 2. Run Go matcher on shared fixtures.
const goOut = execFileSync(
  'go',
  ['run', path.join(__dirname, 'parity_go.go'), fixturesPath],
  { cwd: repoRoot, encoding: 'utf8' },
);
const goRows = JSON.parse(goOut);
assert.ok(goRows.length >= 40, 'Expected at least 40 parity fixtures');

// 3. Compare JS matcher against Go matcher on every fixture.
let passed = 0;
for (const row of goRows) {
  const jsRes = evaluatePraiseText(row.input);
  assert.equal(
    jsRes.reason,
    row.reason,
    `Reason mismatch for ${JSON.stringify(row.input.slice(0, 80))}: js=${jsRes.reason} go=${row.reason}`,
  );
  assert.equal(
    jsRes.norm,
    row.norm,
    `Norm mismatch for ${JSON.stringify(row.input.slice(0, 80))}: js=${jsRes.norm} go=${row.norm}`,
  );
  passed += 1;
}

console.log(`PASS: Go <-> JS praise matcher parity verified across ${passed} fixtures + phrases.json byte-match.`);
