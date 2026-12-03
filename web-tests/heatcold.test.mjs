// Clear heat and cold (#1376): the button on the Fill card of Player > Character, next to Fill hydration, the request it makes and the words of its answer. The editor
// route is tested in Go; here the page is checked: one button, one request without a body, a success in green, a nothing-to-do in amber, a queued edit with its hint, an error in red.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const ROUTE = '/api/player/clear-heat-cold';
const entry = (field, label, before) => ({ field, label, ...(before === undefined ? {} : { before }) });
const ALL = [entry('coldBase', 'cold level (base)', 17.5), entry('coldCurrent', 'cold level', 17.5), entry('frostbiteStacks', 'frostbite stacks', 2),
  entry('heatExhaustionBase', 'heat exhaustion (base)', 42.5), entry('heatExhaustionCurrent', 'heat exhaustion', 42.5), entry('heatstroke', 'sunstroke', true)];
const open = async (ui) => { ui.click('[data-tab="player"]'); await ui.settle(); };
const press = async (reply) => {
  const ui = await boot({ post: { [ROUTE]: reply } });
  await open(ui);
  ui.click('[data-act="clearHeatCold"]'); await ui.settle();
  return ui;
};
const toastOf = (ui) => ui.doc.querySelector('#toast .d-toast');

test('the Fill card has one Clear heat and cold button, right after Fill hydration, with a tooltip that says what it writes and that it is not checked in the game', async () => {
  const ui = await boot({});
  await open(ui);
  const card = [...ui.doc.querySelectorAll('.card')].find((c) => c.querySelector('h3') && c.querySelector('h3').textContent.trim() === 'Fill');
  assert.ok(card, 'the Fill card is drawn');
  const acts = [...card.querySelectorAll('[data-act]')].map((b) => b.dataset.act);
  assert.equal(acts.filter((a) => a === 'clearHeatCold').length, 1);
  assert.equal(acts.indexOf('clearHeatCold'), acts.indexOf('fillWater') + 1, acts.join());
  const b = ui.doc.querySelector('[data-act="clearHeatCold"]');
  assert.equal(b.textContent.trim(), 'Clear heat and cold');
  assert.equal(b.disabled, false);
  assert.equal(b.getAttribute('aria-describedby'), 'heatcoldtip');
  assert.deepEqual([...b.classList].filter((c) => c !== 'd-btn').sort(), [...ui.doc.querySelector('[data-act="fillWater"]').classList].filter((c) => c !== 'd-btn').sort(), 'the same look as the hydration button');
  const tip = ui.doc.getElementById('heatcoldtip').textContent;
  assert.ok(tip.includes('sunstroke') && tip.includes('cold level') && tip.includes('frostbite stacks') && tip.includes('zero'), tip);
  assert.ok(tip.includes('Not checked in the game yet') && tip.includes('left alone') && tip.includes('while a world is loaded it is queued'), tip);
  assert.ok(!/game closes|close the game/i.test(tip), tip);
  ui.dom.window.close();
});

test('pressing it posts once, to its own route, with nothing in the body', async () => {
  const ui = await press({ ok: true, outcome: 'written', cleared: ALL, alreadyClear: [], missing: [] });
  const posts = ui.posted.filter((p) => p.path === ROUTE);
  assert.equal(posts.length, 1);
  assert.deepEqual(posts[0].body || {}, {});
  ui.dom.window.close();
});

test('what was cleared is said once per bar, in green with the plain check, and the page is drawn again', async () => {
  const ui = await press({ ok: true, outcome: 'written', cleared: ALL, alreadyClear: [], missing: [] });
  const t = toastOf(ui);
  assert.ok(t, 'a toast');
  assert.equal(t.textContent.trim(), 'Cleared: cold level, frostbite stacks, heat exhaustion, sunstroke.');
  assert.ok(!t.classList.contains('warn') && !t.classList.contains('bad') && !t.classList.contains('err'), 'a success is green');
  assert.ok(!t.hasAttribute('data-fx') && t.querySelector('svg.d-i'), 'no fill animation: this is not a fill');
  assert.ok(ui.doc.querySelector('[data-act="clearHeatCold"]'), 'the card is still drawn');
  ui.dom.window.close();
});

test('values the save does not hold, and values that were clear, are named', async () => {
  const ui = await press({ ok: true, outcome: 'written', cleared: [ALL[3], ALL[4], ALL[5]], alreadyClear: [], missing: [ALL[0], ALL[1], ALL[2]] });
  assert.equal(toastOf(ui).textContent.trim(), 'Cleared: heat exhaustion, sunstroke. Not in this save: cold level, frostbite stacks.');
  ui.dom.window.close();
});

test('nothing to clear is an amber note, not a success, and says what was clear already', async () => {
  const ui = await press({ ok: true, outcome: '', cleared: [], alreadyClear: ALL, missing: [] });
  const t = toastOf(ui);
  assert.equal(t.textContent.trim(), 'Nothing to clear. Already clear: cold level, frostbite stacks, heat exhaustion, sunstroke.');
  assert.ok(t.classList.contains('warn') && t.classList.contains('note') && !t.classList.contains('bad') && !t.classList.contains('err'), 'amber, never red');
  ui.dom.window.close();
});

test('an edit that is queued carries the queued hint', async () => {
  const ui = await press({ ok: true, outcome: 'queued', cleared: ALL, alreadyClear: [], missing: [] });
  assert.ok(toastOf(ui).textContent.includes('Queued: cold level') && !toastOf(ui).textContent.includes('Cleared') && toastOf(ui).textContent.includes('queued: written as soon as the save can be written'), toastOf(ui).textContent);
  ui.dom.window.close();
});

test('a refusal is red with the editor\'s words, and nothing says it was cleared', async () => {
  const ui = await press({ __fail: 'the character\'s sunstroke is saved as text, not as true or false: nothing was changed', __status: 500 });
  const t = toastOf(ui);
  assert.ok(t.classList.contains('bad') && t.classList.contains('err'), 'red');
  assert.ok(t.textContent.includes('nothing was changed') && !t.textContent.includes('Cleared'), t.textContent);
  assert.equal(t.getAttribute('role'), 'alert');
  ui.dom.window.close();
});

test('a bar with only one of its two values not clear is cleared, and not also "already clear" (#1383)', async () => {
  const ui = await press({ ok: true, outcome: 'written', cleared: [ALL[3]], alreadyClear: [entry('heatExhaustionCurrent', 'heat exhaustion'), entry('coldBase', 'cold level (base)'), entry('coldCurrent', 'cold level')], missing: [] });
  assert.equal(toastOf(ui).textContent.trim(), 'Cleared: heat exhaustion. Already clear: cold level.');
  ui.dom.window.close();
});
