// Read-only sunstroke display (#1409): the Sunstroke line of the Player summary, after the Cold line. Nothing here writes: the tests only look at what is drawn and at the requests the page made.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const SUMMARY = (vitals) => ({ name: 'Tester', status: 'Alive', map: 'Arrakis', faction: '', level: 3, xp: 100, skillPoints: null, intel: null, vitals, identity: {}, ids: {}, currency: [] });
const VITALS = { health: 100, healthMinMax: 100, hydration: 52.5, maxHydration: 100, spiceAddiction: 0, maxSpiceAddiction: 10, cold: null, frostbiteStacks: null };
const open = async (ui) => { ui.click('[data-tab="player"]'); await ui.settle(); };
const row = (ui, label) => [...ui.doc.querySelectorAll('#sumcard .kv')].find((k) => k.querySelector('b').textContent.trim() === label);
const line = (ui, label) => { const kv = row(ui, label); return kv ? kv.querySelector('span').textContent.trim() : null; };
const show = async (vitals) => {
  const ui = await boot({ get: { '/api/player/summary': SUMMARY({ ...VITALS, ...vitals }) } });
  await open(ui);
  return ui;
};

test('the Player summary shows the sunstroke bar and the flag, after the Cold line and before Spice addiction', async () => {
  const ui = await show({ cold: 17.468349, heatExhaustion: 42.75, maxHeatExhaustion: 100, sunstroke: false });
  assert.equal(line(ui, 'Sunstroke'), '42.8 of 100, not active');
  const labels = [...ui.doc.querySelectorAll('#sumcard .kv b')].map((b) => b.textContent.trim());
  assert.equal(labels.indexOf('Sunstroke'), labels.indexOf('Cold') + 1, labels.join('|'));
  assert.equal(labels.indexOf('Spice addiction'), labels.indexOf('Sunstroke') + 1, labels.join('|'));
  assert.equal(line(ui, 'Cold'), '17.5', 'the line next to it is unchanged');
  assert.equal(line(ui, 'Hydration'), '52.5 of 100');
});

test('an active flag says active; the tooltip says the 100 is the game table value, not read from the save', async () => {
  const ui = await show({ heatExhaustion: 100, maxHeatExhaustion: 100, sunstroke: true });
  assert.equal(line(ui, 'Sunstroke'), '100.0 of 100, active');
  const tip = row(ui, 'Sunstroke').querySelector('span [title]').getAttribute('title');
  assert.match(tip, /does not hold the end of the bar/);
  assert.match(tip, /100 is the value in the game/);
});

test('an empty bar reads 0.0 (an answer); no record at all shows a dash, not a 0 and not "not active"', async () => {
  let ui = await show({ heatExhaustion: 0, maxHeatExhaustion: 100, sunstroke: false });
  assert.equal(line(ui, 'Sunstroke'), '0.0 of 100, not active');
  ui.dom.window.close();
  await closeAll();
  ui = await show({ heatExhaustion: null, maxHeatExhaustion: 100, sunstroke: null });
  assert.equal(line(ui, 'Sunstroke'), '-');
  ui.dom.window.close();
  await closeAll();
  ui = await show({}); // an answer from an older editor: the fields are not there at all
  assert.equal(line(ui, 'Sunstroke'), '-');
});

test('only one of the two is known: the flag alone, the bar alone', async () => {
  let ui = await show({ heatExhaustion: null, sunstroke: true });
  assert.equal(line(ui, 'Sunstroke'), 'active');
  ui.dom.window.close();
  await closeAll();
  ui = await show({ heatExhaustion: 12.5, maxHeatExhaustion: 100, sunstroke: null });
  assert.equal(line(ui, 'Sunstroke'), '12.5 of 100');
});

test('hostile values are shown as text and the page writes nothing to show the line', async () => {
  // maxHeatExhaustion is the one value drawn as the save sent it (no Number()), so the payload goes there.
  const payload = '<img src=x onerror=alert(1)>' + String.fromCharCode(60) + 'b>alert(2)' + String.fromCharCode(60) + '/b>';
  const ui = await show({ heatExhaustion: 12.5, maxHeatExhaustion: payload, sunstroke: true });
  const card = ui.doc.querySelector('#sumcard');
  assert.equal(card.querySelector('img'), null, 'no element was made from the text');
  const span = row(ui, 'Sunstroke').querySelector('span');
  assert.equal(span.querySelectorAll('img, b').length, 0, 'no element was made inside the value from the text');
  assert.ok(span.textContent.includes(payload), 'the payload is on the page as text: ' + span.textContent);
  assert.ok(span.innerHTML.includes('&lt;img src=x onerror=alert(1)&gt;'), 'and it is escaped in the markup: ' + span.innerHTML);
  assert.ok(!span.innerHTML.includes('<img'), 'no raw tag in the markup');
  assert.equal(ui.posted.length, 0, 'no POST was made');
});
