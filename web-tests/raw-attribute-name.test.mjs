// TAU-D02-304 (#1451): raw() (html.js) marks a literal fragment that is not escaped. catRail writes its attribute NAME with it, a position the escaping template cannot protect, so
// the helper accepts only the three names its pages use and throws for anything else, and no other call of raw() may appear in the page script without this test being updated on purpose.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const appJs = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.js'), 'utf8');

test('catRail writes the three attribute names its pages read, and throws for any other name, computed or hostile', async () => {
  const ui = await boot({});
  const items = [{ value: 'a', key: 'Combat', label: 'Combat (1 entry)' }];
  for (const attr of ['data-rscat', 'data-crcat', 'data-skgrp']) {
    const out = String(ui.w.catRail(attr, items, 'a'));
    assert.ok(out.includes(attr + '="a"'), attr + ' is written as the attribute name');
  }
  for (const bad of ['', 'rscat', 'data-x', 'DATA-RSCAT', 'data-rscat ', 'data-rscat onfocus=alert(1) x', 'onclick', 'x" onmouseover="alert(1)', '><img src=x onerror=alert(1)>', 'data-rscat\n', null, undefined, 7, {}, ['data-rscat']]) {
    assert.throws(() => ui.w.catRail(bad, items, 'a'), /attribute name not allowed/, 'accepted ' + JSON.stringify(bad));
  }
});

test('raw() is called in the page script only by catRail, with its checked attr, and html.js says it is for constants', () => {
  const lines = appJs.split('\n');
  // a call whose one argument is a plain quoted literal (no template, no concatenation, no variable) cannot carry data, so it needs no entry here: the inline SVG icons are written this way
  const plain = (l) => l.replace(/\braw\('[^'\$]*'\)/g, '');
  const calls = lines.map((l, i) => ({ l: plain(l), n: i + 1 })).filter(({ l }) => /\braw\(/.test(l) && !/^\s*\/\//.test(l));
  assert.deepEqual(calls.map(({ l }) => (l.match(/\braw\([^)]*\)/g) || []).join(' ')), ['raw(attr)'], 'a new raw() call in app.js that is not a plain quoted literal: check that it takes a constant written in the source, then list it here');
  const at = calls[0].n - 1;
  let start = at;
  while (start > 0 && !/^function catRail\(/.test(lines[start])) start--;
  assert.match(lines[start], /^function catRail\(attr, /, 'the one raw() call is inside catRail');
  const guard = lines.slice(start, at).findIndex((l) => /attr !== 'data-rscat' && attr !== 'data-crcat' && attr !== 'data-skgrp'/.test(l) && /throw/.test(l));
  assert.ok(guard >= 0, 'catRail checks attr against the three names before it is written with raw()');
  const htmlJs = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'html.js'), 'utf8');
  assert.match(htmlJs, /raw marks a literal, trusted fragment\. Use only for constants written in the source, never for data/);
});
