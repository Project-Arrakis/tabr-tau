// The asset-name rule over everything the program serves (audit TAU-D02-210, #1447): no file under internal/web/static/ is named with a game-internal asset
// identifier, and no text of those files carries one, with or without an image extension. The Command Center guard (lcc-m7.test.mjs) matches only names with
// an image extension and only its own files, so an extensionless identifier, or a file outside that folder, passed it.
//
// There is no exemption (TAU-D02-201, #1438): the item and row pictures (item-pictures/, row-pictures/ and their map.json files) are named by a content hash, and
// the texture names they came from live only in docs/art/, which is not embedded. The rule runs over every file under internal/web/static/.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import crypto from 'node:crypto';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const staticDir = path.join(root, 'internal', 'web', 'static');
const RULES = [
  [/\bT_[A-Z][A-Za-z0-9]*_[A-Za-z0-9_]+/, 'a game texture identifier'],
  [/\.uasset\b|\.umap\b|\/Game\/[A-Z]/, 'a game-internal asset path'],
];
const TEXT = /\.(md|json|csv|html|js|mjs|css|svg|txt|map)$/i;
const IMAGE = /\.(png|webp)$/i; // the only files that are not read as text; any other extension fails the scan until it is listed on purpose (fail closed)

function walk(dir, out = []) {
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) walk(p, out); else out.push(p);
  }
  return out;
}
const rel = (p) => path.relative(staticDir, p).split(path.sep).join('/');

// the rule: names (path) and, for text files, content; returns the places that break it
function hits(list) {
  const found = [];
  for (const { name, text } of list) {
    for (const [re, what] of RULES) {
      if (re.test(name)) found.push(name + ': file name has ' + what);
      else if (re === RULES[0][0] && /(^|\/)T_[A-Za-z0-9]/.test(name)) found.push(name + ': file name starts with the T_ prefix'); // any T_ name, even one the identifier shape above would not match
      if (text != null) { const m = re.exec(text); if (m) found.push(name + ': text has ' + what + ' (' + m[0].slice(0, 10) + ')'); }
    }
  }
  return found;
}

test('the rule finds an extensionless identifier in a text, a name with or without an extension, and passes ordinary names', () => {
  const T = 'T_UI_' + 'IconSomething_D'; // written in pieces so this file does not carry one
  assert.equal(hits([{ name: 'x/' + T + '.png', text: null }]).length, 1);
  assert.equal(hits([{ name: 'x/' + T, text: null }]).length, 1, 'no extension');
  assert.ok(hits([{ name: 'x/T_' + 'Plain.png', text: null }]).length >= 1, 'a T_ name of any shape');
  assert.equal(hits([{ name: 'x/a.json', text: '{"gameTexture":"' + T + '"}' }]).length, 1, 'extensionless, in a text');
  assert.equal(hits([{ name: 'x/a.js', text: 'const p = "/Gam' + 'e/Foo/Bar"' }]).length, 1);
  assert.equal(hits([{ name: 'maps/icons/arrakeen.png', text: null }, { name: 'app.js', text: 'const T = 1; // the T_ prefix' }]).length, 0);
});

test('no file under internal/web/static/ is named with, or holds, a game-internal asset identifier (the item and row pictures included)', () => {
  const files = walk(staticDir);
  assert.ok(files.length > 2000, 'files found: ' + files.length); // the two picture folders alone hold about 1,950
  const unknown = files.filter((p) => !IMAGE.test(p) && !TEXT.test(p)).map(rel);
  assert.deepEqual(unknown, [], 'a file of an unknown type is not scanned: list its extension in TEXT or IMAGE');
  const list = files.map((p) => ({ name: rel(p), text: IMAGE.test(p) ? null : fs.readFileSync(p, 'utf8') }));
  assert.ok(list.some((f) => f.name.startsWith('item-pictures/map.json')) && list.some((f) => f.name.startsWith('row-pictures/map.json')), 'the two picture tables are checked as text');
  assert.deepEqual(hits(list), []);
});

test('the two picture folders hold only files named by a content hash, and the hash is the first 12 hex digits of its SHA-256', () => {
  for (const dir of ['item-pictures', 'row-pictures']) {
    const names = fs.readdirSync(path.join(staticDir, dir)).sort();
    assert.ok(names.length > 500, dir + ': ' + names.length + ' files');
    assert.ok(names.includes('map.json'));
    for (const n of names) {
      if (n === 'map.json') continue;
      assert.match(n, /^[0-9a-f]{12}\.png$/, dir + '/' + n);
      const sum = crypto.createHash('sha256').update(fs.readFileSync(path.join(staticDir, dir, n))).digest('hex');
      assert.equal(n, sum.slice(0, 12) + '.png', dir + '/' + n + ' is not named by its content');
    }
  }
});
