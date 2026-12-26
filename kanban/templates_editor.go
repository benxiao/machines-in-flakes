package main

// The Markdown editor used for descriptions and comments: a toolbar over a
// plain textarea. Photos (button, paste or drop) upload as card attachments
// and go in as Markdown image links.

const editorCSS = `
.editor { border: 1px solid var(--line-input); border-radius: 12px; background: var(--bg); overflow: hidden; }
.editor:focus-within { border-color: var(--primary); box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 18%, transparent); }
.toolbar { display: flex; gap: 2px; padding: 4px 6px; border-bottom: 1px solid var(--line-soft); background: var(--surface); flex-wrap: wrap; align-items: center; }
.toolbar button, .toolbar select { background: none; border: 1px solid transparent; border-radius: 6px; color: var(--body); font: inherit; font-size: 13px; padding: 4px 9px; cursor: pointer; min-height: 32px; width: auto; }
.toolbar button:hover, .toolbar select:hover { background: var(--surface-2); }
.toolbar select { padding-right: 4px; }
.toolbar .sep { width: 1px; align-self: stretch; background: var(--line-soft); margin: 4px 4px; }
.editor textarea { border: none; border-radius: 0; box-shadow: none; min-height: 120px; display: block; line-height: 1.55; }
.editor textarea:focus { box-shadow: none; }
.editor.drag-over { border-color: var(--accent); }
.editor-foot { display: flex; gap: 8px; align-items: center; margin-top: 10px; }
.editor-foot .muted { font-size: 12px; margin-left: auto; }
.md { line-height: 1.6; overflow-wrap: anywhere; }
.md > :first-child { margin-top: 0; }
.md > :last-child { margin-bottom: 0; }
.md p { margin: 0 0 0.7em; }
.md h1, .md h2, .md h3 { font-family: var(--sans); letter-spacing: 0; color: var(--ink); line-height: 1.25; margin: 0.9em 0 0.4em; }
.md h1 { font-size: 23px; font-weight: 600; }
.md h2 { font-size: 19px; font-weight: 600; }
.md h3 { font-size: 16px; font-weight: 600; }
.md strong { color: var(--ink); }
.md ul, .md ol { margin: 0 0 0.7em; padding-left: 1.4em; }
.md img { max-width: 100%; border-radius: 8px; border: 1px solid var(--line-soft); display: block; margin: 6px 0; }
.md blockquote { margin: 0 0 0.7em; padding-left: 12px; border-left: 3px solid var(--line); color: var(--muted); }
.md pre { background: var(--surface-2); border-radius: 8px; padding: 10px 12px; overflow-x: auto; }
.md table { border-collapse: collapse; margin-bottom: 0.7em; }
.md th, .md td { border: 1px solid var(--line-soft); padding: 4px 8px; }
.md input[type=checkbox] { margin-right: 6px; }
`

// editorToolbar is the toolbar markup; the Photo button only works on a saved card.
const editorToolbar = `<div class="toolbar">
  <button type="button" data-md="bold" title="Bold (Ctrl+B)"><b>B</b></button>
  <select data-md="size" title="Text size" aria-label="Text size">
    <option value="">Size</option><option value="0">Normal</option><option value="3">Large</option><option value="2">Larger</option><option value="1">Largest</option>
  </select>
  <button type="button" data-md="list" title="Bulleted list">• List</button>
  <button type="button" data-md="link" title="Link">Link</button>
  <span class="sep"></span>
  <button type="button" data-md="photo" title="Add photos (or paste / drop them in)">Photo</button>
  <input type="file" accept="image/*" multiple hidden>
</div>`

const editorJS = `
(function () {
  function edit(ta, start, end, text, selFrom, selTo) {
    ta.focus();
    ta.setSelectionRange(start, end);
    if (!document.execCommand('insertText', false, text)) ta.setRangeText(text, start, end, 'end');
    ta.setSelectionRange(selFrom, selTo);
    ta.dispatchEvent(new Event('input'));
  }
  function wrap(ta, mark, placeholder) {
    const s = ta.selectionStart, e = ta.selectionEnd, sel = ta.value.slice(s, e) || placeholder;
    edit(ta, s, e, mark + sel + mark, s + mark.length, s + mark.length + sel.length);
  }
  function lines(ta, change) {
    const v = ta.value, s = v.lastIndexOf('\n', ta.selectionStart - 1) + 1;
    let e = v.indexOf('\n', ta.selectionEnd); if (e < 0) e = v.length;
    const out = v.slice(s, e).split('\n').map(change).join('\n');
    edit(ta, s, e, out, s, s + out.length);
  }
  function insert(ta, text) {
    const s = ta.selectionStart, e = ta.selectionEnd;
    const before = s > 0 && ta.value[s - 1] !== '\n' ? '\n' : '';
    edit(ta, s, e, before + text + '\n', s + before.length + text.length + 1, s + before.length + text.length + 1);
  }
  function upload(ed, files) {
    const card = ed.dataset.card, ta = ed.querySelector('textarea');
    if (!card) { alert('Save the card first, then add photos.'); return; }
    for (const f of files) {
      if (!f.type.startsWith('image/')) continue;
      const tag = '![Uploading ' + (f.name || 'photo') + '…]()';
      insert(ta, tag);
      const fd = new FormData(); fd.append('file', f, f.name || 'pasted.png');
      fetch('/cards/' + card + '/attachments', {method: 'POST', headers: {Accept: 'application/json'}, body: fd})
        .then(r => r.json().then(j => { if (!r.ok) throw new Error(j.error || r.status); return j; }))
        .then(j => { ta.value = ta.value.replace(tag, j.markdown); ta.dispatchEvent(new Event('input')); })
        .catch(err => { ta.value = ta.value.replace(tag + '\n', ''); alert('Upload failed: ' + err.message); });
    }
  }
  document.querySelectorAll('.editor').forEach(ed => {
    const ta = ed.querySelector('textarea'), file = ed.querySelector('input[type=file]');
    if (!ed.dataset.card) { const p = ed.querySelector('[data-md=photo]'); if (p) p.hidden = true; }
    ed.querySelectorAll('button[data-md]').forEach(b => b.addEventListener('click', () => {
      const what = b.dataset.md;
      if (what === 'bold') wrap(ta, '**', 'bold text');
      if (what === 'list') lines(ta, l => /^\s*[-*] /.test(l) ? l.replace(/^(\s*)[-*] /, '$1') : '- ' + l);
      if (what === 'link') {
        const url = prompt('Link address'); if (!url) return;
        const s = ta.selectionStart, e = ta.selectionEnd, t = ta.value.slice(s, e) || 'link';
        edit(ta, s, e, '[' + t + '](' + url + ')', s + 1, s + 1 + t.length);
      }
      if (what === 'photo') file.click();
    }));
    const size = ed.querySelector('select[data-md=size]');
    size.addEventListener('change', () => {
      const n = +size.value; size.value = '';
      lines(ta, l => (n ? '#'.repeat(n) + ' ' : '') + l.replace(/^#{1,6} /, ''));
    });
    file.addEventListener('change', () => { upload(ed, file.files); file.value = ''; });
    ta.addEventListener('keydown', e => { if ((e.ctrlKey || e.metaKey) && e.key === 'b') { e.preventDefault(); wrap(ta, '**', 'bold text'); } });
    ta.addEventListener('paste', e => {
      const imgs = [...(e.clipboardData ? e.clipboardData.files : [])].filter(f => f.type.startsWith('image/'));
      if (imgs.length) { e.preventDefault(); upload(ed, imgs); }
    });
    ed.addEventListener('dragover', e => { if ([...e.dataTransfer.types].includes('Files')) { e.preventDefault(); ed.classList.add('drag-over'); } });
    ed.addEventListener('dragleave', () => ed.classList.remove('drag-over'));
    ed.addEventListener('drop', e => {
      ed.classList.remove('drag-over');
      if (e.dataTransfer.files.length) { e.preventDefault(); upload(ed, e.dataTransfer.files); }
    });
  });
})();
`
