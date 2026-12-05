// The Saved map's Deep Desert picture (#1551): the picture is the terrain relief of the weekly layout the server read, drawn in the frame read from the game; with no layout known the page draws a plain
// grid in the same frame and says why in the server's words. Markers keep the formula of every map (no flip), so a known ground point lands where the frame puts it. Display only.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

// the Deep Desert as the server gives it: the frame of the picture (the game's whole tile square, x and y -1,270,000 to 1,168,400 centimetres), the map space of 4096
const PIC = '/maps/relief/0123456789ab.webp';
const DD = (image) => ({ key: 'DeepDesert', label: 'The Deep Desert', image, width: 4096, height: 4096, minX: -1270000, maxX: 1168400, minY: -1270000, maxY: 1168400 });
const MAPS = [{ key: 'HarkoVillage', label: 'Harko Village' }, { key: 'Arrakeen', label: 'Arrakeen' }, { key: 'DeepDesert', label: 'The Deep Desert' }, { key: 'HaggaBasin', label: 'Hagga Basin' }, { key: 'PolarCap_1', label: 'Polar Cap' }];
const MAP = (config, extra) => ({ config, maps: MAPS, character: null, vehicles: [], bases: [], storage: [], resourceFields: [], markers: [], ...extra });
const text = (el) => el.textContent.replace(/\s+/g, ' ').trim();
const NOTE = 'The Deep Desert picture shows the terrain of one weekly layout, and the editor cannot tell which layout the game is set to load (the layout line of the game\'s Game.ini is missing or unreadable), so the markers are drawn on a plain grid rather than on the terrain of another week';
const open = async (payload) => { const ui = await boot({ get: { '/api/livemap': payload } }); ui.click('[data-tab="livemap"]'); await ui.settle(); return ui; };

test('with a layout known the picture is the one the server names and nothing is said about a missing one', async () => {
  const ui = await open(MAP(DD(PIC)));
  assert.equal(ui.doc.querySelector('#lmnopic'), null);
  assert.ok(ui.fetchedUrls.every((u) => u !== '/maps/deep-desert.png'), 'the console picture is not asked for');
  assert.deepEqual(ui.posted, [], 'display only: nothing is written');
});

test('with no layout known the page draws a plain grid in the frame of the picture and says why', async () => {
  const ui = await open(MAP(DD(''), { pictureNote: NOTE }));
  assert.equal(text(ui.doc.querySelector('#lmnopic')), NOTE + ' (squares of 2.5 km).');
  assert.doesNotMatch(text(ui.doc.querySelector('#lmnopic')), /no picture of The Deep Desert yet/);
});

test('a known ground point lands where the game frame puts it: taxi point A2 and the middle of the map', async () => {
  const ui = await open(MAP(DD(PIC)));
  const cfg = DD(PIC);
  const a2 = ui.w.liveMapPixel(cfg, -992239.7, 972498.6);
  assert.ok(Math.abs(a2.px - ((-992239.7 + 1270000) / 2438400) * 4096) < 1e-6 && Math.abs(a2.py - ((972498.6 + 1270000) / 2438400) * 4096) < 1e-6, JSON.stringify(a2));
  // the point of the frame's own middle is the middle of the map space
  const mid = ui.w.liveMapPixel(cfg, (-1270000 + 1168400) / 2, (-1270000 + 1168400) / 2);
  assert.deepEqual([Math.round(mid.px), Math.round(mid.py)], [2048, 2048]);
});
