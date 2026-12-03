// The asset-name rule over everything the program serves (audit TAU-D02-210, #1447): no file under internal/web/static/ is named with a game-internal asset
// identifier, and no text of those files carries one, with or without an image extension. The Command Center guard (lcc-m7.test.mjs) matches only names with
// an image extension and only its own files, so an extensionless identifier, or a file outside that folder, passed it.
//
// KNOWN BREACH, listed on purpose: the item and row pictures (item-pictures/, row-pictures/ and their map.json files) are still named with the game's texture
// identifiers; renaming them is the open finding TAU-D02-201 (#1438). They are the only exemption, and the test below fails if the list grows or if a folder is
// exempt that no longer holds such a name, so the exemption leaves with #1438 and cannot spread.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const staticDir = path.join(root, 'internal', 'web', 'static');
const EXEMPT = ['item-pictures/', 'row-pictures/'];
const RULES = [
  [/\bT_[A-Z][A-Za-z0-9]*_[A-Za-z0-9_]+/, 'a game texture identifier'],
  [/\.uasset\b|\.umap\b|\/Game\/[A-Z]/, 'a game-internal asset path'],
];
const TEXT = /\.(md|json|csv|html|js|mjs|css|svg|txt)$/i;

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
      if (text != null) { const m = re.exec(text); if (m) found.push(name + ': text has ' + what + ' (' + m[0].slice(0, 10) + ')'); }
    }
  }
  return found;
}

test('the rule finds an extensionless identifier in a text, a name with or without an extension, and passes ordinary names', () => {
  const T = 'T_UI_' + 'IconSomething_D'; // written in pieces so this file does not carry one
  assert.equal(hits([{ name: 'x/' + T + '.png', text: null }]).length, 1);
  assert.equal(hits([{ name: 'x/' + T, text: null }]).length, 1, 'no extension');
  assert.equal(hits([{ name: 'x/a.json', text: '{"gameTexture":"' + T + '"}' }]).length, 1, 'extensionless, in a text');
  assert.equal(hits([{ name: 'x/a.js', text: 'const p = "/Gam' + 'e/Foo/Bar"' }]).length, 1);
  assert.equal(hits([{ name: 'maps/icons/arrakeen.png', text: null }, { name: 'app.js', text: 'const T = 1; // the T_ prefix' }]).length, 0);
});

test('no file under internal/web/static/ (outside the two listed picture folders) is named with, or holds, a game-internal asset identifier', () => {
  const files = walk(staticDir);
  assert.ok(files.length > 500, 'files found: ' + files.length);
  const list = files.filter((p) => !EXEMPT.some((x) => rel(p).startsWith(x)))
    .map((p) => ({ name: rel(p), text: TEXT.test(p) ? fs.readFileSync(p, 'utf8') : null }));
  assert.deepEqual(hits(list), []);
});

test('the exemption is exactly the two picture folders of #1438, and each still holds such a name', () => {
  assert.deepEqual(EXEMPT, ['item-pictures/', 'row-pictures/']);
  for (const x of EXEMPT) {
    const inFolder = walk(path.join(staticDir, x)).map((p) => ({ name: rel(p), text: null }));
    assert.ok(hits(inFolder).length > 0, x + ' no longer holds a game-internal name: remove it from the exemption');
  }
});
