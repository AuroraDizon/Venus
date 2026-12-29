// The phone's screens. window.now and window.voices are called by the app (Main.java).
const $ = id => document.getElementById(id), root = document.documentElement, text = $('text'), P = window.Phone;
let floating = false; let keptID = ''; /* the saved text that's open: saving again changes that one */ let changing = false; let look = {lights: 'both', stars: true}; let st = {active: false}, list = [], loaded = false;
/* The text up to a place, or all of it. The browser keeps typed and pasted line breaks as <br>, which textContent leaves out. */
function flat(node, at) {
  let s = '', done = false;
  (function walk(e) {
    for (let i = 0; i < e.childNodes.length && !done; i++) {
      if (e === node && i === at) { done = true; return; } const c = e.childNodes[i];
      if (c.nodeType === 3) { if (c === node) { s += c.data.slice(0, at); done = true; } else s += c.data; }
      else if (c.nodeName === 'BR') s += '\n'; else { if (s && !s.endsWith('\n')) s += '\n'; walk(c); }
    }
    if (e === node) done = true;
  })(text); return s.replace(/\r\n?/g, '\n');
}
const settle = () => { if (text.firstElementChild) text.textContent = value(); };
let timer; const say = (t, act, go) => { $('toast').textContent = t; if (act) { const b = document.createElement('button'); b.textContent = act; b.onclick = () => { $('toast').classList.remove('on'); go(); }; $('toast').append(b); } $('toast').classList.add('on'); clearTimeout(timer); timer = setTimeout(() => $('toast').classList.remove('on'), 5000); };
const value = () => flat(), blank = () => { text.classList.toggle('blank', !value()); $('face').hidden = !!value(); $('floatask').hidden = !!value() || floating; };
function place(at) { const w = document.createTreeWalker(text, NodeFilter.SHOW_TEXT); let n, last; while ((n = w.nextNode())) { if (at <= n.length) return [n, at]; at -= n.length; last = n; } return last ? [last, last.length] : [text, 0]; }
function range(a, b) { const r = document.createRange(); r.setStart(...place(a)); r.setEnd(...place(b)); return r; }
const can = window.Highlight && CSS.highlights, lit = can ? {sentence: new Highlight(), word: new Highlight()} : null; if (can) { lit.word.priority = 1; for (const k in lit) CSS.highlights.set(k, lit[k]); }
let scrolled = -1, touched = 0; $('scroll').addEventListener('touchmove', () => { touched = Date.now(); }, {passive: true});
function light() {
  if (can) { lit.sentence.clear(); lit.word.clear(); } if (!st.active) return;
  const s = range(...st.piece); if (can) { const word = st.word[1] > st.word[0] && /both|word/.test(look.lights); if (word) lit.word.add(range(...st.word)); if (/both|sentence/.test(look.lights)) { if (word) { lit.sentence.add(range(st.piece[0], st.word[0])); lit.sentence.add(range(st.word[1], st.piece[1])); } else lit.sentence.add(s); } }
  if (scrolled !== st.piece[0] && Date.now() - touched > 4000 && !$('read').hidden) { scrolled = st.piece[0]; const r = s.getBoundingClientRect(), b = $('scroll').getBoundingClientRect(); if (r.top < b.top + 10 || r.bottom > b.bottom - 40) $('scroll').scrollBy({top: r.top - b.top - b.height * .25, behavior: 'smooth'}); }
}
const name = () => list.find(v => v.id === P.voice());
function draw() {
  const going = st.active && !st.paused; root.classList.toggle('active', st.active); root.classList.toggle('waking', going && st.waking);
  $('playicon').setAttribute('d', going ? 'M6.5 5.5h4v13h-4zM13.5 5.5h4v13h-4z' : 'M8 5.5v13l11-6.5z'); $('play').setAttribute('aria-label', going ? 'Pause' : st.active ? 'Go on' : 'Read aloud'); $('back').disabled = $('next').disabled = !st.active;
  $('progress').firstChild.style.width = (st.active ? st.part * 100 : 0) + '%'; text.contentEditable = st.active ? 'false' : 'plaintext-only';
  $('status').textContent = st.active ? st.paused ? 'Paused' : st.waking ? st.fetching ? 'Getting this voice…' : 'One moment…' : 'Tap a word to go there or change it' : loaded && !list.length ? 'This phone has no voices yet. Look under Voices.' : ''; $('who').textContent = name()?.name || ''; $('speed').textContent = (+P.speed().toFixed(2)) + '×'; light();
}
window.now = v => { if (v.err && v.err !== st.err) say(v.err); if ('text' in v && v.text && (v.active || !value())) { settle(); if (value() !== v.text) { if (!changing) keptID = ''; text.textContent = v.text; } changing = false; if (v.job !== st.job) scrolled = -1; blank(); } st = v; draw(); };
window.voices = l => { list = l; loaded = true; drawVoices(); draw(); };
$('play').onclick = () => { if (st.active) return P.toggle(); if (!value().trim()) return say('Paste or type something first.'); text.blur(); settle(); P.read(value(), 0); };
$('back').onclick = () => P.skip(-1); $('next').onclick = () => P.skip(1);
$('speed').onclick = () => { const l = [1, 1.2, 1.5, 1.75, 2, 2.5, .8]; P.speed(l[(l.findIndex(v => Math.abs(v - P.speed()) < .01) + 1) % l.length]); draw(); };
$('paste').onclick = () => { keptID = ''; const t = P.clip(); if (!t.trim()) return say('Nothing is copied yet.'); text.textContent = t; blank(); P.read(t, 0); };
const fixer = change({jump: p => P.seek(p), pause: () => { if (!st.paused) P.toggle(); }, again: () => { if (st.active && st.paused) P.toggle(); }, apply: (t, at) => { changing = true; P.read(t, at); }});
$('clear').onclick = () => { keptID = ''; P.stop(); text.textContent = ''; blank(); };
text.addEventListener('input', () => { if (!value().trim()) text.textContent = ''; blank(); });
text.addEventListener('click', e => { if (!st.active) return; const r = document.caretRangeFromPoint(e.clientX, e.clientY); if (!r || !text.contains(r.startContainer)) return; fixer.open(value(), flat(r.startContainer, r.startOffset).length, e.clientX, e.clientY); });
function drawVoices() {
  const box = $('list'); box.replaceChildren(); let group; if (!list.length) { const p = document.createElement('p'); p.textContent = 'No voices were found. Press “Get more”, or install “Speech Services by Google” from the Play Store.'; box.append(p); }
  for (const v of list) {
    if (v.group !== group) { group = v.group; const h = document.createElement('h2'); h.textContent = group; box.append(h); }
    const d = document.createElement('div'), p = document.createElement('button'), h = document.createElement('button'), s = document.createElement('small'); d.className = 'voice' + (v.id === P.voice() ? ' on' : ''); p.className = 'pick'; h.className = 'hear'; p.append(v.name); if (v.about) { s.textContent = v.about; p.append(s); }
    h.innerHTML = '<svg viewBox="0 0 24 24"><path d="M8 5.5v13l11-6.5z"/></svg>'; h.setAttribute('aria-label', 'Hear ' + v.name); h.onclick = () => P.hear(v.id, `Hello, I’m ${/^Voice/.test(v.name) ? 'one of your voices' : v.name}. Highlight something, and I’ll read it to you.`);
    p.onclick = () => { P.choose(v.id); for (const x of document.querySelectorAll('.voice.on')) x.classList.remove('on'); d.classList.add('on'); draw(); }; d.append(p, h); box.append(d);
  }
}
$('more').onclick = () => P.more();
let shown; function page(p) { shown = p; for (const k of ['read', 'saved', 'voices', 'settings']) $(k).hidden = k !== p; for (const b of $('tabs').children) b.classList.toggle('on', b.dataset.p === p); light(); }
$('tabs').onclick = e => { if (e.target.dataset.p) page(e.target.dataset.p); }; $('who').onclick = () => page('voices');
window.back = () => { if (fixer.shown) { fixer.close(); return true; } if (!$('kinds').hidden) { $('kinds').hidden = true; return true; } if (shown === 'read') return false; page('read'); return true; };
const size = v => { root.style.setProperty('--size', v + 'px'); $('size').value = v; }; $('size').oninput = () => { size($('size').value); P.keep('size', $('size').value); }; size(P.kept('size') || 19);
function sky() { const c = $('sky'), k = devicePixelRatio || 1, w = c.width = innerWidth * k, h = c.height = innerHeight * k, x = c.getContext('2d'); if (!look.stars || look.day) return; let s = 7; const r = () => (s = s * 16807 % 2147483647) / 2147483647; for (let i = 0; i < innerWidth * innerHeight / 1500; i++) { const b = r() ** 7; x.fillStyle = `rgba(${['255,244,230', '225,232,255', '255,222,205'][i % 3]},${.08 + b * .6})`; const d = Math.max(1, k * (.5 + b * .5)); x.fillRect(r() * w, r() * h, d, d); } }
$('save').onclick = () => { if (!value().trim()) return say('There’s nothing to save yet.'); $('kinds').hidden = false; };
$('kinds').onclick = e => { const k = e.target.dataset.k; if (k === undefined && e.target !== $('kinds')) return; $('kinds').hidden = true; if (k === 'venus') keepIt(); else if (k) P.save(value(), k); };
window.saved = t => say(t);
let asked = false; // for the planet above other apps
window.floats = on => { if (asked && !on) $('floathelp').hidden = false; if (on) $('floathelp').hidden = true; floating = on; $('floaton').checked = on; blank(); };
window.taps = (on, go) => { $('tapon').hidden = !on; $('tapoff').hidden = on; if (go) { page('settings'); $('taphead').scrollIntoView({block: 'start'}); } };
$('tapgo').onclick = () => P.allowTap(); $('tappage').onclick = () => P.appPage();
$('floaton').onchange = () => { asked = $('floaton').checked; P.floating($('floaton').checked); };
$('floatask').onclick = () => { asked = true; page('settings'); P.floating(true); };
function keepIt() { const id = P.keepText(keptID, value()); if (!id) return say('It couldn’t be saved.'); keptID = id; drawShelf(); say('Saved in Venus.', 'See it', () => page('saved')); }
function drawShelf() {
  const l = JSON.parse(P.shelf() || '[]'); $('none').hidden = l.length > 0; if (!l.some(k => k.id === keptID)) keptID = '';
  $('shelf').replaceChildren(...l.map(k => { const d = document.createElement('div'), o = document.createElement('button'), b = document.createElement('b'), s = document.createElement('small'), x = document.createElement('button'); d.className = 'text'; o.className = 'open'; b.textContent = k.title; s.textContent = `${new Date(k.when).toLocaleDateString(undefined, {year: 'numeric', month: 'long', day: 'numeric'})}, ${k.words} word${k.words === 1 ? '' : 's'}`; o.append(b, s);
    o.onclick = () => { P.stop(); text.textContent = P.kept(k.id, true); keptID = k.id; blank(); page('read'); $('scroll').scrollTop = 0; }; x.className = 'del'; x.textContent = 'Delete'; x.setAttribute('aria-label', 'Delete ' + k.title); x.onclick = () => { const t = P.kept(k.id, true); P.drop(k.id); drawShelf(); say('Deleted.', 'Undo', () => { P.keepText('', t); drawShelf(); }); }; d.append(o, x); return d; }));
}
window.shelved = drawShelf;
const plainSmall = $('small').src;
function small(tint) { // the little Venus has the same clouds
  if (!tint) { $('small').src = plainSmall; return; } const m = new Image(); m.onload = () => { const c = document.createElement('canvas'); c.width = m.width; c.height = m.height; const x = c.getContext('2d'); x.drawImage(m, 0, 0); const d = x.getImageData(0, 0, c.width, c.height), a = d.data, n = parseInt(tint.slice(1), 16), t = [n >> 16 & 255, n >> 8 & 255, n & 255]; for (let i = 0; i < a.length; i += 4) { const g = (.3 * a[i] + .55 * a[i + 1] + .15 * a[i + 2]) / 255; for (let k = 0; k < 3; k++) a[i + k] = Math.min(255, .82 * (t[k] * g * 1.2 + 102 * g * g * g) + .18 * a[i + k]); } x.putImageData(d, 0, 0); $('small').src = c.toDataURL(); }; m.src = plainSmall;
}
const planet = gas($('gas'), {picture: $('planet'), most: 560, rate: 26});
theme({box: $('looks'), keep: t => P.keep('look', t), changed: v => { look = v; planet.look(v); small(v.tint); P.color(v.night, !!v.day); P.paint(JSON.stringify(v.paint)); sky(); light(); }}).load(P.kept('look'));
addEventListener('resize', sky); page('read'); blank(); draw(); drawShelf();
