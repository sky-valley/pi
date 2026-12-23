"""The v1.11.39 posters. Run: PYTHONPATH=<pi-posters skill folder> python3 draw.py"""
from pathlib import Path

from series import *  # noqa: F403

HERE = Path(__file__).resolve().parent
VERSION, TAG = 'v1.11.39', 'v1.11.39 · tracking pi 1.11.0'
LILAC_GREY = '#D7D5CC'


def group(name, body, extra=''):
    return f'<g id="{name}" {extra}>{body}</g>'


def tick(x, y, k=1, color=GREEN, sw=6):
    return path(f'M{x-11*k} {y} L{x-3*k} {y+8*k} L{x+12*k} {y-10*k}', stroke=color, sw=sw)


# 1 ------------------------------------------------------------------------
def fancy_ticket(x, y, w=134, h=104):
    s = rect(x, y, w, h, CREAM, INK, 5, 6)
    s += rect(x + 9, y + 9, w - 18, h - 18, 'none', BLUE, 3, 3)
    s += circle(x + 32, y + 27, 12, 'none', BLUE, 3) + circle(x + 32, y + 27, 5, BLUE, 'none', 0)
    s += mono(x + 92, y + 89, 'read', 20)
    s += path(f'M{x+20} {y+88} h32', stroke=BLUE, sw=3)
    s += circle(x + 66, y + 26, 11, 'none', RED, 3) + path(f'M{x+61} {y+26} h10', stroke=RED, sw=3)
    s += group('refused-stamp', rect(x + 5, y + 39, w - 10, 31, PAPER, RED, 4, 4)
               + text(x + w / 2, y + 62, 'REFUSED', 20, RED, 'middle', weight=600, spacing=1),
               f'transform="rotate(-6 {x+w/2} {y+55})"')
    return s


def ask_again():
    g = Gopher(182, 595, .95, 'right')
    s = group('gate-sign', rect(513, 440, 14, 335, PAPER, INK, 5) + label(355, 396, 330, 48, 'CLAUDE TOOL CHECK', 23, spacing=2))
    s += shadow(284, 979, 100) + shadow(745, 981, 100)
    s += group('gopher-asks-again', g.legs() + g.core('gopher-core-1'))
    s += group('refused-ticket', fancy_ticket(47, 828))
    s += g.reach('back_shoulder', 152, 832, .3) + hand(152, 832)
    s += g.reach('front_shoulder', 436, 712, .2)
    s += group('plain-ticket', rect(436, 654, 172, 130, PAPER, INK, 5, 6) + mono(522, 692, 'read', 30)
               + path('M452 706 H592', stroke=LILAC_GREY, sw=3) + text(522, 738, 'Reads a file.', 22, anchor='middle', weight=600))
    s += hand(436, 712)
    s += group('gate', path('M424 762 H620 L632 790 H412 Z', '#DDE1E5', INK, 6) + rect(420, 790, 204, 160, PAPER, INK, 7, 12)
               + rect(438, 808, 168, 84, INK, 'none', 0, 7) + text(522, 840, '2ND TRY', 20, PAPER, 'middle', weight=600, spacing=1)
               + text(522, 874, 'ACCEPTED', 23, '#78D5A6', 'middle', weight=600, spacing=1)
               + path('M488 921 H550 M536 908 L551 921 L536 934', stroke=GREEN, sw=7))
    s += group('pi-already-through', path('M664 704 Q650 756 612 766', sw=6) + path('M836 690 Q862 738 846 790', sw=6)
               + pi_body('M664 680 L830 662', 'M712 675 Q698 805 713 944', 'M784 666 Q805 808 791 944',
                         [(718, 651, -5, 2), (780, 644, -5, 2)], 'M736 680 Q749 690 762 677', [(691, 683), (807, 669)])
               + hand(612, 766, 11, PAPER) + hand(846, 790, 11, PAPER))
    s += bubble(640, 502, 212, 'Plain is fine.', 744, 618, 24)
    return s


# 2 ------------------------------------------------------------------------
def cat_picture(x, y, name, w=132, h=104):
    """A framed cat with its file name on a tag below; the frame's top left is (x, y)."""
    c = x + w / 2
    s = path(f'M{c} {y+h} V{y+h+16}', sw=3)
    s += rect(x, y, w, h, PAPER, INK, 5, 4) + rect(x + 11, y + 11, w - 22, h - 22, BLUE, INK, 3)
    s += path(f'M{c-34} {y+h-13} Q{c-32} {y+76} {c-14} {y+74} H{c+14} Q{c+32} {y+76} {c+34} {y+h-13} Z', INK, INK, 2)
    s += path(f'M{c-27} {y+52} L{c-25} {y+20} L{c-9} {y+32} H{c+9} L{c+25} {y+20} L{c+27} {y+52} Q{c+27} {y+76} {c} {y+76} Q{c-27} {y+76} {c-27} {y+52} Z', INK, INK, 3)
    s += circle(c - 12, y + 50, 6.5, YELLOW, 'none', 0) + circle(c + 12, y + 50, 6.5, YELLOW, 'none', 0)
    s += path(f'M{c-7} {y+63} q3.5 4 7 0 q3.5 4 7 0', stroke=PAPER, sw=3)
    s += rect(x - 5, y + h + 14, w + 10, 40, PAPER, INK, 4, 6) + mono(c, y + h + 42, name, 21)
    return s


def hook(x):
    return path(f'M{x} 470 V484 Q{x} 496 {x+9} 496 Q{x+17} 495 {x+16} 487', sw=4)


def label_pictures():
    g = Gopher(656, 618, .9)
    s = group('picture-check-booth', rect(62, 388, 538, 480, GLASS, INK, 7, 10) + label(82, 406, 498, 42, 'PICTURES FOR THE AI', 24, spacing=2)
              + path('M84 470 H578', sw=8))
    hung = ''
    for x, name in ((92, 'pip.png'), (252, 'mochi.png')):
        hung += path(f'M{x+66} 470 V484 M{x+30} 508 L{x+66} 484 L{x+102} 508', sw=4) + cat_picture(x, 508, name)
    s += group('labelled-pictures', hung) + group('waiting-hook', hook(500))
    s += group('pi-takes-a-picture', path('M292 748 Q360 780 432 752', sw=6) + path('M122 768 Q92 800 108 846', sw=6)
               + pi_body('M124 752 L290 734', 'M172 747 Q160 830 166 900', 'M244 738 Q260 830 254 900',
                         [(178, 723, 5, 1), (240, 716, 5, 1)], 'M196 752 Q209 762 222 749', [(151, 755), (267, 741)]))
    s += shadow(752, 981, 100)
    s += group('gopher-hands-it-over', g.legs() + g.core('gopher-core-2') + g.reach('front_shoulder', 564, 742, -.2))
    s += group('picture-with-its-name', path('M462 680 L498 656 L534 680', sw=4) + cat_picture(432, 680, 'tofu.png'))
    s += hand(432, 752, 11, PAPER) + hand(564, 742)
    s += g.reach('back_shoulder', 836, 872, -.15) + hand(836, 872)
    s += group('counter', rect(68, 868, 526, 138, WOOD, INK, 6) + rect(58, 854, 546, 20, PAPER, INK, 6, 3)
               + text(331, 948, 'PICTURE CHECK', 30, anchor='middle', weight=600, spacing=2)) + hand(108, 850, 11, PAPER)
    return s


# 3 ------------------------------------------------------------------------
def file_name(x, y, gap):
    """Screenshot / 9.41 PM.png, with the space before PM marked and `gap` wide."""
    left = x + text_width('9.41', 29, 'mono')
    s = rect(round(left + 1, 1), y + 10, gap, 34, YELLOW, RED, 2)
    return s + mono(x, y, 'Screenshot', 29, anchor='start') + mono(x, y + 37, '9.41', 29, anchor='start') + mono(round(left + gap + 2, 1), y + 37, 'PM.png', 29, anchor='start')


def airmail(x, y, w, h):
    s = rect(x, y, w, h, PAPER, INK, 5, 4)
    for i in range(9):
        a = x + 6 + i * 27
        s += path(f'M{a+6} {y+h-15} h14 l-6 11 h-14 Z', BLUE if i % 2 else RED, 'none', 0)
    return s


def find_file():
    g = Gopher(66, 632, .87, 'right')
    s = group('screenshots-folder', path('M302 950 V414 Q302 398 318 398 H470 Q482 398 488 408 L502 434 H832 Q848 434 848 450 V950 Z', BLUE, INK, 7)
              + text(575, 498, 'SCREENSHOTS', 32, PAPER, 'middle', weight=600, spacing=4)
              + path('M592 950 V560 Q592 540 612 540 H812 Q832 540 832 560 V950 Z', GLASS, INK, 6))
    s += group('door-plate', rect(320, 566, 252, 100, PAPER, INK, 5, 6) + circle(330, 576, 3, INK, 'none', 0) + circle(562, 576, 3, INK, 'none', 0)
               + file_name(338, 607, 6))
    s += shadow(166, 979, 96) + shadow(710, 981, 100)
    s += group('mail-carrier-gopher', g.legs() + g.core('gopher-core-3'))
    s += group('mail-cap', path('M112 638 L102 598 Q104 582 157 580 Q210 582 212 598 L202 634 Q156 624 112 638 Z', RED, INK, 6)
               + path('M117 642 Q158 634 201 640', sw=19)
               + rect(150, 591, 38, 24, PAPER, INK, 3, 3) + path('M151 592 L169 606 L187 592', sw=3))
    s += group('satchel', path('M228 806 L88 862', stroke=INK, sw=15) + path('M228 806 L88 862', stroke=WOOD, sw=6) + rect(40, 850, 94, 76, WOOD, INK, 6, 8) + path('M40 858 V886 Q87 908 134 886 V858 Q134 850 126 850 H48 Q40 850 40 858 Z', SHADOW, INK, 5) + rect(80, 888, 14, 18, PAPER, INK, 3, 2), 'transform="translate(14 0)"')
    s += g.reach('back_shoulder', 76, 852, .2) + hand(76, 852)
    s += g.reach('front_shoulder', 312, 776, .2)
    s += group('letter', airmail(320, 718, 252, 116) + rect(533, 728, 28, 34, RED, INK, 3) + circle(547, 745, 7, PAPER, 'none', 0) + file_name(338, 759, 23), 'transform="translate(-8 0) rotate(3 320 776)"')
    s += hand(312, 776)
    s += group('same-file', circle(446, 691, 19, GREEN, INK, 5) + tick(446, 692, .75, PAPER, 5))
    s += group('pi-at-its-door', path('M632 706 Q592 690 572 636', sw=6) + path('M800 690 Q826 738 810 790', sw=6)
               + pi_body('M628 684 L794 666', 'M676 679 Q662 805 677 944', 'M748 670 Q769 808 755 944',
                         [(682, 655, -5, 2), (744, 648, -5, 2)], 'M700 684 Q713 694 726 681', [(655, 687), (771, 673)])
               + hand(572, 636, 11, PAPER) + hand(810, 790, 11, PAPER))
    return s


poster(HERE, '01-ask-again-plainly', TAG, VERSION, 'Refused? Ask again, plainly.',
       'At a gate signed CLAUDE TOOL CHECK the Gopher lowers an over-stamped, refused ticket and feeds in a plain one that says read, Reads a file. The gate accepts the second try. Pi waits on the far side.',
       headline(['Refused?', 'Ask again,', 'plainly.'], 84), ask_again(), 1,
       ['Tool descriptions get a plainer second try.', 'The newest Claude models are strict about tool descriptions.', 'The retry is automatic, and the work carries on.'])
poster(HERE, '02-label-your-pictures', TAG, VERSION, 'Please label your pictures.',
       'At a picture check counter the Gopher hands pi a framed cat tagged tofu.png. Two identical cats, tagged pip.png and mochi.png, already hang from the rail under a sign: PICTURES FOR THE AI.',
       headline(['Please label', 'your pictures.']), label_pictures(), 2,
       ['Every picture arrives with its file name.', 'Send several, and the AI can tell which is which.', 'Before, they came with no labels.'])
poster(HERE, '03-find-the-file', TAG, VERSION, 'Same name? Find the file.',
       'The Gopher, a mail carrier, holds a letter under the door plate of a folder called SCREENSHOTS. Both say Screenshot 9.41 PM.png, but the space before PM is narrower on the plate. Pi stands in the doorway.',
       headline(['Same name?', 'Find the file.']), find_file(), 3,
       ['A look-alike name still finds the file.', 'Mac screenshot names can hide a narrow space before PM.', 'It checks look-alike spellings before giving up.'])
