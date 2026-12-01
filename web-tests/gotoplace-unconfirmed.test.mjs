// Go to a place: a point that was computed from the game's level data and never seen in use says so in the list and in the line that names the chosen place (#617, D7-2).
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const TP = { key: 'tradepost', label: 'Trading posts' }, TAXI = { key: 'taxi', label: 'Taxis' };
const answer = () => ({ map: 'HaggaBasin', sameMap: true, total: 3, groups: [TP, TAXI], destinations: [
  { group: 'tradepost', label: 'Pinnacle Station Tradepost', x: 1111.4, y: 2222.6, z: 33, distance: 448800, arrival: true },
  { group: 'tradepost', label: 'Griffin\'s Reach Tradepost', x: 9000, y: 8000, z: 70, distance: 5200000, arrival: true, unconfirmed: true },
  { group: 'taxi', label: 'Arrakeen Taxi Service', x: 11695, y: -258, z: 5, distance: 1000, arrival: true, map: 'Arrakeen', otherMap: true }] });

async function open() {
  const get = { '/api/player/destinations': answer() };
  const ui = await boot({ get, post: { '/api/player/teleport': { ok: true } } });
  const save = await (await ui.w.fetch('/api/player')).json();
  save.actor = { ...(save.actor || {}), x: 100, y: 200, z: 300, map: 'HaggaBasin' };
  get['/api/player'] = save;
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="player:admin"]'); await ui.settle();
  return ui;
}
const optionTexts = (ui) => [...ui.doc.querySelectorAll('#tdsel option')].map((o) => o.textContent);

test('a place that was never seen in use says so in the list; a confirmed one does not', async () => {
  const ui = await open();
  const t = optionTexts(ui);
  assert.ok(t.includes('Griffin\'s Reach Tradepost (not yet confirmed in the game) - 52,000 m away'), t.join(' | '));
  assert.ok(t.includes('Pinnacle Station Tradepost - 4,488 m away'), t.join(' | '));
  assert.equal(t.filter((x) => /not yet confirmed/.test(x)).length, 1, 'only the one that is marked');
  ui.dom.window.close();
});

test('the line that names the chosen place says it too', async () => {
  const ui = await open();
  const sel = ui.doc.querySelector('#tdsel');
  const idx = [...sel.options].findIndex((o) => /Griffin/.test(o.textContent));
  sel.value = sel.options[idx].value;
  sel.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.match(ui.doc.querySelector('#tdpick').textContent, /^Selected: Griffin's Reach Tradepost \(not yet confirmed in the game\), 52,000 m away$/);
  sel.value = [...sel.options].find((o) => /Pinnacle/.test(o.textContent)).value;
  sel.dispatchEvent(new ui.w.Event('change', { bubbles: true })); await ui.settle();
  assert.doesNotMatch(ui.doc.querySelector('#tdpick').textContent, /not yet confirmed/);
  ui.dom.window.close();
});
