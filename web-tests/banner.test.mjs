// The banner under the header says what became of the queued changes: one banner, the queue in words, what a reload dropped (kept after the others are written), and a
// queue that cannot be written. The state is fed to the real page code (jsdom); everything else the page asks for is not found, which the banner does not need.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { JSDOM } from 'jsdom';

const here = path.dirname(fileURLToPath(import.meta.url));
const static_ = path.join(here, '..', 'internal', 'web', 'static');
const read = (n) => fs.readFileSync(path.join(static_, n), 'utf8');

const BASE = { path: 'C:\\x\\game.db', dirty: false, pending: [], saveBlocked: false, changedOnDisk: false, gameMode: 'unknown', gameProcesses: [], journalOff: '', held: null, restored: null, lastWrite: null };

async function banner(state) {
  const dom = new JSDOM(read('index.html'), { url: 'http://127.0.0.1:8090/', runScripts: 'dangerously', pretendToBeVisual: true });
  const w = dom.window;
  w.fetch = async (p) => {
    const u = new URL(p, 'http://127.0.0.1:8090');
    if (u.pathname === '/api/save/state') return { ok: true, status: 200, statusText: 'OK', json: async () => ({ ...BASE, ...state }) };
    return { ok: false, status: 404, statusText: 'Not Found', json: async () => ({ error: 'not found' }) };
  };
  w.confirm = () => true;
  w.eval(read('html.js'));
  w.eval(read('livemap.js'));
  w.eval(read('app.js'));
  for (let i = 0; i < 30; i++) await new Promise((r) => w.setTimeout(r, 0));
  const gw = w.document.querySelector('#gamewarn');
  return { text: gw.textContent.replace(/\s+/g, ' ').trim(), gw, doc: w.document, w, close: () => w.close() };
}

test('a queue is one banner with the reason said once and the changes listed in words', async () => {
  const b = await banner({
    dirty: true, saveBlocked: true, blockReason: 'could not check whether the game is running (exit status 1: ERROR: Call cancelled)',
    pending: ['solari +10000', 'xp +500'], lastWrite: { saved: false, queued: 2, why: 'could not check whether the game is running (exit status 1: ERROR: Call cancelled)' },
  });
  assert.equal(b.gw.querySelectorAll('.bn-list').length, 1);
  assert.match(b.text, /2 changes are queued/);
  assert.match(b.text, /Add 10,000 Solari to the backpack/);
  assert.match(b.text, /Add 500 XP/);
  assert.equal((b.text.match(/Could not tell whether Dune: Awakening is running/g) || []).length, 1, 'the reason is said once');
  assert.ok(!/solari \+10000/.test(b.gw.querySelector('.bn-list').textContent), 'no internal wording in the list');
  b.close();
});

test('the notice of a change a reload dropped stays after the others were written, until it is dismissed', async () => {
  const b = await banner({ restored: { applied: 1, conflicts: [{ desc: 'add row 3', why: 'the save no longer accepts it' }], rebased: true, written: true } });
  assert.match(b.text, /1 change was put back onto the newer file the game saved\. It has been written\./);
  assert.match(b.text, /Could not put back: Add row 3 \(the save no longer accepts it\)\. Make it again\./);
  assert.ok(b.doc.querySelector('[data-act="dismissRestored"]'), 'it can be dismissed');
  assert.equal(b.gw.className.includes('warn'), true);
  b.close();
});

test('a notice whose reason says what to do is not followed by the fixed "Make it again." (#1300)', async () => {
  const why = 'it was kept by a different version of the editor, so its changes were not put back; it held: edit 1. They may already be in the file. It also held, made after the editor began writing: edit 2. Make them again';
  const b = await banner({ restored: { applied: 0, conflicts: [{ desc: 'the queued changes kept by an earlier run', why, saysWhatToDo: true }], rebased: false, written: false } });
  assert.match(b.text, /Make them again\)\./);
  assert.ok(!/Make it again/.test(b.text), b.text);
  b.close();
  const c = await banner({ restored: { applied: 0, conflicts: [{ desc: 'add row 3', why: 'the save no longer accepts it' }], rebased: false, written: false } });
  assert.match(c.text, /\(the save no longer accepts it\)\. Make it again\./);
  c.close();
});

test('a reload that put nothing back says so instead of "0 changes were put back"', async () => {
  const b = await banner({ restored: { applied: 0, conflicts: [{ desc: 'add row 3', why: 'it changed 0 rows now and 1 before' }], rebased: true, written: true } });
  assert.ok(!/0 changes/.test(b.text));
  assert.match(b.text, /A queued change was not kept/);
  assert.match(b.text, /Could not put back: Add row 3/);
  b.close();
});

test('a queue that was not kept and cannot be put back says it cannot be written, with the way out', async () => {
  const b = await banner({
    dirty: true, pending: ['solari +5'], journalOff: 'an edit ran a statement the journal does not keep (x)',
    lastWrite: { saved: false, queued: 1, stuck: true, why: 'the pending edits were not kept (an edit ran a statement the journal does not keep (x)): they cannot be put back onto the game\'s newer file; use Discard to read the file again' },
  });
  assert.match(b.text, /1 queued change cannot be written/);
  assert.match(b.text, /did not keep it/);
  assert.ok(!/written to the game file by itself/.test(b.text), 'the promise of a later write is not made');
  assert.ok(b.doc.querySelector('[data-act="discardQueue"]'), 'Discard queue is offered');
  b.close();
});

test('a held queue lists the conflicts and offers Discard queue, once', async () => {
  const b = await banner({ dirty: true, pending: ['Add row 3'], held: { conflicts: [{ desc: 'add row 3', why: 'the game used that id' }] }, lastWrite: { saved: false, queued: 1, why: 'x' } });
  assert.match(b.text, /1 queued change was not written/);
  assert.match(b.text, /Add row 3: the game used that id/);
  assert.equal(b.doc.querySelectorAll('[data-act="discardQueue"]').length, 1);
  b.close();
});

// #592: waiting to be written with nothing listed is a notice, never a Discard button for "0 changes".
test('waiting to be written with nothing listed says so, and offers no Discard queue', async () => {
  const b = await banner({ dirty: true, pending: [] });
  assert.match(b.text, /Unlisted changes are waiting to be written./);
  assert.equal(b.gw.className, 'warn');
  assert.equal(b.doc.querySelector('[data-act="discardQueue"]'), null, 'nothing is listed to discard');
  assert.equal(b.doc.querySelector('#btnDiscard').hidden, true, 'the header has no Discard queue button either');
  assert.ok(!/0 changes/.test(b.text));
  assert.equal(b.gw.querySelectorAll('.bn-list').length, 0, 'there is no list to show');
  b.close();
});

test('with nothing waiting there is no notice and no Discard queue', async () => {
  const b = await banner({ dirty: false, pending: [] });
  assert.ok(!/Unlisted changes/.test(b.text));
  assert.equal(b.doc.querySelector('#btnDiscard').hidden, true);
  b.close();
});

test('a listed queue offers Discard queue in the header and has no unlisted notice', async () => {
  const b = await banner({ dirty: true, pending: ['solari +5'] });
  assert.equal(b.doc.querySelector('#btnDiscard').hidden, false);
  assert.ok(!/Unlisted changes/.test(b.text));
  assert.match(b.text, /1 change is queued/);
  b.close();
});

test('a held queue keeps the Discard queue button, and is not called unlisted', async () => {
  const b = await banner({ dirty: true, pending: ['Add row 3'], held: { conflicts: [{ desc: 'add row 3', why: 'the game used that id' }] } });
  assert.equal(b.doc.querySelector('#btnDiscard').hidden, false);
  assert.ok(!/Unlisted changes/.test(b.text));
  b.close();
});

test('a write that could not be recorded in the write log says so, and that the game file was written', async () => {
  const b = await banner({ writeLogProblem: 'the write could not be recorded in the write log (open write-log.jsonl: access is denied)' });
  assert.equal(b.gw.className, 'warn');
  assert.match(b.text, /The write could not be recorded in the write log \(open write-log\.jsonl: access is denied\)\. The game's file was written; only the record of it is missing\./);
  b.close();
});

test('a note of the written edits that could not be recorded says so, and that the game file was written', async () => {
  const b = await banner({ notesProblem: 'a note of the written edits could not be recorded (the record could not be read); it is tried again at the next write' });
  assert.equal(b.gw.className, 'warn');
  assert.match(b.text, /A note of the written edits could not be recorded \(the record could not be read\); it is tried again at the next write\. The game's file was written; only the editor's own record of the ground a Landsraad raise paid is behind\./);
  b.close();
});

test('dropped notes of Landsraad ground keep a banner after the record banner is gone, and say a restart forgets that ground (#835)', async () => {
  const b = await banner({ notesProblem: '', notesDropped: true });
  assert.equal(b.gw.className, 'warn');
  assert.match(b.text, /Landsraad raises are refused\./);
  assert.match(b.text, /A tier removal is still written, but it keeps the rewards of that tier in the save/);
  assert.doesNotMatch(b.text, /still goes through/);
  assert.match(b.text, /Raises stay refused until the editor is restarted\. A restart forgets the ground that was dropped, so a raise after it may pay that ground again\./);
  b.close();
  const none = await banner({ notesDropped: false });
  assert.equal(none.gw.className, 'hide');
  none.close();
});

test('a record of the Landsraad ground that was moved aside is named in the banner, with the file and without the folder (#838)', async () => {
  const b = await banner({ recordNotice: "the editor's own record of the Landsraad ground it paid could not be used (the file is not usable), so a new record was started and the old file was kept as landsraad-paid-ab12.json.damaged-20261118T100000.000000 in the editor's own folder" });
  assert.equal(b.gw.className, 'warn');
  assert.match(b.text, /The editor's own record of the Landsraad ground it paid could not be used \(the file is not usable\), so a new record was started and the old file was kept as landsraad-paid-ab12\.json\.damaged-20261118T100000\.000000 in the editor's own folder\. The game's file is not touched; a raise now counts only the ground the new record holds\./);
  b.close();
});

test('with no notice about the record the banner stays hidden (#838)', async () => {
  const b = await banner({ recordNotice: '' });
  assert.equal(b.gw.className, 'hide');
  b.close();
});

test('with nothing wrong with the write log the banner stays hidden', async () => {
  const b = await banner({ writeLogProblem: '' });
  assert.equal(b.gw.className, 'hide');
  b.close();
});

test('a table defined differently from the game is a notice at open, not a block', async () => {
  const b = await banner({ schemaNote: 'This save\'s tables are not all defined as in the game this editor was built against (defined differently: items). You can keep editing.' });
  assert.match(b.text, /This save is not quite the one this editor knows\./);
  assert.match(b.text, /defined differently: items/);
  assert.match(b.text, /You can keep editing/);
  assert.equal(b.gw.className.includes('warn'), false, 'it is not a warning that stops anything');
  assert.equal(b.gw.className.includes('hide'), false);
  b.close();
});

test('a save whose tables are as expected shows no such notice', async () => {
  const b = await banner({ schemaNote: '' });
  assert.ok(!/not quite the one/.test(b.text));
  b.close();
});

test('a queued Journey step or vehicle move is listed without its id, and the id is the tooltip of its line (#618)', async () => {
  const b = await banner({ dirty: true, pending: ['journey STEP_ABC_1 completed (3 rows)', 'moved vehicle 4711 next to player', 'xp +500'] });
  const lis = [...b.gw.querySelectorAll('.bn-list li')];
  assert.deepEqual(lis.map((l) => l.textContent), ['Journey step: completed', 'Move a vehicle next to the character', 'Add 500 XP']);
  assert.deepEqual(lis.map((l) => l.getAttribute('title')), ['Journey step id STEP_ABC_1', 'Vehicle number 4711', '']);
  assert.ok(!/STEP_ABC_1|4711/.test(b.gw.querySelector('.bn-list').textContent));
  b.close();
});
