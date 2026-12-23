"""Pi for Go release posters: the shared drawing library.

Scenes import * from here. Coordinates are the 900x1200 canvas. The character
core is fixed; limbs, props and staging are yours to draw.
"""
import json
import math
from html import escape
from pathlib import Path

KIT = Path(__file__).resolve().parent
INK, YELLOW, FLOOR = '#1F2230', '#FFD23F', '#F6B92B'
PAPER, CYAN, RED = '#FFFDF6', '#72CBE9', '#E8482B'
GREEN, CREAM, WOOD = '#2AA56C', '#F9DFB5', '#ECA51B'
BLUE, SHADOW, GLASS = '#578EBE', '#D9A020', '#FFF1B7'
ROUND = "'Zen Maru Gothic','Hiragino Maru Gothic ProN',sans-serif"
SANS = "'Zen Kaku Gothic New','Hiragino Sans',sans-serif"
MONO = "'DejaVu Sans Mono',Menlo,monospace"
# The Zen faces run about 10% smaller than the Hiragino the series was drawn
# with, so text() scales them: a size here means the same as in older editions.
FIT = 1.1
METRICS = json.loads((KIT / 'fonts' / 'metrics.json').read_text())


def text_width(content, size, face='sans', weight=400, spacing=0):
    """Width in canvas px of what text() or mono() draws (face: round|sans|mono)."""
    key = 'sans-medium' if face == 'sans' and weight >= 500 else face
    table = METRICS[key]
    missing = [c for c in content if c not in table]
    if missing:
        raise ValueError(f'{missing} not in the bundled {key} font: {content!r}')
    k = 1 if face == 'mono' else FIT
    return sum(table[c] for c in content) * size * k + (spacing or 0) * len(content)


def _guard(x, content, width, anchor):
    left = x - {'start': 0, 'middle': width / 2, 'end': width}[anchor]
    if left < 36 or left + width > 864:
        print(f'WARNING text runs {left:.0f}..{left + width:.0f}, outside 36..864: {content!r}')


def text(x, y, content, size=24, fill=INK, anchor='start', rounded=False, weight=400, spacing=None):
    face = 'round' if rounded else 'sans'
    _guard(x, content, text_width(content, size, face, weight, spacing), anchor)
    w = 500 if rounded or weight >= 500 else 400
    extra = f' letter-spacing="{spacing}"' if spacing is not None else ''
    return f'<text x="{x}" y="{y}" font-size="{size * FIT:.2f}" fill="{fill}" text-anchor="{anchor}" font-weight="{w}" font-family="{ROUND if rounded else SANS}"{extra}>{escape(content)}</text>'


def mono(x, y, content, size=22, fill=INK, anchor='middle'):
    _guard(x, content, text_width(content, size, 'mono'), anchor)
    return f'<text x="{x}" y="{y}" font-size="{size}" fill="{fill}" text-anchor="{anchor}" font-family="{MONO}">{escape(content)}</text>'


def label(x, y, w, h, words, size=22, bg=INK, fg=PAPER, spacing=1):
    """A sign board centred on its own text; raises when the words do not fit."""
    need = text_width(words, size, 'sans', 600, spacing) + 24
    if need > w:
        raise ValueError(f'{words!r} needs a board {need:.0f}px wide, not {w}')
    return rect(x, y, w, h, bg, 'none', 0, 6) + text(x + w / 2, y + h / 2 + size * .4, words, size, fg, 'middle', weight=600, spacing=spacing)


def rect(x, y, w, h, fill=PAPER, stroke=INK, sw=6, rx=0):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{rx}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}"/>'


def circle(x, y, r, fill=PAPER, stroke=INK, sw=6):
    return f'<circle cx="{x}" cy="{y}" r="{r}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}"/>'


def ellipse(x, y, rx, ry, fill=PAPER, stroke=INK, sw=6, transform=''):
    return f'<ellipse cx="{x}" cy="{y}" rx="{rx}" ry="{ry}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}" transform="{transform}"/>'


def path(d, fill='none', stroke=INK, sw=6, extra=''):
    return f'<path d="{d}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}" stroke-linecap="round" stroke-linejoin="round" {extra}/>'


def arm(d, color=CYAN, width=14):
    return path(d, stroke=INK, sw=width+10) + path(d, stroke=color, sw=width)


def hand(x, y, r=13, color=CREAM):
    return circle(x, y, r, color, INK, 6)


def ear(x, y, r=24):
    return circle(x, y, r, CYAN) + circle(x-2, y-2, r*.48, '#4DA9CC', 'none', 0)


def eye(x, y, rx, ry, px, py, pr=12):
    return ellipse(x, y, rx, ry, '#FFFFFF') + circle(px, py, pr, INK, 'none', 0)


def muzzle(x, y, angle=0):
    return f'<g transform="rotate({angle} {x} {y})">' + path(f'M{x-21},{y+20} Q{x},{y+29} {x+21},{y+19}', sw=4) + rect(x-17, y+5, 14, 23, '#FFFFFF', INK, 4, 3) + rect(x-2, y+5, 14, 23, '#FFFFFF', INK, 4, 3) + ellipse(x, y, 33, 15, CREAM, INK, 5) + ellipse(x-4, y-14, 14, 8, INK, 'none', 0) + '</g>'


def gopher_geometry():
    """Literal accepted torso/ears/face - never edit; export.py compares it with reference/character-master.svg."""
    s = ear(585, 553, 23) + ear(735, 550, 23)
    s += path('M562 643 C565 574 602 538 663 537 C731 536 772 577 772 646 L760 811 C754 861 719 890 664 889 C604 889 565 863 562 814 Z', CYAN, INK, 7)
    s += eye(589, 620, 29, 37, 577, 625, 10) + eye(658, 612, 43, 45, 642, 621, 13)
    s += path('M637 552 Q659 542 680 553', sw=5)
    s += muzzle(612, 680, 6)
    return s


def gopher_core(x, y, scale, facing='left', tilt=0, core_id='gopher-core'):
    if facing == 'left':
        matrix = f'matrix({scale} 0 0 {scale} {x-562*scale} {y-537*scale})'
    else:
        matrix = f'matrix({-scale} 0 0 {scale} {x+772*scale} {y-537*scale})'
    return f'<g id="{core_id}" transform="rotate({tilt} {x+105*scale} {y+180*scale})"><g transform="{matrix}">' + gopher_geometry() + '</g></g>'


def pi_body(bar, left, right, eyes, mouth, cheeks=None):
    s = '<g id="pi-body">'
    for x, y, *_ in eyes:
        s += circle(x, y, 26, INK, 'none', 0)
    for d in (bar, left, right):
        s += path(d, stroke=INK, sw=56)
    for x, y, *_ in eyes:
        s += circle(x, y, 20, PAPER, 'none', 0)
    for d in (bar, left, right):
        s += path(d, stroke=PAPER, sw=44)
    for x, y, dx, dy in eyes:
        s += circle(x+dx, y+dy, 5, INK, 'none', 0)
    s += path(mouth, sw=5)
    if cheeks:
        for x, y in cheeks:
            s += ellipse(x, y, 10, 5, '#FF9E8F', 'none', 0)
    return s + '</g>'


def bubble(x, y, w, words, tipx, tipy, fontsize=25):
    h = 62
    return '<g id="speech">' + path(f'M{x+24},{y} H{x+w-24} Q{x+w},{y} {x+w},{y+25} V{y+h-25} Q{x+w},{y+h} {x+w-24},{y+h} H{x+w*.56} L{tipx},{tipy} L{x+w*.39},{y+h} H{x+24} Q{x},{y+h} {x},{y+h-24} V{y+24} Q{x},{y} {x+24},{y} Z', PAPER, INK, 6) + text(x+w/2, y+40, words, fontsize, weight=600, anchor='middle') + '</g>'


class Gopher:
    """The fixed core plus where limbs attach, in canvas coordinates.

    g = Gopher(80, 610, .9, 'right', tilt=4)
    g.core('gopher-core-1')      the head and body; the id must be gopher-core-N
    g.at('front_shoulder')       canvas (x, y) of a named point
    'front' is the side he faces.
    """
    POINTS = {'front_shoulder': (572, 731), 'back_shoulder': (752, 752), 'front_hip': (623, 878), 'back_hip': (723, 876),
              'head_top': (667, 537), 'mouth': (612, 690), 'chest': (640, 780), 'back_edge': (772, 650), 'front_edge': (562, 700)}

    def __init__(self, x, y, scale=.9, facing='left', tilt=0):
        self.x, self.y, self.s, self.facing, self.tilt = x, y, scale, facing, tilt

    def core(self, core_id):
        return gopher_core(self.x, self.y, self.s, self.facing, self.tilt, core_id)

    def at(self, name):
        lx, ly = self.POINTS[name]
        X = self.x + (lx - 562) * self.s if self.facing == 'left' else self.x + (772 - lx) * self.s
        Y = self.y + (ly - 537) * self.s
        cx, cy, a = self.x + 105 * self.s, self.y + 180 * self.s, math.radians(self.tilt)
        return (round(cx + (X - cx) * math.cos(a) - (Y - cy) * math.sin(a), 1), round(cy + (X - cx) * math.sin(a) + (Y - cy) * math.cos(a), 1))

    def legs(self, sole=974):
        """Standing legs and feet, soles at y=sole. Draw BEFORE core()."""
        s, k, d = '', self.s / .9, (-1 if self.facing == 'left' else 1)
        for hip, out in (('back_hip', -10 * d), ('front_hip', 14 * d)):
            x, y = self.at(hip)
            fx = x + out * k
            leg = f'M{x} {y} L{fx:.1f} {sole - 27 * k:.1f}'
            s += path(leg, stroke=INK, sw=27 * k) + path(leg, stroke=CYAN, sw=16 * k)
            s += ellipse(round(fx + 2 * d, 1), round(sole - 13 * k, 1), 30 * k, 13 * k, CREAM, INK, 5)
        return s

    def reach(self, shoulder, hx, hy, bend=.25, width=15):
        """An arm from 'front_shoulder' or 'back_shoulder' to a hand at (hx, hy).

        bend is how far the elbow swings, as a share of the arm's length
        (negative: the other way). Draw the prop, then hand(hx, hy) over it.
        """
        x, y = self.at(shoulder)
        mx, my = (x + hx) / 2 - (hy - y) * bend, (y + hy) / 2 + (hx - x) * bend
        return arm(f'M{x} {y} Q{mx:.1f} {my:.1f} {hx} {hy}', width=width)


def shadow(x, y, rx=100):
    return ellipse(x, y, rx, 10, SHADOW, 'none', 0)


def header(tag):
    return '<g id="header">' + text(64, 76, 'Pi for Go', 20, spacing=1) + text(836, 76, tag, 20, anchor='end') + path('M64 94 H836', sw=3) + '</g>'


def footer(number, lines):
    if not 2 <= len(lines) <= 3:
        raise ValueError('A caption is one lead line and one or two more')
    s = '<g id="caption">' + rect(0, 1004, 900, 196, '#FFFBF0', 'none', 0) + path('M0 1004 H900', sw=6) + rect(64, 1007, 96, 10, RED, 'none', 0)
    for i, line in enumerate(lines):
        size = 30 if i == 0 else 22
        if text_width(line, size) > 772:
            raise ValueError(f'Caption line is {text_width(line, size):.0f}px wide, over 772: {line!r}')
        s += text(64, 1057 + i * 34, line, size)
    s += path('M64 1143 H836', stroke='#CCCBC4', sw=2) + text(64, 1175, f'{number}/3', 18, '#525B6A') + text(836, 1175, 'Go Gopher: Renée French · CC BY 4.0', 14, '#525B6A', anchor='end')
    return s + '</g>'


def headline(lines, size=87):
    """Two or three lines; the last one is red."""
    ys = {2: (188, 282), 3: (180, 270, 360)}[len(lines)]
    for line in lines:
        if text_width(line, size, 'round') > 776:
            raise ValueError(f'Headline line too wide at size {size}: {line!r}')
    return '<g id="heading">' + ''.join(text(60, y, l, size, RED if i == len(lines) - 1 else INK, rounded=True) for i, (y, l) in enumerate(zip(ys, lines))) + '</g>'


def poster(folder, name, tag, version, title, desc, heading, scene, number, captions):
    """Write folder/name.svg. heading is headline(...); scene is your SVG string."""
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 1200" width="900" height="1200" font-family="{SANS}"><title>{escape(title)} — Pi for Go {version}</title><desc>{escape(desc)}</desc>'
    svg += '<g id="background">' + rect(0, 0, 900, 1200, YELLOW, 'none', 0) + rect(0, 916, 900, 88, FLOOR, 'none', 0) + '</g>'
    svg += header(tag) + heading + '<g id="scene">' + scene + '</g>' + footer(number, captions) + '</svg>\n'
    (Path(folder) / (name + '.svg')).write_text(svg)
