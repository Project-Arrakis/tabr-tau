// #1390, slice 1: the catalog the pickers read keeps the category, source, DLC and group of every entry (the server already sends them) and the number of entries in each category.
// No screen changes with it. The table of the 13 categories is held against the catalog the editor ships, so a refresh that adds or renames a category is noticed here.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const FIX = JSON.parse(fs.readFileSync(path.join(process.env.UI_FIXTURES_DIR || path.join(here, 'fixtures'), 'ui-fixtures.json'), 'utf8'));
const INV = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
async function catalogOf(items) {
  const ui = await boot({ get: { '/api/catalog/items': items, '/api/player/inventory': INV } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  return { ui, cat: await ui.w.loadCatalog() }; // a function declaration of the page: the catalog it holds (loaded by the page already)
}

test('#1390: an entry keeps its category, source, required DLC and group, as text', async () => {
  const items = [
    { id: 'A_1', name: 'Alpha', category: 'clothing', source: 'Clothing' },
    { id: 'B_1', name: 'Beta', category: 'customizations', source: 'Customizations', requiredDlc: 'Filmic Archive', requiredSteamDlc: '4857580' },
    { id: 'C_1', name: 'Gamma', category: 'resources', source: 'Resources', group: 'component' },
    { id: 'D_1', name: 'Delta' },
    { id: 'E_1', name: 'Eps', category: { not: 'text' }, source: 7 },
  ];
  const { cat } = await catalogOf(items);
  const by = Object.fromEntries(cat.list.map((e) => [e.id, e]));
  assert.deepEqual([by.A_1.category, by.A_1.source, by.A_1.requiredDlc, by.A_1.group], ['clothing', 'Clothing', '', '']);
  assert.deepEqual([by.B_1.category, by.B_1.source, by.B_1.requiredDlc], ['customizations', 'Customizations', 'Filmic Archive']);
  assert.equal(by.C_1.group, 'component');
  assert.deepEqual([by.D_1.category, by.D_1.source], ['', ''], 'an entry that has none keeps empty text');
  assert.deepEqual([by.E_1.category, by.E_1.source], ['', ''], 'a value that is not text is dropped');
  assert.equal(by.A_1.label, 'Alpha', 'the picker label and the id are as before');
});

test('#1390: the categories are counted from the whole catalog, by name; an entry with none is filed under Other', async () => {
  const items = [
    { id: 'A_1', name: 'A1', category: 'clothing' }, { id: 'A_2', name: 'A2', category: 'clothing' },
    { id: 'B_1', name: 'B1', category: 'building_sets' }, { id: 'C_1', name: 'C1' },
    { id: 'H_1', name: 'H1', category: '<img src=x onerror=1>' },
  ];
  const { cat } = await catalogOf(items);
  assert.deepEqual(JSON.parse(JSON.stringify(cat.cats.map((c) => [c.key, c.label, c.n]))), [['<img src=x onerror=1>', '<img Src=x Onerror=1>', 1], ['building_sets', 'Building Sets', 1], ['clothing', 'Clothing', 2], ['other', 'Other', 1]]);
  assert.equal(cat.cats.reduce((n, c) => n + c.n, 0), items.length, 'the counts add up to the whole catalog');
});

test('#1390: the shipped catalog has these 13 categories with these counts (a refresh that changes them must change this table)', async () => {
  const items = FIX['/api/catalog/items'].body;
  const { cat } = await catalogOf(items);
  const got = Object.fromEntries(cat.cats.map((c) => [c.key, c.n]));
  const want = { buildings: 281, clothing: 364, consumables: 47, contracts: 231, customizations: 379, emotes: 39, gadgets: 1, misc: 42, placeables: 7, resources: 142, schematics: 684, vehicles: 292, weapons: 462 };
  assert.deepEqual(got, want);
  assert.equal(cat.cats.length, 13);
  // HalloweenCoin (Blood Marks) is in the served catalog and in no picker (#1392): one resource fewer than the catalog holds
  const hidden = items.filter((it) => it.hidden).map((it) => it.id);
  assert.deepEqual(hidden, ['HalloweenCoin']);
  assert.equal(cat.cats.reduce((n, c) => n + c.n, 0), items.length - 1);
  assert.equal(cat.list.length, items.length - 1);
});

test('#1390: an id that is only in the save is listed after the catalog, flagged, and has no category', async () => {
  const items = [{ id: 'A_1', name: 'A1', category: 'clothing' }];
  const inv = { items: [{ id: 5, inventory_id: 1, inventory_name: 'Backpack', position_index: 0, template_id: 'Only_In_Save', stack_size: 1, quality_level: 0, durability: null, max_durability: null, augments: [], aug_limit: 0 }], inventories: INV.inventories, templates: ['Only_In_Save'] };
  const ui = await boot({ get: { '/api/catalog/items': items, '/api/player/inventory': inv } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const opts = [...ui.doc.querySelectorAll('#gt-dl option')].map((o) => o.value);
  assert.deepEqual(opts, ['A1', 'Only_In_Save'], 'the picker rows are as before');
  assert.equal((await ui.w.loadCatalog()).cats.reduce((n, c) => n + c.n, 0), 1, 'the counts are the catalog only');
});
