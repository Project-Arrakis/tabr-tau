// #1390: ONE give-item picker wherever an item is added. Player > Inventory Give item is the reference (the browser: category, filter, grid/list, pictures, the chosen item, then the Selected item box);
// the Bases inventory Add item, the Vehicles cargo hold Add item, the care package's Add item and the cargo hold of Create a vehicle draw the same component and send the same requests as before.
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
const HOSTILE = '<img src=x onerror=alert(1)>';
const ITEMS = [
  { id: 'MelangeSpice', name: 'Spice Melange', category: 'resources' }, // the name is not the id: a body that sent the name would fail
  { id: 'Literjon', name: 'Literjon', category: 'tools' },
  { id: 'DolomiteRock', name: 'Carbon Ore', category: 'resources' },
];
const WITH_HOSTILE = ITEMS.concat([{ id: 'Hostile_1', name: HOSTILE, category: '<b>bold</b>', source: '"quoted"' }]);
const posts = (ui, p) => ui.posted.filter((x) => x.path === p);
const q = (ui, sel) => ui.doc.querySelector(sel);
const set = (ui, sel, v) => { const el = q(ui, sel); assert.ok(el, sel); el.value = v; return el; };
const fire = (ui, el, type) => el.dispatchEvent(new ui.w.Event(type, { bubbles: true }));
const pick = async (ui, id, item) => { ui.click(`#${id}-grid [data-ibpick="${item}"]`); await ui.settle(); };
const tab = (ui, s) => { ui.click(s); return ui.settle(); };

// ---- the five places, each opened on its own page over a catalog
const LIMITS = { kits: 20, items: 50, name: 60, quantity: 1000000, xp: 100000000, skillPoints: 100000, fileBytes: 65536 };
const cargoOf = (inv) => ({ inventory_id: inv, slots: 35, volume: 3500, used: 1, volumeUsed: 70, volumeUnknown: 0, noHold: false, items: [{ id: 9000 + inv, template_id: 'DolomiteRock', stack_size: 500, quality_level: 0, position_index: 0 }] });
const veh = (id, inv) => ({ id, name: 'BP_Buggy_CHOAM', type: 'Buggy', map: 'HaggaBasin', condition: 60, fuel: 10, x: 1, y: 2, components: [], cargo: cargoOf(inv) });
const mod = (id, name, o = {}) => ({ id, name, grade: 6, unique: false, cargoSlots: 0, cargoVolume: 0, weapon: false, ...o });
const VC_SLOTS = [
  { slot: 'Chassis', mandatory: true, modules: [mod('BuggyChassis_6', 'Buggy Chassis Mk6')] },
  { slot: 'UtilitySlot1', mandatory: false, modules: [mod('BuggyBoost_6', 'Buggy Booster Mk6'), mod('BuggyInventory_6', 'Buggy Storage Mk6', { cargoSlots: 20, cargoVolume: 3000 }), mod('BuggyInventory_Unique_Capacity_6', 'Bigger Buggy Boot', { cargoSlots: 30, cargoVolume: 4000, unique: true })] },
];
const T6 = { name: 'T6_Combat', tier: 6, modules: { Chassis: 'BuggyChassis_6', UtilitySlot1: 'BuggyInventory_6' }, maxHealth: 650, fuel: 300, cargoSlots: 35, cargoVolume: 3500 };
const VC_CATALOG = { build: '1.5.15.0', classes: [{ key: 'Buggy', label: 'Buggy', slots: VC_SLOTS, templates: [T6] }] };
const PREVIEW = { ok: true, id: 1, class: 'Buggy', label: 'Buggy', template: 'T6_Combat', tier: 6, build: '1.5.15.0', complete: true, changed: [], notes: [], dryRun: true,
  derived: { maxHealth: 650, critical: 150, fuel: 300, fuelCapacity: 300, cargoSlots: 35, cargoVolume: 3500 }, counts: {}, requested: 0, given: 0, notGiven: [],
  rows: { vehicle_modules: [{ slot: 'Chassis', template_id: 'BuggyChassis_6', name: 'Buggy Chassis Mk6', durability: 1 }, { slot: 'UtilitySlot1', template_id: 'BuggyInventory_6', name: 'Buggy Storage Mk6', durability: 1 }] } };
const vehGet = (items, vehicles) => ({ '/api/vehicles': { vehicles, hidden: 0, recovered: [], backups: [] }, '/api/vehicles/fuel': { total: vehicles.length, notFull: 0, unknown: 0, noFuelRecord: 0 }, '/api/vehicles/catalog': VC_CATALOG, '/api/catalog/items': items });
const baseGet = (items) => ({
  '/api/bases/list': [{ base_id: 7, name: 'Base 7', base_type: 'Advanced Sub-Fief', owner: 'Owner', map: 'HaggaBasin', generators: 0, pieces: 3, placeables: 2, x: 0, y: 0, z: 0 }],
  '/api/bases/inventory': { containers: [1, 2].map((n) => ({ actor_id: n, base_id: 7, building_type: 'GenericContainer_Placeable', group: 'storage', inventory_id: n, items: 1, max_item_count: 20, name: 'Chest ' + n, type: 'Chest' })), groups: [{ count: 2, id: 'storage', label: 'Storage' }] },
  '/api/bases/storage/items': [{ id: 11, inventory_id: 1, template_id: 'Literjon', position_index: 1, quality_level: 0, stack_size: 1 }], '/api/catalog/items': items,
});
const PLACES = {
  give: { id: 'gt', label: 'Give item', controls: ['#gq', '#gg', '[data-act="give"]', '[data-act="queueAdd"]'], async open(items = ITEMS, post = {}) {
    const ui = await boot({ get: { '/api/catalog/items': items, '/api/player/inventory': { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] } }, post: { '/api/player/give': { ok: true, requested: 2, given: 2, reason: '', limit: '' }, ...post } });
    await tab(ui, '[data-tab="player"]'); await tab(ui, '[data-sub="char:inventory"]'); return ui;
  } },
  base: { id: 'bt', label: 'Add item to container', controls: ['#bq', '[data-act="giveInv"]'], async open(items = ITEMS, post = {}) {
    const ui = await boot({ get: baseGet(items), post: { '/api/bases/give': { ok: true, given: 3, requested: 3 }, ...post } });
    for (const s of ['[data-tab="player"]', '[data-sub="player:bases"]', '[data-bstab="inventory"]', '[data-act="openInv"]']) await tab(ui, s);
    return ui;
  } },
  cargo: { id: 'bt', label: 'Add item to cargo hold', controls: ['#bq', '[data-act="giveCargo"]'], async open(items = ITEMS, post = {}) {
    const ui = await boot({ get: vehGet(items, [veh(41, 81)]), post: { '/api/bases/give': { ok: true, requested: 4, given: 4, reason: '', limit: '', volumeChecked: true, volumeNote: '' }, ...post } });
    await tab(ui, '[data-tab="player"]'); await tab(ui, '[data-sub="player:vehicles"]'); await tab(ui, '[data-vhopen="41"]'); return ui;
  } },
  kit: { id: 'kitItem', label: 'Add item to kit', controls: ['#kitQty', '#kitGrade', '[data-act="kitAddLine"]'], async open(items = ITEMS, post = {}) {
    const kits = { kits: [], limits: LIMITS, problem: '' };
    const ui = await boot({ get: { '/api/kits': kits, '/api/catalog/items': items }, post: { '/api/kits/save': { ok: true, saved: 'K', ...kits }, ...post } });
    await tab(ui, '[data-tab="player"]'); await tab(ui, '[data-sub="char:carepackage"]'); await tab(ui, '[data-act="kitNew"]'); return ui;
  } },
  create: { id: 'vcItem', label: 'Items for the new vehicle', controls: ['#vcQty', '[data-act="vcAddItem"]'], async open(items = ITEMS, post = {}) {
    const ui = await boot({ get: vehGet(items, []), post: { '/api/vehicles/spawn-preview': PREVIEW, ...post } });
    await tab(ui, '[data-tab="player"]'); await tab(ui, '[data-sub="player:vehicles"]'); await tab(ui, '[data-act="vcOpen"]'); return ui;
  } },
};

// What every place has in common: a group of its own name that holds the browser (labelled category and filter, a status line for the count, a live region for the chosen item, cards) and, directly under it,
// the row with the Selected item box and the caller's own controls. Nothing is left of the bare text box with the drop-down.
function sharedParts(ui, place) {
  const id = place.id, group = q(ui, `[data-gpick="${id}"]`);
  assert.ok(group, `${id}: the picker is drawn`);
  assert.equal(group.getAttribute('role'), 'group');
  assert.equal(group.getAttribute('aria-label'), place.label, `${id}: the group has its own name`);
  const box = group.querySelector(`.ibrowser[data-ib="${id}"]`), row = group.querySelector('.ib-give');
  assert.ok(box, `${id}: the browser is drawn`);
  assert.equal(box.nextElementSibling, row, `${id}: the row follows the browser`);
  assert.ok(box.querySelector(`#${id}-cat`).closest('label').textContent.includes('Category'), `${id}: labelled category`);
  assert.ok(box.querySelector(`#${id}-q`).closest('label').textContent.includes('Filter'), `${id}: labelled filter`);
  assert.equal(box.querySelector(`#${id}-count`).getAttribute('role'), 'status', `${id}: the count is a status line`);
  assert.equal(box.querySelector(`#${id}-sel`).getAttribute('aria-live'), 'polite', `${id}: the chosen item is a live region`);
  assert.ok(box.querySelectorAll(`#${id}-grid [data-ibpick]`).length >= 3, `${id}: a card for each item`);
  const input = row.querySelector(`#${id}`);
  assert.ok(input, `${id}: the Selected item box is in the row`);
  assert.equal(input.closest('label').textContent.trim(), 'Selected item', `${id}: the box has a visible label`);
  for (const c of place.controls) assert.ok(row.querySelector(c), `${id}: ${c} is in the row`);
  const qty = row.querySelector('input[type="number"]');
  assert.ok(qty.closest('label').textContent.trim().startsWith('Quantity'), `${id}: the quantity is called Quantity`);
  assert.ok(qty.classList.contains('w90'), `${id}: the quantity box has the one width class`);
  // the old picker: a box with a list of its own on its own, with no browser above it
  for (const dl of ui.doc.querySelectorAll('#main datalist')) {
    const g = dl.closest('[data-gpick]');
    assert.ok(g && g.querySelector('.ibrowser'), `a drop-down list (${dl.id}) belongs to a picker with its browser`);
  }
}

for (const [name, place] of Object.entries(PLACES)) {
  test(`${name}: the shared picker is drawn, and a pick marks its card and names the item in the live region`, async () => {
    const ui = await place.open();
    sharedParts(ui, place);
    await pick(ui, place.id, 'MelangeSpice');
    assert.equal(q(ui, `#${place.id}`).value, 'Spice Melange');
    assert.equal(q(ui, `#${place.id}-grid [data-ibpick="MelangeSpice"]`).getAttribute('aria-pressed'), 'true');
    assert.ok(q(ui, `#${place.id}-sel`).textContent.includes('Spice Melange'));
  });
  test(`${name}: names and ids with markup are text, never elements`, async () => {
    const ui = await place.open(WITH_HOSTILE);
    const card = q(ui, `#${place.id}-grid [data-ibpick="Hostile_1"]`);
    assert.ok(card, 'the hostile item has a card');
    assert.equal(card.querySelector('.ib-name').textContent, HOSTILE);
    await pick(ui, place.id, 'Hostile_1');
    assert.equal(q(ui, `#${place.id}-sel .ib-name`).textContent, HOSTILE);
    assert.equal(q(ui, '#main img:not(.ib-img)'), null, 'no image came out of a name');
    assert.equal(q(ui, '#main [onerror]'), null);
    assert.ok(![...ui.doc.querySelectorAll('#main b')].some((b) => b.textContent === 'bold'), 'no element came out of a category');
    assert.equal(ui.doc.querySelectorAll('#main [data-ibpick="Hostile_1"]').length, 1);
  });
}

test('Give item (the reference): a pick then Give item sends the request it always sent, with the id and not the name', async () => {
  const ui = await PLACES.give.open();
  await pick(ui, 'gt', 'MelangeSpice');
  set(ui, '#gq', '2');
  ui.click('[data-act="give"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/player/give').map((p) => p.body), [{ template_id: 'MelangeSpice', quantity: 2, quality: 0 }]);
  assert.equal(q(ui, '[data-act="give"]').textContent, 'Give item');
  assert.equal(q(ui, '[data-act="queueAdd"]').textContent, 'Add item');
});

test('Bases > Inventory > Add item: a pick then Add item posts the same body as before, with the id', async () => {
  const ui = await PLACES.base.open();
  assert.ok(q(ui, '#inv .ibrowser'), 'the picker is inside the opened container');
  await pick(ui, 'bt', 'MelangeSpice');
  set(ui, '#bq', '3');
  ui.click('[data-act="giveInv"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/bases/give').map((p) => p.body), [{ inventory_id: 1, template_id: 'MelangeSpice', quantity: 3 }]);
  assert.ok(q(ui, '#inv .ibrowser[data-ib="bt"]'), 'the container stays open with the picker');
  assert.equal(q(ui, '#bt').value, '', 'the box is empty again');
});

test('Vehicles > Cargo hold > Add item: a pick then Add item posts the same body as before, with the id', async () => {
  const ui = await PLACES.cargo.open();
  await pick(ui, 'bt', 'MelangeSpice');
  set(ui, '#bq', '4');
  ui.click('[data-act="giveCargo"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/bases/give').map((p) => p.body), [{ inventory_id: 81, template_id: 'MelangeSpice', quantity: 4 }]);
});

test('Care package > New kit > Add item: a pick then Add to kit then Save kit sends the same kit; the box is empty and has the focus for the next item', async () => {
  const ui = await PLACES.kit.open();
  assert.ok(q(ui, '#kitAug'), 'the augment row of the care package stays under the picker');
  set(ui, '#kitName', 'K');
  await pick(ui, 'kitItem', 'MelangeSpice');
  set(ui, '#kitQty', '7');
  ui.click('[data-act="kitAddLine"]'); await ui.settle();
  assert.equal(q(ui, '#kitItem').value, '', 'the box is empty after Add to kit');
  assert.equal(ui.doc.activeElement, q(ui, '#kitItem'), 'the focus is on the box');
  ui.click('[data-act="kitSave"]'); await ui.settle();
  assert.deepEqual(posts(ui, '/api/kits/save').map((p) => p.body), [{ was: '', kit: { name: 'K', xp: 0, skillPoints: 0, items: [{ item: 'MelangeSpice', quantity: 7, grade: 0 }] } }]);
});

test('Care package: a kit at its item limit says why Add to kit is off, in a title, a line and the description of the button', async () => {
  const items = Array.from({ length: 3 }, (_, i) => ({ item: 'MelangeSpice', quantity: i + 1 }));
  const kits = { kits: [{ name: 'Full', items, xp: 0, skillPoints: 0, problem: '' }], limits: { ...LIMITS, items: 3 }, problem: '' };
  const ui = await boot({ get: { '/api/kits': kits, '/api/catalog/items': ITEMS } });
  await tab(ui, '[data-tab="player"]'); await tab(ui, '[data-sub="char:carepackage"]'); await tab(ui, '[data-act="kitEdit"]');
  const b = q(ui, '[data-act="kitAddLine"]');
  assert.equal(b.disabled, true);
  assert.equal(b.title, 'This kit holds the most items (3)');
  assert.equal(q(ui, '#kititemsfull').textContent, 'This kit holds the most items (3).');
  assert.equal(b.getAttribute('aria-describedby'), 'kititemsfull');
});

test('Create a vehicle > Add to cargo: a pick then Add to cargo then Preview sends the same items; the box is empty and has the focus', async () => {
  const ui = await PLACES.create.open();
  assert.equal(q(ui, '[data-act="vcAddItem"]').textContent, 'Add to cargo');
  assert.ok(q(ui, '[data-act="vcAddItem"]').classList.contains('primary'), 'the add button is a primary one like the others');
  await pick(ui, 'vcItem', 'MelangeSpice');
  set(ui, '#vcQty', '10');
  ui.click('[data-act="vcAddItem"]'); await ui.settle();
  assert.equal(q(ui, '#vcItem').value, '', 'the box is empty for the next item');
  assert.equal(ui.doc.activeElement, q(ui, '#vcItem'), 'the focus is on the box');
  ui.click('[data-act="vcPreview"]'); await ui.settle();
  const body = posts(ui, '/api/vehicles/spawn-preview').map((p) => p.body);
  assert.equal(body.length, 1);
  assert.deepEqual(body[0].items, [{ template_id: 'MelangeSpice', quantity: 10 }]);
});

// ---- the page-level parts that a second picker, a redraw or a move to another target could break
test('an opened container has its card reachable by Tab and its live region filled at once (the card is built outside a page draw)', async () => {
  const ui = await PLACES.base.open();
  ui.click('[data-act="openInv"][data-id="2"]'); await ui.settle(); // another container: its card is put in by the button, not by a draw of the page
  const tabbable = [...ui.doc.querySelectorAll('#bt-grid [data-ibpick]')].filter((c) => c.tabIndex === 0);
  assert.equal(tabbable.length, 1, 'one card is the one Tab reaches');
  assert.ok(q(ui, '#bt-sel').textContent.includes('No item chosen'), 'the live region says what is chosen');
});

test('a redraw that puts the typed item back marks its card again (Create a vehicle, a part picked in the preview)', async () => {
  const ui = await PLACES.create.open();
  ui.click('[data-act="vcPreview"]'); await ui.settle();
  assert.ok(q(ui, '#vcpreview'), 'the preview is drawn');
  await pick(ui, 'vcItem', 'MelangeSpice');
  assert.equal(q(ui, '#vcItem-grid [data-ibpick="MelangeSpice"]').getAttribute('aria-pressed'), 'true');
  const sel = q(ui, '#vcpreview [data-vcprev="UtilitySlot1"]');
  sel.value = 'BuggyInventory_Unique_Capacity_6'; fire(ui, sel, 'change');
  await ui.wait(900); await ui.settle();
  assert.equal(q(ui, '#vcItem').value, 'Spice Melange', 'what was picked stays');
  assert.equal(q(ui, '#vcItem-grid [data-ibpick="MelangeSpice"]').getAttribute('aria-pressed'), 'true', 'and its card is marked');
  assert.ok(q(ui, '#vcItem-sel').textContent.includes('Spice Melange'));
});

test('typing the name of an item in the Selected item box marks its card as it is typed', async () => {
  const ui = await PLACES.give.open();
  const box = set(ui, '#gt', 'Spice Melange'); fire(ui, box, 'input');
  assert.equal(q(ui, '#gt-grid [data-ibpick="MelangeSpice"]').getAttribute('aria-pressed'), 'true');
  set(ui, '#gt', 'Spice Mel'); fire(ui, q(ui, '#gt'), 'input');
  assert.equal(q(ui, '#gt-grid [data-ibpick="MelangeSpice"]').getAttribute('aria-pressed'), 'false');
});

test('another container, or a vehicle, starts with its own filter, category and box: nothing is carried over from the one before', async () => {
  const ui = await boot({ get: { ...baseGet(ITEMS), ...vehGet(ITEMS, [veh(41, 81), veh(42, 82)]) }, post: {} });
  for (const s of ['[data-tab="player"]', '[data-sub="player:bases"]', '[data-bstab="inventory"]']) await tab(ui, s);
  ui.click('[data-act="openInv"][data-id="1"]'); await ui.settle();
  const f = set(ui, '#bt-q', 'spice'); fire(ui, f, 'input');
  set(ui, '#bt-cat', 'resources'); fire(ui, q(ui, '#bt-cat'), 'change');
  await pick(ui, 'bt', 'MelangeSpice');
  assert.equal(q(ui, '#bt').value, 'Spice Melange');
  ui.click('[data-act="openInv"][data-id="2"]'); await ui.settle();
  assert.equal(q(ui, '#bt').value, '', 'the other container has an empty box');
  assert.equal(q(ui, '#bt-q').value, '', 'and an empty filter');
  assert.equal(q(ui, '#bt-cat').value, '', 'and all categories');
  assert.equal(ui.doc.querySelectorAll('#bt-grid [data-ibpick]').length, 3);
  assert.equal(q(ui, '#bt-sel').textContent.trim(), 'No item chosen');
  // the same container opened again keeps its own place
  const g = set(ui, '#bt-q', 'carbon'); fire(ui, g, 'input');
  // a vehicle's cargo hold uses the same ids: it starts empty too
  await tab(ui, '[data-sub="player:vehicles"]'); await tab(ui, '[data-vhopen="41"]');
  assert.equal(q(ui, '#bt-q').value, '', 'the vehicle does not get the filter of the container');
  assert.equal(ui.doc.querySelectorAll('#bt-grid [data-ibpick]').length, 3);
  // a pick in one vehicle is not in the next
  await pick(ui, 'bt', 'Literjon'); set(ui, '#bt-q', 'lit'); fire(ui, q(ui, '#bt-q'), 'input');
  ui.click('[data-vhopen="42"]'); await ui.settle();
  assert.ok(q(ui, '#bt'), 'the next vehicle has its cargo hold open');
  assert.equal(q(ui, '#bt').value, '', 'its box is empty');
  assert.equal(q(ui, '#bt-q').value, '', 'its filter is empty');
  assert.equal(q(ui, '#bt-sel').textContent.trim(), 'No item chosen');
});

test('two pickers on Vehicles (cargo hold and Create a vehicle) have names of their own, and a redraw gives the focus back to the card that had it', async () => {
  const ui = await boot({ get: vehGet(ITEMS, [veh(41, 81)]), post: {} });
  await tab(ui, '[data-tab="player"]'); await tab(ui, '[data-sub="player:vehicles"]'); await tab(ui, '[data-vhopen="41"]'); await tab(ui, '[data-act="vcOpen"]');
  const groups = [...ui.doc.querySelectorAll('[data-gpick]')];
  assert.deepEqual(groups.map((g) => g.getAttribute('aria-label')).sort(), ['Add item to cargo hold', 'Items for the new vehicle']);
  assert.ok(groups.every((g) => g.getAttribute('role') === 'group'));
  assert.equal(new Set(groups.map((g) => g.dataset.gpick)).size, 2, 'the ids of the two pickers differ');
  for (const h of ui.doc.querySelectorAll('[data-gpick] .row > b')) assert.equal(h.getAttribute('aria-hidden'), 'true', 'the visible heading repeats the group name');
  assert.equal(q(ui, '[data-gpick="vcItem"] .row > b').textContent, 'Add item');
  // the second picker's card has the focus; a redraw that keeps the place (the page's own refresh) must not move it to the first picker
  const card = q(ui, '#vcItem-grid [data-ibpick="Literjon"]');
  card.focus();
  assert.equal(ui.doc.activeElement, card);
  await ui.w.render(true, true); await ui.settle();
  const now = ui.doc.activeElement;
  assert.ok(now && now.dataset.ibpick === 'Literjon', 'the focus is on a card');
  assert.equal(now.closest('.ibrowser').dataset.ib, 'vcItem', 'the card of the Create a vehicle picker, not the one of the cargo hold');
  // the same for the buttons of the browser
  const grid = q(ui, '[data-ib="vcItem"] [data-ibview="list"]');
  grid.focus();
  await ui.w.render(true, true); await ui.settle();
  assert.equal(ui.doc.activeElement.closest('.ibrowser').dataset.ib, 'vcItem');
  assert.equal(ui.doc.activeElement.dataset.ibview, 'list');
});

test('the old picker is gone: no function, no call, and the rules of the style sheet are still used', () => {
  assert.ok(!/\bitemPicker\b/.test(APP), 'itemPicker is not in app.js');
  assert.equal((APP.match(/<datalist id="\$\{inputId\}-dl"/g) || []).length, 1, 'one drop-down of names, inside the shared picker');
  assert.equal((APP.match(/\bgivePicker\(/g) || []).length, 6, 'the definition and the five places that add an item');
  for (const id of ['gt', 'kitItem', 'vcItem', 'bt']) assert.ok(new RegExp(`givePicker\\('${id}'`).test(APP), id);
  assert.ok(!/inputId === 'gt'/.test(APP), 'the wording of an item that is needed no longer depends on the caller');
  assert.ok(/input\.pick-wide\{/.test(CSS) && /class="pick-wide"/.test(APP), 'the width rule is still used by the shared box');
  assert.ok(/\.ib-give \.d-btn\{white-space:nowrap\}/.test(CSS) && /\.vpane \.ib-grid,\.kiteditor \.ib-grid\{height:clamp\(11rem,32vh,16rem\)\}/.test(CSS));
});

test('an empty catalog says what to do only when a filter or a category is set', async () => {
  const ui = await PLACES.give.open([]);
  const text = () => q(ui, '#gt-grid .ib-empty').textContent;
  assert.equal(text().trim(), 'No item in the catalog.');
  set(ui, '#gt-q', 'zzz'); fire(ui, q(ui, '#gt-q'), 'input');
  assert.ok(text().includes('Clear the filter.'));
});
