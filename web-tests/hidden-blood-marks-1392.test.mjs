// #1392: the item the game names Blood Marks (HalloweenCoin) is in the server's catalog with "hidden": true, and no picker offers it: not the item browser or the box of Give item, not the care package
// editor's box. Display only: nothing it sends changes, the item keeps its name wherever an id is shown, and an id typed in full is still an id (the server decides what it writes).
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const CATALOG = [
  { id: 'HalloweenCoin', name: 'Blood Marks', category: 'resources', source: 'Resources', hidden: true },
  { id: 'IronBar', name: 'Iron Bar', category: 'resources', source: 'Resources' },
  { id: 'Helm_1', name: 'Plain Helm', category: 'clothing', source: 'Clothing' },
];
const INV = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
const LIMITS = { kits: 20, items: 50, name: 60, quantity: 1000000, xp: 100000000, skillPoints: 100000, fileBytes: 65536 };
const KITS = { kits: [{ name: 'Starter', items: [{ item: 'HalloweenCoin', quantity: 7 }], xp: 0, skillPoints: 0, problem: '' }], limits: LIMITS, problem: '' };
const text = (el) => el.textContent.replace(/\s+/g, ' ').trim();
const optionValues = (ui, sel) => [...ui.doc.querySelectorAll(sel + ' option')].map((o) => o.getAttribute('value'));

async function openGive() {
  const ui = await boot({ get: { '/api/catalog/items': CATALOG, '/api/player/inventory': INV, '/api/kits': KITS }, post: { '/api/player/give': { ok: true, requested: 1, given: 1, reason: '', limit: '', outcome: 'written' } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  return ui;
}

test('#1392: Give item lists no Blood Marks: not in the drop-down of the box, not as a card, not as a category count', async () => {
  const ui = await openGive();
  assert.deepEqual(optionValues(ui, '#gt-dl').sort(), ['Iron Bar', 'Plain Helm']);
  const cards = [...ui.doc.querySelectorAll('#gt-grid [data-ibpick]')].map((c) => c.dataset.ibpick).sort();
  assert.deepEqual(cards, ['Helm_1', 'IronBar']);
  assert.ok(!/blood marks|halloweencoin/i.test(text(ui.doc.querySelector('.ibrowser'))), 'the browser says nothing of it');
  const res = [...ui.doc.querySelectorAll('#gt-cat option')].find((o) => o.value === 'resources');
  assert.ok(res && /\(1\)/.test(res.textContent), 'the resources category counts one item: ' + (res && res.textContent));
  ui.dom.window.close();
});

test('#1392: typing the in-game name does not pick the hidden item; the give request for any other item is the one it was', async () => {
  const ui = await openGive();
  const box = ui.doc.querySelector('#gt');
  box.value = 'Blood Marks';
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  ui.doc.querySelector('#gq').value = '1';
  ui.click('[data-act="give"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/give').length, 0, 'the name is not an item, so nothing is sent');
  assert.ok(text(ui.doc.querySelector('#toast')).includes('is not an item'), text(ui.doc.querySelector('#toast')));
  box.value = 'Iron Bar';
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  ui.click('[data-act="give"]'); await ui.settle();
  const sent = ui.posted.filter((p) => p.path === '/api/player/give');
  assert.equal(sent.length, 1);
  assert.equal(sent[0].body.template_id, 'IronBar');
  ui.dom.window.close();
});

test('#1392: the care package editor lists no Blood Marks, and a kit that already holds the item still shows it by its name', async () => {
  const ui = await boot({ get: { '/api/catalog/items': CATALOG, '/api/kits': KITS } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:carepackage"]'); await ui.settle();
  assert.ok(text(ui.doc.querySelector('table tbody tr')).includes('7 x Blood Marks'), text(ui.doc.querySelector('table tbody tr')));
  ui.click('[data-act="kitNew"]'); await ui.settle();
  assert.deepEqual(optionValues(ui, '#kitItem-dl').sort(), ['Iron Bar', 'Plain Helm']);
  ui.dom.window.close();
});
