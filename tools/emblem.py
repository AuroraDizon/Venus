"""The icons of Jupitoria, Venus, Pallas and Neptunia: each planet with a sign of what the app does. The same file is in all four
repositories. Needs numpy, scipy and Pillow. Run from the repository's top folder, then tools/winres.py:
    python tools/emblem.py jupitoria|venus|pallas|neptune [FOLDER for the big pictures]"""
import os, subprocess, sys
import numpy as np
from PIL import Image, ImageDraw, ImageFilter
from scipy.ndimage import distance_transform_edt, gaussian_filter as soft_
N, K = 1024, 2; M = N * K                                       # worked out at N, drawn at M
Y, X = np.mgrid[0:M, 0:M].astype(np.float32)
SILVER = np.array([.13, .14, .19]), np.array([.66, .69, .78]), np.array([1, 1, 1])
ORANGE = np.array([.27, .12, .05]), np.array([.90, .69, .51]), np.array([1, .95, .87])
PAPER = ORANGE[0], np.array([.93, .86, .76]), np.array([1, .99, .95])
size = lambda im, s: im.resize((s, s), Image.LANCZOS)
pic = lambda a: Image.fromarray((np.clip(a, 0, 1) * 255).astype('u1'))
flat = lambda im: np.asarray(im).astype(np.float32) / 255

def draw(f):
    m = Image.new('L', (M, M)); f(ImageDraw.Draw(m)); return flat(m)

def metal(mask, edge, bright=0, sheen=0, pal=SILVER):           # a rounded edge that mirrors a bright room
    t = np.clip(distance_transform_edt(mask > .5) / K / edge, 0, 1); h = soft_(edge * np.sqrt(np.clip(1 - (1 - t) ** 2, 0, 1)), 3 * K)
    gy, gx = np.gradient(h * K); nz = 1 / np.sqrt(1 + gx * gx + gy * gy); up = gy * nz * .80 + gx * nz * .45
    e = .40 + bright + .52 * np.exp(-((up - .55) / .20) ** 2) + .20 * np.exp(-((up + .62) / .15) ** 2) - .22 * np.exp(-((up + .22) / .2) ** 2) + .10 * up
    e = np.clip(e + .10 * np.cos(Y / M * 9 + 1) + sheen * np.exp(-(((X + Y * .9) / M - .98) / .10) ** 2), 0, 1.05)[..., None]; lo, md, hi = pal
    return size(pic(np.dstack([np.where(e < .55, lo + (md - lo) * (e / .55), md + (hi - md) * np.clip((e - .55) / .5, 0, 1)), mask])), N)

def put(base, top, dark=.75, off=(12, 18)):                     # with its shadow on what's under it
    s = Image.new('L', (N, N)); s.paste(top.getchannel('A'), off); s = s.filter(ImageFilter.GaussianBlur(20)).point(lambda z: int(z * dark))
    k = Image.new('RGBA', (N, N), (4, 3, 14, 0)); k.putalpha(Image.fromarray(np.minimum(np.asarray(s), np.asarray(base.getchannel('A')))))
    return Image.alpha_composite(Image.alpha_composite(base, k), top)

def larger(im, by, dx=0, dy=0):                                 # round the middle
    w = round(N * by); o = Image.new('RGBA', (N, N)); o.paste(size(im, w), ((N - w) // 2 + dx, (N - w) // 2 + dy)); return o

def box(d, x0, y0, x1, y1, r): d.rounded_rectangle([v * K for v in (x0, y0, x1, y1)], r * K, fill=255)

def folder():
    def back(d):
        box(d, 232, 322, 506, 520, 34); box(d, 232, 378, 792, 720, 34)
        d.polygon([(x * K, y * K) for x, y in ((440, 322), (486, 322), (548, 392), (440, 392))], fill=255)
    a = metal(draw(back), 16, bright=-.08, pal=ORANGE)
    a = put(a, metal(draw(lambda d: box(d, 274, 412, 750, 600, 14)), 8, bright=.42, pal=PAPER), .5, (4, 6))
    return put(a, metal(draw(lambda d: box(d, 232, 444, 792, 738, 36)), 22, sheen=.30, pal=ORANGE), .8, (0, -10))

def sound(waves=((126, 46), (238, 46), (350, 44)), wide=52, clear=.62, light=1.0):
    def f(d):
        box(d, 196, 412, 330, 612, 26); d.polygon([(x * K, y * K) for x, y in ((290, 412), (466, 262), (466, 762), (290, 612))], fill=255); box(d, 438, 246, 486, 778, 24)
        for r, a in waves:
            d.arc([(470 - r - wide / 2) * K, (512 - r - wide / 2) * K, (470 + r + wide / 2) * K, (512 + r + wide / 2) * K], -a, a, fill=255, width=wide * K)
            for t in (-a, a):
                x, y = 470 + r * np.cos(np.radians(t)), 512 + r * np.sin(np.radians(t)); d.ellipse([(x - wide / 2) * K, (y - wide / 2) * K, (x + wide / 2) * K, (y + wide / 2) * K], fill=255)
    g = flat(metal(draw(f), 24, sheen=.12)).copy(); lum = g[..., :3].mean(-1, keepdims=True); hi = np.clip((lum - .72) / .25, 0, 1)
    g[..., :3] = lum * np.array([1.10, .97, 1.22]) * light * (1 - hi) + hi                      # violet glass, bright only at its edges
    g[..., 3:] *= np.clip(clear + .36 * hi + .25 * np.clip(.5 - lum, 0, 1), 0, 1); return pic(g)

def whole(im, px, width):                                       # an Android front layer
    w = round(px * width); f = Image.new('RGBA', (px, px)); f.paste(size(im, w), ((px - w) // 2,) * 2); return f
def ico(path, big, small):
    s = [16, 20, 24, 32, 40, 48, 64, 128, 256]; p = [size(small if n <= 32 else big, n) for n in s]
    p[-1].save(path, sizes=[(n, n) for n in s], append_images=p[:-1]); subprocess.run([sys.executable, 'tools/icofix.py', path], check=True)

def venus():
    v = Image.open('web/venus.webp').convert('RGBA'); n = v.width; e = round(n * (1 - 1.045 / 1.32) / 2); v = size(v.crop((e, e, n - e, n - e)), N)
    y, x = np.mgrid[0:N, 0:N]; a = flat(v).copy(); a[..., 3] *= np.clip((512 - np.hypot(x - 511.5, y - 511.5)) / 18, 0, 1); v = pic(a)
    big, small = put(v, sound(), .80), put(v, larger(sound(((150, 46), (300, 44)), 76, .80, 1.18), 1.24, 20), .9)
    size(big, 256).save('web/icon.png'); size(big, 400).save('docs/logo.png'); ico('venus.ico', big, small)
    whole(big, 432, .70).save('android/res/mipmap-xxxhdpi/fore.png'); return big, big
def jupitoria():
    sys.path.insert(0, 'tools'); import logo; j = logo.globe(1024, ss=2); f = folder(); big, small = put(j, f), put(j, larger(f, 1.34, 0, -16))
    size(big, 512).save('icon.png'); size(big, 256).save('web/icon-256.png'); size(big, 64).save('web/icon-64.png'); ico('jupitoria.ico', big, small); return big, big
def pallas():
    ring, stone = Image.open('tools/logo/ring.png').convert('RGBA'), Image.open('tools/logo/stone.webp').convert('RGBA')
    def at(w):
        h = round(w * stone.height / stone.width); o = Image.new('RGBA', (N, N)); o.paste(stone.resize((w, h), Image.LANCZOS), ((N - w) // 2, (N - h) // 2)); return put(ring, o, .6, (0, 6))
    big, small = at(780), at(850); size(big, 256).save('web/icon.png'); size(big, 256).save('docs/logo.png'); ico('pallas.ico', big, small)
    whole(big, 432, .66).save('android/res/mipmap-xxxhdpi/fore.png'); return big, big
def neptune():
    sys.path.insert(0, 'tools'); from typewriter import both; big, small, n = both()                # only in Neptunia's repository
    size(big, 256).save('web/icon.png', optimize=True); size(big, 192).save('web/logo.webp', quality=92, method=6); ico('neptune.ico', big, small)
    for d, s in (('m', 48), ('h', 72), ('xh', 96), ('xxh', 144), ('xxxh', 192)):
        r = f'android/res/mipmap-{d}dpi/'; size(big, s).save(r + 'ic_launcher.png', optimize=True); whole(big, s * 9 // 4, .648).save(r + 'ic_launcher_foreground.png', optimize=True)
    return big, n

if __name__ == '__main__':
    big, other = {f.__name__: f for f in (venus, jupitoria, pallas, neptune)}[sys.argv[1]]()
    if len(sys.argv) > 2: big.save(f'{sys.argv[2]}/{sys.argv[1]} 1024.png'); other.save(f'{sys.argv[2]}/{sys.argv[1]} part.png')
