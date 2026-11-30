// Unlock all listed (#1303): on the Not owned view of Customizations, one button unlocks every listed cosmetic that has unlock data in one request, entitlement ones included,
// after a question that says plainly that the game may remove the ones the account does not own the next time it loads the save. The result says how many were unlocked.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const fixtureState = () => JSON.parse(fs.readFileSync(process.env.UI_FIXTURES_FILE || path.join(process.env.UI_FIXTURES_DIR || path.join(path.dirname(fileURLToPath(import.meta.url)), 'fixtures'), 'ui-fixtures.json'), 'utf8'))['/api/save/state'].body;
const FREE = { saveBlocked: false, blockReason: '', dirty: false };

const row = (o) => ({ id: 'X', name: 'X', group: 'Other cosmetics', groupId: 'other', learned: false, inInventory: false, inCatalog: true, unlockable: true, unlocked: false, ...o });
const cust = (extra = {}) => ({ libraryAvailable: true, libraryCount: 2, groups: [{ id: 'other', name: 'Other cosmetics', count: 6, requirement: 'Entitlement controlled' }],
  rows: [
    row({ id: 'Own_Unlocked', name: 'Unlocked one', unlocked: true }),
    row({ id: 'Own_Inv', name: 'In a backpack', inInventory: true }),
    row({ id: 'Plain_One', name: 'Plain one' }),
    row({ id: 'Plain_Two', name: 'Plain two' }),
    row({ id: 'MTX_Store', name: 'Store one', entitlement: true }),
    row({ id: 'NoData', name: 'No data', unlockable: false }),
  ], ...extra });
const post = (r = { ok: true, added: 3, cosmetics: 3, entitlement: 1 }) => ({ '/api/player/customizations/unlock': r });

async function open(c = cust(), p = post()) {
  const ui = await boot({ get: { '/api/player/customizations': c, '/api/save/state': { ...fixtureState(), ...FREE } }, post: p });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:customizations"]'); await ui.settle();
  return ui;
}
const notOwned = async (ui) => { ui.click('[data-ctf="missing"]'); await ui.settle(); };
const unlockPosts = (ui) => ui.posted.filter((p) => p.path === '/api/player/customizations/unlock').map((p) => p.body);

test('the button is only on the Not owned view, counts the listed cosmetics that can be unlocked, and says how many need an entitlement', async () => {
  const ui = await open();
  assert.equal(ui.doc.querySelector('[data-act="ctUnlockListed"]'), null, 'not on the All view');
  ui.click('[data-ctf="have"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-act="ctUnlockListed"]'), null, 'not on the owned view');
  await notOwned(ui);
  const b = ui.doc.querySelector('[data-act="ctUnlockListed"]');
  assert.ok(b, 'on the Not owned view');
  assert.equal(b.textContent, 'Unlock all listed (3)', 'two ordinary and one store cosmetic; the one with no unlock data is not counted');
  assert.ok(ui.doc.querySelector('#cthead').textContent.includes('1 of them needs an account entitlement'));
  ui.dom.window.close();
});

test('the list follows the filter on the page: only what is listed is unlocked', async () => {
  const ui = await open();
  await notOwned(ui);
  ui.doc.querySelector('#ctq').value = 'plain';
  ui.click('[data-act="ctfilter"]'); await ui.settle();
  assert.equal(ui.doc.querySelector('[data-act="ctUnlockListed"]').textContent, 'Unlock all listed (2)');
  assert.ok(!ui.doc.querySelector('#cthead').textContent.includes('needs an account entitlement'), 'no entitlement cosmetic is listed now');
  ui.click('[data-act="ctUnlockListed"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ ids: ['Plain_One', 'Plain_Two'] }]);
  ui.dom.window.close();
});

test('the question says the game may remove the entitlement ones, and a cancelled question writes nothing', async () => {
  const ui = await open();
  await notOwned(ui);
  ui.click('[data-act="ctUnlockListed"]'); await ui.settle();
  const q = ui.doc.querySelector('#ask').textContent;
  assert.ok(q.includes('Unlock 3 cosmetics?'), q);
  assert.ok(q.includes('1 of them needs an account entitlement') && q.includes('the game may remove the ones your account does not own the next time it loads the save'), q);
  assert.ok(!/clos(e|ed|ing) the game|game (must|has to) be closed/i.test(q), 'no requirement that the game is closed: ' + q);
  ui.click('[data-act="askNo"]'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [], 'a cancelled question sends nothing');
  ui.dom.window.close();
});

test('one request carries the listed ids, entitlement ones included, and the toast says how many were unlocked (an amber warning that stays when some need an entitlement)', async () => {
  const ui = await open();
  await notOwned(ui);
  ui.click('[data-act="ctUnlockListed"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  assert.deepEqual(unlockPosts(ui), [{ ids: ['Plain_One', 'Plain_Two', 'MTX_Store'] }]);
  const t = ui.doc.querySelector('#toast .d-toast');
  assert.ok(t.classList.contains('part') && !t.classList.contains('err'), t.className);
  assert.ok(t.textContent.startsWith('Unlocked 3 customizations. 1 of them needs an account entitlement: the game may remove the ones your account does not own the next time it loads the save.'), t.textContent);
  ui.dom.window.close();
});

test('with no entitlement cosmetic in the answer the toast is a plain result; with nothing added it says so', async () => {
  const ui = await open(cust(), post({ ok: true, added: 2, cosmetics: 2, entitlement: 0 }));
  await notOwned(ui);
  ui.click('[data-act="ctUnlockListed"]'); await ui.settle();
  ui.click('#aok'); await ui.settle();
  const t = ui.doc.querySelector('#toast .d-toast');
  assert.equal(t.className, 'd-toast');
  assert.equal(t.textContent, 'Unlocked 2 customizations');
  const ui2 = await open(cust(), post({ ok: true, added: 0, cosmetics: 0, entitlement: 0, skipped: 'x' }));
  await notOwned(ui2);
  ui2.click('[data-act="ctUnlockListed"]'); await ui2.settle();
  ui2.click('#aok'); await ui2.settle();
  assert.equal(ui2.doc.querySelector('#toast .d-toast').textContent, 'Nothing new to unlock in that list.');
  ui.dom.window.close();
  ui2.dom.window.close();
});

test('no button when the save has no customization library or when nothing listed can be unlocked', async () => {
  const ui = await open(cust({ libraryAvailable: false, libraryCount: 0 }));
  await notOwned(ui);
  assert.equal(ui.doc.querySelector('[data-act="ctUnlockListed"]'), null);
  const c = cust(); c.rows = c.rows.filter((r) => !r.unlockable || r.unlocked || r.inInventory);
  const ui2 = await open(c);
  await notOwned(ui2);
  assert.equal(ui2.doc.querySelector('[data-act="ctUnlockListed"]'), null, 'nothing to unlock: no button');
  ui.dom.window.close();
  ui2.dom.window.close();
});
