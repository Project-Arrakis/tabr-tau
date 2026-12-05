// #1556: in read-only mode (window.TAU_READ_ONLY === true) the clean-up that removes a card left with nothing in it must not remove the Research card before its list is drawn.
// The card is a heading, a row with the one button that writes (taken out in read-only mode) and two empty places (#rshead, #rsout) that the page fills after the card is drawn.
import test from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

test.afterEach(() => closeAll());

const rr = (id, o) => ({ itemKey: id, name: 'X', category: 'Combat', productGroup: 'Iron Products', type: 'Recipe', state: 'NotPurchased', isNew: false, unlockKind: 'recipe', unlockId: 'X', purchased: false, materialized: false, unlocked: false, needsRepair: false, actionable: true, ...o });
const research = { rows: [rr('RCP_Rifle', { name: 'Rifle' }), rr('RCP_Sand', { name: 'Sandbike', category: 'Vehicles' }), rr('RCP_Two', { name: 'Two', category: 'Vehicles' }), rr('RCP_Held', { name: 'Held', locked: true, state: 'ManuallyLocked' }), rr('RCP_Group', { name: 'Group marker', actionable: false })] };

async function open(readOnly) {
  const ui = await boot({ get: { '/api/player/research': research }, pre: (w) => { if (readOnly) w.TAU_READ_ONLY = true; } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:research"]'); await ui.settle();
  return ui;
}

test('read-only: the Research tab draws its category rail and its list from the answer, and no button that writes', async () => {
  const ui = await open(true);
  const out = ui.doc.querySelector('#rsout');
  assert.ok(out, 'the list place is in the page');
  const names = [...out.querySelectorAll('tbody tr')].map((tr) => tr.textContent);
  assert.equal(names.length, 5);
  assert.ok(names.some((t) => t.includes('Rifle')) && names.some((t) => t.includes('Sandbike')) && names.some((t) => t.includes('Two')));
  assert.ok(ui.doc.querySelectorAll('#rshead .catrail button').length > 1, 'the category rail is drawn');
  assert.ok(ui.doc.querySelector('#rshead').closest('.card'), 'the places are inside the Research card');
  assert.equal(ui.doc.querySelector('[data-act="rsAll"]'), null, 'Unlock all research is not drawn');
  assert.equal(ui.doc.querySelector('[data-act="rsUnlock"]'), null, 'no row has an Unlock button');
  assert.equal(out.querySelectorAll('button').length, 0, 'no button in the list: a locked row and a group marker say it in the State column, not with a disabled button');
  assert.equal(ui.posted.length, 0);
});

test('editor (flag off): the Research tab is as it was, with its Unlock all research button and the same list', async () => {
  const ui = await open(false);
  assert.ok(ui.doc.querySelector('[data-act="rsAll"]'), 'Unlock all research is drawn');
  assert.equal(ui.doc.querySelectorAll('#rsout tbody tr').length, 5);
});
