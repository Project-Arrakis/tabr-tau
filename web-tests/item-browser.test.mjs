// #1390, slice 2: the item browser that chooses the item of Give item. It sits above the box with the id gt, so Give, Add to queue, the augment block and the redraw restore (#1148) are as they were:
// a click on a card writes the item into that box and sends the change event typing there sends. Names, ids and categories are shown as text, never as markup.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const FIX = JSON.parse(fs.readFileSync(path.join(process.env.UI_FIXTURES_DIR || path.join(here, 'fixtures'), 'ui-fixtures.json'), 'utf8'));
const HOSTILE = '<img src=x onerror=alert(1)>';
const CAT = [
  { id: 'Helm_1', name: 'Dyvetz Helm', category: 'clothing', source: 'Clothing' },
  { id: 'Helm_1_Schematic', name: 'Dyvetz Helm', category: 'schematics', source: 'Schematics' },
  { id: 'IronBar', name: 'Iron Bar', category: 'resources', source: 'Resources', group: 'refined_resource' },
  { id: 'Rifle_1', name: 'Rattler', category: 'weapons', source: 'Weapons' },
  { id: 'MTX_1', name: 'Aegis Ensemble', category: 'customizations', source: 'Customizations', requiredDlc: 'Filmic Archive' },
  { id: 'Hostile_1', name: HOSTILE, category: '<b>bold</b>', source: '"quoted"' },
];
const fit = { template_id: 'Helm_1', kind: 'clothing', limit: 2, options: [{ id: 'Aug_A', name: 'Plate', effects: [] }], applied: [] };
const INV = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
async function open(catalog = CAT, post = {}, inv = INV) {
  const ui = await boot({ get: { '/api/catalog/items': catalog, '/api/player/inventory': inv }, post: { '/api/items/augment-options': fit, ...post } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  return ui;
}
const q = (ui, sel) => ui.doc.querySelector(sel);
const all = (ui, sel) => [...ui.doc.querySelectorAll(sel)];
const cards = (ui) => all(ui, '#gt-grid [data-ibpick]');
const ids = (ui) => cards(ui).map((c) => c.dataset.ibpick);
const names = (ui) => cards(ui).map((c) => c.querySelector('.ib-name').textContent);
const fire = (ui, el, type) => el.dispatchEvent(new ui.w.Event(type, { bubbles: true }));
const setFilter = (ui, v) => { const el = q(ui, '#gt-q'); el.value = v; fire(ui, el, 'input'); };
const setCat = (ui, v) => { const el = q(ui, '#gt-cat'); el.value = v; fire(ui, el, 'change'); };
const press = async (ui, el) => { el.dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true })); await ui.settle(); };
const keydown = (ui, el, key) => { const e = new ui.w.KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }); el.dispatchEvent(e); return e; };
const state = (ui) => ({ cat: q(ui, '#gt-cat').value, q: q(ui, '#gt-q').value, view: all(ui, '[data-ibview]').find((b) => b.getAttribute('aria-pressed') === 'true').dataset.ibview, n: cards(ui).length, gt: q(ui, '#gt').value, on: cards(ui).filter((c) => c.getAttribute('aria-pressed') === 'true').map((c) => c.dataset.ibpick) });

test('#1390: the browser is above the Give item row; the box, Qty, Grade, Give and Add to queue keep their ids and words', async () => {
  const ui = await open();
  const card = q(ui, '#gt').closest('.card');
  assert.ok(card.querySelector('.ibrowser'), 'the browser is in the Give item card');
  assert.equal(card.querySelector('h3').textContent, 'Give item');
  assert.ok(q(ui, '.ibrowser').compareDocumentPosition(q(ui, '#gt')) & ui.w.Node.DOCUMENT_POSITION_FOLLOWING, 'the box comes after the browser');
  for (const s of ['#gt', '#gq', '#gg', '#gaug', '[data-act="give"]', '[data-act="queueAdd"]']) assert.ok(q(ui, s), s);
  assert.equal(q(ui, '[data-act="give"]').textContent, 'Give Item');
  assert.equal(q(ui, '[data-act="queueAdd"]').textContent, 'Add Item');
  assert.equal(q(ui, '#gt').getAttribute('aria-label'), 'Selected item');
  assert.equal(q(ui, '#gt').closest('label').textContent.trim(), 'Selected item', 'the box has a visible label, around it');
  assert.equal(q(ui, '#gq').closest('label').textContent.trim(), 'Quantity');
  assert.equal(q(ui, '#gg').closest('label').textContent.replace(/s+/g, ' ').trim().startsWith('Grade'), true);
  assert.equal(all(ui, '[data-ib]').length, 1, 'Player > Inventory has one picker: Give item (the other places that add an item draw the same component on their own pages)');
  assert.ok(q(ui, '#gt-dl option'), 'the box still lists names for the browser\'s own drop-down');
});

test('#1390: the category drop-down has all categories first, then each category with its count from the whole catalog, by name', async () => {
  const ui = await open();
  const opts = all(ui, '#gt-cat option').map((o) => [o.value, o.textContent]);
  assert.deepEqual(opts, [['', 'All categories (6)'], ['<b>bold</b>', '<b>bold</b> (1)'], ['clothing', 'Clothing (1)'], ['customizations', 'Customizations (1)'], ['resources', 'Resources (1)'], ['schematics', 'Schematics (1)'], ['weapons', 'Weapons (1)']]);
  setFilter(ui, 'iron');
  assert.deepEqual(all(ui, '#gt-cat option').map((o) => o.textContent)[0], 'All categories (6)', 'the counts do not follow the filter');
  setCat(ui, 'weapons'); // the filter stays: nothing in Weapons is called iron
  assert.deepEqual(ids(ui), []);
  assert.equal(q(ui, '#gt-count').textContent, 'No item matches');
  assert.equal(q(ui, '#gt-grid [data-ibpick]'), null);
});

test('#1390: the shipped catalog gives the 13 categories with counts that add up to the whole, and a card for each of the first 120', async () => {
  const served = FIX['/api/catalog/items'].body;
  const items = served.filter((it) => !it.hidden); // the page lists no hidden item (#1392: Blood Marks)
  const ui = await open(served);
  const opts = all(ui, '#gt-cat option');
  assert.equal(opts.length, 14);
  assert.equal(opts[0].textContent, `All categories (${items.length})`);
  const sum = opts.slice(1).reduce((n, o) => n + +/\((\d+)\)$/.exec(o.textContent)[1], 0);
  assert.equal(sum, items.length);
  assert.equal(cards(ui).length, 120);
  assert.equal(q(ui, '#gt-count').textContent, `Showing 120 of ${items.length}`);
  assert.equal(q(ui, '[data-ibmore]').textContent, `Show 120 more (${items.length - 120} left)`);
});

test('#1390: the filter matches the name, the template id, the category and the source, in any case, and says how many it found', async () => {
  const ui = await open();
  assert.equal(cards(ui).length, 6);
  assert.equal(q(ui, '#gt-count').textContent, '6 items');
  setFilter(ui, 'IRON'); assert.deepEqual(ids(ui), ['IronBar']);
  assert.equal(q(ui, '#gt-count').textContent, '1 item');
  setFilter(ui, 'rifle_'); assert.deepEqual(ids(ui), ['Rifle_1'], 'by template id');
  setFilter(ui, 'weapons'); assert.deepEqual(ids(ui), ['Rifle_1'], 'by category');
  setFilter(ui, 'filmic'); assert.deepEqual(ids(ui), ['MTX_1'], 'by the DLC an item needs');
  setFilter(ui, 'customizations'); assert.deepEqual(ids(ui), ['MTX_1'], 'by source');
  setFilter(ui, 'dyvetz'); assert.deepEqual(ids(ui), ['Helm_1', 'Helm_1_Schematic'], 'an item and its schematic are two cards');
  assert.deepEqual(names(ui), ['Dyvetz Helm', 'Dyvetz Helm (schematic)']);
  setFilter(ui, ''); assert.equal(cards(ui).length, 6);
});

test('#1390: a card says the name, the id and the category; an item that needs a DLC says so; a missing category is Other', async () => {
  const ui = await open([...CAT, { id: 'NoCat_1', name: 'Nameless' }]);
  const mtx = q(ui, '[data-ibpick="MTX_1"]');
  assert.equal(mtx.querySelector('.ib-name').textContent, 'Aegis Ensemble');
  assert.equal(mtx.querySelector('.ib-id').textContent, 'MTX_1');
  assert.equal(mtx.querySelector('.ib-cat').textContent, 'Customizations');
  assert.equal(mtx.querySelector('.ib-dlc').textContent, 'Requires Filmic Archive');
  assert.equal(q(ui, '[data-ibpick="Helm_1"] .ib-dlc'), null);
  assert.equal(q(ui, '[data-ibpick="NoCat_1"] .ib-cat').textContent, 'Other');
  assert.equal(q(ui, '[data-ibpick="IronBar"] .ib-src').textContent, 'Resources');
});

test('#1390: grid first; the List button switches the view and keeps the cards; both buttons say which is pressed', async () => {
  const ui = await open();
  const btn = (v) => q(ui, `[data-ibview="${v}"]`);
  assert.equal(btn('grid').getAttribute('aria-pressed'), 'true');
  assert.equal(btn('list').getAttribute('aria-pressed'), 'false');
  assert.ok(q(ui, '#gt-grid').classList.contains('ib-tiles'));
  const before = ids(ui);
  await press(ui, btn('list'));
  assert.equal(btn('list').getAttribute('aria-pressed'), 'true');
  assert.equal(btn('grid').getAttribute('aria-pressed'), 'false');
  assert.ok(q(ui, '#gt-grid').classList.contains('ib-list') && !q(ui, '#gt-grid').classList.contains('ib-tiles'));
  assert.deepEqual(ids(ui), before);
  for (const b of all(ui, '[data-ibview]')) { assert.equal(b.tagName, 'BUTTON'); assert.equal(b.type, 'button'); assert.ok(b.classList.contains('d-btn')); }
  assert.equal(q(ui, '.ib-views').getAttribute('role'), 'group');
  assert.ok(q(ui, '.ib-views').getAttribute('aria-label'));
  await press(ui, btn('grid'));
  assert.ok(q(ui, '#gt-grid').classList.contains('ib-tiles'));
});

test('#1390: Show more adds 120 cards, keeps the list where it was, and a new filter or category starts at 120 again', async () => {
  const served = FIX['/api/catalog/items'].body;
  const items = served.filter((it) => !it.hidden); // the page lists no hidden item (#1392: Blood Marks)
  const ui = await open(served);
  const first = ids(ui);
  await press(ui, q(ui, '[data-ibmore]'));
  assert.equal(cards(ui).length, 240);
  assert.deepEqual(ids(ui).slice(0, 120), first, 'the first cards are the same ones');
  assert.equal(q(ui, '#gt-count').textContent, `Showing 240 of ${items.length}`);
  assert.equal(ui.doc.activeElement, cards(ui)[120], 'the focus goes to the first new card');
  setCat(ui, 'weapons');
  assert.equal(cards(ui).length, 120, 'a new category starts at 120');
  assert.equal(q(ui, '#gt-count').textContent, 'Showing 120 of 462');
  await press(ui, q(ui, '[data-ibmore]')); await press(ui, q(ui, '[data-ibmore]')); await press(ui, q(ui, '[data-ibmore]'));
  assert.equal(cards(ui).length, 462, 'all of them, and then no button');
  assert.equal(q(ui, '[data-ibmore]'), null);
  assert.equal(q(ui, '#gt-count').textContent, '462 items');
  setFilter(ui, 'a');
  assert.ok(cards(ui).length <= 120);
});

test('#1390: pressing a card writes the item into the box and sends the change event, and the augment block follows', async () => {
  const ui = await open();
  const seen = [];
  q(ui, '#gt').addEventListener('change', (e) => seen.push(e.target.value));
  await press(ui, q(ui, '[data-ibpick="Helm_1"]'));
  assert.equal(q(ui, '#gt').value, 'Dyvetz Helm');
  assert.deepEqual(seen, ['Dyvetz Helm'], 'one change event, as when the name is typed');
  assert.ok(q(ui, '#gaug .augbox'), 'the Augments block is drawn for the item');
  assert.equal(ui.posted.filter((p) => p.path === '/api/items/augment-options').length, 1);
  assert.equal(q(ui, '[data-ibpick="Helm_1"]').getAttribute('aria-pressed'), 'true');
  assert.deepEqual(state(ui).on, ['Helm_1'], 'one card is marked');
  assert.match(q(ui, '#gt-sel').textContent, /Dyvetz Helm\s*Helm_1 - Clothing/, 'the chosen item is summed up under the grid');
  // the item that shares its name with a schematic: the box holds the label that names the right one
  await press(ui, q(ui, '[data-ibpick="Helm_1_Schematic"]'));
  assert.equal(q(ui, '#gt').value, 'Dyvetz Helm (schematic)');
  assert.deepEqual(state(ui).on, ['Helm_1_Schematic']);
});

test('#1390: Give and Add to queue send what they sent before, for an item chosen on a card', async () => {
  const ui = await open(CAT, { '/api/player/give-items': { ok: true, count: 1, requested: 1, given: 1, reason: '', limit: '', outcome: 'written' }, '/api/player/give': { ok: true, requested: 4, given: 4, reason: '', limit: '', outcome: 'written' } });
  await press(ui, q(ui, '[data-ibpick="IronBar"]'));
  q(ui, '#gq').value = '4'; q(ui, '#gg').value = '2';
  await press(ui, q(ui, '[data-act="give"]'));
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/give').map((p) => p.body), [{ template_id: 'IronBar', quantity: 4, quality: 2 }]);
  await press(ui, q(ui, '[data-ibpick="Rifle_1"]'));
  q(ui, '#gq').value = '2'; q(ui, '#gg').value = '0';
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  await press(ui, q(ui, '[data-act="queueGive"]'));
  assert.deepEqual(ui.posted.find((p) => p.path === '/api/player/give-items').body, { items: [{ template_id: 'Rifle_1', quantity: 2, quality: 0 }] });
});

test('#1390: pressing the chosen card again changes nothing, so the augment slots the person set stay', async () => {
  const ui = await open();
  await press(ui, q(ui, '[data-ibpick="Helm_1"]'));
  q(ui, '#ga0').value = 'Aug_A';
  await press(ui, q(ui, '[data-ibpick="Helm_1"]'));
  assert.equal(q(ui, '#ga0').value, 'Aug_A');
  assert.equal(ui.posted.filter((p) => p.path === '/api/items/augment-options').length, 1);
});

test('#1390: typing a name or an id in the box marks its card; a name that is not an item marks none', async () => {
  const ui = await open();
  const gt = q(ui, '#gt');
  gt.value = 'Rifle_1'; fire(ui, gt, 'change'); await ui.settle();
  assert.deepEqual(state(ui).on, ['Rifle_1']);
  gt.value = 'iron bar'; fire(ui, gt, 'change'); await ui.settle();
  assert.deepEqual(state(ui).on, ['IronBar']);
  gt.value = 'Spice'; fire(ui, gt, 'change'); await ui.settle();
  assert.deepEqual(state(ui).on, []);
  assert.equal(q(ui, '#gt-sel').textContent.trim(), 'No item chosen');
});

test('#1390: after the page redraws, the category, the filter, the view, the cards shown and the chosen item are as they were (#1148)', async () => {
  const items = FIX['/api/catalog/items'].body;
  const ui = await open(items);
  setCat(ui, 'weapons');
  await press(ui, q(ui, '[data-ibmore]'));
  await press(ui, q(ui, '[data-ibview="list"]'));
  setFilter(ui, 'a');
  const want0 = ids(ui);
  assert.ok(want0.length > 10);
  const pickId = want0[3];
  await press(ui, q(ui, `[data-ibpick="${pickId}"]`));
  const want = state(ui);
  assert.equal(want.view, 'list'); assert.deepEqual(want.on, [pickId]);
  await ui.w.render(true, true); await ui.settle(); // what the page does when the game saved
  assert.deepEqual(state(ui), want);
  assert.deepEqual(ids(ui), want0);
  assert.equal(q(ui, `[data-ibpick="${pickId}"]`).tabIndex, 0, 'the chosen card is the one the Tab key reaches');
  assert.match(q(ui, '#gt-sel').textContent, new RegExp(pickId));
  await ui.w.render('scroll'); await ui.settle(); // a redraw that puts the boxes back to what the save holds keeps the browser's own choices
  assert.equal(state(ui).cat, 'weapons'); assert.equal(state(ui).q, 'a'); assert.equal(state(ui).view, 'list');
});

test('#1390: a page the browser reloaded (F5) gets the filter and the chosen item back from the saved view, and the cards are drawn for the filter', async () => {
  const ui = await open();
  setFilter(ui, 'iron');
  await press(ui, q(ui, '[data-ibpick="IronBar"]'));
  const snap = ui.w.viewSnapshot();
  assert.equal(snap.ctl['#gt-q|0'][0], 'iron');
  ui.dom.window.close();
  const ui2 = await boot({ get: { '/api/catalog/items': CAT, '/api/player/inventory': INV }, session: { 'tabr-tau-view': JSON.stringify(snap) } });
  assert.equal(q(ui2, '#gt-q').value, 'iron');
  assert.deepEqual(ids(ui2), ['IronBar'], 'the cards are drawn for the filter');
  assert.deepEqual(state(ui2).on, ['IronBar'], 'and the chosen item is marked');
});

test('#1390: there is a "No picture" tile on every card until a picture is known; the picture hook is called with the id; a picture is lazy and a broken one becomes the tile', async () => {
  const ui = await open();
  assert.equal(all(ui, '#gt-grid .ib-pic').length, 6);
  assert.ok(all(ui, '#gt-grid .ib-pic').every((p) => p.classList.contains('ib-nopic') && p.getAttribute('aria-hidden') === 'true'));
  assert.equal(all(ui, '#gt-grid img').length, 0);
  const asked = [];
  ui.w.pictureFor = (id) => { asked.push(id); return id === 'IronBar' ? '/pictures/ironbar.webp' : ''; };
  await ui.w.render(true, true); await ui.settle();
  assert.ok(asked.includes('IronBar') && asked.includes('Helm_1'));
  const img = q(ui, '[data-ibpick="IronBar"] img');
  assert.ok(img);
  assert.equal(img.getAttribute('loading'), 'lazy');
  assert.equal(img.getAttribute('decoding'), 'async');
  assert.equal(img.getAttribute('alt'), '');
  assert.equal(img.getAttribute('src'), '/pictures/ironbar.webp');
  assert.ok(!q(ui, '[data-ibpick="IronBar"] .ib-pic').classList.contains('ib-nopic'));
  assert.ok(q(ui, '[data-ibpick="Rifle_1"] .ib-pic').classList.contains('ib-nopic'));
  img.dispatchEvent(new ui.w.Event('error')); // the file is missing
  assert.equal(q(ui, '[data-ibpick="IronBar"] img'), null, 'no broken-image sign');
  assert.ok(q(ui, '[data-ibpick="IronBar"] .ib-pic').classList.contains('ib-nopic'));
});

test('#1390: hostile names, categories, sources and ids are text; nothing becomes markup', async () => {
  const ui = await open([...CAT, { id: 'Q"><script>1</script>', name: 'Quote\' "x"', category: 'a&b', source: HOSTILE }]);
  assert.equal(all(ui, '#main img, #main script').length, 0);
  assert.equal(all(ui, '#main b').filter((b) => !b.classList.contains('ib-name') && b.closest('.ibrowser')).length, 0);
  const h = q(ui, '[data-ibpick="Hostile_1"]');
  assert.equal(h.querySelector('.ib-name').textContent, HOSTILE);
  assert.equal(h.querySelector('.ib-cat').textContent, '<b>bold</b>');
  assert.equal(h.querySelector('.ib-src').textContent, '"quoted"');
  assert.ok(cards(ui).some((c) => c.dataset.ibpick === 'Q"><script>1</script>'));
  await press(ui, h);
  assert.equal(q(ui, '#gt').value, HOSTILE);
  assert.match(q(ui, '#gt-sel').textContent, /onerror=alert\(1\)/);
  assert.equal(all(ui, '#gt-sel img').length, 0);
  setFilter(ui, '<img');
  assert.deepEqual(ids(ui), ['Hostile_1', 'Q"><script>1</script>'], 'the name of one and the source of the other hold the text');
  assert.ok(all(ui, '#gt-cat option').some((o) => o.textContent.includes('A&b')), 'a category with an ampersand is text');
});

test('#1390: an id that is only in the save is listed under In your save and can be chosen on a card', async () => {
  const inv = { items: [{ id: 5, inventory_id: 1, inventory_name: 'Backpack', position_index: 0, template_id: 'Only_In_Save', stack_size: 1, quality_level: 0, durability: null, max_durability: null, augments: [], aug_limit: 0 }], inventories: INV.inventories, templates: ['Only_In_Save'] };
  const ui = await open(CAT, {}, inv);
  const opt = all(ui, '#gt-cat option').find((o) => o.value === '@save');
  assert.equal(opt.textContent, 'In your save (1)');
  assert.equal(q(ui, '#gt-cat option').textContent, 'All categories (7)');
  setCat(ui, '@save');
  assert.deepEqual(ids(ui), ['Only_In_Save']);
  assert.equal(q(ui, '[data-ibpick="Only_In_Save"] .ib-cat').textContent, 'In your save');
  await press(ui, q(ui, '[data-ibpick="Only_In_Save"]'));
  assert.equal(q(ui, '#gt').value, 'Only_In_Save');
  assert.deepEqual(state(ui).on, ['Only_In_Save']);
});

test('#1390: a typed template id still works in the box without the browser; Give sends it', async () => {
  const ui = await open(CAT, { '/api/player/give': { ok: true, requested: 1, given: 1, reason: '', limit: '', outcome: 'written' } });
  q(ui, '#gt').value = 'Rifle_1';
  await press(ui, q(ui, '[data-act="give"]'));
  assert.deepEqual(ui.posted.find((p) => p.path === '/api/player/give').body, { template_id: 'Rifle_1', quantity: 1, quality: 0 });
});

test('#1390: keyboard: Tab reaches one card; arrows, Home and End move between cards; Enter or Space on a card (a button) picks it', async () => {
  const ui = await open();
  assert.deepEqual(cards(ui).map((c) => c.tabIndex), [0, -1, -1, -1, -1, -1], 'one tab stop in the grid');
  const [a, b] = cards(ui);
  a.focus();
  assert.equal(keydown(ui, a, 'ArrowRight').defaultPrevented, true);
  assert.equal(ui.doc.activeElement, b);
  assert.deepEqual(cards(ui).map((c) => c.tabIndex), [-1, 0, -1, -1, -1, -1]);
  keydown(ui, b, 'ArrowDown'); assert.equal(ui.doc.activeElement, cards(ui)[2], 'with nothing laid out, down is the next card');
  keydown(ui, cards(ui)[2], 'ArrowLeft'); assert.equal(ui.doc.activeElement, b);
  keydown(ui, b, 'End'); assert.equal(ui.doc.activeElement, cards(ui)[5]);
  keydown(ui, cards(ui)[5], 'Home'); assert.equal(ui.doc.activeElement, a);
  keydown(ui, a, 'ArrowUp'); assert.equal(ui.doc.activeElement, a, 'the first card has nothing above it');
  assert.ok(cards(ui).every((c) => c.tagName === 'BUTTON' && c.type === 'button'));
});

test('#1390: the filter box: Enter picks the one item it names or leaves; Escape clears it', async () => {
  const ui = await open();
  const f = q(ui, '#gt-q');
  f.value = 'ruin'; fire(ui, f, 'input'); keydown(ui, f, 'Enter');
  assert.equal(q(ui, '#gt').value, '', 'no item named ruin: nothing is picked');
  f.value = 'Rifle_1'; fire(ui, f, 'input'); keydown(ui, f, 'Enter'); await ui.settle();
  assert.equal(q(ui, '#gt').value, 'Rattler');
  f.value = 'dyvetz'; fire(ui, f, 'input');
  const was = q(ui, '#gt').value;
  keydown(ui, f, 'Enter'); await ui.settle();
  assert.equal(q(ui, '#gt').value, was, 'two items are left: Enter picks neither');
  f.value = 'dyvetz helm (schematic)'; fire(ui, f, 'input'); keydown(ui, f, 'Enter'); await ui.settle();
  assert.equal(q(ui, '#gt').value, 'Dyvetz Helm (schematic)');
  assert.equal(keydown(ui, f, 'Escape').defaultPrevented, true);
  assert.equal(f.value, ''); assert.equal(cards(ui).length, 6);
});

test('#1390: every control has a name, the ids are unique, the toggle says it is pressed, and the panel is a labelled group', async () => {
  const ui = await open();
  const box = q(ui, '.ibrowser');
  for (const el of box.querySelectorAll('input, select, button')) {
    const name = el.getAttribute('aria-label') || (el.labels && [...el.labels].map((l) => l.textContent).join(' ')) || el.textContent;
    assert.ok(name && name.trim(), `a control has no name: ${el.outerHTML.slice(0, 80)}`);
  }
  assert.equal(q(ui, '#gt-grid').getAttribute('role'), 'group');
  assert.ok(q(ui, '#gt-grid').getAttribute('aria-label'));
  assert.equal(q(ui, '#gt-count').getAttribute('role'), 'status');
  assert.ok(q(ui, '#gt-q').closest('label').textContent.includes('Filter'));
  assert.ok(q(ui, '#gt-cat').closest('label').textContent.includes('Category'));
  assert.ok(cards(ui).every((c) => c.getAttribute('aria-pressed') === 'false'));
  const idList = all(ui, '[id]').map((e) => e.id);
  assert.equal(new Set(idList).size, idList.length);
  const css = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8');
  assert.ok(/\.ib-card:focus-visible\{outline:2px solid var\(--focus\)/.test(css), 'a focused card has the focus ring');
  assert.ok(/\.ib-grid\{height:clamp\(/.test(css), 'the panel has one height, so nothing below it moves');
  assert.ok(/\.ib-sel\{[^}]*min-height:52px/.test(css), 'the chosen item has a reserved row');
});

test('#1390: the style uses only tokens for colour and size, and no text under the floor', async () => {
  const css = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8').replace(/\r/g, '');
  const block = css.slice(css.indexOf('/* The item browser (#1390)'), css.indexOf('.row.mt12{margin-top:12px}')).replace(/\/\*[\s\S]*?\*\//g, '');
  assert.ok(block.length > 500);
  assert.equal(/#[0-9a-fA-F]{3,8}\b/.test(block), false, 'no colour of its own');
  assert.equal(/font-size:\s*(\d+)px/.test(block), false, 'no pixel font size: the tokens');
  for (const m of block.matchAll(/font-size:var\((--t-[a-z0-9]+)\)/g)) assert.ok(['--t-xs', '--t-sm', '--t-md', '--t-base'].includes(m[1]), m[1]);
});

// ---- UX review of PR 1398 (2026-12-02): must 1 (the queue on a phone), must 2 (nothing found), and the should-fixes

test('#1390 UX M2: nothing found says so inside the panel, with the filter, the category and the way back', async () => {
  const ui = await open();
  setFilter(ui, 'zzz');
  assert.equal(cards(ui).length, 0);
  const e = q(ui, '#gt-grid .ib-empty');
  assert.ok(e);
  assert.equal(e.textContent.trim(), 'No item matches "zzz". Clear the filter.');
  setCat(ui, 'weapons');
  assert.equal(q(ui, '#gt-grid .ib-empty').textContent.trim(), 'No item matches "zzz" in Weapons. Clear the filter or choose All categories.');
  setFilter(ui, '');
  assert.equal(cards(ui).length, 1);
  assert.equal(q(ui, '#gt-grid .ib-empty'), null);
  setFilter(ui, '<b>x</b>'); setCat(ui, '');
  assert.equal(q(ui, '#gt-grid .ib-empty').textContent.trim(), 'No item matches "<b>x</b>". Clear the filter.');
  assert.equal(q(ui, '#gt-grid .ib-empty b'), null, 'the filter text is text');
  assert.equal(q(ui, '#gt-count').textContent, 'No item matches');
});

test('#1390 UX M1: the queue has no empty picture tile, no empty Augments column, no height cap, and a 36 px Remove with a cross', async () => {
  const ui = await open();
  await press(ui, q(ui, '[data-ibpick="IronBar"]'));
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  assert.deepEqual([...ui.doc.querySelectorAll('.ib-queue thead th')].map((t) => t.textContent.trim()), ['Item', 'Quantity', 'Grade', 'Remove from the queue'], 'no Augments column when no line has augments');
  assert.equal(all(ui, '.ib-queue .ib-pic').length, 0);
  assert.equal(q(ui, '.ib-queue [data-act="queueDel"]').textContent, '\u00d7');
  assert.equal(q(ui, '.ib-queue [data-act="queueDel"]').getAttribute('aria-label'), 'Remove Iron Bar from the queue');
  const css = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8').replace(/\r/g, '');
  assert.ok(/\.ib-queue\{max-height:none/.test(css), 'the queue does not scroll inside itself');
  assert.ok(/\.ib-queue td\.ib-qx button\{min-width:36px\}/.test(css), 'Remove is 36 px wide');
  const phone = css.slice(css.indexOf('@media screen and (max-width:720px){\n  .ib-queue'));
  assert.ok(/\.ib-queue tr\{display:flex;flex-wrap:wrap/.test(phone), 'on a phone a line is a block that wraps');
  assert.ok(/\.ib-queue td\.ib-qx\{order:1[^}]*\}\.ib-queue td\.ib-qx button\{min-width:44px;min-height:44px\}/.test(phone), 'Remove is in the first row, 44 px on a phone');
  assert.ok(/\.ib-queue thead\{position:absolute/.test(phone), 'the header row is for screen readers only on a phone');
  assert.ok(/td\[data-label\]:not\(:first-child\)::before\{content:attr\(data-label\)/.test(phone), 'each value names itself');
  for (const td of all(ui, '.ib-queue tbody td:not(.ib-qx)')) assert.ok(td.dataset.label, 'a data-label on every cell');
});

test('#1390 UX: a queued line with augments gets the Augments column, with the cells in order', async () => {
  const ui = await open();
  await press(ui, q(ui, '[data-ibpick="Helm_1"]'));
  q(ui, '#ga0').value = 'Aug_A'; q(ui, '#gag').value = '4';
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  await press(ui, q(ui, '[data-ibpick="IronBar"]'));
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  assert.deepEqual([...ui.doc.querySelectorAll('.ib-queue thead th')].map((t) => t.textContent.trim()), ['Item', 'Quantity', 'Grade', 'Augments', 'Remove from the queue']);
  assert.equal(all(ui, '.ib-queue tbody tr').length, 2);
  for (const r of all(ui, '.ib-queue tbody tr')) assert.equal(r.cells.length, 5);
});

test('#1390 UX: the chosen card has a fill and a check mark, a name wraps, the id gives way to the category, and the empty tile is left out of a list', async () => {
  const css = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8').replace(/\r/g, '');
  assert.ok(/\.ib-card\[aria-pressed="true"\]\{[^}]*background:color-mix\(in srgb,var\(--acc\) \d+%,var\(--panel2\)\)/.test(css), 'a tinted fill');
  assert.ok(/\.ib-card\[aria-pressed="true"\] \.ib-name::before\{content:"\\2713/.test(css), 'a check mark');
  assert.ok(/\.ib-name\{[^}]*-webkit-line-clamp:2/.test(css), 'a name wraps to two lines');
  assert.ok(/\.ib-sel \.ib-name\{display:block;overflow:visible/.test(css), 'the chosen item wraps whole');
  assert.ok(/\.ib-id\{flex:0 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis/.test(css), 'the id shrinks first');
  assert.ok(/\.ib-cat\{flex:none/.test(css), 'the category stays');
  assert.ok(/\.ib-list:not\(:has\(\.ib-img\)\) \.ib-nopic/.test(css), 'no empty tile in a list until pictures exist');
  assert.ok(/\.ib-list \.ib-card:has\(\.ib-dlc\)\{min-height:3\.5rem/.test(css), 'a row with a DLC line has room');
  assert.ok(/button\.ib-v\[aria-pressed="true"\]\{outline:2px solid Highlight/.test(css), 'the pressed view button shows in forced colours');
});

test('#1390 UX: Enter in the filter with several items left moves to the first card; with one it picks it', async () => {
  const ui = await open();
  setFilter(ui, 'dyvetz');
  const f = q(ui, '#gt-q'); f.focus();
  keydown(ui, f, 'Enter');
  assert.equal(ui.doc.activeElement, cards(ui)[0]);
  assert.equal(q(ui, '#gt').value, '', 'nothing is chosen yet');
});

// ---- slice 3: the queue of Give item as a table

const rowsOf = (ui) => [...ui.doc.querySelectorAll('.ib-queue tbody tr')].map((r) => [...r.cells].filter((c) => !c.classList.contains('ib-qx')).map((c) => c.textContent.trim()));

test('#1390: the queue is a table of item, quantity, grade and augments, with a picture slot, and a button that removes a line', async () => {
  const ui = await open();
  assert.equal(q(ui, '.ib-queue'), null, 'no table until something is queued');
  await press(ui, q(ui, '[data-ibpick="Helm_1"]'));
  q(ui, '#gq').value = '3'; q(ui, '#gg').value = '2'; q(ui, '#ga0').value = 'Aug_A'; q(ui, '#gag').value = '4';
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  await press(ui, q(ui, '[data-ibpick="IronBar"]'));
  q(ui, '#gq').value = '10';
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  assert.deepEqual([...ui.doc.querySelectorAll('.ib-queue thead th')].map((t) => t.textContent.trim()), ['Item', 'Quantity', 'Grade', 'Augments', 'Remove from the queue']);
  assert.deepEqual(rowsOf(ui), [['Dyvetz Helm (item)', '3', '2', 'Plate (grade 4)'], ['Iron Bar', '10', '0', '']]);
  assert.match(q(ui, '#main').textContent, /Queue \(2\)/);
  assert.equal(all(ui, '.ib-queue .ib-pic').length, 0, 'no picture slot (and no empty tile) until a picture is known');
  assert.equal(q(ui, '.ib-queue [data-act="queueDel"][data-id="0"]').getAttribute('aria-label'), 'Remove Dyvetz Helm (item) from the queue');
  await press(ui, q(ui, '.ib-queue [data-act="queueDel"][data-id="0"]'));
  assert.deepEqual(rowsOf(ui), [['Iron Bar', '10', '0']]);
});

test('#1390: Give queued items sends the queue as it was (the table only shows it), and a hostile name is text', async () => {
  const ui = await open(CAT, { '/api/player/give-items': { ok: true, count: 2, requested: 2, given: 2, reason: '', limit: '', outcome: 'written' } });
  await press(ui, q(ui, '[data-ibpick="Hostile_1"]'));
  q(ui, '#gq').value = '2';
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  await press(ui, q(ui, '[data-ibpick="Helm_1"]'));
  q(ui, '#ga0').value = 'Aug_A'; q(ui, '#gag').value = '3';
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  assert.equal(all(ui, '.ib-queue img').length, 0);
  assert.equal(q(ui, '.ib-queue tbody tr td').textContent.trim(), HOSTILE);
  await press(ui, q(ui, '[data-act="queueGive"]'));
  assert.deepEqual(ui.posted.find((p) => p.path === '/api/player/give-items').body, { items: [{ template_id: 'Hostile_1', quantity: 2, quality: 0 }, { template_id: 'Helm_1', quantity: 1, quality: 0, augments: ['Aug_A'], grade: 3 }] });
  assert.equal(q(ui, '.ib-queue'), null);
});

test('#1390: the queue table asks the same picture hook as the cards', async () => {
  const ui = await open();
  ui.w.pictureFor = (id) => (id === 'IronBar' ? '/p/iron.webp' : '');
  await press(ui, q(ui, '[data-ibpick="IronBar"]'));
  await press(ui, q(ui, '[data-act="queueAdd"]'));
  const img = q(ui, '.ib-queue img');
  assert.ok(img); assert.equal(img.getAttribute('src'), '/p/iron.webp'); assert.equal(img.getAttribute('loading'), 'lazy');
});

// TAU-D02-303 (#1450): the summary line under the grid is an aria-live region, so it is written only when the chosen item (or its picture) changes, never for a keystroke in the filter;
// the count is the line a screen reader should read, so it is written only when its words change.
test('#1450: typing in the filter and changing the category do not rewrite the live summary of the chosen item; the count changes only with its words', async () => {
  const ui = await open();
  const sel = q(ui, '#gt-sel'), cnt = q(ui, '#gt-count');
  const watch = (el) => { const mo = new ui.w.MutationObserver(() => {}); mo.observe(el, { childList: true, subtree: true, characterData: true, attributes: true }); return mo; };
  for (const chosen of ['', 'Rifle_1']) {
    if (chosen) await press(ui, q(ui, '[data-ibpick="' + chosen + '"]'));
    const sMo = watch(q(ui, '#gt-sel')), cMo = watch(q(ui, '#gt-count'));
    sMo.takeRecords(); cMo.takeRecords();
    let lastCount = q(ui, '#gt-count').textContent, countWrites = 0;
    for (const v of ['r', 'ri', 'rif', 'rifl', 'rifle', 'rifle ', 'rifle', 'rif']) { // some keystrokes change the count, some leave it as it was
      setFilter(ui, v);
      const now = q(ui, '#gt-count').textContent;
      if (cMo.takeRecords().length) { countWrites++; assert.notEqual(now, lastCount, 'the count was written with the words it already had after "' + v + '"'); }
      else assert.equal(now, lastCount, 'the count changed without a write');
      lastCount = now;
    }
    setCat(ui, 'weapons'); setCat(ui, '');
    assert.equal(sMo.takeRecords().length, 0, 'the live summary was rewritten while only the filter or category changed (chosen: ' + (chosen || 'none') + ')');
    assert.ok(countWrites >= 1, 'the count must still change when its words do');
    sMo.disconnect(); cMo.disconnect();
  }
  assert.equal(q(ui, '#gt-sel').getAttribute('aria-live'), 'polite');
  assert.equal(q(ui, '#gt-count').getAttribute('role'), 'status');
  assert.equal(sel.isConnected && cnt.isConnected, true, 'the live regions are kept, not replaced');
  // a change of the chosen item still updates the summary
  setFilter(ui, '');
  assert.match(q(ui, '#gt-sel').textContent, /Rattler/, 'the summary still names the chosen item after the filter was cleared');
  await press(ui, q(ui, '[data-ibpick="IronBar"]'));
  assert.match(q(ui, '#gt-sel').textContent, /Iron Bar/, 'choosing another item must update the summary');
  assert.ok(!/Rattler/.test(q(ui, '#gt-sel').textContent));
});
