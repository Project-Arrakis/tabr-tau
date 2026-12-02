// Read-only cold display (game 1.6.0.0): the Cold line of the Player summary next to Hydration, and the tooltip of an inventory item that has cold stats.
// Nothing here writes: the tests only look at what is drawn and at the requests the page made.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const SUMMARY = (vitals) => ({ name: 'Tester', status: 'Alive', map: 'PolarCap_1', faction: '', level: 3, xp: 100, skillPoints: null, intel: null, vitals, identity: {}, ids: {}, currency: [] });
const VITALS = { health: 100, healthMinMax: 100, hydration: 52.5, maxHydration: 100, spiceAddiction: 0, maxSpiceAddiction: 10 };
const open = async (ui) => { ui.click('[data-tab="player"]'); await ui.settle(); };
const line = (ui, label) => {
  const kv = [...ui.doc.querySelectorAll('#sumcard .kv')].find((k) => k.querySelector('b').textContent.trim() === label);
  return kv ? kv.querySelector('span').textContent.trim() : null;
};

test('the Player summary shows the cold level next to Hydration, with the frostbite stacks when there are some', async () => {
  const ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: 17.468349, frostbiteStacks: 2 }) } });
  await open(ui);
  assert.equal(line(ui, 'Hydration'), '52.5 of 100');
  assert.equal(line(ui, 'Cold'), '17.5, 2 frostbite stacks');
  const labels = [...ui.doc.querySelectorAll('#sumcard .kv b')].map((b) => b.textContent.trim());
  assert.equal(labels.indexOf('Cold'), labels.indexOf('Hydration') + 1, 'the Cold line follows the Hydration line: ' + labels.join('|'));
  ui.dom.window.close();
});

test('an empty bar reads 0.0, one stack reads "1 frostbite stack", and a save with no cold record shows a dash, not a 0', async () => {
  let ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: 0, frostbiteStacks: 0 }) } });
  await open(ui);
  assert.equal(line(ui, 'Cold'), '0.0');
  ui.dom.window.close();
  await closeAll();
  ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: 40, frostbiteStacks: 1 }) } });
  await open(ui);
  assert.equal(line(ui, 'Cold'), '40.0, 1 frostbite stack');
  ui.dom.window.close();
  await closeAll();
  ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: null, frostbiteStacks: null }) } });
  await open(ui);
  assert.equal(line(ui, 'Cold'), '-');
  ui.dom.window.close();
});

test('the page asks for nothing new and writes nothing to show the cold line', async () => {
  const ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: 5, frostbiteStacks: 0 }) } });
  await open(ui);
  assert.deepEqual(ui.posted || [], [], 'no POST was made');
  ui.dom.window.close();
});

const INV = (items) => ({ items, inventories: [{ id: 1, inventory_type: 0, max_item_count: 20, max_item_volume: 1000 }], templates: [] });
const row = (id, tpl, extra = {}) => ({ id, template_id: tpl, stack_size: 1, quality_level: 1, position_index: id, inventory_id: 1, inventory_type: 0, inventory_name: 'Backpack', durability: null, max_durability: null, augments: [], aug_limit: 0, fill: null, ...extra });

test('an inventory item with cold stats names them in its tooltip; the others keep the id alone', async () => {
  const ui = await boot({ get: { '/api/player/inventory': INV([
    row(1, 'Radiation_Suit', { cold: { protection: 10, mitigation: 0.25 } }),
    row(2, 'ExplorationSuit_Choam_06_Top', { cold: { protection: 30, mitigation: 0.1 } }),
    row(3, 'D_AdvancedStillsuit', { cold: { protection: 1.25, mitigation: 0 } }),
    row(4, 'SolarisCoin')]) } });
  await open(ui);
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  const tips = [...ui.doc.querySelectorAll('td span[title]')].map((s) => s.title).filter((t) => /Radiation_Suit|ExplorationSuit|D_AdvancedStillsuit|SolarisCoin/.test(t));
  assert.deepEqual(tips, [
    'Radiation_Suit - Cold Protection 10, Cryo Mitigation 25%',
    'ExplorationSuit_Choam_06_Top - Cold Protection 30, Cryo Mitigation 10%',
    'D_AdvancedStillsuit - Cold Protection 1.25',
    'SolarisCoin']);
  ui.dom.window.close();
});

test('the cold stage sits next to the number as an estimate in a tooltip, never as a percent; no stage and no record stay plain', async () => {
  let ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: 72.5, coldStage: 'Deep Cold', frostbiteStacks: 1 }) } });
  await open(ui);
  assert.equal(line(ui, 'Cold'), '72.5 (Deep Cold), 1 frostbite stack');
  const kv = [...ui.doc.querySelectorAll('#sumcard .kv')].find((k) => k.querySelector('b').textContent.trim() === 'Cold');
  const tip = kv.querySelector('span[title]');
  assert.ok(tip && /estimate/i.test(tip.title), 'the stage carries a tooltip that says estimate');
  assert.ok(!/%/.test(kv.textContent), 'no percent is shown');
  ui.dom.window.close();
  await closeAll();
  ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: 10.555532, coldStage: null, frostbiteStacks: 0 }) } });
  await open(ui);
  assert.equal(line(ui, 'Cold'), '10.6');
  assert.equal(ui.doc.querySelectorAll('#sumcard .kv span[title]').length, 0, 'no stage, no tooltip');
  ui.dom.window.close();
  await closeAll();
  ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, cold: null, coldStage: null, frostbiteStacks: null }) } });
  await open(ui);
  assert.equal(line(ui, 'Cold'), '-');
  ui.dom.window.close();
});
