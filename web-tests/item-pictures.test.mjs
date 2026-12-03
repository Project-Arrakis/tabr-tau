// #1389: the pictures of the item browser. pictureFor(id) reads /item-pictures/map.json once (item id -> picture index, picture file name -> index; the names are content hashes, #1438) and answers the URL of the picture file; an item that is not in the
// table (no picture) keeps the "No picture" tile; the console palette tiles that are not used show the shared swatches texture; ids and table names are never put into markup or into a path unchecked.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const HOSTILE = '<img src=x onerror=alert(1)>';
const CAT = [
  { id: 'IronBar', name: 'Iron Bar', category: 'resources', source: 'Resources', group: 'refined_resource' },
  { id: 'Rifle_1', name: 'Rattler', category: 'weapons', source: 'Weapons' },
  { id: 'Alexin_HeavyArmor_Swatch', name: 'House Alexin Swatch', category: 'customizations', source: 'Customizations' },
  { id: '__proto__', name: 'Proto', category: 'resources', source: 'Resources' },
  { id: 'constructor', name: 'Constructor', category: 'resources', source: 'Resources' },
  { id: 'Badname_1', name: 'Bad texture name', category: 'resources', source: 'Resources' },
  { id: HOSTILE, name: HOSTILE, category: 'resources', source: 'Resources' },
];
// the map as scripts/neutral-picture-names.mjs writes it: ids -> index, file names (12 hex digits of the content hash) -> index
const MAP = {
  ids: { IronBar: 0, Alexin_HeavyArmor_Swatch: 1, Badname_1: 2, constructor: 0 },
  textures: { 'a1b2c3d4e5f6': 0, '0f1e2d3c4b5a': 1, '../../app.js': 2 },
};
const INV = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
async function open(get = {}) {
  const ui = await boot({ get: { '/api/catalog/items': CAT, '/api/player/inventory': INV, ...get }, post: {} });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  await ui.settle();
  return ui;
}
const card = (ui, id) => [...ui.doc.querySelectorAll('#gt-grid [data-ibpick]')].find((c) => c.dataset.ibpick === id);

test('#1389: a known id shows its game texture, a none id shows the placeholder tile, a palette-tile id shows the swatches texture', async () => {
  const ui = await open({ '/item-pictures/map.json': MAP });
  const iron = card(ui, 'IronBar').querySelector('img.ib-img');
  assert.ok(iron, 'the picture of Iron Bar');
  assert.equal(iron.getAttribute('src'), '/item-pictures/a1b2c3d4e5f6.png');
  assert.equal(iron.getAttribute('loading'), 'lazy');
  assert.equal(iron.getAttribute('alt'), '', 'the name is the text next to the picture, so the picture is decoration (a name as alt text would be read twice)');
  const rifle = card(ui, 'Rifle_1');
  assert.equal(rifle.querySelector('img'), null);
  assert.ok(rifle.querySelector('.ib-pic.ib-nopic'), 'a none item keeps the placeholder tile');
  const swatch = card(ui, 'Alexin_HeavyArmor_Swatch').querySelector('img.ib-img');
  assert.equal(swatch.getAttribute('src'), '/item-pictures/0f1e2d3c4b5a.png');
});

test('#1389: the table is asked for once, however often the cards are drawn again', async () => {
  const ui = await open({ '/item-pictures/map.json': MAP });
  const filter = ui.doc.querySelector('#gt-q');
  filter.value = 'iron'; filter.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
  filter.value = ''; filter.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
  await ui.settle();
  assert.equal(ui.fetched.filter((p) => p === '/item-pictures/map.json').length, 1);
  assert.ok(card(ui, 'IronBar').querySelector('img.ib-img'), 'the picture is still there after the cards were drawn again');
});

test('#1389: hostile ids and texture names: no markup, no inherited keys, no path out of the folder', async () => {
  const ui = await open({ '/item-pictures/map.json': MAP });
  const hostile = card(ui, HOSTILE);
  assert.ok(hostile, 'the hostile card is drawn');
  assert.equal(hostile.querySelector('img.ib-img'), null);
  assert.equal(ui.doc.querySelector('img[src="x"]'), null, 'the id is text, not markup');
  assert.equal(hostile.querySelector('.ib-id').textContent, HOSTILE);
  assert.equal(card(ui, '__proto__').querySelector('img'), null, '__proto__ is not an own key of the table');
  assert.equal(card(ui, 'constructor').querySelector('img.ib-img').getAttribute('src'), '/item-pictures/a1b2c3d4e5f6.png', 'an own key named constructor is an ordinary id');
  assert.equal(card(ui, 'Badname_1').querySelector('img'), null, 'a table name that is not 12 lowercase hex digits is never put in a path');
  for (const img of ui.doc.querySelectorAll('#gt-grid img')) assert.match(img.getAttribute('src'), /^\/item-pictures\/[0-9a-f]{12}\.png$/);
});

test('#1389: a table that cannot be read leaves every card with the placeholder tile and breaks nothing', async () => {
  const ui = await open({ '/item-pictures/map.json': { __fail: 'gone', __status: 404 } });
  assert.equal(ui.doc.querySelectorAll('#gt-grid img').length, 0);
  assert.ok(ui.doc.querySelectorAll('#gt-grid .ib-nopic').length >= 5);
  assert.ok(card(ui, 'IronBar'));
});
