// Mermaid editor panel: load from server, live preview, syntax error recovery.
let _previewTimer;

async function loadDiagram(machineId) {
  const code = await API.mermaid(machineId);
  document.getElementById('mermaidEditor').value = code;
  await renderPreviewFromCode(code);
}

function schedulePreview() {
  clearTimeout(_previewTimer);
  _previewTimer = setTimeout(async () => {
    await renderPreviewFromCode(document.getElementById('mermaidEditor').value);
  }, 300);
}

async function renderPreviewFromCode(code) {
  const el = document.getElementById('diagram');
  el.innerHTML = '';
  if (!code.trim()) return;
  const uid = 'fsm' + Date.now();
  try {
    const { svg } = await mermaid.render(uid, code);
    document.getElementById(uid)?.remove();
    el.innerHTML = svg;
  } catch(e) {
    document.getElementById(uid)?.remove();
    // Re-initialize to clear Mermaid's corrupted internal state after a render error.
    mermaid.initialize({ startOnLoad: false, theme: 'default' });
    el.innerHTML = '<em style="color:#94a3b8;font-size:0.85rem">Invalid Mermaid syntax</em>';
  }
}
