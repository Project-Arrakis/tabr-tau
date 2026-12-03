// No design mock names a game-internal asset: the picture files of docs/design/mock/ are named by what they show (a skill id), never by the game's texture
// identifier, and no text of the mocks carries such an identifier (audit TAU-D02-209, #1446). The shipped files and the Command Center folder have their own guards.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const mockDir = path.join(root, 'docs', 'design', 'mock');
const TEXTURE = /\bT_[A-Z][A-Za-z0-9]*_[A-Za-z0-9_]+/;
const TEXT = /\.(md|json|csv|html|js|mjs|css|txt|svg)$/i;

function walk(dir, out = []) {
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) walk(p, out); else out.push(p);
  }
  return out;
}

test('the design mocks hold no file named with a game texture identifier', () => {
  const all = walk(mockDir);
  assert.ok(all.length > 5, 'files found: ' + all.length);
  assert.deepEqual(all.map((p) => path.relative(root, p).split(path.sep).join('/')).filter((p) => TEXTURE.test(p)), []);
});

test('the text of the design mocks names no game texture identifier', () => {
  const found = [];
  for (const p of walk(mockDir).filter((f) => TEXT.test(f))) {
    const m = TEXTURE.exec(fs.readFileSync(p, 'utf8'));
    if (m) found.push(path.relative(root, p).split(path.sep).join('/') + ': ' + m[0].slice(0, 12));
  }
  assert.deepEqual(found, []);
});

test('every picture the Skills mock asks for is a file next to it', () => {
  const dir = path.join(mockDir, 'skills');
  const html = fs.readFileSync(path.join(dir, 'skills-a-columns.html'), 'utf8');
  const have = new Set(fs.readdirSync(path.join(dir, 'pictures')).map((f) => f.replace(/\.png$/, '')));
  const asked = new Set();
  for (const m of html.matchAll(/"((?:ability|perk|attribute|spice)-[a-z0-9-]+)"/g)) asked.add(m[1]);
  for (const m of html.matchAll(/(?:nav|portrait): '([a-z0-9-]+)'/g)) asked.add(m[1]);
  for (const m of html.matchAll(/\bi: '([a-z0-9-]+)'/g)) asked.add(m[1]);
  assert.ok(asked.size >= 23, 'pictures asked for: ' + asked.size);
  assert.deepEqual([...asked].filter((n) => !have.has(n)), []);
});
