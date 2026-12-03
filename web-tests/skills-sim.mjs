// A stand-in for the editor's skill requests in a jsdom test (#1418): after a POST to a skill route is answered, the object the test serves for GET /api/player/skills holds the ranks the request set,
// so the page reads back the state its own change produced (the Undo offer is dropped when the ranks it read are not the ones the action set). It follows the rules of the server for scope only
// (Max and Reset of a school, a tree or all; one rank; a batch of ranks); points are not worked out, the tests that care about points assert the request bodies.
export function simulateSkills(ui, data) {
  const orig = ui.w.fetch;
  const set = (m, r) => { m.rank = r; m.spent = r > 0 ? (m.ladder[r - 1] ?? m.spent) : 0; };
  const scope = (b) => data.modules.filter((m) => m.known && m.school !== 'Hidden' && m.school !== 'Other' && (b.school === 'all' || b.school === undefined || m.school === b.school) && (b.tree === undefined || m.tree === b.tree));
  ui.w.fetch = async (p, opt = {}) => {
    const res = await orig(p, opt);
    if ((opt.method || 'GET') !== 'POST' || !res.ok) return res;
    const path = new URL(p, 'http://127.0.0.1:8090').pathname, b = opt.body ? JSON.parse(opt.body) : {};
    if (path === '/api/player/skills/module') {
      if (b.ranks) for (const [id, r] of Object.entries(b.ranks)) { const m = data.modules.find((x) => x.id === id); if (m) set(m, r); }
      else { const m = data.modules.find((x) => x.id === b.module); if (m) set(m, b.level); }
    } else if (path === '/api/player/skills/max') scope(b).forEach((m) => set(m, m.max));
    else if (path === '/api/player/skills/reset') scope(b).forEach((m) => set(m, 0));
    return res;
  };
}
