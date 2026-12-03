// #1468: Player > Inventory > Character: pressing Augments on a row, or an augment of the row, selects that item and brings its Augments card (above the list) into view, with the focus on its first
// control. The redraw keeps the page where it was (render('scroll')), so before the fix the page did not move. jsdom lays nothing out, so the test records the scrolls (scrollIntoView on the card,
// and its options) and reads the focus. With the system's reduced motion the move is at once ('auto'), otherwise smooth. A focus already inside the card is left alone. Nothing is written.
import test, { afterEach } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { boot, closeAll } from './boot.mjs';

afterEach(closeAll);

const here = path.dirname(fileURLToPath(import.meta.url));
const CSS = fs.readFileSync(path.join(here, '..', 'internal', 'web', 'static', 'app.css'), 'utf8');
const FIX = JSON.parse(fs.readFileSync(path.join(process.env.UI_FIXTURES_DIR || path.join(here, 'fixtures'), 'ui-fixtures.json'), 'utf8'));
const fit = { template_id: 'Helm_1', kind: 'clothing', limit: 2, options: [{ id: 'Aug_A', name: 'Plate', effects: [] }, { id: 'Aug_B', name: 'Weave', effects: [] }], applied: [{ id: 'Aug_B', name: 'Weave', quality: '5' }], unfitted: [] };

async function inventory({ reduced = false } = {}) {
  const log = [];
  const inv = JSON.parse(JSON.stringify(FIX['/api/player/inventory'].body));
  inv.items = [
    { id: 7, inventory_id: 1, inventory_name: 'Backpack', position_index: 0, template_id: 'Helm_1', stack_size: 1, quality_level: 5, durability: null, max_durability: null, augments: [{ name: 'Aug_B', quality: '5' }], aug_limit: 2 },
    { id: 8, inventory_id: 1, inventory_name: 'Backpack', position_index: 1, template_id: 'Helm_1', stack_size: 1, quality_level: 5, durability: null, max_durability: null, augments: [], aug_limit: 2 },
  ];
  inv.templates = ['Helm_1'];
  const ui = await boot({
    get: { '/api/player/inventory': inv }, post: { '/api/items/augment-options': fit },
    pre: (w) => {
      w.matchMedia = (q) => ({ matches: reduced && /prefers-reduced-motion:\s*reduce/.test(q), media: q, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {} });
      w.Element.prototype.scrollIntoView = function (o) { log.push({ el: this, o }); };
    },
  });
  ui.click('[data-tab="player"]'); await ui.settle();
  ui.click('[data-sub="char:inventory"]'); await ui.settle();
  log.length = 0; // the scrolls of opening the page are not the subject
  return { ui, log };
}
const cardScrolls = (log) => log.filter((e) => e.el.id === 'augcard');

test('#1468: Augments on a row opens the card, scrolls it into view (smooth) and focuses its first control', async () => {
  const { ui, log } = await inventory();
  assert.equal(ui.doc.querySelector('#augcard'), null, 'no card before');
  ui.click('[data-act="augEdit"][data-id="8"]'); await ui.settle();
  const card = ui.doc.querySelector('#augcard');
  assert.ok(card, 'the Augments card is drawn');
  assert.equal(card.querySelector('h3').textContent.trim().startsWith('Augments:'), true);
  const s = cardScrolls(log);
  assert.equal(s.length, 1, 'the card is scrolled to once');
  assert.deepEqual({ block: s[0].o.block, behavior: s[0].o.behavior }, { block: 'start', behavior: 'smooth' });
  assert.equal(ui.doc.activeElement, card.querySelector('select'), 'the first control of the card has the focus');
  assert.equal(ui.doc.activeElement.id, 'augG');
  assert.equal(ui.posted.filter((p) => p.path !== '/api/items/augment-options').length, 0, 'nothing was written');
});

test('#1468: an augment of the row does the same, and with reduced motion the move is at once', async () => {
  const { ui, log } = await inventory({ reduced: true });
  const tag = ui.doc.querySelector('button.aug-tag[data-act="augEdit"][data-id="7"]');
  assert.ok(tag, 'the augment of an item that takes augments is a button');
  assert.equal(tag.textContent.trim().length > 0, true);
  assert.match(tag.getAttribute('aria-label'), /^Edit the augments of /);
  ui.click('button.aug-tag[data-id="7"]'); await ui.settle();
  const s = cardScrolls(log);
  assert.equal(s.length, 1);
  assert.equal(s[0].o.behavior, 'auto', 'reduced motion: no smooth scroll');
  assert.equal(ui.doc.activeElement.id, 'augG');
});

test('#1468: a focus already inside the card is not taken away', async () => {
  const { ui, log } = await inventory();
  ui.click('[data-act="augEdit"][data-id="8"]'); await ui.settle();
  ui.doc.querySelector('#au1').focus();
  log.length = 0;
  ui.click('[data-act="augEdit"][data-id="8"]'); await ui.settle(); // pressed again without the pointer moving the focus
  assert.equal(cardScrolls(log).length, 1, 'still brought into view');
  assert.equal(ui.doc.activeElement.id, 'au1', 'the focus stays where it was inside the card');
});

test('#1468: the augment button looks like the tag it replaces', () => {
  assert.match(CSS, /button\.tag\.aug-tag\{[^}]*cursor:pointer/);
  assert.match(CSS, /button\.tag\.aug-tag\{[^}]*font-family:inherit/);
});
