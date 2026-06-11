// API layer — all fetch calls in one place.
const API = {
  machines:  ()             => fetch('/api/machines').then(r => r.json()),
  send: (id, event, payload) => {
    let url = '/api/send?machine=' + id + '&event=' + encodeURIComponent(event);
    if (payload !== undefined && payload !== '') url += '&payload=' + encodeURIComponent(payload);
    return fetch(url).then(r => r.json());
  },
  reset:     (id)           => fetch('/api/reset?machine=' + id).then(r => r.json()),
  startAt:   (id, to, from) => fetch('/api/startat?machine=' + id + '&to=' + encodeURIComponent(to) + (from ? '&from=' + encodeURIComponent(from) : '')).then(r => r.json()),
  history:   (id)           => fetch('/api/history?machine=' + id).then(r => r.json()),
  mermaid:   (id)           => fetch('/api/mermaid?machine=' + id).then(r => r.text()),
  topology:  (id)           => fetch('/api/topology?machine=' + id).then(r => r.json()),
  serialize:   (id)       => fetch('/api/serialize?machine=' + id).then(r => r.text()),
  deserialize: (id, json) => fetch('/api/deserialize?machine=' + id, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: json,
  }).then(r => r.json()),
  import: (id, mermaidText) => fetch('/api/import', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id, mermaid: mermaidText }),
  }).then(r => r.json()),
};
