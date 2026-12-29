#!/usr/bin/env python3
"""Makes Venus's still pictures and icons from what tools/still.js took: python tools/planet.py VIOLET.png NATURAL.png (Pillow)"""
import os, sys
from PIL import Image
m, nat = (Image.open(p).convert('RGBA') for p in sys.argv[1:3]); n = m.width
fit = lambda m, n: m.convert('RGBa').resize((n, n), Image.LANCZOS).convert('RGBA')
here = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..')
fit(m, 1000).save(here + '/web/venus.webp', quality=88, method=6); fit(m, 640).save(here + '/android/web/venus.webp', quality=86, method=6)
e = round(n * (1 - 1.045 / 1.32) / 2); c = m.crop((e, e, n - e, n - e))  # the icon fills its square
fit(c, 256).save(here + '/web/icon.png'); nc = nat.crop((e, e, n - e, n - e)); fit(nc, 256).save(here + '/natural.png'); fit(nc, 120).save(here + '/android/web/small.webp', quality=90)  # these take on the theme's color while running
sizes = [256, 128, 64, 48, 40, 32, 24, 20, 16]; l = [fit(c, k) for k in sizes]
l[0].save(here + '/venus.ico', sizes=[(k, k) for k in sizes], append_images=l[1:])
f = Image.new('RGBA', (432, 432)); f.alpha_composite(fit(m, 384), (24, 24)); f.save(here + '/android/res/mipmap-xxxhdpi/fore.png')
fit(m, 400).save(here + '/docs/logo.png')
