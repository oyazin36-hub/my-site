"""アプリのアイコン(比較表の絵: 最安値の行が緑)を描いて icon.png / icon.ico を作る。
usage: python3 make_icon.py <出力フォルダ>"""
import sys
from pathlib import Path
from PIL import Image, ImageDraw

out = Path(sys.argv[1])
out.mkdir(parents=True, exist_ok=True)

S = 1024                      # 大きく描いてから縮小(なめらかにする)
img = Image.new('RGBA', (S, S), (0, 0, 0, 0))
d = ImageDraw.Draw(img)
d.rounded_rectangle((40, 40, S - 40, S - 40), radius=200, fill=(30, 58, 95, 255))      # 紺の地
d.rounded_rectangle((170, 150, S - 170, S - 150), radius=60, fill=(255, 255, 255, 255))  # 白い用紙
d.rectangle((170, 150, S - 170, 290), fill=(214, 226, 240, 255))                        # 表の見出し行
rows = [(390, 640, (150, 160, 175)), (520, 560, (150, 160, 175)), (650, 470, (46, 160, 67)),
        (780, 690, (150, 160, 175))]
for y, x1, col in rows:                                   # 各社の単価(横棒)。緑=最安値
    d.rounded_rectangle((240, y, 330, y + 70), radius=18, fill=(190, 200, 212))
    d.rounded_rectangle((370, y, x1, y + 70), radius=18, fill=col)
img.save(out / 'icon.png')
sizes = [256, 128, 64, 48, 32, 24, 16]
img.resize((256, 256), Image.LANCZOS).save(out / 'icon.ico', sizes=[(s, s) for s in sizes])
img.resize((192, 192), Image.LANCZOS).save(out / 'icon-192.png')
print('icon written to', out)
