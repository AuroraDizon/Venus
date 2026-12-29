#!/usr/bin/env python3
"""Builds out/Venus.apk, on Windows or Linux. Needs Python 3, a JDK (17 or newer) and, from Google's
Android SDK, the build tools (35) and platform android-35.

    python android/build.py --tools BUILD_TOOLS --platform android-35 --jdk JDK --keys FOLDER

--keys: the folder with key.jks and key.pass. They are only read. Without it the APK is signed with a
throwaway key, for trying it: such an APK can't replace the real Venus."""
import argparse, base64, glob, os, re, shutil, subprocess, sys, tempfile, zipfile
HERE = os.path.dirname(os.path.abspath(__file__))
o = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
for n in ('tools', 'platform', 'jdk'): o.add_argument('--' + n, required=True)
o.add_argument('--keys'); o.add_argument('--out', default=os.path.join(HERE, 'out', 'Venus.apk')); o = o.parse_args()
os.environ['JAVA_HOME'] = o.jdk
EXE = '.exe' if os.name == 'nt' else ''
java, tool = lambda n: os.path.join(o.jdk, 'bin', n + EXE), lambda n: os.path.join(o.tools, n + EXE)
ANDROID = os.path.join(o.platform, 'android.jar')

def run(*a):
    r = subprocess.run([str(x) for x in a], capture_output=True, text=True)
    if r.returncode: sys.exit(f'{os.path.basename(str(a[0]))} failed:\n{(r.stdout + r.stderr)[-6000:]}')
    return r.stdout

def page():
    """the screens as one file with everything inside"""
    read = lambda p: open(os.path.join(HERE, p), encoding='utf8').read()
    # each in a room of its own, for they use the same short names
    part = lambda n: f'const {n} = (() => {{\n' + re.sub(r'^export ', '', read(f'../web/{n}.js'), flags=re.M) + f'return {n};\n}})();\n'
    data = lambda p, kind: f'data:{kind};base64,' + base64.b64encode(open(os.path.join(HERE, p), 'rb').read()).decode()
    fonts = ''.join(f"@font-face{{font-family:{n};font-weight:{w};src:url({data('../web/fonts/' + f, 'font/woff2')})}}" for n, w, f in (
        ('Literata', '200 900', 'literata-latin-opsz-normal.woff2'), ('Inter', '400', 'inter-latin-400-normal.woff2'), ('Inter', '600', 'inter-latin-600-normal.woff2'), ('Marcellus', '400', 'marcellus-latin-400-normal.woff2')))
    return read('web/index.html').replace('src="venus.webp"', f'src="{data("web/venus.webp", "image/webp")}"').replace('src="small.webp"', f'src="{data("web/small.webp", "image/webp")}"').replace('/*STYLE*/', fonts + read('web/style.css')).replace('/*SCRIPT*/', '(() => {\n' + part('gas') + part('theme') + part('change') + read('web/app.js') + '})();')

work = tempfile.mkdtemp(prefix='venus-apk-')
try:
    j = lambda *p: os.path.join(work, *p)
    os.makedirs(os.path.dirname(os.path.abspath(o.out)), exist_ok=True)
    for d in ('gen', 'obj', 'dex', 'assets'): os.makedirs(j(d))
    open(j('assets', 'index.html'), 'w', encoding='utf8').write(page())
    run(tool('aapt2'), 'compile', '--dir', os.path.join(HERE, 'res'), '-o', j('res.zip'))
    run(tool('aapt2'), 'link', '-I', ANDROID, '--manifest', os.path.join(HERE, 'AndroidManifest.xml'), '-A', j('assets'), '-o', j('app.apk'), '--java', j('gen'), '--auto-add-overlay', '-R', j('res.zip'))
    src = glob.glob(j('gen', '**', '*.java'), recursive=True) + glob.glob(os.path.join(HERE, 'src', '**', '*.java'), recursive=True)
    open(j('src.txt'), 'w', encoding='utf8').writelines('"' + s.replace('\\', '/') + '"\n' for s in src)
    run(java('javac'), '-nowarn', '-encoding', 'UTF-8', '-source', '8', '-target', '8', '-Xlint:-options', '-bootclasspath', os.pathsep.join((ANDROID, os.path.join(o.tools, 'core-lambda-stubs.jar'))), '-d', j('obj'), '@' + j('src.txt'))
    with zipfile.ZipFile(j('own.jar'), 'w') as z:
        for d, _, fs in os.walk(j('obj')):
            for f in fs: z.write(os.path.join(d, f), os.path.relpath(os.path.join(d, f), j('obj')))
    run(java('java'), '-cp', os.path.join(o.tools, 'lib', 'd8.jar'), 'com.android.tools.r8.D8', '--release', '--min-api', '26', '--lib', ANDROID, '--output', j('dex'), j('own.jar'))
    with zipfile.ZipFile(j('app.apk'), 'a') as z: z.write(j('dex', 'classes.dex'), 'classes.dex', zipfile.ZIP_DEFLATED)
    run(tool('zipalign'), '-f', '4', j('app.apk'), j('aligned.apk'))
    if o.keys: ks, pw = os.path.join(o.keys, 'key.jks'), open(os.path.join(o.keys, 'key.pass')).read().strip()
    else:
        ks, pw = j('try.jks'), 'throwaway'
        run(java('keytool'), '-genkeypair', '-keystore', ks, '-alias', 'try', '-keyalg', 'RSA', '-keysize', '2048', '-validity', '30', '-storepass', pw, '-keypass', pw, '-dname', 'CN=Try')
    os.environ['VENUS_PASS'] = pw  # not on the command line, where other programs can see it
    signer = [java('java'), '-jar', os.path.join(o.tools, 'lib', 'apksigner.jar')]
    run(*signer, 'sign', '--ks', ks, '--ks-pass', 'env:VENUS_PASS', '--key-pass', 'env:VENUS_PASS', '--v4-signing-enabled', 'false', '--out', o.out, j('aligned.apk'))
    print('signed by', re.search(r'SHA-256 digest: (\w+)', run(*signer, 'verify', '--print-certs', o.out))[1], '' if o.keys else '(throwaway)')
    print(*[l for l in run(tool('aapt'), 'dump', 'badging', o.out).splitlines() if re.match('package|sdkVersion|target|launchable', l)], sep='\n')
    print(o.out, f'{os.path.getsize(o.out) / 1e6:.1f} MB')
finally:
    shutil.rmtree(work, ignore_errors=True)
