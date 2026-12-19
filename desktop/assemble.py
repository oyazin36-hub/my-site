"""web/index.html から、デスクトップ版(ネット不要)の画面一式を組み立てる。

  python3 -I assemble.py <web/index.html> <エンジンのnode_modules> <アイコンのフォルダ> <出力フォルダ>

・CDN(jsdelivr)から読んでいた読取りエンジンを、同梱の vendor/ から読むように書き換える
・同梱ファイルが元の改ざん検知(SRI)の値と一致するか確認する(1バイトでも違えば中止)
・読取り処理そのもの(web/index.html の中身)は一切変えない
"""
import base64
import hashlib
import re
import shutil
import sys
from pathlib import Path

src_html, nm, icon_dir, out = (Path(a) for a in sys.argv[1:5])

# CDN上のURL → (同梱先のパス, node_modules内のファイル)
CDN = 'https://cdn.jsdelivr.net/npm/'
FILES = {
    'pdfjs-dist@3.11.174/build/pdf.min.js': ('vendor/pdfjs/pdf.min.js', 'pdfjs-dist/build/pdf.min.js'),
    'pdfjs-dist@3.11.174/build/pdf.worker.min.js': ('vendor/pdfjs/pdf.worker.min.js', 'pdfjs-dist/build/pdf.worker.min.js'),
    'tesseract.js@5.1.1/dist/tesseract.min.js': ('vendor/tesseract/tesseract.min.js', 'tesseract.js/dist/tesseract.min.js'),
    '@techstark/opencv-js@4.10.0-release.1/dist/opencv.js': ('vendor/opencv/opencv.js', '@techstark/opencv-js/dist/opencv.js'),
}
# Tesseractが内部で読み込むファイル(ページのURLを書き換えずに、場所の指定で切り替える)
EXTRA = {
    'vendor/tesseract/worker.min.js': 'tesseract.js/dist/worker.min.js',
    'vendor/tesseract-core/tesseract-core-simd-lstm.wasm.js': 'tesseract.js-core/tesseract-core-simd-lstm.wasm.js',
    'vendor/tesseract-core/tesseract-core-lstm.wasm.js': 'tesseract.js-core/tesseract-core-lstm.wasm.js',
    'vendor/tessdata/jpn.traineddata.gz': '@tesseract.js-data/jpn/4.0.0_best_int/jpn.traineddata.gz',
    'vendor/tessdata/eng.traineddata.gz': '@tesseract.js-data/eng/4.0.0_best_int/eng.traineddata.gz',
}
VERSIONS = {'pdfjs-dist': '3.11.174', 'tesseract.js': '5.1.1', 'tesseract.js-core': '5.1.1',
            '@techstark/opencv-js': '4.10.0-release.1'}


def fail(msg):
    sys.exit('組み立て中止: ' + msg)


def sub_once(pattern, repl, text, what, count=1):
    new, n = re.subn(pattern, repl, text)
    if n != count:
        fail(f'{what} の書き換え箇所が {n} か所(想定 {count})。index.html の変更に合わせて assemble.py を直してください')
    return new


# --- 同梱するエンジンの版を確認 ---
import json  # noqa: E402
for pkg, ver in VERSIONS.items():
    got = json.loads((nm / pkg / 'package.json').read_text(encoding='utf-8'))['version']
    if got != ver:
        fail(f'{pkg} の版が {got}(想定 {ver})')

html = src_html.read_text(encoding='utf-8')

# --- <script src=CDN integrity=...> を同梱ファイルに書き換え(SRIの値は残して照合) ---
for url, (local, nmfile) in FILES.items():
    full = CDN + url
    if full not in html:
        fail(f'{full} が index.html に見つからない')
    data = (nm / nmfile).read_bytes()
    m = re.search(re.escape(full) + r'"\s+integrity="(sha384-[^"]+)"', html)
    if m:
        want = m.group(1)
        got = 'sha384-' + base64.b64encode(hashlib.sha384(data).digest()).decode()
        if got != want:
            fail(f'{nmfile} の内容が改ざん検知(SRI)の値と一致しない')
    html = html.replace(full, local)

# pdf.js の作業用スレッドと、Tesseract の部品・言語データの場所
html = sub_once(r"Tesseract\.createWorker\(('[a-z+]+'), 1\)", r"Tesseract.createWorker(\1, 1, TESS_LOCAL)",
                html, 'Tesseract.createWorker', count=3)
head_add = ('<link rel="icon" href="favicon.ico">\n'
            '<script>\n'
            '// デスクトップ版: 読取りエンジンはアプリに同梱(ネット接続不要)\n'
            'const TESS_LOCAL={\n'
            "  workerPath:new URL('vendor/tesseract/worker.min.js',location.href).href,\n"
            "  corePath:new URL('vendor/tesseract-core',location.href).href,\n"
            "  langPath:new URL('vendor/tessdata',location.href).href\n"
            '};\n'
            '</script>\n')
html = sub_once(r'(</title>\n)', lambda m: m.group(1) + head_add, html, '<title>')
html = sub_once(r'<title>[^<]*</title>', '<title>相見積もり比較アプリ</title>', html, '<title>の名前')
html = sub_once(r'(<span class="tag"[^>]*>版 [^<]+)</span>', r'\1・デスクトップ版</span>', html, '版の表示')
html = sub_once(r'初回は読取りエンジン（約15MB）の取得に少し時間がかかります（ネット接続が必要）。',
                '読取りエンジンはアプリに入っているので、ネット接続は不要です。', html, '案内文')
html = sub_once(r'OpenCV\.js の読み込みに失敗（ネット接続を確認）', 'OpenCV.js の読み込みに失敗（アプリを起動し直してください）',
                html, 'OpenCVのエラー文')
# ウィンドウが開いている間だけアプリ(裏方)を動かすための合図。閉じると裏方も自動で終わる
html = sub_once(r'</body>', "<script>try{new EventSource('/__alive');}catch(e){}</script>\n</body>",
                html, '</body>')
html = sub_once(r'バージョン固定 \+ jsdelivr配信。', 'バージョン固定 + アプリに同梱。', html, 'ライブラリの説明')
left = sorted(set(re.findall(r'https?://[^\'"\s)<>]+', html)))
left = [u for u in left if not u.startswith('http://www.w3.org/')]
if left:
    fail('ネットから読むURLが残っている: ' + ', '.join(left))

# --- 出力 ---
if out.exists():
    shutil.rmtree(out)
out.mkdir(parents=True)
(out / 'index.html').write_text(html, encoding='utf-8')
for local, nmfile in [(v[0], v[1]) for v in FILES.values()] + list(EXTRA.items()):
    dst = out / local
    dst.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(nm / nmfile, dst)
shutil.copyfile(icon_dir / 'icon.ico', out / 'favicon.ico')
shutil.copyfile(icon_dir / 'icon.png', out / 'icon.png')
total = sum(f.stat().st_size for f in out.rglob('*') if f.is_file())
print(f'組み立て完了: {out} ({total / 1e6:.1f} MB)')
