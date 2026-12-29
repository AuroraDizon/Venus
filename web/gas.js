// Venus herself: a ball of gas, drawn live. Clouds are carried round by the wind, faster at the equator, and
// folded into each other; the air above them catches the light past the planet's edge. Drag to turn her.
// Without a graphics card for it, the picture in the page stays.
const VERT = `#version 300 es
in vec2 p; out vec2 at; void main() { at = p * 1.32; gl_Position = vec4(p, 0, 1); }`;
const FRAG = `#version 300 es
precision highp float;
in vec2 at; out vec4 color; uniform float t, spin, lean, px, glow, much; uniform vec3 tint;
const vec3 L = vec3(-.605, .465, .646);
float hash(vec3 p) { p = fract(p * vec3(.1031, .1030, .0973)); p += dot(p, p.yxz + 33.33); return fract((p.x + p.y) * p.z); }
float noise(vec3 x) { vec3 i = floor(x), f = fract(x); f = f * f * f * (f * (f * 6. - 15.) + 10.);
  return mix(mix(mix(hash(i), hash(i + vec3(1,0,0)), f.x), mix(hash(i + vec3(0,1,0)), hash(i + vec3(1,1,0)), f.x), f.y), mix(mix(hash(i + vec3(0,0,1)), hash(i + vec3(1,0,1)), f.x), mix(hash(i + vec3(0,1,1)), hash(i + vec3(1,1,1)), f.x), f.y), f.z) * 2. - 1.; }
const mat3 R = mat3(.00, .80, .60, -.80, .36, -.48, -.60, -.48, .64);
float fbm(vec3 p, int n) { float a = .5, s = 0.; for (int i = 0; i < n; i++) { s += a * noise(p); p = R * p * 2.03 + 3.1; a *= .5; } return s; }
vec3 roundY(vec3 v, float a) { float c = cos(a), s = sin(a); return vec3(c * v.x + s * v.z, v.y, c * v.z - s * v.x); }
// how thick the clouds are at a place; far is how long the wind has carried them
float clouds(vec3 n, float far, vec3 seed, int fine) {
  float y = n.y, wind = .55 * exp(-y * y * 3.) ; vec3 q = roundY(n, spin + far * wind - 1.5 * abs(y) - .5 * y * y); // the slant makes the sideways Y she is known for
  q = vec3(q.x, q.y * 2.5, q.z) + seed;
  vec3 w = vec3(fbm(q * 1.15, 3), fbm(q * 1.15 + 5.2, 3) * .5, fbm(q * 1.15 + 9.7, 3));
  float a = fbm(q * 1.5 + w * 1.7, fine);
  return a + .42 * fbm(vec3(q.x, q.y * 1.8, q.z) * 2.6 + w * 2.8 + a * 1.3, fine - 1) + .10 * sin(y * 13. + w.x * 5.);
}
float sky(vec3 n, int fine) { // two carried copies take turns, so the wind never winds them up
  float f = t / 90., a = fract(f), b = fract(f + .5); vec3 drift = vec3(cos(t * .003), sin(t * .0023), sin(t * .003)) * 2.;
  float x = clouds(n, (a - .5) * 2., drift + floor(mod(f, 64.)) * 1.7, fine), y = clouds(n, (b - .5) * 2., drift + 40. + floor(mod(f + .5, 64.)) * 1.7, fine), k = abs(a * 2. - 1.);
  return mix(x, y, k) / sqrt(k * k + (1. - k) * (1. - k));
}
void main() {
  float r = length(at); if (r > 1.31) { color = vec4(0); return; }
  float side = dot(at / max(r, .001), normalize(L.xy)), z = sqrt(max(0., 1. - r * r)); vec3 n = normalize(vec3(at / max(1., r), z));
  vec3 rose = mix(vec3(1., .62, .38), tint, much * .6), air = mix(vec3(1., .88, .66), tint, much * .75); vec3 c = vec3(0); float cover = 0.;
  if (r < 1.03) {
    float cl = cos(lean), sl = sin(lean); vec3 v = vec3(n.x, cl * n.y - sl * n.z, sl * n.y + cl * n.z), l = vec3(L.x, cl * L.y - sl * L.z, sl * L.y + cl * L.z);
    float d = sky(v, 6), up = sky(normalize(v + l * .035), 4), low = sky(normalize(v * .97 + vec3(.13, .02, 0)), 4);
    float thick = smoothstep(-.95, .90, d), deep = smoothstep(-.6, .6, low), puff = clamp((d - up) * 1.5, -.5, .5);
    vec3 under = mix(vec3(.40, .205, .075), vec3(.64, .385, .165), deep), over = mix(vec3(.76, .54, .275), vec3(.90, .735, .47), smoothstep(.45, 1., thick));
    c = mix(under, over, smoothstep(.08, .8, thick)); float g = dot(c, vec3(.3, .55, .15)); c = mix(c, tint * (g * 1.25 + .02) + vec3(g * g * .22), much);
    float m = dot(n, L), day = smoothstep(-.30, .95, m), dusk = exp(-pow((m + .02) / .20, 2.));
    c *= (day * day * .55 + day * day * day * .6) * (1. + puff * .62 * smoothstep(-.1, .5, m)); // light goes a little way round, as it does in air
    c += rose * dusk * .085 * (.5 + thick * .8); c += under * .007 * (1. - day) * (.5 + thick);
    float haze = pow(1. - z, 1.7); c = mix(c, air * vec3(1., .93, .84) * (.006 + .80 * smoothstep(-.30, .80, m)), haze * .85); // looking along the air, not into it
    c *= 1.12 + glow * .10; cover = 1. - smoothstep(.972 - px, 1.014 + px, r);
  }
  // the air beyond the edge: thin, layered, brighter towards the Sun
  float out1 = max(0., r - .985), lit = smoothstep(-.75, .85, side + (1. - r) * .4), wisp = .82 + .3 * fbm(vec3(at * 3.4, t * .035), 3);
  float veil = (.62 * exp(-out1 / .020) + .26 * exp(-out1 / .062) * wisp + (.075 + glow * .05) * exp(-out1 / .17) * wisp) * (.05 + .95 * lit) * smoothstep(1.31, 1.12, r);
  vec3 ac = mix(rose, air, lit) * 1.05;
  c = 1. - exp(-c * 1.45); c = pow(c, vec3(1. / 2.05));
  vec3 o = c * cover + ac * veil * (1. - cover); float A = cover + veil * (1. - cover);
  o += (hash(vec3(gl_FragCoord.xy, 7.)) - .5) / 255.; color = vec4(clamp(o, 0., A), A);
}`;

export function gas(canvas, {picture, most = 900, rate = 30} = {}) {
  const still = matchMedia('(prefers-reduced-motion: reduce)'); let g, u = {}, size = 0, cap = most, look = {moves: true, tint: null}, spin = 2.2, lean = .16, pull = 0, clock = 40, last = 0, glow = 0, wish = 0, slow = 0, held = null, ready = false;
  const fall = () => { ready = false; canvas.style.visibility = 'hidden'; if (picture) picture.style.visibility = ''; };
  function start() {
    g = canvas.getContext('webgl2', {alpha: true, premultipliedAlpha: true, antialias: false, powerPreference: 'low-power'}); if (!g) return fall();
    const p = g.createProgram(); for (const [k, s] of [[g.VERTEX_SHADER, VERT], [g.FRAGMENT_SHADER, FRAG]]) { const x = g.createShader(k); g.shaderSource(x, s); g.compileShader(x); if (!g.getShaderParameter(x, g.COMPILE_STATUS) && !g.isContextLost()) { console.warn(g.getShaderInfoLog(x)); return fall(); } g.attachShader(p, x); }
    g.linkProgram(p); if (!g.getProgramParameter(p, g.LINK_STATUS)) return fall(); g.useProgram(p); g.bindBuffer(g.ARRAY_BUFFER, g.createBuffer()); g.bufferData(g.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), g.STATIC_DRAW);
    const a = g.getAttribLocation(p, 'p'); g.enableVertexAttribArray(a); g.vertexAttribPointer(a, 2, g.FLOAT, false, 0, 0); for (const k of ['t', 'spin', 'lean', 'px', 'glow', 'much', 'tint']) u[k] = g.getUniformLocation(p, k);
    ready = true; size = 0; canvas.style.visibility = ''; if (picture) picture.style.visibility = 'hidden'; paint();
  }
  function paint() {
    if (!ready) return; const w = Math.min(cap, Math.round(canvas.clientWidth * (devicePixelRatio || 1))); if (!w) return;
    if (w !== size) { size = canvas.width = canvas.height = w; g.viewport(0, 0, w, w); }
    const n = look.tint ? parseInt(look.tint.slice(1), 16) : 0, f = v => Math.pow(v / 255, 2.05);
    g.uniform1f(u.t, clock); g.uniform1f(u.spin, spin % (2 * Math.PI)); g.uniform1f(u.lean, lean); g.uniform1f(u.px, 2.64 / w); g.uniform1f(u.glow, glow); g.uniform1f(u.much, look.tint ? .82 : 0); g.uniform3f(u.tint, f(n >> 16 & 255), f(n >> 8 & 255), f(n & 255)); g.drawArrays(g.TRIANGLES, 0, 3);
  }
  function step(now) {
    requestAnimationFrame(step); const gap = now - last; if (gap < 1000 / rate - 4) return; last = now; if (document.hidden || !canvas.clientWidth || !ready) return;
    const s = Math.min(.1, gap / 1000), goes = look.moves && !still.matches; if (!goes && !held && Math.abs(pull) < .0005 && Math.abs(glow - wish) < .01 && size) return;
    if (goes) { clock += s * (1 + glow * .8); if (!held) spin += s * .022; } glow += (wish - glow) * Math.min(1, s * 1.6);
    if (!held) { spin += pull; pull *= Math.exp(-s * 1.7); } paint();
    slow = gap < 400 ? slow * .92 + gap * .08 : slow; if (slow > 75 && cap > 240) { cap = Math.round(Math.max(240, Math.min(cap, size) * .8)); slow = 0; } // a weak graphics card gets fewer points
  }
  canvas.addEventListener('pointerdown', e => { const r = canvas.getBoundingClientRect(); if (Math.hypot(e.clientX - r.left - r.width / 2, e.clientY - r.top - r.height / 2) > r.width / 2.64) return; held = [e.clientX, e.clientY]; pull = 0; canvas.setPointerCapture(e.pointerId); });
  canvas.addEventListener('pointermove', e => { if (!held) return; const k = 2.4 / canvas.clientWidth; pull = -(e.clientX - held[0]) * k; spin += pull; lean = Math.max(-.9, Math.min(.9, lean + (e.clientY - held[1]) * k)); held = [e.clientX, e.clientY]; });
  for (const k of ['pointerup', 'pointercancel']) canvas.addEventListener(k, () => { held = null; });
  canvas.addEventListener('webglcontextlost', e => { e.preventDefault(); fall(); }); canvas.addEventListener('webglcontextrestored', start);
  new ResizeObserver(paint).observe(canvas); start(); requestAnimationFrame(step);
  return {look(v) { look = v; paint(); }, reading(on) { wish = on ? 1 : 0; }, at(c, s) { clock = c; spin = s; paint(); }};
}
