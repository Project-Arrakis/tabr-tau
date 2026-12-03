// The Skills tab (#1418): the character's skills grouped by school and tree, with the pictures of a fixed table, rank pips as one radio group per skill (arrow keys, Home and End), a filter, folding
// trees, a sticky balance bar, Max and Reset per tree with Undo, Pay for changes charging Max and refusing it when the points are short, and the Other group. The page sends the editor's own skill
// requests (module, max, reset, points, starter) and no other. No browser engine: jsdom, hostile names, no network.
import test from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';
import { simulateSkills } from './skills-sim.mjs';

test.afterEach(() => closeAll());

const hostile = '<img src=x onerror=1>';
const m = (o) => ({ id: 'Skills.Ability.X', name: 'X', school: 'Trooper', kind: 'Ability', type: 'Ability', rank: 0, max: 3, spent: 0, ladder: [1, 4, 8], known: true, tree: 0, order: 1, top: false, ...o });
const TREES = { Trooper: ['Gunnery', 'Suspensor Training', 'Tactical Tech', 'School keys'], Mentat: ['Mental Calculus', 'Assassination', 'Tactician', 'School keys'] };
const rows = () => [
  m({ id: 'Skills.Ability.EnergyCapsule', name: 'Energy Capsule', max: 1, ladder: [2], order: 0, top: true }),
  m({ id: 'Skills.Attribute.Weaponry1', name: 'Ranged Damage ' + hostile, kind: 'Attribute', type: 'Passive', rank: 2, spent: 4, order: 1 }),
  m({ id: 'Skills.Perk.BodyShots', name: 'Center of Mass', kind: 'Perk', type: 'Technique', rank: 1, spent: 2, ladder: [2, 5, 9], order: 2 }),
  m({ id: 'Skills.Ability.SuspensorBlast', name: 'Suspensor Blast', tree: 1, order: 0, top: true, max: 1, ladder: [2] }),
  m({ id: 'Skills.Perk.Dash', name: 'Suspensor Dash', kind: 'Perk', type: 'Technique', tree: 1, order: 1, rank: 3, spent: 9, ladder: [2, 5, 9] }),
  m({ id: 'Skills.Key.Trooper1', name: 'Trooper Key', kind: 'Key', type: 'Key', tree: 3, order: 0, max: 1, ladder: [1] }),
  m({ id: 'Skills.Ability.Mind', name: 'Mind', school: 'Mentat', tree: 0, top: true, order: 0 }),
  m({ id: 'Skills.Ability.ControlSpace', name: 'Control Space', school: 'Hidden', tree: -1, max: 1, ladder: [2] }),
  m({ id: 'Skills.Attribute.Explorer6', name: 'Explorer6', school: 'Other', kind: 'Attribute', type: 'Passive', known: false, rank: 1, spent: 9, max: 0, ladder: [], tree: -1 }),
];
const sk = (o = {}) => ({ total: 100, unspent: 20, spent: 15, schools: [{ key: 'Trooper', label: 'Trooper' }, { key: 'Mentat', label: 'Mentat' }], trees: TREES, modules: rows(), resetCount: 4, ...o });
const PICS = { icons: ['sk-001', 'sk-002', '../../x', 'sk-1'], skills: { 'Skills.Ability.EnergyCapsule': 0, 'Skills.Attribute.Weaponry1': 1, 'Skills.Perk.BodyShots': 2, 'Skills.Ability.SuspensorBlast': 3, 'Skills.Perk.Dash': 99 },
  schools: { Trooper: { nav: 'school-trooper-nav', art: 'school-trooper-art' }, Mentat: { nav: '../evil', art: 'school-trooper-nav' } } };
const phone = (w) => { w.matchMedia = (s) => ({ matches: /760/.test(s), media: s, addEventListener() {}, removeEventListener() {} }); };

// extra.sim: the skill requests change the ranks the page reads back (skills-sim.mjs), as the server does; without it the page reads the same ranks again after a change
async function open(over = {}, extra = {}) {
  const data = sk(over);
  const ui = await boot({ get: { '/api/player/skills': data, '/skill-pictures/map.json': PICS, ...(extra.get || {}) }, post: { '/api/player/skills/module': { ok: true, pointsBefore: 4, pointsAfter: 8 }, '/api/player/skills/max': { ok: true, changed: 2 }, '/api/player/skills/reset': { ok: true, changed: 1, noop: false }, '/api/player/skills/points': { ok: true }, ...(extra.post || {}) }, pre: extra.pre });
  ui.freeze();
  if (extra.sim) simulateSkills(ui, data);
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:skills"]'); await ui.settle();
  await ui.settle(); // the table of pictures comes after the first draw, and the page is drawn again
  return ui;
}
const q = (ui, s) => ui.doc.querySelector(s);
const qa = (ui, s) => [...ui.doc.querySelectorAll(s)];
const click = (ui, el) => el.dispatchEvent(new ui.w.MouseEvent('click', { bubbles: true, cancelable: true }));
const key = (ui, el, k) => { el.focus(); el.dispatchEvent(new ui.w.KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true })); };
const pip = (ui, id, r) => q(ui, `[data-act="skRank"][data-id="${id}"][data-r="${r}"]`);
const modulePosts = (ui) => ui.posted.filter((p) => p.path === '/api/player/skills/module').map((p) => p.body);
const card = (ui, name) => qa(ui, '.sk-card').find((c) => c.querySelector('.sk-tog span').textContent === name);
const charge = async (ui) => { const s = q(ui, '#skCharge'); s.checked = true; s.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle(); };

test('the school tabs, the school header and the trees as cards, the top skill first, the key rows in their own card', async () => {
  const ui = await open();
  const tabs = qa(ui, '#skhead [role="tab"]');
  assert.equal(q(ui, '#skhead [role="tablist"]').getAttribute('aria-label'), 'School');
  assert.deepEqual(tabs.map((t) => t.dataset.skgrp), ['Trooper', 'Mentat', 'Other']);
  assert.deepEqual(tabs.map((t) => t.getAttribute('aria-selected')), ['true', 'false', 'false']);
  assert.deepEqual(tabs.map((t) => t.tabIndex), [0, -1, -1], 'one tab stop: the chosen tab');
  assert.equal(q(ui, '#skpanel').getAttribute('role'), 'tabpanel');
  assert.equal(q(ui, '#skpanel').getAttribute('aria-labelledby'), tabs[0].id);
  assert.equal(q(ui, '#skschool h3').textContent, 'Trooper', 'the school name is a heading');
  assert.ok(q(ui, '#skschool').textContent.includes('Gunnery'));
  const heads = qa(ui, '#skout h4');
  assert.deepEqual(heads.map((h) => h.textContent.trim()), ['Gunnery', 'Suspensor Training', 'School keys'], 'trees with skills are cards; a tree with none is not drawn');
  for (const h of heads) assert.equal(h.firstElementChild.tagName, 'BUTTON', 'the heading holds the button, not the other way round');
  const gun = card(ui, 'Gunnery');
  assert.deepEqual([...gun.querySelectorAll('.sk-nm')].map((n) => n.textContent), ['Energy Capsule', 'Ranged Damage ' + hostile, 'Center of Mass'], 'the top skill first, then the tree\'s own order');
  assert.equal(q(ui, 'img[src="x"]'), null, 'a hostile name is text');
  assert.ok(card(ui, 'School keys'));
  assert.equal(q(ui, '#skbal #skCharge').getAttribute('role'), 'switch', 'the sticky bar holds the Pay for changes switch');
  assert.equal(ui.posted.length, 0, 'drawing the page sends nothing');
});

test('the pictures come from the fixed table: a bad name, a bad index or a missing entry shows the plain tile', async () => {
  const ui = await open();
  const src = (id) => { const r = qa(ui, '.sk-row').find((x) => x.querySelector(`[data-id="${id}"]`)); return r.querySelector('img')?.getAttribute('src') ?? null; };
  assert.equal(src('Skills.Ability.EnergyCapsule'), '/skill-pictures/sk-001.png');
  assert.equal(src('Skills.Attribute.Weaponry1'), '/skill-pictures/sk-002.png');
  assert.equal(src('Skills.Perk.BodyShots'), null, 'an icon name that is not sk-NNN is never a file name');
  assert.equal(src('Skills.Perk.Dash'), null, 'an index outside the list');
  assert.ok(qa(ui, '#main img').every((i) => /^\/skill-pictures\/(sk-\d{3}|school-[a-z]+-(nav|art))\.png$/.test(i.getAttribute('src'))), 'every picture is a file of the fixed list');
  assert.ok(!ui.doc.body.textContent.includes('T_UI'), 'no game texture name on the page');
  const img = q(ui, '#skout img'); const slot = img.parentNode;
  img.dispatchEvent(new ui.w.Event('error'));
  assert.equal(slot.querySelector('img'), null, 'a picture that does not load leaves the plain tile');
});

test('no table of pictures: no picture is drawn and nothing breaks', async () => {
  const ui = await open({}, { get: { '/skill-pictures/map.json': { __fail: 'nope', __status: 404 } } });
  assert.equal(qa(ui, '#main img').length, 0);
  assert.ok(qa(ui, '.sk-row').length > 0);
});

test('rank pips: one radio group per skill with a clear-to-0 target, one tab stop, names that say the rank', async () => {
  const ui = await open();
  const grp = q(ui, '[role="radiogroup"][aria-label="Rank of Center of Mass"]');
  assert.ok(grp, 'a radio group named for the skill');
  const radios = [...grp.querySelectorAll('[role="radio"]')];
  assert.equal(radios.length, 4, 'rank 0 and the three ranks');
  assert.deepEqual(radios.map((r) => r.getAttribute('aria-checked')), ['false', 'true', 'false', 'false']);
  assert.deepEqual(radios.map((r) => r.tabIndex), [-1, 0, -1, -1], 'one tab stop per skill: the current rank');
  assert.ok(radios[0].getAttribute('aria-label').includes('rank 0'));
  assert.ok(radios[3].getAttribute('aria-label').includes('rank 3 of 3'));
  click(ui, radios[3]); await ui.settle();
  assert.deepEqual(modulePosts(ui), [{ module: 'Skills.Perk.BodyShots', level: 3, charge: false }]);
  click(ui, pip(ui, 'Skills.Perk.BodyShots', 1)); await ui.settle(); // the current rank again: nothing to do
  assert.equal(modulePosts(ui).length, 1);
});

test('rank pips: arrow keys move one rank, Home clears, End sets the top rank, the ends do not wrap', async () => {
  const ui = await open();
  const id = 'Skills.Perk.BodyShots';
  key(ui, pip(ui, id, 1), 'ArrowRight'); await ui.settle();
  assert.deepEqual(modulePosts(ui).at(-1), { module: id, level: 2, charge: false });
  key(ui, pip(ui, id, 1), 'ArrowUp'); await ui.settle();
  assert.equal(modulePosts(ui).at(-1).level, 2, 'Up raises too');
  key(ui, pip(ui, id, 1), 'ArrowLeft'); await ui.settle();
  assert.equal(modulePosts(ui).at(-1).level, 0, 'Left lowers: rank 0 is the clear target');
  key(ui, pip(ui, id, 1), 'ArrowDown'); await ui.settle();
  assert.equal(modulePosts(ui).at(-1).level, 0, 'Down lowers too');
  key(ui, pip(ui, id, 1), 'Home'); await ui.settle();
  assert.equal(modulePosts(ui).at(-1).level, 0, 'Home clears the skill');
  key(ui, pip(ui, id, 1), 'End'); await ui.settle();
  assert.equal(modulePosts(ui).at(-1).level, 3, 'End sets the top rank');
  const n = modulePosts(ui).length;
  key(ui, pip(ui, 'Skills.Perk.Dash', 3), 'ArrowRight'); await ui.settle(); // already at the top: no wrap, no request
  key(ui, pip(ui, 'Skills.Ability.EnergyCapsule', 0), 'ArrowLeft'); await ui.settle();
  key(ui, pip(ui, 'Skills.Ability.EnergyCapsule', 0), 'x'); await ui.settle();
  assert.equal(modulePosts(ui).length, n, 'a key that changes nothing sends nothing');
});

test('school tabs: arrow keys, Home and End move between schools and the panel follows', async () => {
  const ui = await open();
  const tab = (k) => q(ui, `#skhead [data-skgrp="${k}"]`);
  key(ui, tab('Trooper'), 'ArrowRight'); await ui.settle();
  assert.equal(tab('Mentat').getAttribute('aria-selected'), 'true');
  assert.equal(q(ui, '#skschool h3').textContent, 'Mentat');
  assert.deepEqual(qa(ui, '#skout .sk-nm').map((n) => n.textContent), ['Mind']);
  key(ui, tab('Mentat'), 'End'); await ui.settle();
  assert.equal(tab('Other').getAttribute('aria-selected'), 'true');
  key(ui, tab('Other'), 'ArrowRight'); await ui.settle();
  assert.equal(tab('Trooper').getAttribute('aria-selected'), 'true', 'it wraps round');
  key(ui, tab('Trooper'), 'ArrowLeft'); await ui.settle();
  assert.equal(tab('Other').getAttribute('aria-selected'), 'true');
  key(ui, tab('Other'), 'Home'); await ui.settle();
  assert.equal(tab('Trooper').getAttribute('aria-selected'), 'true');
  assert.equal(ui.posted.length, 0, 'moving between schools sends nothing');
});

test('Pay for changes: a pip that cannot be afforded is marked and refused with a message, and the charge goes with the request', async () => {
  const ui = await open({ unspent: 3 });
  await charge(ui);
  assert.equal(q(ui, '#skCharge').checked, true, 'the switch keeps its state');
  const bs = 'Skills.Perk.BodyShots'; // rank 1 holds 2 points; rank 2 costs 5, rank 3 costs 9
  assert.equal(pip(ui, bs, 3).getAttribute('aria-disabled'), 'true', 'marked before the click');
  assert.equal(pip(ui, bs, 2).getAttribute('aria-disabled'), null);
  click(ui, pip(ui, bs, 3)); await ui.settle();
  assert.equal(modulePosts(ui).length, 0, 'a pip that cannot be afforded sends nothing');
  const t = q(ui, '#toast').textContent;
  assert.ok(t.includes('3 points are unspent') && t.includes('Nothing changed'), t);
  click(ui, pip(ui, bs, 2)); await ui.settle();
  assert.deepEqual(modulePosts(ui), [{ module: bs, level: 2, charge: true }]);
});

test('filter: a word, Learned and Not learned, trees with no match are left out, and a filter with no match says so and clears', async () => {
  const ui = await open();
  const box = q(ui, '#skQ');
  const typeIn = (v) => { const b = q(ui, '#skQ'); b.focus(); b.value = v; b.dispatchEvent(new ui.w.Event('input', { bubbles: true })); };
  typeIn('suspensor');
  assert.equal(q(ui, '#skQ'), box, 'typing never replaces the box');
  assert.equal(ui.doc.activeElement, box, 'it keeps the keyboard');
  assert.deepEqual(qa(ui, '.sk-card').map((c) => c.querySelector('.sk-tog span').textContent), ['Suspensor Training']);
  typeIn('');
  click(ui, q(ui, '[data-act="skMode"][data-m="learned"]')); await ui.settle();
  assert.equal(q(ui, '[data-act="skMode"][data-m="learned"]').getAttribute('aria-pressed'), 'true');
  assert.deepEqual(qa(ui, '.sk-nm').map((n) => n.textContent), ['Ranged Damage ' + hostile, 'Center of Mass', 'Suspensor Dash'], 'only what has points');
  click(ui, q(ui, '[data-act="skMode"][data-m="not"]')); await ui.settle();
  assert.deepEqual(qa(ui, '.sk-nm').map((n) => n.textContent), ['Energy Capsule', 'Suspensor Blast', 'Trooper Key']);
  typeIn('zzz');
  assert.equal(qa(ui, '.sk-card').length, 0);
  assert.ok(q(ui, '#skout').textContent.includes('zzz'), 'one line for the whole page says what matched nothing');
  click(ui, q(ui, '[data-act="skClear"]')); await ui.settle();
  assert.equal(q(ui, '#skQ').value, '');
  assert.equal(q(ui, '[data-act="skMode"][data-m="all"]').getAttribute('aria-pressed'), 'true');
  assert.equal(qa(ui, '.sk-card').length, 3);
  assert.equal(ui.posted.length, 0, 'filtering sends nothing');
});

test('a phone starts with the first tree open, and a filter opens the folded tree it matches', async () => {
  const ui = await open({}, { pre: phone });
  assert.deepEqual(qa(ui, '.sk-tog').map((b) => b.getAttribute('aria-expanded')), ['true', 'false', 'false']);
  const b = q(ui, '#skQ'); b.value = 'dash'; b.dispatchEvent(new ui.w.Event('input', { bubbles: true }));
  assert.equal(card(ui, 'Suspensor Training').querySelector('.sk-tog').getAttribute('aria-expanded'), 'true');
});

test('trees fold and unfold: the heading button says aria-expanded and owns the list, Expand all and Collapse all', async () => {
  const ui = await open();
  const tog = (n) => card(ui, n).querySelector('.sk-tog');
  assert.deepEqual(qa(ui, '.sk-tog').map((b) => b.getAttribute('aria-expanded')), ['true', 'true', 'true'], 'a wide screen starts with every tree open');
  assert.ok(ui.doc.getElementById(tog('Gunnery').getAttribute('aria-controls')), 'the button names the list it folds');
  tog('Gunnery').focus(); click(ui, tog('Gunnery')); await ui.settle();
  assert.equal(tog('Gunnery').getAttribute('aria-expanded'), 'false');
  assert.equal(ui.doc.activeElement, tog('Gunnery'), 'the keyboard stays on the button');
  click(ui, tog('Gunnery')); await ui.settle();
  assert.equal(tog('Gunnery').getAttribute('aria-expanded'), 'true');
  click(ui, q(ui, '[data-act="skFoldAll"]')); await ui.settle();
  assert.deepEqual(qa(ui, '.sk-tog').map((b) => b.getAttribute('aria-expanded')), ['false', 'false', 'false']);
  click(ui, q(ui, '[data-act="skUnfoldAll"]')); await ui.settle();
  assert.deepEqual(qa(ui, '.sk-tog').map((b) => b.getAttribute('aria-expanded')), ['true', 'true', 'true']);
  assert.equal(ui.posted.length, 0);
});

test('Max and Reset of a tree: one request with the school and the tree, applied at once, and Undo puts the ranks back in one request', async () => {
  const ui = await open({}, { sim: true });
  click(ui, card(ui, 'Gunnery').querySelector('[data-act="skTMax"]')); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/max').map((p) => p.body), [{ school: 'Trooper', tree: 0, charge: false }], 'no question first');
  const undo = q(ui, '[data-act="skUndo"]');
  assert.ok(undo, 'Undo is offered');
  click(ui, undo); await ui.settle();
  const b = modulePosts(ui);
  assert.equal(b.length, 1);
  assert.equal(b[0].charge, false);
  assert.deepEqual(b[0].ranks, { 'Skills.Ability.EnergyCapsule': 0, 'Skills.Attribute.Weaponry1': 2, 'Skills.Perk.BodyShots': 1 }, 'every skill of the tree at the rank it had');
  assert.equal(q(ui, '[data-act="skUndo"]'), null, 'the offer is gone once it is used');
  assert.equal(ui.doc.activeElement.id, 'skCharge', 'the keyboard goes to the Pay switch when the Undo button is gone');
});

test('Reset of a tree names the count that was shown; a tree with nothing to reset sends nothing', async () => {
  const ui = await open({}, { sim: true });
  click(ui, card(ui, 'Gunnery').querySelector('[data-act="skTReset"]')); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/reset').map((p) => p.body), [{ expected: 2, school: 'Trooper', tree: 0, charge: false }], 'Ranged Damage and Center of Mass have points');
  assert.ok(q(ui, '[data-act="skUndo"]'));
  click(ui, card(ui, 'School keys').querySelector('[data-act="skTReset"]')); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/skills/reset').length, 1, 'nothing to reset: no request');
});

test('Pay for changes: Max of a tree is refused with the numbers when the points are short, and charged when they are enough', async () => {
  // Gunnery to max: Energy Capsule 2, Ranged Damage 8-4=4, Center of Mass 9-2=7: 13 points
  let ui = await open({ unspent: 12 });
  await charge(ui);
  const mx = card(ui, 'Gunnery').querySelector('[data-act="skTMax"]');
  assert.equal(mx.getAttribute('aria-disabled'), 'true');
  click(ui, mx); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/skills/max').length, 0, 'refused before any request');
  const t = q(ui, '#toast').textContent;
  assert.ok(t.includes('13') && t.includes('12') && t.includes('Nothing changed'), t);
  ui = await open({ unspent: 13 }, { sim: true });
  await charge(ui);
  click(ui, card(ui, 'Gunnery').querySelector('[data-act="skTMax"]')); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/max').map((p) => p.body), [{ school: 'Trooper', tree: 0, charge: true }]);
  click(ui, q(ui, '[data-act="skUndo"]')); await ui.settle();
  assert.equal(modulePosts(ui).at(-1).charge, true, 'Undo gives the points back the same way the change took them');
});

test('Max of a school and of all schools ask first and offer Undo', async () => {
  const ui = await open({}, { sim: true });
  click(ui, q(ui, '[data-act="skMax"][data-school="Trooper"]')); await ui.settle();
  assert.ok(q(ui, '#ask [role="dialog"], #ask [role="alertdialog"]'), 'a school-wide change asks first');
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/skills/max').length, 0);
  ui.tick(450); click(ui, q(ui, '#aok')); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/max').map((p) => p.body), [{ school: 'Trooper', charge: false }]);
  assert.ok(q(ui, '[data-act="skUndo"]'));
  click(ui, q(ui, '[data-act="skUndoX"]')); await ui.settle();
  assert.equal(q(ui, '[data-act="skUndo"]'), null, 'Dismiss drops the offer');
  click(ui, q(ui, '[data-act="skMax"][data-school="all"]')); await ui.settle();
  ui.click('[data-act="askNo"]'); await ui.settle();
  assert.equal(ui.posted.filter((p) => p.path === '/api/player/skills/max').length, 1, 'Cancel sends nothing');
});

test('the Other group: hidden and unknown skills; a known one has pips, an unknown one says "Rank unknown"; no Max or Reset on the card', async () => {
  const ui = await open();
  click(ui, q(ui, '[data-skgrp="Other"]')); await ui.settle();
  assert.equal(q(ui, '#skschool h3').textContent, 'Other');
  assert.deepEqual(qa(ui, '#skout .sk-nm').map((n) => n.textContent), ['Control Space', 'Explorer6'], 'known first');
  assert.equal(qa(ui, '#skout [role="radiogroup"]').length, 1, 'only the skill with known ranks has pips');
  assert.ok(q(ui, '#skout').textContent.includes('Rank unknown'));
  assert.equal(q(ui, '#skout .sk-tact'), null, 'the editor never maxes or resets the skills outside the trees');
  assert.equal(q(ui, '[data-act="skStarter"]'), null, 'no starter skills for Other');
  click(ui, pip(ui, 'Skills.Ability.ControlSpace', 1)); await ui.settle();
  assert.deepEqual(modulePosts(ui), [{ module: 'Skills.Ability.ControlSpace', level: 1, charge: false }]);
});

test('a server with no trees still shows every skill of the school, in one card with no Max or Reset', async () => {
  const ui = await open({ trees: undefined, modules: rows().map(({ tree, order, top, ...r }) => r) });
  assert.equal(qa(ui, '.sk-card').length, 1);
  assert.equal(qa(ui, '#skout .sk-row').length, 6, 'the six Trooper rows');
  assert.equal(q(ui, '#skout [data-act="skTMax"]'), null);
});

test('hostile school, tree and skill names stay text, in every place they are drawn', async () => {
  const ui = await open({ schools: [{ key: 'Trooper', label: 'Trooper ' + hostile }], trees: { Trooper: ['Gunnery ' + hostile, 'B', 'C', 'School keys'] }, modules: [m({ id: 'Skills.X"><img src=x>', name: hostile, tree: 0 })] });
  assert.equal(q(ui, 'img[src="x"]'), null);
  assert.ok(q(ui, '#skschool h3').textContent.includes(hostile));
  assert.ok(q(ui, '#skout').textContent.includes(hostile));
  click(ui, qa(ui, '[data-act="skRank"]').find((x) => x.dataset.r === '2')); await ui.settle();
  assert.equal(modulePosts(ui)[0].module, 'Skills.X"><img src=x>', 'the id goes back as it came, in the request body');
});

test('the Skill points panel: Set unspent points sends the number, and a phone keeps the bulk actions behind More actions', async () => {
  const ui = await open({}, { pre: phone });
  const more = q(ui, '#skmore');
  assert.equal(more.hasAttribute('open'), false, 'on a phone the bulk actions are behind a disclosure');
  q(ui, '#skPts').value = '77';
  click(ui, q(ui, '[data-act="skPoints"]')); await ui.settle();
  assert.deepEqual(ui.posted.filter((p) => p.path === '/api/player/skills/points').map((p) => p.body), [{ points: 77 }]);
  const wide = await open();
  assert.equal(q(wide, '#skmore').hasAttribute('open'), true, 'a wide screen shows them');
});

// The Undo offer belongs to the state its action produced (#1418): it is dropped when the skills are read again and no longer hold the ranks the action set, and by Discard, Reload and Restore.
const maxGunnery = async (ui) => { click(ui, card(ui, 'Gunnery').querySelector('[data-act="skTMax"]')); await ui.settle(); assert.ok(q(ui, '[data-act="skUndo"]'), 'Undo is offered after Max'); };
const readAgain = async (ui) => { ui.click('[data-sub="player:character"]'); await ui.settle(); ui.click('[data-sub="player:skills"]'); await ui.settle(); await ui.settle(); };

test('the Undo offer stays while the skills are read again and still hold the ranks the action set', async () => {
  const ui = await open({}, { sim: true });
  await maxGunnery(ui);
  await readAgain(ui);
  assert.ok(q(ui, '[data-act="skUndo"]'), 'the same state: the offer is kept');
});

test('the Undo offer is dropped when the freshly read ranks are not the ones the action produced (queue discarded, file reloaded, game saved something else)', async () => {
  const ui = await open({}, { sim: true });
  await maxGunnery(ui);
  // the world changes behind the page: what was Max is back at the old ranks (a discarded queue, a restored file) or the game lowered one skill
  const modules = (await (await ui.w.fetch('/api/player/skills')).json()).modules;
  modules.find((m) => m.id === 'Skills.Perk.BodyShots').rank = 1;
  await readAgain(ui);
  assert.equal(q(ui, '[data-act="skUndo"]'), null, 'no Undo for a state that is gone');
  assert.equal(q(ui, '.sk-undo'), null);
  assert.equal(modulePosts(ui).length, 0, 'and nothing was written to take it away');
});

test('Discard, Reload from disk and Restore drop the Undo offer once the request is answered, and a refused request keeps it', async () => {
  const typeAndOk = async (ui) => { const t = ui.doc.querySelector('#atype'); if (t) { t.value = 'restore'; t.dispatchEvent(new ui.w.Event('input', { bubbles: true })); } ui.tick(450); ui.click('#aok'); await ui.settle(); };
  const viaButton = (act, extra = {}) => async (ui) => { const b = ui.doc.createElement('button'); b.dataset.act = act; Object.assign(b.dataset, extra); ui.doc.body.appendChild(b); b.click(); await ui.settle(); await typeAndOk(ui); };
  for (const [how, go, ok, route] of [
    ['Discard', async (ui) => { ui.click('#btnDiscard'); await ui.settle(); await typeAndOk(ui); }, { '/api/save/discard': { ok: true } }, '/api/save/discard'],
    ['Reload', viaButton('reload'), { '/api/save/rebase': { ok: true } }, '/api/save/rebase'],
    ['Restore', viaButton('restore', { n: 'game-1.db' }), { '/api/save/restore': { ok: true } }, '/api/save/restore'],
  ]) {
    let ui = await open({}, { sim: true, post: ok });
    await maxGunnery(ui);
    await go(ui);
    assert.ok(ui.posted.some((p) => p.path === route), how + ' sent its request');
    assert.equal(q(ui, '[data-act="skUndo"]'), null, how + ' drops the offer');
    ui.dom.window.close();
    // a refused request changed nothing, so the offer is still true
    ui = await open({}, { sim: true, post: { [route]: { __fail: 'refused', __status: 409 } } });
    await maxGunnery(ui);
    await go(ui);
    assert.ok(q(ui, '[data-act="skUndo"]'), how + ' refused: the offer stays');
  }
});

test('Undo reads the skills again before it writes: a working copy newer than the page means no old ranks are posted', async () => {
  const ui = await open({}, { sim: true });
  await maxGunnery(ui);
  // another window or a refresh in the background changed the skills; this page has not drawn since
  const modules = (await (await ui.w.fetch('/api/player/skills')).json()).modules;
  modules.find((m) => m.id === 'Skills.Perk.BodyShots').rank = 1;
  click(ui, q(ui, '[data-act="skUndo"]')); await ui.settle();
  assert.equal(modulePosts(ui).length, 0, 'the stale ranks are not written');
  assert.ok(q(ui, '#toast').textContent.includes('Undo is no longer offered') && q(ui, '#toast').textContent.includes('Nothing was changed'), q(ui, '#toast').textContent);
  assert.equal(q(ui, '[data-act="skUndo"]'), null, 'and the offer is gone from the page');
});
