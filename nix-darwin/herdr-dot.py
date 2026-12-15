"""Herdr の装飾専用。英数字には割り当てず、私用領域に収める。"""
import sys
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont

patterns = {
    "0": "0e11131519110e", "1": "040c040404040e", "2": "0e11010204081f",
    "3": "1e01010e01011e", "4": "02060a121f0202", "5": "1f10101e01011e",
    "6": "0e10101e11110e", "7": "1f010204080808", "8": "0e11110e11110e",
    "9": "0e11110f01010e", "S": "0f10100e01011e", "P": "1e11111e101010",
    "A": "0e11111f111111", "C": "0f10101010100f", "E": "1f10101e10101f",
    "W": "1111111115150a", "+": "0004041f040400",
    "B": "1e11111e11111e",
    "D": "1e11111111111e",
    "F": "1f10101e101010",
    "G": "0f10101711110f",
    "H": "1111111f111111",
    "I": "1f04040404041f",
    "J": "0702020212120c",
    "K": "11121418141211",
    "L": "1010101010101f",
    "M": "111b1515111111",
    "N": "11191515131111",
    "O": "0e11111111110e",
    "Q": "0e11111115120d",
    "R": "1e11111e141211",
    "T": "1f040404040404",
    "U": "1111111111110e",
    "V": "111111110a0a04",
    "X": "11110a040a1111",
    "Y": "11110a04040404",
    "Z": "1f01020408101f",
    "/": "01010204081010",
}
glyphs = {".notdef": TTGlyphPen(None).glyph()}
cmap = {}


def square(pen, x, y, radius):
    pen.moveTo((x-radius, y-radius))
    pen.lineTo((x-radius, y+radius))
    pen.lineTo((x+radius, y+radius))
    pen.lineTo((x+radius, y-radius))
    pen.closePath()


def add(offset, pen):
    cp = 0x10F000 + offset
    name = f"u{cp:X}"
    cmap[cp] = name
    glyphs[name] = pen.glyph()


for char, pattern in patterns.items():
    pen = TTGlyphPen(None)
    for j, bits in enumerate(bytes.fromhex(pattern)):
        for i in range(5):
            if bits & (16 >> i):
                square(pen, 100+i*100, 670-j*100, 44)
    add(ord(char), pen)

pen = TTGlyphPen(None)
for j in range(3):
    for i in range(3):
        square(pen, 100+i*200, 570-j*200, 78 if i == 1 or j == 1 else 27)
add(ord("#"), pen)

pen = TTGlyphPen(None)
for x in (10, 310):
    pen.moveTo((x, 775))
    pen.lineTo((x+105, 950))
    pen.lineTo((x+175, 950))
    pen.lineTo((x+70, 775))
    pen.closePath()
add(0x70, pen)
for level in range(3):
    pen = TTGlyphPen(None)
    for j in range(7):
        for i in range(3):
            square(pen, 100+i*200, 950-j*200, 18+level*9)
    add(0x71+level, pen)

# 端末のセル境界を越えて同じ対角線と濃淡を保つ。
for direction in range(2):
    for row in range(6):
        for col in range(12):
            pen = TTGlyphPen(None)
            for j in range(9):
                for i in range(4):
                    x, y = 4*col+i, 9*row+j
                    distance = abs((47-x if direction else x)-y*47/53)
                    fade = min(1, (y+1)/9, (54-y)/9)
                    radius = round((7+56*max(0, 1-distance/21))*fade)
                    if distance >= 2 and radius >= 4:
                        square(pen, 75+i*150, 970-j*150, radius)
            add(128+direction*72+row*12+col, pen)

font = FontBuilder(1000, isTTF=True)
font.setupGlyphOrder(list(glyphs))
font.setupCharacterMap(cmap)
font.setupGlyf(glyphs)
font.setupHorizontalMetrics({name: (600, getattr(g, "xMin", 0)) for name, g in glyphs.items()})
font.setupHorizontalHeader(ascent=970, descent=-230)
font.setupNameTable(dict(familyName="Herdr Dot", styleName="Regular",
                         fullName="Herdr Dot Regular", psName="HerdrDot-Regular",
                         uniqueFontIdentifier="HerdrDot-Regular-1.0", version="Version 1.0"))
font.setupOS2(sTypoAscender=970, sTypoDescender=-230, usWinAscent=970, usWinDescent=230)
font.setupPost(isFixedPitch=1)
font.setupMaxp()
font.font["head"].created = font.font["head"].modified = 3800000000
font.save(sys.argv[1])
assert TTFont(sys.argv[1]).getBestCmap() == cmap
