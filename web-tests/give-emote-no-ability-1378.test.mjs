// #1378: Give item and the care package editor: an emote whose ability the game removed (game 1.6.0.0: the emote table still names it, its package is gone) can be given but does
// nothing when used, so the box under the picker says so, in the place where the augments note of #1360 is shown. Display only: the give request is unchanged. The catalog the editor
// serves marks such an emote with "abilityRemoved": true.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const CATALOG = [
  { id: 'Emote_Gone', name: 'Heartbeat of War', category: 'emotes', abilityRemoved: true },
  { id: 'Emote_Fine', name: 'Wave', category: 'emotes' },
  { id: 'Helm_1', name: 'Plain Helm', category: 'clothing' },
];
const INV = { items: [], inventories: [{ id: 1, inventory_type: 0, max_item_count: 5, max_item_volume: 1000 }], templates: [] };
const FIT = { template_id: 'Helm_1', kind: 'clothing', limit: 1, options: [{ id: 'Aug_A', name: 'Plate', effects: [] }], applied: [] };
const text = (el) => el.textContent.replace(/\s+/g, ' ').trim();
const OK = { ok: true, requested: 1, given: 1, reason: '', limit: '', outcome: 'written' };
async function openGive() {
  const ui = await boot({ get: { '/api/catalog/items': CATALOG, '/api/player/inventory': INV }, post: { '/api/items/augment-options': FIT, '/api/player/give': OK } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  return ui;
}
async function pick(ui, label) {
  const box = ui.doc.querySelector('#gt');
  box.value = label;
  box.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
}

test('#1378: Give item says an emote with no ability does nothing, and asks the server nothing about augments for it', async () => {
  const ui = await openGive();
  await pick(ui, 'Heartbeat of War');
  const note = ui.doc.querySelector('#gaug .emote-noability');
  assert.ok(note, 'the note is in the box under the picker');
  assert.equal(text(note), 'Does nothing in game 1.6.0 (its ability was removed). It can still be given.');
  assert.equal(note.getAttribute('title'), 'Emote_Gone', 'the id is the tooltip');
  assert.equal(ui.doc.querySelector('#gaug .augbox'), null, 'no augment slots for an emote');
  assert.equal(ui.posted.filter((p) => p.path === '/api/items/augment-options').length, 0, 'the display needs no request');
});

test('#1378: no note for an emote that works, for other items, or after the picker moves on', async () => {
  const ui = await openGive();
  await pick(ui, 'Wave');
  assert.equal(ui.doc.querySelector('.emote-noability'), null, 'an emote with its ability has no note');
  await pick(ui, 'Heartbeat of War');
  assert.ok(ui.doc.querySelector('.emote-noability'));
  await pick(ui, 'Plain Helm');
  assert.equal(ui.doc.querySelector('.emote-noability'), null, 'the note goes when another item is picked');
  assert.ok(ui.doc.querySelector('#gaug .augbox'), 'and the augments block of that item is there');
  await pick(ui, 'Heartbeat of War');
  await pick(ui, '');
  assert.equal(ui.doc.querySelector('.emote-noability'), null, 'and when the picker is emptied');
});

test('#1378: giving the emote is not blocked: the request is the one every item sends', async () => {
  const ui = await openGive();
  await pick(ui, 'Heartbeat of War');
  ui.doc.querySelector('#gq').value = '1';
  ui.click('[data-act="give"]'); await ui.settle();
  const sent = ui.posted.filter((p) => p.path === '/api/player/give');
  assert.equal(sent.length, 1, 'one request');
  assert.equal(sent[0].body.template_id, 'Emote_Gone');
  assert.equal(sent[0].body.quantity, 1);
});
