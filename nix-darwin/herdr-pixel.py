"""Herdr の装飾専用。Geist Pixel Square の字形を私用領域へ移す。"""
import sys
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont

ADVANCE = 600
# 私用領域の文字 → 取り出す Geist Pixel の文字。
sources = {0x10F023: 0x25CA, 0x10F02F: 0x2F}

source = TTFont(sys.argv[1])
assert source["head"].unitsPerEm == 1000
source_cmap = source.getBestCmap()
glyph_set = source.getGlyphSet()

glyphs = {".notdef": TTGlyphPen(None).glyph()}
cmap = {}
for cp, src in sources.items():
    name = source_cmap[src]
    # 拡縮せず、600 幅のセルの中央へ水平移動だけする。
    dx = (ADVANCE - source["hmtx"][name][0]) // 2
    pen = TTGlyphPen(None)
    glyph_set[name].draw(TransformPen(pen, (1, 0, 0, 1, dx, 0)))
    glyph = pen.glyph()
    glyph.recalcBounds(None)
    glyphs[f"u{cp:X}"] = glyph
    cmap[cp] = f"u{cp:X}"

names = dict(familyName="Herdr Pixel", styleName="Regular",
             fullName="Herdr Pixel Regular", psName="HerdrPixel-Regular",
             uniqueFontIdentifier="HerdrPixel-Regular-1.0", version="Version 1.0")
# OFL の条件として、元フォントの著作権表示とライセンスを引き継ぐ。
for key, name_id in (("copyright", 0), ("licenseDescription", 13), ("licenseInfoURL", 14)):
    value = source["name"].getDebugName(name_id)
    if value:
        names[key] = value

font = FontBuilder(1000, isTTF=True)
font.setupGlyphOrder(list(glyphs))
font.setupCharacterMap(cmap)
font.setupGlyf(glyphs)
font.setupHorizontalMetrics({name: (ADVANCE, getattr(g, "xMin", 0)) for name, g in glyphs.items()})
font.setupHorizontalHeader(ascent=970, descent=-230)
font.setupNameTable(names)
font.setupOS2(sTypoAscender=970, sTypoDescender=-230, usWinAscent=970, usWinDescent=230)
font.setupPost(isFixedPitch=1)
font.setupMaxp()
font.font["head"].created = font.font["head"].modified = 3800000000
font.save(sys.argv[2])

built = TTFont(sys.argv[2])
assert built.getBestCmap() == cmap
for cp, name in cmap.items():
    advance, bearing = built["hmtx"][name]
    glyph = built["glyf"][name]
    assert advance == ADVANCE and bearing == glyph.xMin
    assert 0 <= glyph.xMin and glyph.xMax <= ADVANCE
