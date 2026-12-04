// #1469: Config tab: the labels of the Reset buttons (a setting's Reset, its disabled forms, and Reset all to defaults) stay on one line. The row they sit in wraps instead, so on a phone the button
// goes to the next line whole. jsdom lays nothing out, so the rule is read from the style sheet (the same way give-augments-layout-1136.test.mjs reads widths), and the buttons the rule must
// reach are read from the page.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const CSS = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8');
const S = '/Script/DuneSandbox.UserServerCustomSettings';
const FILE = {
  name: 'ServerCustomSettings.ini', text: '', gameRunning: false,
  entries: [{ line: 1, section: S, key: 'DifficultyLevel', value: 'Custom' }, { line: 2, section: S, key: 'GatheringAmount', value: '4.000000' }, { line: 4, section: S, key: 'LootRespawnSpeed', value: '1.000000' }],
  defaults: [{ line: 1, key: 'DifficultyLevel', known: false, atDefault: false }, { line: 2, key: 'GatheringAmount', known: true, default: '1.000000', atDefault: false, min: 0.1, max: 10 }, { line: 4, key: 'LootRespawnSpeed', known: true, default: '1.000000', atDefault: true, min: 0.1, max: 10 }],
  resetCounts: { change: 1, atDefault: 1, noDefault: 1, otherParts: 0 },
};
const rule = () => { const m = CSS.match(/(?:^|\})([^{}]*cfgReset[^{}]*)\{([^}]*)\}/); assert.ok(m, 'a rule for the Reset buttons'); return { sel: m[1], body: m[2] }; };

test('#1469: every Config Reset button is reached by the one-line rule', async () => {
  const ui = await boot({ get: { '/api/config/files': [{ name: FILE.name, empty: false }], '/api/config/file': FILE, '/api/config/backups': [] } });
  ui.click('[data-tab="config"]'); await ui.settle();
  const all = ui.doc.querySelector('[data-act="cfgResetAll"]');
  assert.ok(all, 'Reset all to defaults');
  const live = ui.doc.querySelector('button[data-act="cfgReset"]');
  assert.ok(live, 'a setting Reset');
  const off = [...ui.doc.querySelectorAll('td button[disabled]')].filter((b) => b.textContent.trim() === 'Reset');
  assert.equal(off.length, 2, 'the Reset of a setting at its default and of one with no default');
  const { sel } = rule();
  assert.ok(sel.includes('button[data-act="cfgReset"]') && sel.includes('button[data-act="cfgResetAll"]'));
  assert.ok(sel.includes('button.cfg-rst'), 'the class every Reset button of a setting carries (issue 1493 took the describedby note away)');
  for (const x of [live, ...off]) assert.ok(x.classList.contains('cfg-rst'), 'the Reset of ' + (x.dataset.key || x.getAttribute('aria-label')));
});

test('#1469: the rule keeps the label on one line and never makes the button wider than its row', () => {
  const { body } = rule();
  assert.match(body, /white-space:\s*nowrap/, 'one line');
  assert.match(body, /flex:\s*none/, 'the row wraps; the button does not shrink');
  assert.match(body, /max-width:\s*100%/, 'never wider than the row, on a phone too');
  assert.match(CSS, /\.row\{[^}]*flex-wrap:\s*wrap/, 'the row the button sits in wraps');
});
