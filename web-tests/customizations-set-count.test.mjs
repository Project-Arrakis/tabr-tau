// Each set card of Player > Customizations says how many of its cosmetics the character has ("x of N unlocked"), counted the way the Unlocked or in inventory chip counts (#1302).
// A set with nothing left for Unlock set to do is marked and its button is dimmed; a set that still has something to unlock, or only an entitlement cosmetic missing, keeps its button.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const row = (o) => ({ id: 'X', name: 'X', group: 'A', groupId: 'a', learned: false, inInventory: false, inCatalog: true, unlockable: true, unlocked: false, ...o });
const cust = (extra = {}) => ({ libraryAvailable: true, libraryCount: 5,
  groups: [{ id: 'a', name: 'Set A', count: 2, requirement: '' }, { id: 'b', name: 'Set B', count: 3, requirement: '' }, { id: 'c', name: 'Set C', count: 2, requirement: 'Entitlement controlled' },
    { id: 'd', name: 'Set D', count: 1, requirement: '' }, { id: 'e', name: 'Set E', count: 2, requirement: 'Requires Lost Harvest' }],
  rows: [
    row({ id: 'A1', groupId: 'a', unlocked: true }), row({ id: 'A2', groupId: 'a', unlocked: true }), // complete, all in the library
    row({ id: 'B1', groupId: 'b', unlocked: true }), row({ id: 'B2', groupId: 'b', inInventory: true }), row({ id: 'B3', groupId: 'b' }), // 2 of 3 (one only in an inventory)
    row({ id: 'C1', groupId: 'c', unlocked: true }), row({ id: 'MTX_C2', groupId: 'c', entitlement: true }), // an entitlement cosmetic is missing
    row({ id: 'D1', groupId: 'd', inInventory: true }), // all owned, one only in an inventory: Unlock set can still add it to the library
    row({ id: 'E1', groupId: 'e', unlocked: true }), row({ id: 'E2', groupId: 'e', unlockable: false }), // one has no unlock data
  ], ...extra });

async function open(c) {
  const ui = await boot({ get: { '/api/player/customizations': c } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:customizations"]'); await ui.settle();
  return ui;
}
const count = (ui, id) => ui.doc.querySelector(`[data-setcount="${id}"]`).textContent;
const btn = (ui, id) => ui.doc.querySelector(`.setcard [data-act="ctUnlockSet"][data-id="${id}"], .setcard [data-setdone="${id}"]`);

test('a set card says x of N unlocked, counted like the Unlocked or in inventory chip', async () => {
  const ui = await open(cust());
  assert.equal(count(ui, 'a'), '2 of 2 unlocked');
  assert.equal(count(ui, 'b'), '2 of 3 unlocked');
  assert.equal(count(ui, 'c'), '1 of 2 unlocked · Entitlement controlled', 'the note stays, the count shows');
  assert.equal(count(ui, 'd'), '1 of 1 unlocked');
  assert.equal(count(ui, 'e'), '1 of 2 unlocked · Requires Lost Harvest');
  const sum = ['a', 'b', 'c', 'd', 'e'].reduce((n, id) => n + Number(count(ui, id).split(' ')[0]), 0);
  assert.ok(ui.doc.querySelector('#cthead').textContent.includes(`Unlocked or in inventory (${sum})`), 'the cards add up to the chip');
  ui.dom.window.close();
});

test('a set with nothing left to unlock is marked and its Unlock set button is dimmed; the others keep the button', async () => {
  const ui = await open(cust());
  assert.ok(btn(ui, 'a').disabled, 'complete: dimmed');
  assert.ok(ui.doc.querySelector('#ctdone-a').textContent.includes('Nothing left to unlock'));
  assert.equal(btn(ui, 'a').getAttribute('aria-describedby'), 'ctdone-a');
  for (const id of ['b', 'c', 'd', 'e']) { assert.ok(!btn(ui, id).disabled, id + ' keeps its button'); assert.equal(ui.doc.querySelector('#ctdone-' + id), null); }
  assert.equal(ui.doc.querySelector('.setcard [data-act="ctUnlockSet"][data-id="a"]'), null, 'the dimmed button carries no action, so nothing can ask or write');
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/customizations/unlock').length, 0);
  ui.dom.window.close();
});

test('a save with no customization library counts what is in an inventory and has no Unlock set buttons', async () => {
  const c = cust({ libraryAvailable: false, libraryCount: 0 });
  c.rows = c.rows.map((r) => ({ ...r, unlocked: false })); // the server marks nothing unlocked when it cannot read the library
  const ui = await open(c);
  assert.equal(count(ui, 'a'), '0 of 2 in inventory');
  assert.equal(count(ui, 'b'), '1 of 3 in inventory');
  assert.equal(count(ui, 'd'), '1 of 1 in inventory');
  assert.equal(ui.doc.querySelectorAll('[data-act="ctUnlockSet"]').length, 0);
  ui.dom.window.close();
});
