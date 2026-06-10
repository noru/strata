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

function openDiagramModal() {
  const src = document.getElementById('diagram').innerHTML;
  if (!src) return;
  const body = document.getElementById('diagramModalBody');
  body.innerHTML = src;
  const svgEl = body.querySelector('svg');
  if (svgEl) {
    svgEl.removeAttribute('width');
    svgEl.removeAttribute('height');
    svgEl.style.cssText = '';   // wipe mermaid's inline max-width
    svgEl.style.width = '100%';
    svgEl.style.height = 'auto';
  }
  document.getElementById('diagramModal').classList.remove('hidden');
}

function closeDiagramModal() {
  document.getElementById('diagramModal').classList.add('hidden');
  document.getElementById('diagramModalBody').innerHTML = '';
}

document.addEventListener('keydown', e => { if (e.key === 'Escape') closeDiagramModal(); });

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
