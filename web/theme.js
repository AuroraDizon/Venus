// The look: ready-made themes, any color of your own on top, and themes you keep. The PC and the phone share this file.
export const THEMES = {
  venus: ['Venus', '#0d0815', '#271a3a', '#ebe4f6', '#bb9cf0', '#1f0099', '#9a47ff'], rose: ['Rose', '#120a10', '#331d2c', '#f7e6ec', '#f0a6bf', '#ffd9a8'], amber: ['Amber clouds', '#0d0803', '#33210f', '#f8ecd9', '#e7a65a', '#ffe0a0'], midnight: ['Midnight', '#000000', '#15151a', '#ececf2', '#a9aec6', '#f5dfb4'],
  mercury: ['Mercury', '#040509', '#161b29', '#e3e7f0', '#c9d3e6', '#ffd7a1'], earth: ['Earth', '#040b12', '#12293a', '#e0f0f5', '#6fc7df', '#ffe0a3'], forest: ['Forest', '#050c08', '#15291d', '#e4f1e6', '#86cf9b', '#f7dfa0'], mars: ['Mars', '#0f0504', '#331813', '#f5e5e0', '#ec8160', '#ffd9a1'],
  jupiter: ['Jupiter', '#0d0906', '#2f2218', '#f3e9dc', '#dfb088', '#ffd48f'], saturn: ['Saturn', '#0c0a05', '#2b2516', '#f3edd9', '#e6cf8b', '#ffc98a'], uranus: ['Uranus', '#030d0e', '#102e30', '#def3f1', '#84dfd4', '#ffe3a6'], neptune: ['Neptune', '#04061a', '#161e47', '#e2e7fb', '#8aa4ff', '#ffd7a1'], pluto: ['Pluto', '#0d0815', '#271a3a', '#ebe4f6', '#bb9cf0', '#ffcfa6'],
  daylight: ['Daylight', '#e6dfd4', '#fbf8f2', '#2f2430', '#9a4766', '#f0bd74'], paper: ['Paper', '#d9cdb8', '#f5ecd9', '#3a2c1e', '#8a5a2b', '#eab765'], morning: ['Morning sky', '#cfdbe6', '#f4f8fb', '#1f2c3a', '#2f6690', '#f3c27a'],
};
const PARTS = [['night', 'Background'], ['panel', 'Panel'], ['ink', 'Lettering'], ['rose', 'Buttons and lines'], ['cream', 'Play button'], ['gas', 'Venus’s clouds']];
// the two marks that follow the voice; pairs that are easy to tell apart, for reading along
const MARKS = {bright: ['Yellow word, blue sentence', '#ffe14d', '#2b4a86'], green: ['Green word, violet sentence', '#8df5a0', '#4b3277'], pink: ['Pink word, teal sentence', '#ff9ccf', '#1d5a5c'], orange: ['Orange word, gray sentence', '#ffb14a', '#4a4a55'], theme: ['The colors of the theme', '', ''], own: ['Colors of my own', '', '']};
const LETTERS = {literata: ['Literata', 'Literata,Georgia,serif'], inter: ['Inter', 'Inter,"Segoe UI",sans-serif'], marcellus: ['Marcellus', 'Marcellus,Georgia,serif'], georgia: ['Georgia', 'Georgia,serif'], verdana: ['Verdana', 'Verdana,sans-serif'], mono: ['Typewriter', '"Courier New",monospace']};
const LIGHTS = {both: 'The word and its sentence', word: 'Only the word', sentence: 'Only the sentence', none: 'Nothing'}, FIRST = {theme: 'venus', own: {}, mine: [], letters: 'literata', glass: 90, lights: 'both', marks: 'bright', word: '#ffe14d', line: '#2b4a86', moves: true, stars: true};
const HEX = /^#[0-9a-f]{6}$/, rgb = h => { const n = parseInt(h.slice(1), 16); return [n >> 16 & 255, n >> 8 & 255, n & 255]; };
const mix = (a, b, k) => { const x = rgb(a), y = rgb(b); return '#' + x.map((v, i) => Math.round(v + (y[i] - v) * k).toString(16).padStart(2, '0')).join(''); };
const light = h => { const [r, g, b] = rgb(h); return (.299 * r + .587 * g + .114 * b) / 255; };

/* box: where the choices go. keep(text) stores them. changed(look) tells what the page has to do itself. */
export function theme({box, keep, changed}) {
  const css = document.head.appendChild(document.createElement('style')); let set = {...FIRST};
  const make = (t, c, s) => { const e = document.createElement(t); if (c) e.className = c; if (s) e.textContent = s; return e; };
  function read(text) {
    let v = {}; try { v = JSON.parse(text || '{}') || {}; } catch { /* the first look then */ }
    const clean = o => Object.fromEntries(Object.entries(o && typeof o === 'object' ? o : {}).filter(([k, c]) => PARTS.some(p => p[0] === k) && (HEX.test(c) || k === 'gas' && c === 'none')));
    set = {...FIRST, ...v, own: clean(v.own), mine: (Array.isArray(v.mine) ? v.mine : []).map(clean).filter(m => PARTS.slice(0, 5).every(([k]) => m[k])).map(m => ({gas: 'none', ...m})).slice(0, 12)};
    if (!THEMES[set.theme]) set.theme = 'venus'; if (!LETTERS[set.letters]) set.letters = 'literata'; if (!LIGHTS[set.lights]) set.lights = 'both'; if (!MARKS[set.marks]) set.marks = 'bright'; for (const k of ['word', 'line']) if (!HEX.test(set[k])) set[k] = FIRST[k]; set.glass = Math.max(30, Math.min(100, +set.glass || 90));
    if (Object.keys(set.own).length) { const c = colors(), k = Object.keys(THEMES).find(k => PARTS.every(([p]) => ready(k)[p] === c[p])); if (k) { set.theme = k; set.own = {}; } }
  }
  const ready = k => Object.fromEntries(PARTS.map(([p], i) => [p, THEMES[k][i + 1] || 'none'])), colors = () => ({...ready(set.theme), ...set.own}); // 'none': the clouds as they are in nature
  const marks = c => set.marks === 'own' ? [set.word, set.line] : set.marks === 'theme' ? [c.cream, mix(c.panel, c.rose, .24)] : [MARKS[set.marks][1], light(c.panel) > .5 ? mix(MARKS[set.marks][2], '#ffffff', .72) : MARKS[set.marks][2]];
  function apply() {
    const c = colors(), st = document.documentElement.style, on = light(c.cream) > .5 ? '#241503' : '#ffffff', mark = Math.abs(light(c.cream) - light(c.panel)) > .22 ? c.cream : c.rose; // for lines and small signs, which have to stand out
    for (const [k, v] of Object.entries({night: c.night, panel: c.panel, ink: c.ink, rose: c.rose, cream: c.cream, mark, 'panel-lo': mix(c.panel, c.night, .6), soft: mix(c.ink, c.panel, .28), faint: mix(c.ink, c.panel, .42), 'on-cream': on, 'cream-hi': mix(c.cream, '#ffffff', .4), 'cream-lo': mix(c.cream, '#8a4a10', .2), glass: set.glass + '%', letters: LETTERS[set.letters][1]})) st.setProperty('--' + k, v);
    st.colorScheme = light(c.panel) > .5 ? 'light' : 'dark'; const m = document.querySelector('meta[name=theme-color]'); if (m) m.content = c.night;
    // written out, for older browsers don't know variables in here
    const [w, l] = marks(c), over = h => light(h) > .5 ? '#17120a' : '#ffffff';
    css.textContent = `::highlight(sentence){color:${over(l)};background-color:${l}}::highlight(word){color:${over(w)};background-color:${w}}`;
    changed({night: c.night, day: light(c.night) > .5, tint: c.gas === 'none' ? null : c.gas, moves: set.moves, stars: set.stars, lights: set.lights, paint: [mix(c.panel, c.night, .55), c.rose, c.cream, c.ink, c.gas, set.marks === 'theme' ? mark : marks(c)[0]]});
  }
  let wait; const save = () => { clearTimeout(wait); wait = setTimeout(() => keep(JSON.stringify(set)), 250); };
  const put = (k, v) => { set[k] = v; save(); apply(); }, own = (k, v) => { const o = {...set.own}; if (v) o[k] = v; else delete o[k]; put('own', o); };
  const row = (name, e) => { const l = make('label', 'row'); l.append(make('span', '', name), e); return l; };
  const onoff = (k, name) => { const i = make('input', 'sw'); i.type = 'checkbox'; i.checked = set[k]; i.onchange = () => put(k, i.checked); return row(name, i); };
  const pick = (k, list, name) => { const s = make('select'); for (const [v, n] of Object.entries(list)) s.append(new Option(Array.isArray(n) ? n[0] : n, v)); s.value = set[k]; s.onchange = () => put(k, s.value); return row(name, s); };
  function tile(name, c, on, go) { const b = make('button', 'sky'), i = make('i'), g = c.gas === 'none' ? '#dcb878' : c.gas; i.style.background = `radial-gradient(circle at 34% 30%,${mix(g, '#ffffff', .4)},${g} 40%,${mix(g, '#000000', .65)})`; b.style.background = `linear-gradient(150deg,${c.panel},${c.night})`; b.style.color = c.ink; b.style.setProperty('--edge', c.rose); b.append(i, make('span', '', name)); b.setAttribute('aria-pressed', on); b.onclick = go; return b; }
  function draw() {
    const c = colors(), changedOwn = Object.keys(set.own).length > 0, sky = make('div', 'skies'), cols = make('div', 'cols'), same = m => PARTS.every(([k]) => m[k] === c[k]);
    for (const [k, t] of Object.entries(THEMES)) sky.append(tile(t[0], ready(k), set.theme === k && !changedOwn, () => { set.own = {}; put('theme', k); draw(); }));
    const mine = make('div', 'skies'); set.mine.forEach((m, n) => { const w = make('div', 'own'), x = make('button', 'x', '×'); x.title = 'Remove this theme'; x.setAttribute('aria-label', `Remove My theme ${n + 1}`); x.onclick = () => { put('mine', set.mine.filter((_, i) => i !== n)); draw(); }; w.append(tile(`My theme ${n + 1}`, m, changedOwn && same(m), () => { put('own', {...m}); draw(); }), x); mine.append(w); });
    for (const [k, name] of PARTS) { const d = make('div', 'col'), l = make('label'), i = make('input'); i.type = 'color'; i.value = c[k] === 'none' ? '#e2bd7c' : c[k]; i.oninput = () => own(k, i.value); i.onchange = draw; l.append(i, make('span', '', name)); d.append(l); const link = (t, v) => { const x = make('button', 'link', t); x.setAttribute('aria-label', t + ': ' + name); x.onclick = () => { own(k, v); draw(); }; d.append(x); }; if (k === 'gas' && c.gas !== 'none') link('Natural', ready(set.theme).gas === 'none' ? undefined : 'none'); if (k in set.own && !(k === 'gas' && ready(set.theme).gas === 'none')) link('Undo'); cols.append(d); }
    const g = make('input'); g.type = 'range'; g.min = 30; g.max = 100; g.value = set.glass; g.oninput = () => put('glass', +g.value);
    const add = make('button', 'btn', 'Keep these colors as my theme'); add.disabled = !changedOwn || set.mine.some(same) || set.mine.length >= 12; add.onclick = () => { put('mine', [...set.mine, {...c}]); draw(); };
    const [w, l] = marks(c), sample = make('p', 'sample'), a = make('span', '', 'This is how the '), b = make('b', '', 'word'), z = make('span', '', ' and its sentence look.'); const over = h => light(h) > .5 ? '#17120a' : '#ffffff';
    for (const e of [a, z]) if (/both|sentence/.test(set.lights)) { e.style.background = l; e.style.color = over(l); } if (/both|word/.test(set.lights)) { b.style.background = w; b.style.color = over(w); } else if (set.lights === 'sentence') { b.style.background = l; b.style.color = over(l); } sample.append(a, b, z);
    const which = pick('marks', MARKS, 'Colors that follow the voice'); which.querySelector('select').onchange = e => { if (e.target.value === 'own' && set.marks !== 'own') [set.word, set.line] = marks(c); put('marks', e.target.value); draw(); };
    const mineToo = make('div', 'cols'); for (const [k, n] of [['word', 'The word being said'], ['line', 'Its sentence']]) { const d = make('div', 'col'), t = make('label'), i = make('input'); i.type = 'color'; i.value = set[k]; i.oninput = () => put(k, i.value); i.onchange = draw; t.append(i, make('span', '', n)); d.append(t); mineToo.append(d); }
    const lights = pick('lights', LIGHTS, 'While reading, light up'); lights.querySelector('select').onchange = e => { put('lights', e.target.value); draw(); };
    const first = make('button', 'btn', 'Back to how Venus came'); first.onclick = () => { set = {...FIRST, own: {}, mine: set.mine}; save(); apply(); draw(); }; const foot = make('div', 'foot'); foot.append(add, first);
    box.replaceChildren(make('h2', '', 'Themes'), sky, ...(set.mine.length ? [make('h2', '', 'My themes'), mine] : []), make('h2', '', 'Your own colors'), cols, foot, make('h2', '', 'Reading along'), sample, lights, which, ...(set.marks === 'own' ? [mineToo] : []), make('h2', '', 'Details'), pick('letters', LETTERS, 'Letters of the text'), row('Panel: clear to solid', g), onoff('moves', 'Venus’s clouds move'), onoff('stars', 'Stars'));
  }
  return {load(text) { read(text); apply(); draw(); }};
}
