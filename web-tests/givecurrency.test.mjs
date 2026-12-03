// Give currency (#1392): on Player > Character > Overview, in the Money card, ONE drop-down gives Solari, House credit or Ice.
// Solari and House credit are the wallet request (/api/player/currency, currency 0 and 1); Ice is the item ProcessedIce through the ordinary give request (/api/player/give).
// The Solari in backpack row stays, and there is no Blood Marks row or request any more.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const posts = (ui, p) => ui.posted.filter((x) => x.path === p);
const WALLET = '/api/player/currency';
const GIVE = '/api/player/give';
const player = (o = {}) => ({ controllerId: 1, pawnId: 2, accountId: 1, name: 'Tester', actor: { x: 1, y: 2, z: 3 }, journey: { done: 1, total: 2 }, solari: 100, ...o });
const giveOk = (o = {}) => ({ ok: true, itemId: 0, stacks: 0, requested: 100, given: 100, reason: '', limit: '', volumeChecked: true, volumeNote: '', ...o });

async function openOverview(ui) { ui.click('[data-tab="player"]'); await ui.settle(); }
const pick = (ui, v) => { const s = ui.doc.querySelector('#curSel'); s.value = v; s.dispatchEvent(new ui.w.Event('change', { bubbles: true })); };
const amount = (ui, v) => { const el = ui.doc.querySelector('#curAmt'); el.value = v; el.dispatchEvent(new ui.w.Event('input', { bubbles: true })); };
const toastText = (ui) => ui.doc.querySelector('#toast').textContent;

test('the Money card has Solari in backpack and one Give currency drop-down with Solari, House credit and Ice, and no Blood Marks', async () => {
  const ui = await boot({ get: { '/api/player': player() } });
  await openOverview(ui);
  const opts = [...ui.doc.querySelectorAll('#curSel option')];
  assert.deepEqual(opts.map((o) => o.textContent), ['Solari', 'House credit', 'Ice']);
  assert.deepEqual(opts.map((o) => o.value), ['0', '1', 'ice']);
  assert.equal(ui.doc.querySelectorAll('#curSel').length, 1, 'one drop-down');
  assert.equal(ui.doc.querySelectorAll('[data-act="currency"]').length, 1, 'one Give button for it');
  const row = ui.doc.querySelector('#curSel').closest('.row');
  assert.equal(row.querySelector('b').textContent, 'Give currency');
  assert.equal(ui.doc.querySelector('#curAmt').value, '100');
  const money = ui.doc.querySelector('#solari').closest('.card');
  assert.ok(money.textContent.includes('Solari in backpack'), 'the backpack row is kept');
  assert.ok(ui.doc.querySelector('[data-act="solari"]'), 'with its own button');
  const text = ui.doc.querySelector('#main').textContent;
  assert.ok(!/blood marks|halloweencoin/i.test(text), 'no Blood Marks anywhere on the page');
  assert.equal(ui.doc.querySelectorAll('[data-act="bloodMarks"], #bmAmt, #bmHave').length, 0);
  assert.ok(!/relog/i.test(text), 'no relog note: the editor writes the save');
  ui.dom.window.close();
});

test('the wallet tip keeps its sentence about the backpack Solari and says what Ice is', async () => {
  const ui = await boot({ get: { '/api/player': player() } });
  await openOverview(ui);
  const tip = ui.doc.querySelector('#wallettip');
  assert.ok(tip, 'the tip exists');
  assert.ok(tip.textContent.includes('kept apart from the Solari stacks in your backpack'), tip.textContent);
  assert.ok(tip.textContent.includes('Ice') && tip.textContent.includes('Processed Ice items in your backpack'), tip.textContent);
  ui.dom.window.close();
});

test('Solari posts the wallet request with currency 0', async () => {
  const ui = await boot({ get: { '/api/player': player() }, post: { [WALLET]: { ok: true, currency: 0, before: 5, after: 105 } } });
  await openOverview(ui);
  pick(ui, '0'); amount(ui, '100');
  ui.click('[data-act="currency"]'); await ui.settle();
  assert.deepEqual(posts(ui, WALLET).map((p) => p.body), [{ currency: 0, amount: 100 }]);
  assert.equal(posts(ui, GIVE).length, 0, 'Solari is not an item give');
  assert.ok(toastText(ui).includes('Solari in wallet 5 → 105'), toastText(ui));
  ui.dom.window.close();
});

test('House credit posts the wallet request with currency 1', async () => {
  const ui = await boot({ get: { '/api/player': player() }, post: { [WALLET]: { ok: true, currency: 1, before: 0, after: 250 } } });
  await openOverview(ui);
  pick(ui, '1'); amount(ui, '250');
  ui.click('[data-act="currency"]'); await ui.settle();
  assert.deepEqual(posts(ui, WALLET).map((p) => p.body), [{ currency: 1, amount: 250 }]);
  assert.equal(posts(ui, GIVE).length, 0);
  assert.ok(toastText(ui).includes('House credit in wallet 0 → 250'), toastText(ui));
  ui.dom.window.close();
});

test('Ice goes through the give request as the item ProcessedIce, and not through the wallet', async () => {
  const ui = await boot({ get: { '/api/player': player() }, post: { [GIVE]: giveOk() } });
  await openOverview(ui);
  pick(ui, 'ice'); amount(ui, '100');
  ui.click('[data-act="currency"]'); await ui.settle();
  assert.deepEqual(posts(ui, GIVE).map((p) => p.body), [{ template_id: 'ProcessedIce', quantity: 100 }]);
  assert.equal(posts(ui, WALLET).length, 0, 'Ice is not a wallet currency');
  assert.equal(ui.posted.length, 1, 'one press is one request');
  assert.ok(toastText(ui).includes('Gave 100 Ice'), toastText(ui));
  assert.equal(ui.doc.querySelector('#toast .err'), null);
  ui.dom.window.close();
});

test('Ice that only partly fits is a warning with the real amount and the reason; a refusal is shown in the editor\'s words', async () => {
  let ui = await boot({ get: { '/api/player': player() }, post: { [GIVE]: giveOk({ requested: 9000, given: 5000, reason: 'the backpack is full', limit: 'slots' }) } });
  await openOverview(ui);
  pick(ui, 'ice'); amount(ui, '9000');
  ui.click('[data-act="currency"]'); await ui.settle();
  assert.deepEqual(posts(ui, GIVE).map((p) => p.body), [{ template_id: 'ProcessedIce', quantity: 9000 }]);
  const part = ui.doc.querySelector('#toast .part');
  assert.ok(part && part.textContent.includes('Gave 5,000 of 9,000 Ice: the backpack is full'), toastText(ui));
  ui.dom.window.close();
  ui = await boot({ get: { '/api/player': player() }, post: { [GIVE]: { __fail: 'Nothing was given: the backpack is full.', __code: 'no_room', __status: 409 } } });
  await openOverview(ui);
  pick(ui, 'ice');
  ui.click('[data-act="currency"]'); await ui.settle();
  const err = ui.doc.querySelector('#toast .err');
  assert.ok(err && err.textContent.includes('Nothing was given: the backpack is full'), toastText(ui));
  assert.ok(!toastText(ui).includes('Gave'), 'no success is claimed');
  ui.dom.window.close();
});

test('hostile values: a value of the drop-down that is none of the three sends nothing, and a bad amount is sent as it is for the editor to refuse', async () => {
  const ui = await boot({ get: { '/api/player': player() }, post: { [WALLET]: { ok: true, currency: 0, before: 0, after: 1 }, [GIVE]: giveOk() } });
  await openOverview(ui);
  const sel = ui.doc.querySelector('#curSel');
  for (const bad of ['2', '-1', '1e0', 'ProcessedIce', 'Ice', '', '<img src=x onerror=alert(1)>', '0; drop table items']) {
    const o = ui.doc.createElement('option'); o.value = bad; o.textContent = 'x'; sel.appendChild(o);
    sel.value = bad;
    ui.click('[data-act="currency"]'); await ui.settle();
    assert.equal(ui.posted.length, 0, `nothing is sent for the value ${JSON.stringify(bad)}`);
    assert.ok(ui.doc.querySelector('#toast .err'), 'the refusal is on the page');
    assert.ok(!toastText(ui).includes('<img'), 'no markup is made from a value');
  }
  assert.equal(ui.doc.querySelectorAll('#main img').length, 0);
  // an empty or non-numeric amount is posted as 0 (a number the editor refuses), never as text
  pick(ui, 'ice'); amount(ui, '');
  ui.click('[data-act="currency"]'); await ui.settle();
  assert.deepEqual(posts(ui, GIVE).map((p) => p.body), [{ template_id: 'ProcessedIce', quantity: 0 }]);
  assert.deepEqual(posts(ui, WALLET), []);
  ui.dom.window.close();
});

test('an amount the editor refuses for a wallet is shown, not swallowed', async () => {
  const ui = await boot({ get: { '/api/player': player() }, post: { [WALLET]: { __fail: 'amount must be a whole number from 1 to 1,000,000,000,000', __code: 'bad_argument', __status: 422 } } });
  await openOverview(ui);
  pick(ui, '1'); amount(ui, '-5');
  ui.click('[data-act="currency"]'); await ui.settle();
  assert.deepEqual(posts(ui, WALLET).map((p) => p.body), [{ currency: 1, amount: -5 }]);
  assert.ok(ui.doc.querySelector('#toast .err').textContent.includes('whole number'));
  ui.dom.window.close();
});
