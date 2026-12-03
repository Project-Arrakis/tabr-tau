// The Saved map's map chooser (#1489): one labelled drop-down of the maps the server lists, the page opens on the map the character is on (the server answers with it when asked to follow),
// a character on a map the list has none for gets a visible line, and the choice is a read only (nothing is written).
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const HAGGA = { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752.21, maxX: 354547.46, minY: -450630.14, maxY: 353821.95 };
// the map of the far north: its own picture and the game's fixed frame (internal/ops/livemap.go, displayMaps)
const FAR = { key: 'PolarCap_1', label: 'Polar Cap', image: '/maps/sink-basin.png', width: 4096, height: 4096, minX: -203200, maxX: 203200, minY: -203200, maxY: 203200 };
// a map a later change adds with no picture: the server gives it a square frame around what the save holds there (frameOfPoints), and the page draws a plain grid
const NOPIC = { key: 'NoPicture_1', label: 'No Picture', image: '', width: 4096, height: 4096, minX: -400000, maxX: 400000, minY: -400000, maxY: 400000 };
const MAPS = [{ key: 'HarkoVillage', label: 'Harko Village' }, { key: 'Arrakeen', label: 'Arrakeen' }, { key: 'DeepDesert', label: 'The Deep Desert' }, { key: 'HaggaBasin', label: 'Hagga Basin' }, { key: 'PolarCap_1', label: 'Polar Cap' }];
const MAP = (config, extra) => ({ config, maps: MAPS, character: null, vehicles: [], bases: [], storage: [], resourceFields: [], markers: [], ...extra });
const text = (el) => el.textContent.replace(/\s+/g, ' ').trim();
const open = async (payload) => { const ui = await boot({ get: { '/api/livemap': payload } }); ui.click('[data-tab="livemap"]'); await ui.settle(); return ui; };

test('the drop-down lists exactly the maps of the list, in order, with a label', async () => {
  const ui = await open(MAP(HAGGA));
  const sel = ui.doc.querySelector('#lmmapsel');
  assert.deepEqual([...sel.options].map((o) => [o.value, text(o)]), MAPS.map((m) => [m.key, m.label]));
  assert.equal(sel.tagName, 'SELECT');
  const label = sel.closest('label');
  assert.ok(label && text(label).startsWith('Map'), 'a visible label names it');
  assert.equal(ui.doc.querySelectorAll('#main [data-lmmap]').length, 0);
  assert.deepEqual(ui.posted, [], 'display only: nothing is written');
});

test('opened afresh the page asks to follow the character, and shows the map the server answers with', async () => {
  const ui = await open(MAP(FAR, { here: { map: 'PolarCap_1', label: 'Polar Cap', listed: true }, character: { name: 'Me', x: 120000, y: -140000, z: 0 } }));
  assert.ok(ui.fetchedUrls.includes('/api/livemap?map=HaggaBasin&follow=1'), ui.fetchedUrls.join(' '));
  const sel = ui.doc.querySelector('#lmmapsel');
  assert.equal(sel.value, 'PolarCap_1');
  assert.equal(ui.w.liveMapState().map, 'PolarCap_1', 'the choice made for the person is the last choice');
  assert.equal(ui.doc.querySelector('#lmhere'), null, 'the character is on a listed map: nothing to say');
  assert.equal(ui.doc.querySelector('#lmc').getAttribute('aria-label').startsWith('Saved map of Polar Cap.'), true);
});

test('the far north has its picture: nothing is said about a missing one, and the game frame places a pin', async () => {
  const ui = await open(MAP(FAR, { markers: [{ t: 'AzuritePickup', x: 100000, y: -100000, d: 3 }] }));
  assert.equal(ui.doc.querySelector('#lmnopic'), null, 'a map with a picture says nothing about one');
  assert.equal(FAR.image.toLowerCase().includes('polar'), false, 'the file name carries no name of the map');
  const p = ui.w.liveMapPixel(FAR, 100000, -100000);
  assert.deepEqual([Math.round(p.px), Math.round(p.py)], [3056, 1040]);
  const centre = ui.w.liveMapPixel(FAR, 0, 0);
  assert.deepEqual([Math.round(centre.px), Math.round(centre.py)], [2048, 2048]);
});

test('a map with no picture says so and draws its markers on a plain grid', async () => {
  const ui = await open(MAP(NOPIC, { markers: [{ t: 'AzuritePickup', x: 100000, y: -300000, d: 3 }] }));
  assert.equal(text(ui.doc.querySelector('#lmnopic')), 'The editor has no picture of No Picture yet, so its markers are drawn on a plain grid (squares of 1 km).');
  // the page reads the markers against the server's frame as for any map
  const p = ui.w.liveMapPixel(NOPIC, 100000, -300000);
  assert.deepEqual([Math.round(p.px), Math.round(p.py)], [2560, 512]);
});

test('a character on a map the list has none for: a visible line, and the last choice is kept', async () => {
  const here = { map: 'Overland', label: 'the overmap', listed: false };
  const ui = await boot({ get: { '/api/livemap': MAP({ ...HAGGA, key: 'DeepDesert', label: 'The Deep Desert' }, { here }) } });
  ui.w.liveMapShow('DeepDesert', 0.5, 0.5, 'X', null); // not the way in: the Landsraad board focuses with fresh set, the page must not follow then
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const line = ui.doc.querySelector('#lmhere');
  assert.ok(line, 'the line is there');
  assert.equal(text(line), 'The character is on the overmap, which the Saved map has no map of. This shows The Deep Desert.');
  assert.equal(ui.doc.querySelector('#lmmapsel').value, 'DeepDesert');
});

test('choosing a map from the drop-down is a read of that map and does not follow the character', async () => {
  const ui = await open(MAP(HAGGA, { here: { map: 'HaggaBasin', label: 'Hagga Basin', listed: true } }));
  ui.fetchedUrls.length = 0;
  const sel = ui.doc.querySelector('#lmmapsel');
  sel.value = 'PolarCap_1'; sel.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.deepEqual(ui.fetchedUrls.filter((u) => u.startsWith('/api/livemap')), ['/api/livemap?map=PolarCap_1']);
  assert.deepEqual(ui.posted, []);
});

test('the select is keyboard reachable and carries no tabindex that takes it out of the order', async () => {
  const ui = await open(MAP(HAGGA));
  const sel = ui.doc.querySelector('#lmmapsel');
  assert.equal(sel.disabled, false);
  assert.ok(sel.tabIndex >= 0);
});

test('a frame no wider than a square says nothing of squares; a wider one names them', async () => {
  const small = await open(MAP({ ...NOPIC, minX: -29850, maxX: 29850, minY: -29850, maxY: 29850 })); // 597 m across
  assert.equal(text(small.doc.querySelector('#lmnopic')), 'The editor has no picture of Polar Cap yet, so its markers are drawn on a plain grid.');
  const wide = await open(MAP({ ...NOPIC, minX: -100000, maxX: 100000, minY: -100000, maxY: 100000 })); // 2 km across
  assert.match(text(wide.doc.querySelector('#lmnopic')), /plain grid \(squares of 1 km\)\.$/);
});

test('a read that failed and Try again keep the map the person chose; leaving the tab and coming back follows the character again', async () => {
  const get = { '/api/livemap': MAP(HAGGA, { here: { map: 'HaggaBasin', label: 'Hagga Basin', listed: true } }) };
  const ui = await boot({ get });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  assert.ok(ui.fetchedUrls.includes('/api/livemap?map=HaggaBasin&follow=1'), ui.fetchedUrls.join(' '));
  const sel = ui.doc.querySelector('#lmmapsel');
  get['/api/livemap'] = MAP(NOPIC, { here: { map: 'HaggaBasin', label: 'Hagga Basin', listed: true } }); // the server answers for the map asked for
  sel.value = 'PolarCap_1'; sel.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  // the next read of the open tab fails; the person presses Try again
  get['/api/livemap'] = { __fail: 'the save could not be read' };
  ui.w.document.querySelector('#lmmapsel').dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.ok(ui.doc.querySelector('[data-act="retry"]'), 'the error card with Try again');
  get['/api/livemap'] = MAP(NOPIC, { here: { map: 'HaggaBasin', label: 'Hagga Basin', listed: true } });
  ui.fetchedUrls.length = 0;
  ui.click('[data-act="retry"]'); await ui.settle();
  const reads = ui.fetchedUrls.filter((u) => u.startsWith('/api/livemap'));
  assert.deepEqual(reads, ['/api/livemap?map=PolarCap_1'], 'Try again asks for the chosen map and does not follow the character');
  assert.equal(ui.doc.querySelector('#lmmapsel').value, 'PolarCap_1');
  // another tab and back: the character's map again
  get['/api/livemap'] = MAP(HAGGA, { here: { map: 'HaggaBasin', label: 'Hagga Basin', listed: true } });
  ui.click('[data-tab="config"]'); await ui.settle();
  ui.fetchedUrls.length = 0;
  ui.click('[data-tab="livemap"]'); await ui.settle();
  assert.deepEqual(ui.fetchedUrls.filter((u) => u.startsWith('/api/livemap')), ['/api/livemap?map=PolarCap_1&follow=1']);
  assert.equal(ui.doc.querySelector('#lmmapsel').value, 'HaggaBasin');
});

test('a read that failed on the first visit asks to follow the character again on Try again', async () => {
  const get = { '/api/livemap': { __fail: 'the save could not be read' } };
  const ui = await boot({ get });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  get['/api/livemap'] = MAP(HAGGA, { here: { map: 'HaggaBasin', label: 'Hagga Basin', listed: true } });
  ui.fetchedUrls.length = 0;
  ui.click('[data-act="retry"]'); await ui.settle();
  assert.deepEqual(ui.fetchedUrls.filter((u) => u.startsWith('/api/livemap')), ['/api/livemap?map=HaggaBasin&follow=1']);
});

test('a map name from the save is text: the line about it creates no element and keeps the name whole', async () => {
  const evil = '<img src=x onerror=alert(1)>"&';
  const ui = await open(MAP(HAGGA, { here: { map: evil, label: evil, listed: false } }));
  const line = ui.doc.querySelector('#lmhere');
  assert.ok(line);
  assert.equal(line.querySelector('img'), null);
  assert.equal(ui.doc.querySelectorAll('#main img[src="x"]').length, 0);
  assert.equal(text(line), 'The character is on ' + evil + ', which the Saved map has no map of. This shows Hagga Basin.');
});
