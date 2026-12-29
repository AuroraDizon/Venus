// A word that was clicked while Venus reads: go there, or change it, here or everywhere. The PC and the phone share this.
const IN = /[\p{L}\p{N}]/u;
/* where the word at a place begins and ends; "Mara's" is the word Mara */
export function wordAround(s, at) {
  const ok = i => i >= 0 && i < s.length && (IN.test(s[i]) || /[\ud800-\udfff]/.test(s[i]) || /['’-]/.test(s[i]) && IN.test(s[i - 1] || '') && IN.test(s[i + 1] || ''));
  if (!ok(at)) at--; if (!ok(at)) return null; let a = at, b = at + 1; while (ok(a - 1)) a--; while (ok(b)) b++;
  const own = s.slice(a, b).match(/['’]s$/i); if (own && at < b - 2) b -= 2; return [a, b];
}
export function places(s, word) {
  const x = new RegExp('(?<![\\p{L}\\p{N}])' + word.replace(/[.*+?^${}()|[\]\\/-]/g, '\\$&') + '(?![\\p{L}\\p{N}])', 'giu'); return [...s.matchAll(x)].map(m => m.index);
}
/* the new text, and where the clicked word is in it */
export function changed(s, [a, b], to, everywhere) {
  const n = b - a, l = everywhere ? places(s, s.slice(a, b)) : [a]; let out = '', done = 0, at = a; for (const i of l) { out += s.slice(done, i); if (i === a) at = out.length; out += to; done = i + n; } return [out + s.slice(done), at];
}
/* jump(place), pause(), apply(text, place), again() */
export function change({jump, pause, apply, again}) {
  const box = document.body.appendChild(document.createElement('div')); box.id = 'change'; box.hidden = true; let held = false;
  const make = (t, c, s) => { const e = document.createElement(t); if (c) e.className = c; if (s) e.textContent = s; return e; };
  const close = go => { if (box.hidden) return; box.hidden = true; if (held && go !== false) again(); held = false; };
  function put(x, y) { box.hidden = false; const r = box.getBoundingClientRect(); box.style.left = Math.max(10, Math.min(innerWidth - r.width - 10, x - r.width / 2)) + 'px'; box.style.top = (y + 18 + r.height > innerHeight - 10 ? Math.max(10, y - r.height - 18) : y + 18) + 'px'; }
  function open(s, at, x, y) {
    close(); const w = wordAround(s, at); if (!w) return jump(at); const word = s.slice(...w);
    const go = make('button', 'btn', 'Read from here'), ch = make('button', 'btn main', `Change “${word.length > 24 ? word.slice(0, 23) + '…' : word}”`); go.onclick = () => { close(false); jump(at); };
    ch.onclick = () => {
      held = true; pause(); const n = places(s, word).length, f = make('form'), l = make('label', '', 'Change it to'), i = make('input'), all = make('label', 'all'), c = make('input'), row = make('div', 'acts'), no = make('button', 'btn', 'Cancel'), ok = make('button', 'btn main', 'Change');
      i.type = 'text'; i.value = word; i.maxLength = 200; i.spellcheck = false; i.autocomplete = 'off'; l.append(i); c.type = 'checkbox'; c.checked = true; all.append(c, ` Everywhere in this text (${n} places)`); all.hidden = n < 2; no.type = 'button'; no.onclick = () => close(); row.append(no, ok); f.append(l, all, row);
      f.onsubmit = e => { e.preventDefault(); const to = i.value.trim().replace(/\s+/g, ' '); if (!to || to === word) return close(); const [t, p] = changed(s, w, to, c.checked && n > 1); close(false); apply(t, p); };
      box.replaceChildren(f); put(x, y); i.focus(); i.select();
    };
    box.replaceChildren(go, ch); put(x, y);
  }
  document.addEventListener('pointerdown', e => { if (!box.contains(e.target)) close(); }, true);
  box.addEventListener('keydown', e => { e.stopPropagation(); if (e.key === 'Escape') close(); });
  return {open, close, get shown() { return !box.hidden; }};
}
