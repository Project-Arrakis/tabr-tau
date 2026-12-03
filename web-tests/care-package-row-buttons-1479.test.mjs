// #1479: Player > Character > Care package: the five buttons of a kit row (Apply, Edit, Duplicate, Export, Delete) are in one cell, and the cell keeps them on one line, so Delete is not left alone on a
// second line (the same family as #1469). jsdom lays nothing out, so the cell's contents are read from the page and the rule from the style sheet (the pattern of give-augments-layout-1136.test.mjs).
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const CSS = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8');
const LIMITS = { kits: 20, items: 50, name: 60, quantity: 1000000, xp: 100000000, skillPoints: 100000, fileBytes: 65536 };
const KIT = { name: 'Starter', items: [{ item: 'SpicedFuelCell', quantity: 100 }], xp: 5000, skillPoints: 3, problem: '' };

test('#1479: the five kit buttons are in one cell, and the cell is kept on one line by the style sheet', async () => {
  const ui = await boot({ get: { '/api/kits': { kits: [KIT], limits: LIMITS, problem: '' } } });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:carepackage"]'); await ui.settle();
  const apply = ui.doc.querySelector('td > button[data-act="kitApply"]');
  assert.ok(apply, 'the Apply button is a direct child of the cell');
  assert.deepEqual([...apply.parentElement.querySelectorAll(':scope > button')].map((b) => b.dataset.act), ['kitApply', 'kitEdit', 'kitDup', 'kitExport', 'kitDel'], 'the five buttons, in the one cell');
  const m = CSS.match(/(?:^|\})([^{}]*kitApply[^{}]*)\{([^}]*)\}/);
  assert.ok(m, 'a rule for the cell of the kit buttons');
  assert.match(m[1].replace(/\/\*[^*]*\*\//g, '').trim(), /^td:has\(> button\[data-act="kitApply"\]\)$/);
  assert.match(m[2], /white-space:\s*nowrap/);
});
