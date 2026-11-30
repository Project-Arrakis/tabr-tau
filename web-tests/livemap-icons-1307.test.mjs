// Marker pictures from the game's own interface textures (#1307): the base totem, the point of interest, the House Tseida control point and the radiation hazard have a picture in the
// "Markers on this map" table (and so on the map, which draws the same file); the drumsand and quicksand rows keep their dot, because the game has no icon for them.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const HAGGA = { key: 'HaggaBasin', label: 'Hagga Basin', image: '/maps/hagga-basin.png', width: 4096, height: 4096, minX: -456752.21, maxX: 354547.46, minY: -450630.14, maxY: 353821.95 };
const MAPS = [{ key: 'HaggaBasin', label: 'Hagga Basin' }];
const TYPES = ['HomeBase', 'ExplorationPointOfInterest', 'ControlPointHouseTseida', 'Hazard_Radiation', 'Hazard_Drumsand', 'Hazard_Quicksand'];
const DATA = { config: HAGGA, maps: MAPS, character: null, vehicles: [], bases: [], storage: [], resourceFields: [], markers: TYPES.map((t, i) => ({ t, x: i * 100, y: i * 100, d: 1 })) };

test('the four types the game has a texture for show their picture in the marker table; the two hatch hazards keep their dot', async () => {
  const ui = await boot({ get: { '/api/livemap': DATA } });
  ui.click('[data-tab="livemap"]'); await ui.settle();
  const icon = {};
  for (const r of ui.doc.querySelectorAll('#main table tbody tr')) icon[r.querySelector('span[title]').title] = (r.querySelector('.lm-ic') || { className: '' }).className;
  assert.match(icon.HomeBase, /lm-i-homebase\b/);
  assert.match(icon.ExplorationPointOfInterest, /lm-i-explorationpointofinterest\b/);
  assert.match(icon.ControlPointHouseTseida, /lm-i-controlpointhousetseida\b/);
  assert.match(icon.Hazard_Radiation, /lm-i-hazard_radiation\b/);
  assert.equal(icon.Hazard_Drumsand, '');
  assert.equal(icon.Hazard_Quicksand, '');
});
