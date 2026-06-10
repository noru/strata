// Topology panel: fetch analysis from server and render the report.

function clearTopologyResults() {
  document.getElementById('topologyResults').innerHTML = '';
}

async function analyzeTopology() {
  const id = document.getElementById('machineSelect').value;
  const r = await API.topology(id);
  document.getElementById('topologyResults').innerHTML = renderTopologyReport(r);
}

function renderTopologyReport(r) {
  function row(status, label, detail) {
    const icons = { ok: '✓', warn: '⚠', skip: '—' };
    const cls   = { ok: 'topo-icon-ok', warn: 'topo-icon-warn', skip: 'topo-icon-skip' };
    const detailHtml = detail ? `<span class="topo-detail">${detail}</span>` : '';
    return `<div class="topo-row">
      <span class="${cls[status]}">${icons[status]}</span>
      <div class="topo-label">${label}${detailHtml}</div>
    </div>`;
  }

  const parts = [];
  parts.push(r.Issues
    ? `<div class="topo-summary topo-warn-bg">Issues found</div>`
    : `<div class="topo-summary topo-ok-bg">No issues</div>`);

  if (!r.HasCycles) {
    parts.push(row('ok', 'No cycles'));
  } else {
    const detail = (r.Cycles || []).map(c => [...c, c[0]].join(' → ')).join('\n');
    parts.push(row('warn', `${(r.Cycles||[]).length} cycle(s) detected`, detail));
  }

  if (!r.HasCycles && r.TopologicalOrder && r.TopologicalOrder.length) {
    const levelStr = r.TopologicalOrder
      .map(level => level.length > 1 ? `[${level.join(', ')}]` : level[0])
      .join(' → ');
    parts.push(row('ok', 'Topological order (by level)', levelStr));
  }

  const unreachable = r.UnreachableStates || [];
  parts.push(unreachable.length === 0
    ? row('ok', 'All states reachable from initial')
    : row('warn', `${unreachable.length} unreachable state(s)`, unreachable.join(', ')));

  const traps = r.TrapStates || [];
  parts.push(traps.length === 0
    ? row('ok', 'No trap states')
    : row('warn', `${traps.length} trap state(s) — non-final with no outgoing transitions`, traps.join(', ')));

  const shadows = r.ShadowTransitions || [];
  if (shadows.length === 0) {
    parts.push(row('ok', 'No shadow transitions'));
  } else {
    const detail = shadows.map(s =>
      `${s.From} –[${s.Event}]→ ${s.Dead.To}  never fires  (${s.Active.To} matches first)`
    ).join('\n');
    parts.push(row('warn', `${shadows.length} shadow transition(s)`, detail));
  }

  if (r.NoExitStates === null || r.NoExitStates === undefined) {
    parts.push(row('skip', 'Dead-end check skipped — no final states defined'));
  } else {
    const noExit = r.NoExitStates;
    parts.push(noExit.length === 0
      ? row('ok', 'All reachable states can reach a final state')
      : row('warn', `${noExit.length} dead-end state(s) — reachable but cannot reach any final state`, noExit.join(', ')));
  }

  return parts.join('');
}
