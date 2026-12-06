// Bases > Inventory "Slots used" and Bases > Power "Holds" (#1558): a number the data lacks is left out, never written as "undefined", "null" or "NaN" and never as an invented 0.
// A number that is present is written exactly as before.
import test from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const BASE7 = [{ base_id: 7, name: 'Base', base_type: 'Advanced Sub-Fief', owner: 'Owner', map: 'HaggaBasin', generators: 0, pieces: 0, placeables: 0, x: 0, y: 0, z: 0 }];
const GROUPS = [{ count: 6, id: 'storage', label: 'Storage' }, { count: 0, id: 'refining', label: 'Refining' }, { count: 0, id: 'crafting', label: 'Crafting' }, { count: 0, id: 'other', label: 'Other' }];
const box = (inventory_id, name, items, cap) => {
  const r = { actor_id: inventory_id, base_id: 7, building_type: 'GenericContainer_Placeable', group: 'storage', inventory_id, items, name, type: 'Chest' };
  if (cap !== 'absent') r.max_item_count = cap;
  return r;
};
const gen = (name, queued, extra = {}) => {
  const r = { name, devices: 1, capacity: 0, empty: 0, ...extra };
  if (queued !== 'absent') r.queued = queued;
  return r;
};
const bad = /undefined|null|NaN/;

async function open(get, tab) {
  const ui = await boot({ get: { '/api/bases/list': BASE7, ...get } });
  for (const s of ['[data-tab="player"]', '[data-sub="player:bases"]', `[data-bstab="${tab}"]`]) { ui.click(s); await ui.settle(); }
  return ui;
}
// The text of each cell of a table's body, row by row, for the column with this heading.
function column(ui, heading) {
  const table = [...ui.doc.querySelectorAll('#main table')].find((t) => [...t.querySelectorAll('th')].some((h) => h.textContent.trim() === heading));
  assert.ok(table, 'a table with the column ' + heading);
  const at = [...table.querySelectorAll('th')].findIndex((h) => h.textContent.trim() === heading);
  return [...table.querySelectorAll('tbody tr')].map((tr) => tr.children[at].textContent.trim());
}

test('Inventory, Slots used: a capacity the data lacks is left out of the sentence; a capacity that is there reads as before', async () => {
  const containers = [box(1, 'Present', 3, 20), box(2, 'Zero', 3, 0), box(3, 'No capacity', 4, 'absent'), box(4, 'Cap none', 5, null), box(5, 'Empty', 0, 'absent'), box(6, 'Full', 20, 20)];
  const ui = await open({ '/api/bases/inventory': { containers, groups: GROUPS } }, 'inventory');
  const cells = column(ui, 'Slots used');
  assert.deepEqual(cells, ['3 of 20', '3 of 0', '4', '5', '0', '20 of 20']);
  for (const c of cells) assert.ok(!bad.test(c), 'no undefined, null or NaN in: ' + c);
  assert.ok(!bad.test(ui.doc.querySelector('#main').textContent), 'no undefined, null or NaN anywhere on the tab');
  ui.dom.window.close();
});

test('Power, Holds: an amount the data lacks is a dash, never NaN and never 0; a real 0 and the amounts that are there read as before', async () => {
  const types = [gen('Present', 1234, { capacity: 2000 }), gen('Zero', 0), gen('No amount', 'absent'), gen('Amt none', null), gen('Small', 5, { capacity: 10 }), gen('No amount, fuel', 'absent', { fuel: 'Fuel' })];
  const ui = await open({ '/api/bases/power': { types } }, 'power');
  const holds = column(ui, 'Holds');
  assert.deepEqual(holds, [(1234).toLocaleString(), '0', '-', '-', '5', '-']);
  for (const c of holds) assert.ok(!bad.test(c), 'no undefined, null or NaN in: ' + c);
  assert.notEqual(holds[2], '0', 'a missing amount is not shown as 0');
  assert.notEqual(holds[3], '0', 'a null amount is not shown as 0');
  assert.deepEqual(column(ui, 'Full'), [(2000).toLocaleString(), '-', '-', '-', '10', '-'], 'the neighbouring column is untouched');
  assert.ok(!bad.test(ui.doc.querySelector('#main').textContent), 'no undefined, null or NaN anywhere on the tab');
  ui.dom.window.close();
});

test('Power, Holds: an amount that is there keeps the fuel name after it', async () => {
  const types = [gen('Fuel generator', 40, { fuel: 'Fuel' })];
  const ui = await open({ '/api/bases/power': { types } }, 'power');
  assert.deepEqual(column(ui, 'Holds'), ['40 Fuel']);
  ui.dom.window.close();
});
