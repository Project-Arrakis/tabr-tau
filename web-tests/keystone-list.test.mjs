// The keystone list of the Specializations dossier (#1379): under the Keystones bar, the keystones of the selected specialization, each marked Earned or Not earned, as many as the bar's total
// and as many earned as its count. Read only: it draws what the specialization read holds, as text (never markup), and sends nothing.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { lccDir, load } from './lcc-load.mjs';

const k = (id, name, earned) => ({ id, name, earned });
function resp(over = {}) {
  const crafting = [
    k('Crafting_CraftingKeystone_ArmoirAugmentSlots10', 'Garment Augmentation Limit', true),
    k('Crafting_CraftingKeystone_RefiningYield12', 'Superior Spice Yield', false),
    k('Crafting_CraftingKeystone_RecyclingYield14', 'Recycling Yield', true),
    k('Crafting_CraftingKeystone_Odd', '', false),
  ];
  const row = (track, number, keystones, notInSave) => ({ track, number, xp: 100, level: 1, keystoneOwned: keystones.filter((x) => x.earned).length, keystoneTotal: keystones.length, granted: false, keystones, keystonesNotInSave: notInSave });
  return {
    maxXp: 44182, resetCount: 1, tracks: ['Combat', 'Crafting', 'Exploration', 'Gathering', 'Sabotage'], unassigned: [],
    rows: [row('Combat', 4, [k('Combat_CombatKeystone_SkillPoint1', 'Skill Points', false)], 46), row('Crafting', 1, crafting, 43), row('Exploration', 3, [], 47), row('Gathering', 2, [], 47), row('Sabotage', 5, [], 47)],
    ...over,
  };
}

function draw(r, sel = 'crafting') {
  const { dom, w } = load();
  dom.window.eval(fs.readFileSync(path.join(lccDir, 'lcc-spec.js'), 'utf8'));
  const S = w.LCCS;
  S.state.sel = sel;
  S.state.keysOpen = false;
  const box = w.document.createElement('div');
  w.document.body.appendChild(box);
  const vm = S.readSpecs(r, null);
  S.mount(box, vm, {});
  return { S, w, box, vm, redraw: () => S.mount(box, vm, {}) };
}
const txt = (e) => (e ? e.textContent.replace(/\s+/g, ' ').trim() : null);

test('the list sits right under the Keystones bar, is closed to begin with, and says how many are earned and not earned', () => {
  const d = draw(resp());
  const list = d.box.querySelector('#lcs-keylist');
  assert.ok(list, 'the list is there');
  assert.equal(list.tagName, 'DETAILS');
  assert.equal(list.open, false);
  assert.equal(txt(list.querySelector('summary')), 'KEYSTONE LIST · 2 EARNED · 2 NOT EARNED');
  const dossier = d.box.querySelector('.lcc-sp-dossier');
  const bar = dossier.querySelector('.lcc-sp-keybar');
  assert.ok(bar, 'the Keystones bar');
  // after the progress block that holds the bar, before the level scale
  const kids = [...dossier.children];
  assert.ok(kids.indexOf(bar.closest('.lcc-sp-prog')) < kids.indexOf(list), 'the list comes after the bar');
  assert.ok(kids.indexOf(list) < kids.indexOf(dossier.querySelector('.lcc-sp-scale')), 'and before the level scale');
  assert.equal(txt(dossier.querySelector('#lcs-keys')), '2 / 4', 'the bar the list matches');
});

test('every keystone is a row with its name, its id, and the words Earned or Not earned, in the order given', () => {
  const d = draw(resp());
  const rows = [...d.box.querySelectorAll('.lcc-sp-kl-row')];
  assert.equal(rows.length, 4, 'as many as the bar total');
  assert.equal(rows.filter((r) => r.dataset.earned === 'true').length, 2, 'as many earned as the bar count');
  assert.deepEqual(rows.map((r) => r.dataset.id), ['Crafting_CraftingKeystone_ArmoirAugmentSlots10', 'Crafting_CraftingKeystone_RefiningYield12', 'Crafting_CraftingKeystone_RecyclingYield14', 'Crafting_CraftingKeystone_Odd']);
  assert.deepEqual(rows.map((r) => txt(r.querySelector('.lcc-sp-kl-state'))), ['Earned', 'Not earned', 'Earned', 'Not earned']);
  assert.equal(txt(rows[0].querySelector('.lcc-sp-kl-name')), 'Garment Augmentation Limit');
  assert.equal(txt(rows[0].querySelector('.lcc-sp-kl-id')), 'Crafting_CraftingKeystone_ArmoirAugmentSlots10');
  // a keystone the game has no name for shows its id, once
  assert.equal(txt(rows[3].querySelector('.lcc-sp-kl-name')), 'Crafting_CraftingKeystone_Odd');
  assert.equal(rows[3].querySelector('.lcc-sp-kl-id'), null);
  // the marks are decoration; the words carry the meaning
  for (const r of rows) assert.equal(r.querySelector('.lcc-sp-kl-mark').getAttribute('aria-hidden'), 'true');
});

test('the list follows the selected specialization', () => {
  const d = draw(resp(), 'combat');
  const rows = [...d.box.querySelectorAll('.lcc-sp-kl-row')];
  assert.deepEqual(rows.map((r) => r.dataset.id), ['Combat_CombatKeystone_SkillPoint1']);
  assert.equal(txt(d.box.querySelector('#lcs-keylist summary')), 'KEYSTONE LIST · 0 EARNED · 1 NOT EARNED');
  assert.equal(d.box.querySelector('#lcs-keylist').dataset.track, 'combat');
});

test('a specialization with no keystone in the save says so, and the open state is kept when the view is drawn again', () => {
  const d = draw(resp(), 'gathering');
  assert.equal(txt(d.box.querySelector('#lcs-keylist summary')), 'KEYSTONE LIST · NONE IN THIS SAVE');
  assert.equal(d.box.querySelectorAll('.lcc-sp-kl-row').length, 0);
  assert.match(txt(d.box.querySelector('#lcs-keylist-none')), /holds no keystone for this specialization/);
  d.box.querySelector('#lcs-keylist').open = true;
  d.box.querySelector('#lcs-keylist').dispatchEvent(new d.w.Event('toggle'));
  d.redraw();
  assert.equal(d.box.querySelector('#lcs-keylist').open, true, 'opened once, it stays open after a redraw');
});

test('the note about keystones the game lists but this save does not hold is there with the count, and only then', () => {
  const d = draw(resp());
  assert.match(txt(d.box.querySelector('#lcs-keylist-more')), /^The game lists 43 more keystones for this specialization that this save’s keystone list does not hold\. They are not counted above\.$/);
  const r = resp();
  r.rows[1].keystonesNotInSave = 0;
  assert.equal(draw(r).box.querySelector('#lcs-keylist-more'), null);
  r.rows[1].keystonesNotInSave = 1;
  assert.match(txt(draw(r).box.querySelector('#lcs-keylist-more')), /^The game lists 1 more keystone .* It is not counted above\.$/);
});

test('an answer with no keystone list draws no list, and the page is otherwise the same', () => {
  const r = resp();
  for (const row of r.rows) { delete row.keystones; delete row.keystonesNotInSave; }
  const d = draw(r);
  assert.equal(d.box.querySelector('#lcs-keylist'), null);
  assert.ok(d.box.querySelector('.lcc-sp-keybar'));
});

test('a name or id from a save is text, never markup, and the list sends and writes nothing', () => {
  const r = resp();
  r.rows[1].keystones[1] = k('Crafting_<img src=x onerror=alert(1)>', '<b>bold</b>', false);
  const d = draw(r);
  assert.equal(d.box.querySelector('#lcs-keylist img'), null);
  assert.equal(d.box.querySelector('#lcs-keylist b'), null);
  assert.match(txt(d.box.querySelectorAll('.lcc-sp-kl-name')[1]), /<b>bold<\/b>/);
  // no button, link or form inside the list: nothing in it can send a request
  assert.equal(d.box.querySelectorAll('#lcs-keylist button, #lcs-keylist a, #lcs-keylist form, #lcs-keylist [data-act]').length, 0);
});

test('the styles of the list keep the text floor (names 12 px, other text 11 px) and live in the view\'s own scope', () => {
  const css = fs.readFileSync(path.join(lccDir, 'lcc-spec.css'), 'utf8').replace(/\r/g, '');
  for (const [sel, min] of [['.lcc-sp-kl-name', 12], ['.lcc-sp-kl-sum', 12], ['.lcc-sp-kl-id', 11], ['.lcc-sp-kl-state', 11], ['.lcc-sp-kl-note', 12]]) {
    const m = new RegExp('^' + sel.replace(/\./g, '\\.') + ' \\{[^}]*font: \\d+ ([\\d.]+)px', 'm').exec(css);
    assert.ok(m, sel + ' has a font');
    assert.ok(Number(m[1]) >= min, sel + ' is ' + m[1] + ' px');
  }
});
