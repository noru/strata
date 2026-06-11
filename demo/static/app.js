// Core app: machine selection, state panel, event buttons, history, toast.
// applyMermaid lives here because it coordinates state, editor, and topology panels.

let _toastTimer;

function showToast(msg) {
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.classList.add('show');
  clearTimeout(_toastTimer);
  _toastTimer = setTimeout(() => el.classList.remove('show'), 2500);
}

function currentMachine() {
  return document.getElementById('machineSelect').value;
}

async function loadMachine() {
  const id = currentMachine();
  clearTopologyResults();
  await refreshState(id);
  await loadDiagram(id);
}

async function refreshState(id) {
  const data = await API.machines();
  const m = data[id];
  if (!m) return;
  document.getElementById('currentState').textContent = m.current;
  document.getElementById('doneLabel').style.display = m.done ? 'block' : 'none';
  const subEl = document.getElementById('subState');
  if (m.subCurrent) {
    subEl.style.display = 'block';
    document.getElementById('subStateName').textContent = m.subCurrent;
  } else {
    subEl.style.display = 'none';
  }
  const prevEl = document.getElementById('prevState');
  if (m.previous) {
    prevEl.style.display = 'block';
    document.getElementById('prevStateName').textContent = m.previous;
  } else {
    prevEl.style.display = 'none';
  }
  renderButtons(m.events || []);
  populateStartAtSelects(m.states || []);
  await refreshHistory(id);
}

function populateStartAtSelects(states) {
  const sorted = [...states].sort();
  const toSel = document.getElementById('startAtTo');
  const fromSel = document.getElementById('startAtFrom');
  const prevTo = toSel.value;
  const prevFrom = fromSel.value;
  toSel.innerHTML = sorted.map(s => `<option value="${s}">${s}</option>`).join('');
  fromSel.innerHTML = '<option value="">(none)</option>' +
    sorted.map(s => `<option value="${s}">${s}</option>`).join('');
  if (sorted.includes(prevTo)) toSel.value = prevTo;
  if (prevFrom === '' || sorted.includes(prevFrom)) fromSel.value = prevFrom;
  document.getElementById('startAtError').textContent = '';
}

async function jumpToState() {
  const id = currentMachine();
  const to = document.getElementById('startAtTo').value;
  const from = document.getElementById('startAtFrom').value;
  const errEl = document.getElementById('startAtError');
  errEl.textContent = '';
  const data = await API.startAt(id, to, from);
  if (data.error) {
    errEl.textContent = data.error;
    return;
  }
  clearTopologyResults();
  await refreshState(id);
  await loadDiagram(id);
}

async function refreshHistory(id) {
  const entries = await API.history(id);
  const el = document.getElementById('history');
  if (!entries || !entries.length) {
    el.innerHTML = '<em style="color:#94a3b8">No transitions yet</em>';
    return;
  }
  el.innerHTML = [...entries].reverse().map(e => {
    const payloadStr = e.Payload != null
      ? `<span class="history-payload">${JSON.stringify(e.Payload)}</span>`
      : '';
    return `<div>${e.From} &rarr; <strong>${e.To}</strong> <span style="color:#64748b">[${e.Event}]</span>${payloadStr}</div>`;
  }).join('');
}

function renderButtons(events) {
  document.getElementById('eventButtons').innerHTML = (events || []).map(ev =>
    `<button onclick="sendEvent('${ev}')">${ev}</button>`
  ).join('');
}

async function sendEvent(event) {
  const id = currentMachine();
  const payload = document.getElementById('payloadInput').value.trim();
  const data = await API.send(id, event, payload || undefined);
  if (data.error) showToast('"' + event + '" failed: ' + data.error);
  await refreshState(id);
}

async function resetMachine() {
  const id = currentMachine();
  await API.reset(id);
  clearTopologyResults();
  await refreshState(id);
  await loadDiagram(id);
}

async function exportJSON() {
  const id = currentMachine();
  const statusEl = document.getElementById('serialStatus');
  statusEl.textContent = '';
  const text = await API.serialize(id);
  document.getElementById('serialEditor').value = text;
  statusEl.textContent = 'Exported';
  setTimeout(() => { statusEl.textContent = ''; }, 2000);
}

async function importJSON() {
  const id = currentMachine();
  const statusEl = document.getElementById('serialStatus');
  const json = document.getElementById('serialEditor').value.trim();
  if (!json) { showToast('Paste JSON first'); return; }
  statusEl.textContent = '';
  const data = await API.deserialize(id, json);
  if (data.error) {
    showToast('Restore failed: ' + data.error);
    return;
  }
  statusEl.textContent = 'Restored to ' + data.current;
  setTimeout(() => { statusEl.textContent = ''; }, 2500);
  clearTopologyResults();
  await refreshState(id);
  await loadDiagram(id);
}

async function applyMermaid() {
  const id = currentMachine();
  const mermaidText = document.getElementById('mermaidEditor').value;
  const statusEl = document.getElementById('importStatus');
  statusEl.textContent = 'Applying...';
  statusEl.style.color = '#64748b';
  try {
    const data = await API.import(id, mermaidText);
    if (data.error) {
      showToast('Import failed: ' + data.error);
      statusEl.textContent = '';
      return;
    }
    statusEl.textContent = 'Applied!';
    statusEl.style.color = '#16a34a';
    setTimeout(() => { statusEl.textContent = ''; }, 2000);
    clearTopologyResults();
    await refreshState(id);
    await loadDiagram(id);
  } catch(e) {
    showToast('Import error: ' + e.message);
    statusEl.textContent = '';
  }
}

// Bootstrap
mermaid.initialize({ startOnLoad: false, theme: 'default' });
loadMachine();
