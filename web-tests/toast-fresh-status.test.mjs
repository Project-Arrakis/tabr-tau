// An edit answer with no outcome (an empty flush: the edit was written by another request or by the autosave tick, or nothing was changed) must not leave the toast to the last status poll
// (#1279): the poll is up to a few seconds old and is not read while the tab is hidden. The page reads the status again before it words the message. An answer with an outcome is worded
// from that outcome and asks nothing more.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const fixtureState = () => JSON.parse(fs.readFileSync(process.env.UI_FIXTURES_FILE || path.join(process.env.UI_FIXTURES_DIR || path.join(path.dirname(fileURLToPath(import.meta.url)), 'fixtures'), 'ui-fixtures.json'), 'utf8'))['/api/save/state'].body;
const WAITING = { saveBlocked: true, blockReason: 'A world is loaded.', dirty: true };
const FREE = { saveBlocked: false, blockReason: '', dirty: false };

// Presses an action that words its toast from the page's own state (Clear sand everywhere: "Cleared N pieces in the whole save" and the queued hint when edits are being queued).
async function press(ui, action) {
  const b = ui.doc.createElement('button');
  b.setAttribute('data-act', action);
  ui.doc.body.append(b);
  ui.click(`[data-act="${action}"]`);
  await ui.settle();
  return ui.doc.querySelector('#toast').textContent;
}
const stateReads = (ui) => ui.fetched.filter((p) => p === '/api/save/state').length;

test('an answer with no outcome does not read the toast from an old poll that said queued', async () => {
  const GET = { '/api/save/state': { ...fixtureState(), ...WAITING } };
  const ui = await boot({ get: GET, post: { '/api/bases/clear-sand-all': { pieces: 3 } } });
  GET['/api/save/state'] = { ...fixtureState(), ...FREE }; // the game let go and the autosave wrote the edit, after the last poll
  const t = await press(ui, 'sandAll');
  assert.ok(t.includes('Cleared 3 pieces in the whole save'), t);
  assert.ok(!t.includes('queued'), t);
});

test('an answer with no outcome does not read the toast from an old poll that said nothing waits', async () => {
  const GET = { '/api/save/state': { ...fixtureState(), ...FREE } };
  const ui = await boot({ get: GET, post: { '/api/bases/clear-sand-all': { pieces: 3 } } });
  GET['/api/save/state'] = { ...fixtureState(), ...WAITING }; // a world was loaded after the last poll: the edit waits
  const t = await press(ui, 'sandAll');
  assert.ok(t.includes('Cleared 3 pieces in the whole save') && t.includes('queued'), t);
});

test('an answer with an outcome is worded from it and does not ask for the status again', async () => {
  const GET = { '/api/save/state': { ...fixtureState(), ...WAITING } };
  const ui = await boot({ get: GET, post: { '/api/bases/clear-sand-all': { pieces: 3, outcome: 'written' } } });
  GET['/api/save/state'] = { ...fixtureState(), ...WAITING };
  const before = stateReads(ui);
  const t = await press(ui, 'sandAll');
  assert.ok(t.includes('Cleared 3 pieces in the whole save') && !t.includes('queued'), t);
  assert.equal(stateReads(ui), before, 'the outcome of the answer is enough');
});

test('a status that cannot be read leaves the older one, and the edit is still reported', async () => {
  const GET = { '/api/save/state': { ...fixtureState(), ...WAITING } };
  const ui = await boot({ get: GET, post: { '/api/bases/clear-sand-all': { pieces: 3 } } });
  GET['/api/save/state'] = { __fail: 'offline' };
  const reads = stateReads(ui);
  const t = await press(ui, 'sandAll');
  assert.ok(t.includes('Cleared 3 pieces in the whole save'), t);
  assert.ok(stateReads(ui) > reads, 'the status was asked for and could not be read');
  assert.ok(t.includes('queued'), 'the older status (a world is loaded, edits wait) stays: ' + t);
});
