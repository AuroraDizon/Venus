// Venus's window. The reading itself happens in Venus.exe; this shows it and asks for things.
import {gas} from './gas.js';
import {change} from './change.js';
import {theme} from './theme.js';
const $ = id => document.getElementById(id), root = document.documentElement;
const text = $('text');
let state = null, now = {active: false}, job = null, voices = [], mine = null, foreign = false, sample = null, sampleTurn = 0;

async function ask(path, body) {
  const r = await fetch(path, {method: 'POST', body: body === undefined ? undefined : JSON.stringify(body)});
  if (!r.ok) { say((await r.text()).trim()); return false; }
  return true;
}
let shelf = [], keptID = '', keptText = null;
let toastTimer;
function say(t, act, go) { $('toast').textContent = t; if (act) { const b = document.createElement('button'); b.textContent = act; b.onclick = go; $('toast').append(b); } $('toast').classList.add('on'); clearTimeout(toastTimer); toastTimer = setTimeout(() => $('toast').classList.remove('on'), 5000); }
const set = change => ask('/_set', change);

// ---- the text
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
const value = () => flat();
const settle = () => { if (text.firstElementChild) text.textContent = value(); }; // one plain piece, so that places in it can be found
function show(t) { text.textContent = t; blank(); }
function blank() {
  if (!text.textContent.trim()) { keptID = ''; keptText = null; } keepMark();
  const v = value(), n = v.trim() ? v.trim().split(/\s+/).length : 0; text.classList.toggle('blank', !v);
  const min = n / 165 / (state?.set.speed || 1);
  $('count').textContent = n ? `${n.toLocaleString()} word${n === 1 ? '' : 's'}, ${min < 1 ? 'less than a minute' : `about ${Math.round(min)} minute${Math.round(min) === 1 ? '' : 's'}`}` : '';
}
/* a place in the text, as the page's own node and offset */
function place(at) {
  const w = document.createTreeWalker(text, NodeFilter.SHOW_TEXT); let n, last = null;
  while ((n = w.nextNode())) { if (at <= n.length) return [n, at]; at -= n.length; last = n; }
  return last ? [last, last.length] : [text, 0];
}
function range(a, b) { const r = document.createRange(); r.setStart(...place(a)); r.setEnd(...place(b)); return r; }
const offset = (node, at) => flat(node, at).length;

const lit = {sentence: new Highlight(), word: new Highlight()};
lit.word.priority = 1; for (const k in lit) CSS.highlights.set(k, lit[k]);
let scrolled = -1, touched = 0;
$('scroll').addEventListener('wheel', () => { touched = Date.now(); }, {passive: true});
function light() {
  lit.sentence.clear(); lit.word.clear();
  if (!now.active || job !== now.job) return;
  const s = range(...now.piece); const word = now.word[1] > now.word[0] && /both|word/.test(look.lights); if (/both|sentence/.test(look.lights)) { if (word) { lit.sentence.add(range(now.piece[0], now.word[0])); lit.sentence.add(range(now.word[1], now.piece[1])); } else lit.sentence.add(s); }
  if (word) lit.word.add(range(...now.word));
  if (scrolled !== now.piece[0] && Date.now() - touched > 4000) { // follow, unless somebody is looking elsewhere
    scrolled = now.piece[0]; const r = s.getBoundingClientRect(), b = $('scroll').getBoundingClientRect();
    if (r.top < b.top + 30 || r.bottom > b.bottom - 90) $('scroll').scrollBy({top: r.top - b.top - b.height * .28, behavior: 'smooth'});
  }
}

const PLAY = 'M8 5.5v13l11-6.5z', PAUSE = 'M6.5 5.5h4v13h-4zM13.5 5.5h4v13h-4z';
function draw() {
  const going = now.active && !now.paused;
  root.classList.toggle('active', now.active); root.classList.toggle('waking', now.active && now.waking && !now.paused); root.classList.toggle('reading', now.active);
  $('playicon').setAttribute('d', going ? PAUSE : PLAY); $('play').title = going ? 'Pause' : now.active ? 'Go on' : 'Read aloud'; $('play').setAttribute('aria-label', $('play').title);
  $('back').disabled = $('next').disabled = !now.active;
  $('run').setAttribute('stroke-dasharray', `${now.active ? now.part : 0} 2`);
  text.contentEditable = now.active ? 'false' : 'plaintext-only';
  const st = $('status'); st.replaceChildren();
  if (!state) return;
  if (now.active) st.textContent = now.paused ? 'Paused' : now.waking ? 'One moment…' : 'Click a word to go there or change it.';
  else if (state.shortcut) { const k = document.createElement('kbd'); k.textContent = state.set.hotkey.name; st.append('Highlight text in any program, or point at a word, then press ', k); }
  else st.textContent = 'Another program uses Venus’s shortcut. Choose a new one in Settings.';
  planet.reading(going && !now.waking); light();
}

function hushFile() { if (!player.paused) player.pause(); }
function stopSample() { sampleTurn++; if (sample) { sample.pause(); sample = null; } }
async function play() {
  stopSample();
  if (now.active) return ask('/_do?what=toggle');
  if (state?.voices !== 'ready') return say('Venus needs its voices first.');
  let from = 0; const s = getSelection();
  if (s.rangeCount && text.contains(s.anchorNode) && !s.isCollapsed) from = offset(s.getRangeAt(0).startContainer, s.getRangeAt(0).startOffset);
  settle(); ask('/_read', {text: value(), from});
}
$('play').onclick = play;
$('back').onclick = () => ask('/_do?what=back'); $('next').onclick = () => ask('/_do?what=next');
text.addEventListener('input', () => { mine = null; foreign = false; $('mine').hidden = true; if (!value().trim()) text.textContent = ''; blank(); });
text.addEventListener('click', e => {
  if (!now.active || !getSelection().isCollapsed) return;
  const c = document.caretPositionFromPoint ? document.caretPositionFromPoint(e.clientX, e.clientY) : null, r = c ? null : document.caretRangeFromPoint?.(e.clientX, e.clientY);
  const node = c?.offsetNode || r?.startContainer; if (node && text.contains(node)) fixer.open(value(), offset(node, c ? c.offset : r.startOffset), e.clientX, e.clientY);
});
const fixer = change({jump: p => ask('/_do?what=seek&to=' + p), pause: () => ask('/_do?what=pause'), again: () => { if (now.active && now.paused) ask('/_do?what=toggle'); }, apply: (t, at) => ask('/_change', {text: t, from: at})});
$('clear').onclick = async () => { if (now.active) await ask('/_do?what=stop'); mine = null; foreign = false; $('mine').hidden = true; show(''); text.contentEditable = 'plaintext-only'; text.focus(); };
$('mine').onclick = async () => { if (now.active) await ask('/_do?what=stop'); show(mine); mine = null; foreign = false; $('mine').hidden = true; };
$('paste').onclick = async () => {
  const r = await fetch('/_clip', {method: 'POST'}); if (!r.ok) return say((await r.text()).trim());
  const t = await r.text(); mine = null; foreign = false; keptID = ''; keptText = null; $('mine').hidden = true;
  if (now.active) await ask('/_do?what=stop');
  show(t); if (state?.voices !== 'ready') return say('Venus needs its voices first.'); ask('/_read', {text: t, from: 0});
};
document.addEventListener('keydown', e => {
  if (e.code === 'Space' && (e.ctrlKey || now.active) && !e.target.closest('button,input')) { e.preventDefault(); play(); }
  if (e.key === 'Escape' && now.active && !recording) ask('/_do?what=stop');
});

$('mini').onclick = () => ask('/_mini', {text: value()});
document.addEventListener('visibilitychange', () => { if (!document.hidden) fetch('/_mini?off=1', {method: 'POST'}).catch(() => {}); });

// ---- texts kept in Venus: only when Save is pressed
const keepMark = () => { const on = keptText !== null && value().trim() === keptText; $('keep').classList.toggle('on', on); $('keep').textContent = on ? 'Saved' : 'Save'; };
$('keep').onclick = async () => {
  const t = value().trim(); if (!t) return say('There’s nothing to save yet.'); if (t === keptText) return page('saved');
  const r = await fetch('/_shelf', {method: 'POST', body: JSON.stringify({id: keptID, text: t})}); if (!r.ok) return say((await r.text()).trim()); keptID = (await r.json()).id; keptText = t; keepMark(); say('Saved in Venus.', 'See it', () => page('saved'));
};
async function openKept(id, read) {
  const r = await fetch('/_shelf?id=' + id); if (!r.ok) return say((await r.text()).trim()); const k = await r.json(); if (now.active) await ask('/_do?what=stop');
  mine = null; foreign = false; $('mine').hidden = true; show(k.text); keptID = k.id; keptText = k.text.trim(); keepMark(); $('scroll').scrollTop = 0; page('read'); if (read) play();
}
function drawShelf(l) {
  shelf = l; $('none').hidden = l.length > 0; if (keptID && !l.some(k => k.id === keptID)) { keptID = ''; keptText = null; } keepMark();
  $('shelf').replaceChildren(...l.map(k => {
    const d = document.createElement('div'), o = document.createElement('button'), b = document.createElement('b'), s = document.createElement('small'), p = document.createElement('button'), x = document.createElement('button'); d.className = 'text'; o.className = 'open'; b.textContent = k.title;
    s.textContent = `${new Date(k.when).toLocaleDateString(undefined, {year: 'numeric', month: 'long', day: 'numeric'})}, ${k.words.toLocaleString()} word${k.words === 1 ? '' : 's'}`; o.append(b, s); o.onclick = () => openKept(k.id); p.className = 'btn'; p.textContent = 'Read'; p.setAttribute('aria-label', 'Read ' + k.title); p.onclick = () => openKept(k.id, true);
    x.className = 'btn'; x.textContent = 'Delete'; x.setAttribute('aria-label', 'Delete ' + k.title); x.onclick = () => gone(k); const e = document.createElement('button'); e.className = 'btn'; e.textContent = 'Export…'; e.setAttribute('aria-label', 'Export ' + k.title); e.onclick = async () => { await openKept(k.id); menu(true); }; d.append(o, p, e, x); return d;
  }));
}
async function gone(k) {
  const t = await fetch('/_shelf?id=' + k.id); if (!t.ok) return; const text = (await t.json()).text; const r = await fetch('/_shelf?id=' + k.id, {method: 'DELETE'}); if (!r.ok) return say((await r.text()).trim());
  say(`Deleted “${k.title}”.`, 'Undo', () => { ask('/_shelf', {text}); $('toast').classList.remove('on'); });
}

// ---- files
const kinds = $('kinds'), menu = on => { kinds.hidden = !on; $('save').setAttribute('aria-expanded', on); if (on) { kinds.style.left = $('save').offsetLeft + 'px'; kinds.style.top = $('save').offsetTop + $('save').offsetHeight + 6 + 'px'; kinds.firstElementChild.focus(); } };
$('save').onclick = () => { if (!value().trim()) return say('There’s nothing to save yet.'); menu(kinds.hidden); };
document.addEventListener('pointerdown', e => { if (!kinds.hidden && !e.target.closest('#kinds,#save')) menu(false); });
kinds.addEventListener('keydown', e => { const l = [...kinds.children], i = l.indexOf(document.activeElement); if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); l[(i + (e.key === 'ArrowDown' ? 1 : l.length - 1)) % l.length].focus(); } if (e.key === 'Escape') { e.stopPropagation(); menu(false); $('save').focus(); } });
kinds.onclick = e => { const kind = e.target.dataset.k; if (!kind) return; menu(false); if (kind === 'mp3' && state?.voices !== 'ready') return say('Venus needs its voices first.'); ask('/_save', {text: value(), kind}); };
$('saving').lastElementChild.onclick = () => ask('/_save?stop=1');
function saving(v) {
  $('saving').hidden = !v.busy; $('saving').firstElementChild.textContent = 'Making the sound file'; $('saving').querySelector('progress').value = v.part;
  if (/\.mp3$/.test(v.name || '')) { sounds(v.name, true); say('The sound file is ready. Press play to check it.'); }
  else if (v.name) say(`Saved in Documents, in the folder Venus, as “${v.name}”.`, 'Show it', () => ask('/_show')); else if (v.err) say(v.err);
}

// ---- listening to a saved sound file
const player = new Audio(), clock = s => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`; let dragging = false;
async function sounds(name, open) {
  const l = await (await fetch('/_sounds')).json(); $('files').hidden = !l.length; if (!l.length) { player.pause(); $('audio').hidden = true; return; }
  if (!open) return; const was = $('afile').value; $('afile').replaceChildren(...l.map(n => new Option(n.replace(/\.mp3$/i, ''), n))); $('afile').value = l.includes(name) ? name : l.includes(was) ? was : l[0]; $('audio').hidden = false; load();
}
function load() { const u = '/_sound?name=' + encodeURIComponent($('afile').value); if (player.getAttribute('src') !== u) { player.src = u; $('apos').value = 0; } drawAudio(); }
function drawAudio() {
  const on = !player.paused, d = player.duration || 0; $('aicon').setAttribute('d', on ? PAUSE : PLAY); $('aplay').title = on ? 'Pause the sound file' : 'Play the sound file'; $('aplay').setAttribute('aria-label', $('aplay').title);
  if (!dragging) $('apos').value = d ? player.currentTime / d * 1000 : 0; $('atime').value = `${clock(dragging ? $('apos').value / 1000 * d : player.currentTime)} / ${clock(d)}`;
}
for (const k of ['play', 'pause', 'ended', 'timeupdate', 'loadedmetadata', 'seeked']) player.addEventListener(k, drawAudio);
player.addEventListener('error', () => { if (player.getAttribute('src')) { say('That sound file can’t be played. It may have been moved or deleted.'); player.removeAttribute('src'); sounds(null, false); drawAudio(); } });
$('aplay').onclick = async () => { if (!player.paused) return player.pause(); stopSample(); if (now.active && !now.paused) await ask('/_do?what=pause'); if (!player.getAttribute('src')) load(); player.play().catch(() => {}); };
$('apos').oninput = () => { dragging = true; drawAudio(); }; $('apos').onchange = () => { if (player.duration) player.currentTime = $('apos').value / 1000 * player.duration; dragging = false; drawAudio(); };
$('afile').onchange = () => { const on = !player.paused; load(); if (on) player.play().catch(() => {}); };
$('files').onclick = () => { if ($('audio').hidden) sounds(null, true); else $('aclose').onclick(); }; $('aclose').onclick = () => { player.pause(); $('audio').hidden = true; };
$('ashow').onclick = () => ask('/_show?name=' + encodeURIComponent($('afile').value));

// ---- the voices
const PLAYS = '<svg viewBox="0 0 24 24"><path d="M8 5.5v13l11-6.5z"/></svg>';
async function drawVoices() {
  voices = await (await fetch('/_voices')).json(); const box = $('voices'); box.replaceChildren(); let grid, group;
  for (const v of voices) {
    if (v.group !== group) { group = v.group; const h = document.createElement('h2'); h.textContent = group; grid = document.createElement('div'); grid.className = 'grid'; box.append(h, grid); }
    const d = document.createElement('div'), p = document.createElement('button'), h = document.createElement('button'), b = document.createElement('b'); d.className = 'voice'; d.dataset.id = v.id; p.className = 'pick'; h.className = 'hear';
    b.textContent = v.name; p.append(b); if (v.about) { const s = document.createElement('small'); s.textContent = v.about; p.append(s); }
    h.innerHTML = PLAYS; h.title = 'Hear ' + v.name; h.setAttribute('aria-label', h.title); p.onclick = () => { if (state.set.voice !== v.id) set({voice: v.id}); }; h.onclick = () => hear(v, h); d.append(p, h); grid.append(d);
  }
  marks();
}
async function hear(v, b) {
  stopSample(); hushFile(); if (state?.voices !== 'ready') return say('Venus needs its voices first.');
  const turn = sampleTurn; b.classList.add('busy');
  try { const r = await fetch('/_try?voice=' + v.id); if (!r.ok) return say((await r.text()).trim()); const u = URL.createObjectURL(await r.blob()); if (turn !== sampleTurn) return URL.revokeObjectURL(u); sample = new Audio(u); sample.onended = () => URL.revokeObjectURL(u); await sample.play(); }
  catch { if (turn === sampleTurn) say('That voice couldn’t be played.'); } finally { b.classList.remove('busy'); }
}
function marks() {
  for (const d of document.querySelectorAll('.voice')) { const on = d.dataset.id === state?.set.voice; d.classList.toggle('on', on); d.firstChild.setAttribute('aria-pressed', on); }
  const v = voices.find(v => v.id === state?.set.voice); if (v) $('who').textContent = `${v.name}, ${v.about || {'British men': 'British man', 'British women': 'British woman', 'American men': 'American man', 'American women': 'American woman'}[v.group]}`;
}

// ---- settings
const times = v => (+v).toFixed(2).replace(/\.?0+$/, '') + '×';
$('speed').oninput = () => { $('speedv').value = times($('speed').value); };
$('speed').onchange = () => set({speed: +$('speed').value});
$('size').oninput = () => root.style.setProperty('--size', $('size').value + 'px');
$('size').onchange = () => set({size: +$('size').value});
$('button').onchange = () => set({button: $('button').checked});
$('stay').onchange = () => set({stay: $('stay').checked});
$('login').onchange = () => ask('/_login?on=' + ($('login').checked ? 1 : 0));
let recording = false;
const NAMES = {Space: 'Space', Backquote: '`', Minus: '-', Equal: '=', BracketLeft: '[', BracketRight: ']', Semicolon: ';', Quote: "'", Comma: ',', Period: '.', Slash: '/', Backslash: '\\', Insert: 'Insert', Home: 'Home', End: 'End', PageUp: 'Page Up', PageDown: 'Page Down', ArrowUp: 'Up', ArrowDown: 'Down', ArrowLeft: 'Left', ArrowRight: 'Right', Pause: 'Pause'};
for (const b of [$('hotkey'), $('herekey')]) { b.onclick = () => { recording = b; b.textContent = 'Press the new shortcut…'; }; b.onblur = () => { recording = false; if (state) b.textContent = state.set[b.dataset.k].name; }; }
document.addEventListener('keydown', async e => {
  if (!recording) return; e.preventDefault(); e.stopPropagation();
  const b = recording; if (e.key === 'Escape') return b.blur();
  if (['Control', 'Alt', 'Shift', 'Meta', 'AltGraph'].includes(e.key)) return;
  const key = /^Key/.test(e.code) ? e.code.slice(3) : /^Digit/.test(e.code) ? e.code.slice(5) : /^F\d+$/.test(e.code) ? e.code : NAMES[e.code];
  if (!key) return say('That key can’t be used. Try a letter.');
  if (!e.ctrlKey && !e.altKey && !/^F\d+$/.test(key)) return say('Hold Ctrl or Alt with it, so that typing doesn’t set it off.');
  const name = [e.ctrlKey && 'Ctrl', e.altKey && 'Alt', e.shiftKey && 'Shift', key].filter(Boolean).join(' + ');
  recording = false; await set({[b.dataset.k]: {mods: (e.altKey ? 1 : 0) | (e.ctrlKey ? 2 : 0) | (e.shiftKey ? 4 : 0), key: e.keyCode, name}}); b.blur();
}, true);

function drawState() {
  const s = state.set, f = document.activeElement;
  if (f !== $('speed')) $('speed').value = s.speed; $('speedv').value = times($('speed').value);
  $('size').value = s.size; root.style.setProperty('--size', s.size + 'px'); $('button').checked = s.button; $('stay').checked = s.stay || state.login; $('stay').disabled = state.login; $('login').checked = state.login; $('version').textContent = state.version;
  for (const b of [$('hotkey'), $('herekey')]) if (recording !== b) b.textContent = s[b.dataset.k].name; $('herenote').hidden = state.hereok; $('herenote').textContent = 'Another program already uses this shortcut. Click it and press a different one.';
  $('hotnote').hidden = state.shortcut; $('hotnote').textContent = 'Another program already uses this shortcut. Click it and press a different one.';
  const getting = state.voices === 'getting', mb = n => Math.round(n / 1e6); $('fetch').hidden = state.voices === 'ready';
  $('fetchtitle').textContent = getting ? 'Getting the voices' : 'Venus needs its voices';
  $('fetchtext').textContent = state.err || (getting ? `${mb(state.have)} of ${mb(state.total)} MB` : `They are downloaded once, ${mb(state.total)} MB, and then work without the internet.`);
  $('fetchbar').hidden = !getting; $('fetchbar').value = state.total ? state.have / state.total : 0; $('fetchgo').hidden = getting; $('fetchgo').textContent = state.err ? 'Try again' : 'Get the voices';
  marks(); blank(); draw();
}
$('fetchgo').onclick = () => ask('/_voices');

function page(p) { for (const b of $('tabs').children) b.setAttribute('aria-selected', b.dataset.p === p); for (const k of ['read', 'saved', 'voices', 'settings']) $(k).hidden = k !== p; if (p === 'read') light(); }
$('tabs').onclick = e => { if (e.target.dataset.p) page(e.target.dataset.p); };
$('who').onclick = () => page('voices');

// ---- the look
let look = {night: '#0d0815', stars: true, lights: 'both'}, kept = null;
const planet = gas($('gas'), {picture: $('planet')});
const looks = theme({box: $('looks'), keep: t => { kept = t; localStorage.look = t; set({look: t, paint: look.paint}); }, changed: v => { look = v; planet.look(v); sky(); light(); }});
function sky() { // points of light, each with its own faint color
  const c = $('sky'), k = devicePixelRatio || 1, w = c.width = innerWidth * k, h = c.height = innerHeight * k, x = c.getContext('2d'); x.fillStyle = look.night; x.fillRect(0, 0, w, h);
  const n = parseInt(look.night.slice(1), 16), up = v => Math.min(255, Math.round(v * 1.5 + 12)), glow = x.createRadialGradient(w * .22, h * .42, 0, w * .22, h * .42, Math.max(w, h) * .6);
  glow.addColorStop(0, `rgba(${up(n >> 16)},${up(n >> 8 & 255)},${up(n & 255)},.8)`); glow.addColorStop(1, `rgba(${up(n >> 16)},${up(n >> 8 & 255)},${up(n & 255)},0)`); x.fillStyle = glow; x.fillRect(0, 0, w, h); if (!look.stars || look.day) return;
  let s = 7; const r = () => (s = s * 16807 % 2147483647) / 2147483647;
  for (let i = 0; i < innerWidth * innerHeight / 1500; i++) { const b = r() ** 7; x.fillStyle = `rgba(${['255,244,230', '225,232,255', '255,222,205'][i % 3]},${.1 + b * .8})`; const d = Math.max(1, k * (.6 + b * .7)); x.fillRect(r() * w, r() * h, d, d); }
}
addEventListener('resize', sky);

function live() {
  const e = new EventSource('/_live');
  e.onmessage = m => {
    const v = JSON.parse(m.data);
    if (v.k === 'state') { state = v; if (kept === null) { kept = v.set.look || ''; if (kept !== (localStorage.look || '')) { localStorage.look = kept; looks.load(kept); } } drawState(); }
    else if (v.k === 'shelf') drawShelf(v.list);
    else if (v.k === 'saving') saving(v);
    else if (v.k === 'now') { if (v.err && v.err !== now.err) say(v.err); now = v; if (now.active && !now.paused) hushFile(); draw(); }
    else if (v.k === 'text') {
      stopSample();
      if (!v.inside) { const t = value(); if (t.trim() && !foreign && t !== v.text) { mine = t; $('mine').hidden = false; } foreign = true; if (value() !== v.text) { keptID = ''; keptText = null; } }
      settle(); if (value() !== v.text) show(v.text); job = v.job; scrolled = -1; if (v.now) now = v.now; draw();
    }
  };
  e.onerror = () => { $('status').textContent = 'Venus has stopped. Open it again from its icon.'; };
}
looks.load(localStorage.look); page('read'); blank(); draw(); live(); drawVoices(); sounds(null, false); fetch('/_shelf').then(r => r.json()).then(drawShelf);

// ---- a new version: GitHub is asked when the window opens, and twice a day
const topup = TopUpdate({app: 'Venus', button: $('topup'), what: 'Open its page', text: 'Its page opens in your browser. Download Venus.exe there, close Venus, and put the new one in place of the old. Your settings and saved texts stay.', look: askNewer, go: () => fetch('/_getnewer', {method: 'POST'})});
async function askNewer() { const r = await fetch('/_newer', {method: 'POST'}); if (!r.ok) throw new Error(await r.text()); return (await r.json()).version; }
const quietly = () => askNewer().then(v => topup.is(v), () => {}); setTimeout(quietly, 4000); setInterval(quietly, 12 * 36e5);
