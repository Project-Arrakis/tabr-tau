// The Saved map's marker types that need more than their split id (#1313, part of #1307): the game's invisible helper marker (NoIcon) and the survey point it hides
// are labelled, kept in the table with their counts and drawn only when their layer is turned on; the Agave Seed is a plant; Brittle Bush has its Plant Fiber
// picture and its words; a base totem does not read as "Your base".
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const HAGGA = { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752.21, maxX: 354547.46, minY: -450630.14, maxY: 353821.95 };
const MAPS = [{ key: 'HaggaBasin', label: 'Hagga Basin' }, { key: 'Arrakeen', label: 'Arrakeen' }];
const mk = (t, n, d) => Array.from({ length: n }, (_, i) => ({ t, x: i * 10, y: i * 10, d: d === undefined ? 1 : d }));
const MARKERS = [...mk('NoIcon', 3), ...mk('SurveyPoint', 2), ...mk('SaguaroSeed', 2), ...mk('BrittleBush', 4), ...mk('HomeBase', 5, 0), ...mk('AzuriteOre', 1)];
const DATA = (markers) => ({ config: HAGGA, maps: MAPS, character: null, vehicles: [], bases: [], storage: [], resourceFields: [], markers });
const text = (el) => el.textContent.replace(/\s+/g, ' ').trim();

async function open(markers) {
  const ui = await boot({ get: { '/api/livemap': DATA(markers) } });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  return ui;
}
const rows = (ui) => Object.fromEntries([...ui.doc.querySelectorAll('#main table tbody tr')].map((r) => { const c = [...r.children]; return [c[0].querySelector('span[title]').title, { name: text(c[0]), group: text(c[1]), n: text(c[2]), icon: !!c[0].querySelector('.lm-ic') && c[0].querySelector('.lm-ic').className }]; }));

test('NoIcon is "Unmarked point (helper)" with the raw type in the tooltip, and its row and count stay in the table', async () => {
  const ui = await open(MARKERS);
  const r = rows(ui);
  assert.equal(r.NoIcon.name, 'Unmarked point (helper)');
  assert.equal(r.NoIcon.n, '3');
  assert.equal(r.NoIcon.group, 'Helper points (hidden by the game)');
  assert.equal(ui.doc.querySelector('span[title="NoIcon"]').textContent, 'Unmarked point (helper)');
});

test('the helper layer is off at first, keeps its count in the layer button, and turns on with a click', async () => {
  const ui = await open(MARKERS);
  const btn = ui.doc.querySelector('[data-lmg="helper"]');
  assert.ok(btn, 'the layer button is there');
  assert.equal(btn.getAttribute('aria-pressed'), 'false');
  assert.ok(btn.classList.contains('off'));
  assert.equal(text(btn), 'Helper points (hidden by the game) (5)', 'NoIcon 3 + SurveyPoint 2: the totals still reconcile');
  // the other layers are on
  assert.equal(ui.doc.querySelector('[data-lmg="flora"]').getAttribute('aria-pressed'), 'true');
  ui.click('[data-lmg="helper"]');
  assert.equal(ui.doc.querySelector('[data-lmg="helper"]').getAttribute('aria-pressed'), 'true');
});

test('the helper layer stays off when the page is drawn again', async () => {
  const ui = await open(MARKERS);
  await ui.w.liveMapView();
  assert.equal(ui.doc.querySelector('[data-lmg="helper"]').getAttribute('aria-pressed'), 'false');
});

test('the Agave Seed is a plant, Brittle Bush has the Plant Fiber picture and its words', async () => {
  const ui = await open(MARKERS);
  const r = rows(ui);
  assert.equal(r.SaguaroSeed.name, 'Agave Seed');
  assert.equal(r.SaguaroSeed.group, 'Plants');
  assert.equal(r.BrittleBush.name, 'Brittle Bush (Plant Fiber)');
  assert.equal(r.BrittleBush.group, 'Plants');
  assert.match(r.BrittleBush.icon, /lm-i-plantfiber/);
  assert.equal(text(ui.doc.querySelector('[data-lmg="flora"]')), 'Plants (6)');
});

test('SurveyPoint is off with the helper layer; a base totem does not read as "Your base"', async () => {
  const ui = await open(MARKERS);
  const r = rows(ui);
  assert.equal(r.SurveyPoint.group, 'Helper points (hidden by the game)');
  assert.equal(r.HomeBase.name, 'Base totem (any player)');
  assert.ok(!/your base/i.test(r.HomeBase.name));
  assert.equal(r.HomeBase.group, 'Places');
  assert.equal(r.HomeBase.n, '5');
});

test('a type named like an object property is still just a type', async () => {
  const ui = await open([{ t: '__proto__', x: 1, y: 1, d: 1 }, { t: 'constructor', x: 2, y: 2, d: 1 }]);
  const names = [...ui.doc.querySelectorAll('#main table tbody tr td:first-child')].map(text);
  assert.deepEqual(names.sort(), ['constructor', 'proto']); // the id is split into words as before; the name table is read as own keys only
});
