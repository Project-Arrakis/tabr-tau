// #1399: shields, power packs and vehicle PSUs (game 1.6.0.0) take augments. The page draws the same Augments block for them as for clothing and weapons, with the number of slots the
// server says (1, 1 and 2) and only the augments it offers, in Give item, in the queue and in an inventory item's Augments card; a PSU says it must be in the character's inventory.
// The server's answers are fed to the real page code (jsdom); the compatibility itself is checked by the Go tests.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const FIX = JSON.parse(fs.readFileSync(path.join(process.env.UI_FIXTURES_DIR || path.join(here, 'fixtures'), 'ui-fixtures.json'), 'utf8'));
const text = (el) => el.textContent.replace(/\s+/g, ' ').trim();

const SHIELD = 'HoltzmanShieldActiveDrain_Unique_01', PSU = 'BuggyGenerator_PolarCap_6_Unique', HELM = 'Helm_1';
const fits = {
  [SHIELD]: { template_id: SHIELD, kind: 'shield', limit: 1, options: [{ id: 'T6_Augment_Shield1', name: 'Field Reinforcement Module', effects: ['Shield +10%'], minGrade: 3 }, { id: 'T6_Augment_Shield2', name: 'Field Recovery Regulator', effects: [] }], applied: [], unfitted: [] },
  [PSU]: { template_id: PSU, kind: 'vehiclePsu', limit: 2, options: [{ id: 'T6_Augment_Vehicle_Armor1', name: 'Hardcase Plating', effects: [] }, { id: 'T6_Augment_Vehicle_GroundHandling1', name: 'Terrainmaster Handling Kit', effects: [] }], applied: [{ id: 'T6_Augment_Vehicle_Armor1', name: 'Hardcase Plating', quality: '3' }], unfitted: [] },
  [HELM]: { template_id: HELM, kind: 'clothing', limit: 2, options: [{ id: 'Aug_A', name: 'Plate', effects: [] }], applied: [], unfitted: [] },
};
async function page() {
  const inv = JSON.parse(JSON.stringify(FIX['/api/player/inventory'].body));
  const row = (id, template_id, aug_limit) => ({ id, inventory_id: 1, inventory_name: 'Backpack', position_index: id, template_id, stack_size: 1, quality_level: 6, durability: null, max_durability: null, augments: [], aug_limit });
  inv.items = [row(11, SHIELD, 1), row(12, PSU, 2), row(13, HELM, 2), row(14, 'PowerPack_Unique_Regen_05', 0)];
  inv.templates = [SHIELD, PSU, HELM, 'PowerPack_Unique_Regen_05'];
  const ui = await boot({ get: { '/api/player/inventory': inv }, post: {} });
  // the options come from the template or the item the page asks about
  const orig = ui.w.fetch;
  ui.w.fetch = async (p, opt = {}) => {
    const u = new URL(p, 'http://127.0.0.1:8090');
    if (u.pathname === '/api/items/augment-options' && opt.body) {
      const b = JSON.parse(opt.body), t = b.template_id || ({ 11: SHIELD, 12: PSU, 13: HELM }[b.item_id]);
      ui.posted.push({ path: u.pathname, body: b });
      return { ok: true, status: 200, statusText: 'OK', json: async () => fits[t] };
    }
    return orig(p, opt);
  };
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  return ui;
}
async function pick(ui, t) {
  ui.doc.querySelector('#gt').value = t;
  ui.doc.querySelector('#gt').dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
}

test('#1399: Give item draws one slot for a shield and two for a PSU, with the augments the server offers', async () => {
  const ui = await page();
  await pick(ui, SHIELD);
  let box = ui.doc.querySelector('#gaug');
  assert.deepEqual([...box.querySelectorAll('.aug-slots select')].map((s) => s.id), ['ga0'], 'a shield holds one augment');
  assert.deepEqual([...box.querySelectorAll('#ga0 option')].map((o) => o.value), ['', 'T6_Augment_Shield1', 'T6_Augment_Shield2'], 'only the shield augments');
  assert.equal(box.querySelector('.aug-psu'), null, 'no PSU note on a shield');
  assert.deepEqual([...box.querySelectorAll('#ga0 option')].map((o) => o.textContent), ['(none)', 'Field Reinforcement Module (Shield +10%) [from grade 3]', 'Field Recovery Regulator'], 'the minimum grade is shown when there is one');
  await pick(ui, PSU);
  box = ui.doc.querySelector('#gaug');
  assert.deepEqual([...box.querySelectorAll('.aug-slots select')].map((s) => s.id), ['ga0', 'ga1'], 'a PSU holds two');
  assert.deepEqual([...box.querySelectorAll('#ga1 option')].map((o) => o.value), ['', 'T6_Augment_Vehicle_Armor1', 'T6_Augment_Vehicle_GroundHandling1']);
  assert.match(text(box.querySelector('.aug-psu')), /must be in the character's inventory/);
  await pick(ui, HELM);
  assert.equal(ui.doc.querySelector('#gaug .aug-psu'), null, 'clothing has no PSU note');
  assert.equal(ui.doc.querySelectorAll('#gaug .aug-slots select').length, 2);
});

test('#1399: an item with no slots (a Mk5 power pack) draws no block', async () => {
  const ui = await page();
  const orig = ui.w.fetch;
  ui.w.fetch = async (p, opt = {}) => (new URL(p, 'http://127.0.0.1:8090').pathname === '/api/items/augment-options' && JSON.parse(opt.body).template_id === 'PowerPack_Unique_Regen_05'
    ? { ok: true, status: 200, statusText: 'OK', json: async () => ({ template_id: 'PowerPack_Unique_Regen_05', kind: 'other', limit: 0, options: [], applied: [] }) } : orig(p, opt));
  await pick(ui, 'PowerPack_Unique_Regen_05');
  assert.equal(ui.doc.querySelector('#gaug .augbox'), null);
});

test('#1399: the queue takes the augments picked for a shield and a PSU', async () => {
  const ui = await page();
  await pick(ui, PSU);
  ui.doc.querySelector('#ga0').value = 'T6_Augment_Vehicle_Armor1'; ui.doc.querySelector('#ga1').value = 'T6_Augment_Vehicle_GroundHandling1'; ui.doc.querySelector('#gag').value = '4';
  ui.click('[data-act="queueAdd"]'); await ui.settle();
  await pick(ui, SHIELD);
  ui.doc.querySelector('#ga0').value = 'T6_Augment_Shield2';
  ui.click('[data-act="queueAdd"]'); await ui.settle();
  ui.click('[data-act="queueGive"]'); await ui.settle();
  const give = ui.posted.filter((p) => p.path === '/api/player/give-items').map((p) => p.body.items.map((i) => ({ t: i.template_id, a: i.augments, g: i.grade })));
  assert.deepEqual(give, [[{ t: PSU, a: ['T6_Augment_Vehicle_Armor1', 'T6_Augment_Vehicle_GroundHandling1'], g: 4 }, { t: SHIELD, a: ['T6_Augment_Shield2'], g: 5 }]]);
});

test('#1399: the Augments button and card of an inventory shield and PSU, and the PSU note on the card', async () => {
  const ui = await page();
  const buttons = [...ui.doc.querySelectorAll('[data-act="augEdit"]')].map((b) => b.getAttribute('data-id'));
  assert.deepEqual(buttons, ['11', '12', '13'], 'the Mk5 power pack (no slots) has no button');
  ui.click('[data-act="augEdit"][data-id="12"]'); await ui.settle();
  let card = ui.doc.querySelector('#au0').closest('.card');
  assert.equal(card.querySelectorAll('.aug-slots select').length, 2);
  assert.equal(card.querySelector('#au0').value, 'T6_Augment_Vehicle_Armor1', 'the augment already on the PSU is preselected');
  assert.match(text(card.querySelector('.aug-psu')), /must be in the character's inventory/);
  ui.doc.querySelector('#au1').value = 'T6_Augment_Vehicle_GroundHandling1';
  ui.click('[data-act="augApply"]'); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/items/augment').map((p) => p.body), [{ item_id: 12, augments: ['T6_Augment_Vehicle_Armor1', 'T6_Augment_Vehicle_GroundHandling1'], grade: 5, unlock_slots: true }]);
  ui.click('[data-act="augEdit"][data-id="11"]'); await ui.settle();
  card = ui.doc.querySelector('#au0').closest('.card');
  assert.equal(card.querySelectorAll('.aug-slots select').length, 1);
  assert.equal(card.querySelector('.aug-psu'), null);
});

// #1428: an Apply that changed nothing (the item already had these augments) is answered changed:false with a note. The page shows the note as a note, not "Augments set", and not as
// something waiting to be saved; an answer that changed something reads as before.
async function applyWith(answer) {
  const ui = await page();
  const orig = ui.w.fetch;
  ui.w.fetch = async (p, opt = {}) => {
    if (new URL(p, 'http://127.0.0.1:8090').pathname === '/api/items/augment') {
      ui.posted.push({ path: '/api/items/augment', body: JSON.parse(opt.body) });
      return { ok: true, status: 200, statusText: 'OK', json: async () => answer };
    }
    return orig(p, opt);
  };
  ui.click('[data-act="augEdit"][data-id="12"]'); await ui.settle();
  ui.click('[data-act="augApply"]'); await ui.settle();
  return ui;
}

test('#1428: Apply with nothing changed shows the server\'s note as a note, not "Augments set"', async () => {
  const note = 'The item already has exactly these augments, so nothing was changed.';
  const ui = await applyWith({ ok: true, augments: 1, slotsUnlocked: 0, changed: false, note });
  const toasts = [...ui.doc.querySelectorAll('#toast .d-toast')];
  assert.equal(toasts.length, 1, 'one message');
  assert.equal(text(toasts[0]), note);
  assert.ok(toasts[0].classList.contains('warn') && toasts[0].classList.contains('note') && !toasts[0].classList.contains('err'), 'a note, not a success and not an error');
  assert.ok(!text(ui.doc.querySelector('#toast')).includes('Augments set'));
});

test('#1428: Apply that changed something still says "Augments set"', async () => {
  const ui = await applyWith({ ok: true, augments: 2, slotsUnlocked: 1, changed: true });
  const t = text(ui.doc.querySelector('#toast'));
  assert.match(t, /Augments set \(2\), 1 slot keystones unlocked/);
});
