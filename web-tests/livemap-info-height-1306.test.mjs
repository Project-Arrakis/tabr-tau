// The line under the Saved map (#lminfo) keeps one line of height while it is empty, so hovering a marker (which fills it) does not move the chips and tables
// below it (#1306). jsdom has no layout, so the check is on the style the line gets from app.css: the cascade, not a pixel.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const CSS = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8');
const CFG = { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752, maxX: 354547, minY: -450630, maxY: 353821 };
const DATA = { config: CFG, maps: [{ key: 'HaggaBasin', label: 'Hagga Basin' }], character: { name: 'Me', x: 0, y: 0, z: 0 }, vehicles: [], bases: [], storage: [], resourceFields: [], markers: [{ t: 'AzuriteOre', x: 4, y: 4, d: 1 }] };

test('the empty info line under the map reserves one line of height (the page does not jump when it is filled)', async () => {
  const ui = await boot({ get: { '/api/livemap': DATA } });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const info = ui.doc.querySelector('#lminfo');
  assert.ok(info, 'the info line is drawn');
  assert.equal(info.textContent, '', 'nothing hovered, nothing said');
  const st = ui.doc.createElement('style');
  st.textContent = CSS;
  ui.doc.head.appendChild(st);
  const min = ui.w.getComputedStyle(info).minHeight;
  assert.match(min, /^\d+(\.\d+)?(em|px|rem|lh)$/, `the empty line has a minimum height, got "${min}"`);
  const n = parseFloat(min);
  // one line of the page's text is 1.5 (body line-height) times the font size; a smaller reserve would still let the page move
  if (min.endsWith('em') || min.endsWith('rem')) assert.ok(n >= 1.5, `reserves at least one line: ${min}`);
  else if (min.endsWith('lh')) assert.ok(n >= 1, `reserves at least one line: ${min}`);
  else assert.ok(n >= 20, `reserves at least one line: ${min}`);
  // the line's text and its look are not changed: it is still the muted paragraph under the map
  assert.ok(info.classList.contains('mut'));
  assert.equal(info.tagName, 'P');
});
