// #1390: ONE give-item picker wherever an item is added. Player > Inventory Give item is the reference (the browser: category, filter, grid/list, pictures, the chosen item, then the Selected item box);
// the Bases inventory Add item, the Vehicles cargo hold Add item, the care package's Add an item and the cargo hold of Create a vehicle draw the same component and send the same requests as before.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const APP = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.js'), 'utf8');
const CSS = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8');
const ITEMS = [
  { id: 'MelangeSpice', name: 'Spice Melange', category: 'resources' },
  { id: 'Literjon', name: 'Literjon', category: 'tools' },
  { id: 'DolomiteRock', name: 'Carbon Ore', category: 'resources' },
];
const posts = (ui, p) => ui.posted.filter((x) => x.path === p);
const q = (ui, sel) => ui.doc.querySelector(sel);
const set = (ui, sel, v) => { const el = q(ui, sel); assert.ok(el, sel); el.value = v; return el; };
const pick = async (ui, id, item) => { ui.click(`#${id}-grid [data-ibpick="${item}"]`); await ui.settle(); };

// What every place has in common: the browser (labelled category and filter, a status line for the count, a live region for the chosen item, cards) directly above the row that holds the Selected item box
// and the caller's own controls. Nothing is left of the bare text box with the drop-down.
function sharedParts(ui, id, controls) {
  const box = q(ui, `.ibrowser[data-ib="${id}"]`), row = q(ui, `[data-gpick="${id}"]`);
  assert.ok(box, `${id}: the browser is drawn`);
  assert.ok(row, `${id}: the row of the picker is drawn`);
  assert.equal(box.nextElementSibling, row, `${id}: the row follows the browser`);
  assert.ok(box.querySelector(`#${id}-cat`).closest('label').textContent.includes('Category'), `${id}: labelled category`);
  assert.ok(box.querySelector(`#${id}-q`).closest('label').textContent.includes('Filter'), `${id}: labelled filter`);
  assert.equal(box.querySelector(`#${id}-count`).getAttribute('role'), 'status', `${id}: the count is a status line`);
  assert.equal(box.querySelector(`#${id}-sel`).getAttribute('aria-live'), 'polite', `${id}: the chosen item is a live region`);
  assert.ok(box.querySelectorAll(`#${id}-grid [data-ibpick]`).length >= 3, `${id}: a card for each item`);
  const input = row.querySelector(`#${id}`);
  assert.ok(input, `${id}: the Selected item box is in the row`);
  assert.equal(input.closest('label').textContent.trim(), 'Selected item', `${id}: the box has a visible label`);
  for (const c of controls) assert.ok(row.querySelector(c), `${id}: ${c} is in the row`);
  // the old picker: a box with a list of its own on its own, with no browser above it
  for (const dl of ui.doc.querySelectorAll('#main datalist')) {
    const r = dl.closest('[data-gpick]');
    assert.ok(r && r.previousElementSibling && r.previousElementSibling.classList.contains('ibrowser'), `a drop-down list (${dl.id}) belongs to a picker with its browser`);
  }
}

test('Give item (the reference): the shared picker, and a pick then Give Item sends the request it always sent', async () => {
  const ui = await boot({ get: { '/api/catalog/items': ITEMS }, post: { '/api/player/give': { ok: true, requested: 2, given: 2, reason: '', limit: '' } } });
  ui.click('[data-tab="player"]'); await ui.settle(); ui.click('[data-sub="char:inventory"]'); await ui.settle();
  sharedParts(ui, 'gt', ['#gq', '#gg', '[data-act="give"]', '[data-act="queueAdd"]']);
  await pick(ui, 'gt', 'MelangeSpice');
  assert.equal(q(ui, '#gt').value, 'Spice Melange');
  assert.equal(q(ui, '#gt-grid [data-ibpick="MelangeSpice"]').getAttribute('aria-pressed'), 'true');
  set(ui, '#gq', '2');
  ui.click('[data-act="give"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/player/give').map((p) => p.body), [{ template_id: 'MelangeSpice', quantity: 2, quality: 0 }]);
});

test('Bases > Inventory > Add item: the shared picker; a pick then Add item posts the same body as before', async () => {
  const stack = { id: 11, inventory_id: 1, template_id: 'Literjon', position_index: 1, quality_level: 0, stack_size: 1 };
  const ui = await boot({
    get: {
      '/api/bases/list': [{ base_id: 7, name: 'Base 7', base_type: 'Advanced Sub-Fief', owner: 'Owner', map: 'HaggaBasin', generators: 0, pieces: 3, placeables: 2, x: 0, y: 0, z: 0 }],
      '/api/bases/inventory': { containers: [{ actor_id: 1, base_id: 7, building_type: 'GenericContainer_Placeable', group: 'storage', inventory_id: 1, items: 1, max_item_count: 20, name: 'Chest', type: 'Chest' }], groups: [{ count: 1, id: 'storage', label: 'Storage' }] },
      '/api/bases/storage/items': [stack], '/api/catalog/items': ITEMS,
    },
    post: { '/api/bases/give': { ok: true, given: 3, requested: 3 } },
  });
  for (const s of ['[data-tab="player"]', '[data-sub="player:bases"]', '[data-bstab="inventory"]', '[data-act="openInv"]']) { ui.click(s); await ui.settle(); }
  sharedParts(ui, 'bt', ['#bq', '[data-act="giveInv"]']);
  assert.ok(q(ui, '#inv .ibrowser'), 'the picker is inside the opened container');
  await pick(ui, 'bt', 'MelangeSpice');
  assert.equal(q(ui, '#bt-grid [data-ibpick="MelangeSpice"]').getAttribute('aria-pressed'), 'true', 'the chosen card is marked');
  assert.ok(q(ui, '#bt-sel').textContent.includes('Spice Melange'), 'the chosen item is told');
  set(ui, '#bq', '3');
  ui.click('[data-act="giveInv"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/bases/give').map((p) => p.body), [{ inventory_id: 1, template_id: 'MelangeSpice', quantity: 3 }]);
  assert.ok(q(ui, '#inv .ibrowser[data-ib="bt"]'), 'the container stays open with the picker');
});

test('Vehicles > Cargo hold > Add item: the shared picker; a pick then Add item posts the same body as before', async () => {
  const cargo = { inventory_id: 81, slots: 35, volume: 3500, used: 1, volumeUsed: 70, volumeUnknown: 0, noHold: false, items: [{ id: 9001, template_id: 'DolomiteRock', stack_size: 500, quality_level: 0, position_index: 0 }] };
  const vehicles = { vehicles: [{ id: 41, name: 'BP_Buggy_CHOAM', type: 'Buggy', map: 'HaggaBasin', condition: 60, fuel: 10, x: 1, y: 2, components: [], cargo }], hidden: 0, recovered: [], backups: [] };
  const ui = await boot({
    get: { '/api/vehicles': vehicles, '/api/vehicles/fuel': { total: 1, notFull: 0, unknown: 0, noFuelRecord: 0 }, '/api/catalog/items': ITEMS },
    post: { '/api/bases/give': { ok: true, requested: 4, given: 4, reason: '', limit: '', volumeChecked: true, volumeNote: '' } },
  });
  ui.click('[data-tab="player"]'); await ui.settle(); ui.click('[data-sub="player:vehicles"]'); await ui.settle(); ui.click('[data-vhopen="41"]'); await ui.settle();
  sharedParts(ui, 'bt', ['#bq', '[data-act="giveCargo"]']);
  await pick(ui, 'bt', 'Literjon');
  set(ui, '#bq', '4');
  ui.click('[data-act="giveCargo"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/bases/give').map((p) => p.body), [{ inventory_id: 81, template_id: 'Literjon', quantity: 4 }]);
});

test('Care package > New kit > Add an item: the shared picker; a pick then Add to kit then Save kit sends the same kit as before', async () => {
  const LIMITS = { kits: 20, items: 50, name: 60, quantity: 1000000, xp: 100000000, skillPoints: 100000, fileBytes: 65536 };
  const kits = { kits: [], limits: LIMITS, problem: '' };
  const ui = await boot({ get: { '/api/kits': kits, '/api/catalog/items': ITEMS }, post: { '/api/kits/save': { ok: true, saved: 'K', ...kits } } });
  ui.click('[data-tab="player"]'); await ui.settle(); ui.click('[data-sub="char:carepackage"]'); await ui.settle();
  ui.click('[data-act="kitNew"]'); await ui.settle();
  sharedParts(ui, 'kitItem', ['#kitQty', '#kitGrade', '[data-act="kitAddLine"]']);
  assert.ok(q(ui, '#kitAug'), 'the augment row of the care package stays under the picker');
  set(ui, '#kitName', 'K');
  await pick(ui, 'kitItem', 'MelangeSpice');
  set(ui, '#kitQty', '7');
  ui.click('[data-act="kitAddLine"]'); await ui.settle();
  ui.click('[data-act="kitSave"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/kits/save').map((p) => p.body), [{ was: '', kit: { name: 'K', xp: 0, skillPoints: 0, items: [{ item: 'MelangeSpice', quantity: 7, grade: 0 }] } }]);
});

test('Create a vehicle > Items for the cargo hold: the shared picker; a pick then Add then Preview sends the same items as before', async () => {
  const mod = (id, name, o = {}) => ({ id, name, grade: 6, unique: false, cargoSlots: 0, cargoVolume: 0, weapon: false, ...o });
  const SLOTS = [
    { slot: 'Chassis', mandatory: true, modules: [mod('BuggyChassis_6', 'Buggy Chassis Mk6')] },
    { slot: 'UtilitySlot1', mandatory: false, modules: [mod('BuggyBoost_6', 'Buggy Booster Mk6'), mod('BuggyInventory_6', 'Buggy Storage Mk6', { cargoSlots: 20, cargoVolume: 3000 })] },
  ];
  const T6 = { name: 'T6_Combat', tier: 6, modules: { Chassis: 'BuggyChassis_6', UtilitySlot1: 'BuggyInventory_6' }, maxHealth: 650, fuel: 300, cargoSlots: 35, cargoVolume: 3500 };
  const CATALOG = { build: '1.5.15.0', classes: [{ key: 'Buggy', label: 'Buggy', slots: SLOTS, templates: [T6] }] };
  const ui = await boot({
    get: { '/api/vehicles': { vehicles: [], hidden: 0, recovered: [], backups: [] }, '/api/vehicles/fuel': { total: 0, notFull: 0, unknown: 0, noFuelRecord: 0 }, '/api/vehicles/catalog': CATALOG, '/api/catalog/items': ITEMS },
    post: { '/api/vehicles/spawn-preview': { ok: true, id: 1, class: 'Buggy', label: 'Buggy', template: 'T6_Combat', tier: 6, build: '1.5.15.0', complete: true, changed: [], notes: [], dryRun: true, derived: {}, counts: {}, requested: 10, given: 10, notGiven: [], rows: { vehicle_modules: [] } } },
  });
  ui.click('[data-tab="player"]'); await ui.settle(); ui.click('[data-sub="player:vehicles"]'); await ui.settle();
  ui.click('[data-act="vcOpen"]'); await ui.settle();
  sharedParts(ui, 'vcItem', ['#vcQty', '[data-act="vcAddItem"]']);
  await pick(ui, 'vcItem', 'MelangeSpice');
  set(ui, '#vcQty', '10');
  ui.click('[data-act="vcAddItem"]'); await ui.settle();
  assert.equal(q(ui, '#vcItem').value, '', 'the box is empty for the next item');
  ui.click('[data-act="vcPreview"]'); await ui.settle();
  const body = posts(ui, '/api/vehicles/spawn-preview').map((p) => p.body);
  assert.equal(body.length, 1);
  assert.deepEqual(body[0].items, [{ template_id: 'MelangeSpice', quantity: 10 }]);
});

test('the old picker is gone: no function, no call, and nothing in the style sheet is left of it', () => {
  assert.ok(!/\bitemPicker\b/.test(APP), 'itemPicker is not in app.js');
  assert.equal((APP.match(/<datalist id="\$\{inputId\}-dl"/g) || []).length, 1, 'one drop-down of names, inside the shared picker');
  assert.equal((APP.match(/\bgivePicker\(/g) || []).length, 6, 'the definition and the five places that add an item');
  for (const id of ['gt', 'kitItem', 'vcItem', 'bt']) assert.ok(new RegExp(`givePicker\\('${id}'`).test(APP), id);
  assert.ok(!/inputId === 'gt'/.test(APP), 'the wording of an item that is needed no longer depends on the caller');
  assert.ok(/input\.pick-wide\{/.test(CSS) && /class="pick-wide"/.test(APP), 'the width rule is still used by the shared box');
});
