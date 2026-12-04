// Item pictures in the inventories (#1470): the item rows of Character > Inventory, a base container (Bases > Inventory > Open) and a vehicle's cargo hold show the game's picture of the item left of its name,
// the same picture the Give item picker shows, in the slot the Research and Crafting rows use (36 px picture in a 40 px slot, empty alt: the name is the text). An item with no picture shows the plain neutral tile; a pale picture sits
// on the dark plate; a table that comes after the rows were drawn fills the slots in place (nothing is drawn again, so a number typed in a row stays); a hostile id or table name never makes a src outside the fixed list.
// Display only: nothing is sent, and the stack, grade, Delete and Add item controls of the rows are as they were.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const HOSTILE = '<img src=x onerror=1>';
const PIC_IRON = 'a1b2c3d4e5f6', PIC_GLYPH = '0f1e2d3c4b5a', PIC_ROCK = 'ffeeddccbbaa';
// the item table as the page ships it: ids -> index, file names (12 hex digits) -> index, dark = the indexes of the pale pictures
const MAP = {
  ids: { IronBar: 0, Glyph_Mod: 1, DolomiteRock: 2, Badname_1: 3, constructor: 0, [HOSTILE]: 0 },
  textures: { [PIC_IRON]: 0, [PIC_GLYPH]: 1, [PIC_ROCK]: 2, '../../app.js': 3 },
  dark: [1],
};
const CAT = [
  { id: 'IronBar', name: 'Iron Bar', category: 'resources', source: 'Resources', group: 'refined_resource' },
  { id: 'Glyph_Mod', name: 'Glyph Mod', category: 'weapons', source: 'Augments' },
  { id: 'DolomiteRock', name: 'Carbon Ore', category: 'resources', source: 'Resources' },
  { id: 'NoPicture_1', name: 'Plain Thing', category: 'tools', source: 'Tools' },
  { id: 'Badname_1', name: 'Bad texture name', category: 'resources', source: 'Resources' },
  { id: 'constructor', name: 'Constructor', category: 'resources', source: 'Resources' },
  { id: HOSTILE, name: HOSTILE, category: 'resources', source: 'Resources' },
];
const item = (id, tpl, extra = {}) => ({ id, template_id: tpl, stack_size: 3, quality_level: 1, position_index: id, inventory_id: 1, inventory_type: 0, inventory_name: 'Backpack', durability: null, max_durability: null, augments: [], aug_limit: 0, fill: null, ...extra });
const INV = {
  items: [item(1, 'IronBar'), item(2, 'Glyph_Mod'), item(3, 'NoPicture_1', { cold: { protection: 2.5, mitigation: 0.1 } }), item(4, 'Badname_1'), item(5, 'constructor'), item(6, HOSTILE), item(7, 'NotInTheCatalog_9')],
  inventories: [{ id: 1, inventory_type: 0, max_item_count: 20, max_item_volume: 1000 }], templates: [],
};
const GET = (extra = {}) => ({ '/api/catalog/items': CAT, '/api/player/inventory': INV, '/item-pictures/map.json': MAP, ...extra });

async function openInventory(get = GET(), opts = {}) {
  const ui = await boot({ get, post: {}, ...opts });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  await ui.settle();
  return ui;
}
const rowOf = (ui, scope, id) => [...ui.doc.querySelectorAll(`${scope} .rowcell`)].find((c) => c.title === id || c.title.startsWith(id + ' - '));
const srcOf = (c) => c.querySelector('img')?.getAttribute('src');
const isNeutral = (c) => {
  const slot = c.querySelector('.rowpic');
  return slot.classList.contains('rowpic-none') && !slot.classList.contains('rowpic-wait') && slot.getAttribute('aria-hidden') === 'true' && slot.children.length === 0 && slot.textContent === '' && !c.querySelector('img');
};

test('Character > Inventory: each item row shows the picture of its item; no picture is the neutral tile; a pale picture is on the dark plate', async () => {
  const ui = await openInventory();
  const iron = rowOf(ui, '#main table', 'IronBar');
  assert.equal(srcOf(iron), `/item-pictures/${PIC_IRON}.png`);
  const im = iron.querySelector('img');
  assert.equal(im.getAttribute('alt'), '', 'decoration: the name is the text beside it');
  assert.equal(im.getAttribute('width'), '36');
  assert.equal(im.getAttribute('loading'), 'lazy');
  assert.equal(iron.querySelector('.rowname').textContent, 'Iron Bar');
  assert.ok(!iron.querySelector('.rowpic').classList.contains('rowpic-dark'));
  assert.ok(rowOf(ui, '#main table', 'Glyph_Mod').querySelector('.rowpic').classList.contains('rowpic-dark'), 'a pale picture sits on the dark plate');
  assert.equal(srcOf(rowOf(ui, '#main table', 'Glyph_Mod')), `/item-pictures/${PIC_GLYPH}.png`);
  const plain = rowOf(ui, '#main table', 'NoPicture_1');
  assert.ok(isNeutral(plain), 'an item with no picture: the plain neutral tile');
  assert.equal(plain.querySelector('.rowname').textContent, 'Plain Thing');
  assert.match(plain.title, /^NoPicture_1 - Cold Protection 2\.5/, 'the id and cold tooltip is as it was');
  assert.ok(isNeutral(rowOf(ui, '#main table', 'NotInTheCatalog_9')), 'an item the catalog does not know: the neutral tile, its id as the name');
  assert.ok(!iron.querySelector('.rowpic').closest('#inv, .vpane'), 'the character inventory is not in the two tables the phone rule hides the slot in (it keeps its pictures)');
  assert.equal(ui.posted.length, 0, 'nothing is sent');
});

test('the controls of the rows are as they were: stack, grade and Delete', async () => {
  const ui = await openInventory();
  const tr = rowOf(ui, '#main table', 'IronBar').closest('tr');
  assert.equal(tr.querySelector('input[data-field="stack_size"]').value, '3');
  assert.equal(tr.querySelector('select[data-field="quality"]').value, '1');
  assert.ok(tr.querySelector('[data-act="delItem"]'), 'Delete is still there');
  assert.equal(tr.querySelector('input[data-field="stack_size"]').getAttribute('aria-label'), 'Stack of Iron Bar');
});

test('an item has the same picture in the inventory and in the Give item picker', async () => {
  const ui = await openInventory();
  const card = [...ui.doc.querySelectorAll('#gt-grid [data-ibpick]')].find((c) => c.dataset.ibpick === 'IronBar');
  assert.ok(card, 'the picker card');
  assert.equal(card.querySelector('img.ib-img').getAttribute('src'), srcOf(rowOf(ui, '#main table', 'IronBar')));
});

test('the table comes after the rows: the slots are filled in place, a number typed in a row stays, and the table is asked for once', async () => {
  let release;
  const gate = new Promise((r) => { release = r; });
  const ui = await openInventory(GET(), { pre: (w) => { const orig = w.fetch; w.fetch = (p, o) => (String(p).includes('/item-pictures/map.json') ? gate.then(() => orig(p, o)) : orig(p, o)); } });
  const waiting = [...ui.doc.querySelectorAll('#main table .rowpic.rowpic-wait')];
  assert.equal(waiting.length, INV.items.length, 'every slot is blank while the table has not come');
  assert.ok(waiting.every((s) => s.children.length === 0 && s.hasAttribute('data-picid')));
  const stack = ui.doc.querySelector('#main table input[data-field="stack_size"]');
  stack.value = '77';
  release(); await ui.settle(); await ui.settle();
  assert.equal(ui.doc.querySelector('#main table input[data-field="stack_size"]'), stack, 'the same box: the table was not drawn again');
  assert.equal(stack.value, '77', 'what was typed stays');
  assert.equal(ui.doc.querySelectorAll('#main table .rowpic-wait').length, 0, 'no blank slot is left');
  assert.equal(ui.doc.querySelectorAll('#main table [data-picid]').length, 0);
  assert.equal(srcOf(rowOf(ui, '#main table', 'IronBar')), `/item-pictures/${PIC_IRON}.png`);
  assert.ok(rowOf(ui, '#main table', 'Glyph_Mod').querySelector('.rowpic').classList.contains('rowpic-dark'));
  assert.ok(isNeutral(rowOf(ui, '#main table', 'NoPicture_1')));
  assert.equal(ui.fetched.filter((p) => p === '/item-pictures/map.json').length, 1);
});

test('with no item table every row shows the neutral tile and the page still works', async () => {
  const ui = await openInventory(GET({ '/item-pictures/map.json': { __fail: 'gone', __status: 404 } }));
  const cells = [...ui.doc.querySelectorAll('#main table .rowcell')];
  assert.equal(cells.length, INV.items.length);
  assert.ok(cells.every(isNeutral), 'every slot is the neutral tile, none is left blank');
  assert.equal(ui.doc.querySelectorAll('#main table img').length, 0);
  assert.equal(ui.fetched.filter((p) => p === '/item-pictures/map.json').length, 1);
});

test('hostile ids, ids that name inherited properties and table names that are not hashes never make a src outside the fixed list', async () => {
  const ui = await openInventory();
  for (const id of ['Badname_1', 'constructor']) {
    // 'constructor' is an own id of this table (index 0), so it has the picture of index 0; the inherited property of the table object is never looked up
    const c = rowOf(ui, '#main table', id);
    if (id === 'Badname_1') assert.ok(isNeutral(c), 'a table name that is not 12 hex digits is no picture');
    else assert.equal(srcOf(c), `/item-pictures/${PIC_IRON}.png`);
  }
  assert.equal(ui.doc.querySelector('#main img[src="x"]'), null, 'a hostile id is text');
  assert.ok([...ui.doc.querySelectorAll('#main table img')].every((im) => /^\/item-pictures\/[0-9a-f]{12}\.png$/.test(im.getAttribute('src'))), 'every src is a file of the fixed list');
  assert.ok(ui.doc.querySelector('#main table').textContent.includes(HOSTILE), 'the hostile name is shown as text');
});

test('a hostile table (dark list, ids and texture names of the wrong kind) is only ever no picture or the light plate', async () => {
  const bad = { ids: { IronBar: 'x', Glyph_Mod: -1, DolomiteRock: 99, NoPicture_1: null }, textures: { [PIC_IRON]: 0 }, dark: 'yes' };
  const ui = await openInventory(GET({ '/item-pictures/map.json': bad }));
  for (const id of ['IronBar', 'Glyph_Mod', 'NoPicture_1']) assert.ok(isNeutral(rowOf(ui, '#main table', id)), id);
  assert.equal(ui.doc.querySelectorAll('#main table img').length, 0);
});

test('a base container (Bases > Inventory > Open) shows the pictures too', async () => {
  const stack = (id, tpl) => ({ id, inventory_id: 1, template_id: tpl, position_index: id, quality_level: 0, stack_size: 5 });
  const box = { actor_id: 1, base_id: 7, building_type: 'GenericContainer_Placeable', group: 'storage', inventory_id: 1, items: 3, max_item_count: 20, name: 'Chest', type: 'Chest' };
  const get = {
    '/api/bases/list': [{ base_id: 7, name: 'Base 7', base_type: 'Advanced Sub-Fief', owner: 'Owner', map: 'HaggaBasin', generators: 0, pieces: 3, placeables: 2, x: 0, y: 0, z: 0 }],
    '/api/bases/inventory': { containers: [box], groups: [{ count: 1, id: 'storage', label: 'Storage' }] },
    '/api/bases/storage/items': [stack(11, 'IronBar'), stack(12, 'Glyph_Mod'), stack(13, 'NoPicture_1')],
    '/api/catalog/items': CAT, '/item-pictures/map.json': MAP,
  };
  const ui = await boot({ get, post: {} });
  for (const s of ['[data-tab="player"]', '[data-sub="player:bases"]', '[data-bstab="inventory"]', '[data-act="openInv"]']) { ui.click(s); await ui.settle(); }
  await ui.settle();
  assert.ok(ui.doc.querySelector('#inv [data-act="delItem"]'), 'the container is open');
  assert.equal(srcOf(rowOf(ui, '#inv', 'IronBar')), `/item-pictures/${PIC_IRON}.png`);
  assert.ok(rowOf(ui, '#inv', 'Glyph_Mod').querySelector('.rowpic').classList.contains('rowpic-dark'));
  assert.ok(isNeutral(rowOf(ui, '#inv', 'NoPicture_1')));
  assert.equal(ui.posted.length, 0);
});

test('a vehicle\'s cargo hold shows the pictures too', async () => {
  const it = (id, tpl, pos) => ({ id: 9000 + id, template_id: tpl, stack_size: 500, quality_level: 0, position_index: pos });
  const cargo = { inventory_id: 81, slots: 35, volume: 3500, used: 3, volumeUsed: 700, volumeUnknown: 0, noHold: false, items: [it(1, 'DolomiteRock', 0), it(2, 'IronBar', 1), it(3, 'NoPicture_1', 2)] };
  const veh = { vehicles: [{ id: 41, name: 'BP_Buggy_CHOAM', type: 'Buggy', map: 'HaggaBasin', condition: 60, fuel: 10, x: 1, y: 2, components: [], cargo }], hidden: 0, recovered: [], backups: [] };
  const get = { '/api/vehicles': veh, '/api/vehicles/fuel': { total: 1, notFull: 0, unknown: 0, noFuelRecord: 0 }, '/api/catalog/items': CAT, '/item-pictures/map.json': MAP };
  const ui = await boot({ get, post: {} });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  ui.click('[data-vhopen="41"]'); await ui.settle();
  await ui.settle();
  const pane = '#cargoroom';
  const hold = ui.doc.querySelector(pane).closest('.vpane');
  const cell = (id) => [...hold.querySelectorAll('.rowcell')].find((c) => c.title === id);
  assert.equal(srcOf(cell('DolomiteRock')), `/item-pictures/${PIC_ROCK}.png`);
  assert.equal(srcOf(cell('IronBar')), `/item-pictures/${PIC_IRON}.png`);
  assert.ok(isNeutral(cell('NoPicture_1')));
  assert.ok(hold.querySelector('input[data-field="stack_size"]'), 'the quantity boxes are still there');
  assert.equal(ui.posted.length, 0);
});

test('the slot of an inventory row is the same size with a picture and without (the names stay in line), and the neutral tile is visible (CSS)', async () => {
  const { readFileSync } = await import('node:fs');
  const css = readFileSync(new URL('../internal/web/static/app.css', import.meta.url), 'utf8');
  const slot = /\.rowpic\{([^}]*)\}/.exec(css)?.[1] ?? '';
  assert.match(slot, /width:40px/); assert.match(slot, /height:40px/);
  assert.ok(!/visibility\s*:\s*hidden|display\s*:\s*none/.test(/\.rowpic\.rowpic-none\{([^}]*)\}/.exec(css)?.[1] ?? ''), 'the neutral tile is not hidden');
});

test('on a phone (480 px and narrower) the base container and the vehicle cargo hold drop the row pictures so Delete and Grade stay on screen; the character inventory and the other lists keep them (CSS)', async () => {
  const { readFileSync } = await import('node:fs');
  const css = readFileSync(new URL('../internal/web/static/app.css', import.meta.url), 'utf8');
  const m = /@media \(max-width:480px\)\{(#inv \.rowpic,\.vpane \.rowpic)\{([^}]*)\}\}/.exec(css);
  assert.ok(m, 'a narrow-screen rule for the picture slot of the two tables that fitted before');
  assert.match(m[2], /^display:none$/);
  // the rule is only for those two tables: nothing narrower than these two selectors hides the slot in general
  assert.ok(!/@media \(max-width:480px\)\{\.rowpic[,{]/.test(css), 'the slot is not hidden everywhere');
});
