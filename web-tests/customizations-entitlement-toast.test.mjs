// Unlocking a store or DLC cosmetic from the Customizations list writes the unlock, so its toast is an amber warning that stays until it is dismissed (the game may remove the
// unlock when it loads the save), not a red error, and the sentence about the account entitlement starts after a full stop (#1304).
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const fixtureState = () => JSON.parse(fs.readFileSync(process.env.UI_FIXTURES_FILE || path.join(process.env.UI_FIXTURES_DIR || path.join(path.dirname(fileURLToPath(import.meta.url)), 'fixtures'), 'ui-fixtures.json'), 'utf8'))['/api/save/state'].body;
const FREE = { saveBlocked: false, blockReason: '', dirty: false };
const WAITING = { saveBlocked: true, blockReason: 'A world is loaded.', dirty: true };

const row = (o) => ({ id: 'X', name: 'X', group: 'Atreides', groupId: 'atreides', learned: false, inInventory: false, inCatalog: true, unlockable: true, ...o });
const cust = { libraryAvailable: true, libraryCount: 5, groups: [{ id: 'atreides', name: 'Atreides', count: 2, requirement: '' }],
  rows: [row({ id: 'B1C3_Atre_Sword', name: 'Sword' }), row({ id: 'MTX_Atre_Rifle', name: 'Store rifle', entitlement: true })] };
const WARNING = 'This cosmetic needs an account entitlement. If your account does not own it the game removes the unlock when it loads the save.';

async function open(post, state = FREE) {
  const ui = await boot({ get: { '/api/player/customizations': cust, '/api/save/state': { ...fixtureState(), ...state } }, post: { '/api/player/customizations/unlock': post } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:customizations"]'); await ui.settle();
  return ui;
}

test('an entitlement cosmetic that was unlocked says so as an amber warning that stays, with a full stop after the count', async () => {
  const ui = await open({ ok: true, added: 1, warning: WARNING });
  ui.click('#ctout [data-act="ctUnlock"][data-ent="1"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  const t = ui.doc.querySelector('#toast .d-toast');
  assert.ok(t, 'a toast is shown');
  assert.ok(t.classList.contains('part') && t.classList.contains('warn'), 'an amber warning: ' + t.className);
  assert.ok(!t.classList.contains('err') && !t.classList.contains('bad'), 'not a red error: ' + t.className);
  assert.equal(t.getAttribute('role'), 'status');
  assert.ok(t.querySelector('button.x'), 'it stays until it is dismissed');
  assert.equal(t.textContent.replace(/\u00d7$/, ''), 'Unlocked 1 customization. ' + WARNING);
  ui.dom.window.close();
});

test('while the edit waits, the queued hint closes the first sentence and the entitlement sentence follows', async () => {
  const ui = await open({ ok: true, added: 1, warning: WARNING }, WAITING);
  ui.click('#ctout [data-act="ctUnlock"][data-ent="1"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  const t = ui.doc.querySelector('#toast .d-toast');
  assert.ok(t.classList.contains('part') && !t.classList.contains('err'), t.className);
  assert.equal(t.textContent.replace(/×$/, ''), 'Unlocked 1 customization (queued: written as soon as the save can be written). ' + WARNING);
  ui.dom.window.close();
});

test('an ordinary cosmetic that was unlocked says only that, as a plain result', async () => {
  const ui = await open({ ok: true, added: 1 });
  ui.click('#ctout [data-act="ctUnlock"][data-ent=""]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  const t = ui.doc.querySelector('#toast .d-toast');
  assert.equal(t.className, 'd-toast');
  assert.equal(t.textContent, 'Unlocked 1 customization');
  ui.dom.window.close();
});

test('Unlock set that skipped entitlement cosmetics is a plain result with the count, not an error or a warning', async () => {
  const ui = await open({ ok: true, added: 4, skippedEntitlement: 2 });
  ui.click('.setcard [data-act="ctUnlockSet"][data-id="atreides"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  const t = ui.doc.querySelector('#toast .d-toast');
  assert.equal(t.className, 'd-toast');
  assert.ok(t.textContent.includes('Unlocked 4 customizations') && t.textContent.includes('2 store or DLC cosmetics skipped'), t.textContent);
  ui.dom.window.close();
});
