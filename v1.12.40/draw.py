"""The v1.12.40 posters. Run: PYTHONPATH=<kit> python3 draw.py"""
from pathlib import Path

from series import *  # noqa: F403

OUT = Path(__file__).resolve().parent
VERSION, TAG = 'v1.12.40', 'v1.12.40 · tracking pi 1.12.0'


def parcel(x, y, n, w=94, h=90):
    s = rect(x, y, w, h, CREAM, INK, 5, 4)
    s += path(f'M{x+w/2} {y+3} V{y+20}', stroke=WOOD, sw=12)
    s += text(x + w / 2, y + 55, f'{n} of 4', 24, anchor='middle', weight=600)
    return s + mono(x + w / 2, y + 77, 'trip.mov', 15)


def all_here():
    s = '<g id="remote-files-sign">' + label(350, 392, 300, 48, 'REMOTE FILES', 25, spacing=2) + '</g>'
    s += '<g id="old-copy-still-on-the-wall">'
    s += circle(148, 402, 4, INK, 'none', 0) + path('M148 402 L112 426 M148 402 L184 426', sw=3)
    s += rect(80, 426, 136, 94, PAPER, INK, 5, 5)
    s += text(148, 455, 'OLD COPY', 18, anchor='middle', weight=600) + mono(148, 479, 'trip.mov', 17)
    s += text(148, 507, 'STILL SAFE', 16, GREEN, anchor='middle', weight=600) + '</g>'
    g = Gopher(76, 574, .93, 'right')
    s += '<g id="gopher-parcel-clerk">' + g.core('gopher-core-1')
    s += g.reach('back_shoulder', 104, 862, .12) + hand(104, 862, 14)
    s += g.reach('front_shoulder', 339, 606, .22) + '</g>'
    s += '<g id="three-parcels-and-a-space">'
    s += parcel(398, 780, 1) + parcel(492, 780, 2) + parcel(398, 690, 3)
    s += path('M501 773 V696 H583 V773', sw=4, extra='stroke-dasharray="9 10"') + '</g>'
    s += '<g id="saved-stamp-waiting">' + path('M339 611 V644', sw=16) + rect(289, 642, 100, 42, RED, INK, 5, 5)
    s += text(339, 671, 'SAVED', 22, PAPER, anchor='middle', weight=600, spacing=1) + hand(339, 608, 14) + '</g>'
    s += '<g id="counter">' + rect(64, 886, 544, 118, WOOD, INK, 6) + rect(57, 870, 558, 19, PAPER, INK, 6, 3)
    s += text(336, 939, 'LARGE FILE DESK', 27, anchor='middle', weight=600, spacing=2)
    s += text(336, 978, 'SAVED ONLY WHEN COMPLETE', 20, anchor='middle', weight=600, spacing=1) + '</g>'
    s += '<g id="pi-brings-the-last-parcel">' + shadow(752, 979, 94)
    s += path('M668 700 Q628 690 608 616', sw=6) + path('M826 688 Q858 730 846 790', sw=6)
    s += pi_body('M667 681 L826 659', 'M715 675 Q706 804 717 943', 'M791 664 Q804 801 791 943', [(713, 653, -5, 2), (777, 646, -5, 2)], 'M737 681 Q750 692 763 679', [(692, 685), (806, 666)])
    s += f'<g transform="rotate(-7 556 626)">{parcel(509, 578, 4)}</g>'
    return s + hand(607, 612, 11, PAPER) + hand(846, 790, 11, PAPER) + '</g>'


def your_windows():
    s = '<g id="your-screen">' + rect(254, 935, 90, 29, PAPER, INK, 6, 2) + path('M254 960 L222 982 H376 L344 960 Z', PAPER)
    s += rect(60, 404, 478, 538, PAPER, INK, 7, 12) + text(299, 451, 'YOUR SCREEN', 25, anchor='middle', weight=600, spacing=1)
    s += rect(74, 471, 450, 455, GLASS, INK, 4, 2) + '</g>'
    s += '<g id="pi-reads-in-peace">' + path('M166 732 Q132 790 214 812', sw=6)
    s += pi_body('M170 706 L345 686', 'M210 701 Q200 796 210 892', 'M304 693 Q317 798 303 892', [(221, 680, 5, 6), (286, 673, 5, 6)], 'M237 706 Q251 716 264 702', [(196, 709), (323, 692)])
    s += path('M362 704 Q414 744 396 806', sw=6)
    s += '<g transform="rotate(-3 306 800)">' + rect(222, 748, 168, 118, PAPER, INK, 5, 5) + mono(306, 780, 'notes.txt', 20)
    s += path('M242 798 H370 M242 816 H370 M242 834 H330', stroke='#B9B8B0', sw=4) + '</g>'
    s += hand(220, 812, 11, PAPER) + hand(393, 806, 11, PAPER) + '</g>'
    s += bubble(196, 505, 220, 'So peaceful.', 256, 642, 25)
    s += '<g id="desk">' + rect(74, 865, 450, 61, WOOD, INK, 5) + rect(69, 853, 460, 18, PAPER, INK, 5, 3)
    s += text(299, 908, 'NOTHING POPS UP', 23, anchor='middle', weight=600, spacing=2) + '</g>'
    s += '<g id="on-windows-sign">' + label(594, 430, 230, 46, 'ON WINDOWS', 24, spacing=2) + '</g>'
    g = Gopher(622, 600, .92, 'left')
    s += '<g id="gopher-keeps-the-window">' + shadow(720, 981, 98) + g.legs(976) + g.core('gopher-core-2')
    s += g.reach('back_shoulder', 812, 862, -.35) + arm('M632 800 Q566 796 590 850', width=15)
    s += '<g id="empty-console-window">' + rect(588, 772, 220, 138, '#3B3E4B', INK, 6, 8)
    s += path('M591 802 V783 Q591 775 599 775 H797 Q805 775 805 783 V802 Z', PAPER, 'none', 0) + path('M588 803 H808', sw=5)
    s += path('M779 783 L791 795 M791 783 L779 795', sw=3) + mono(604, 795, 'console', 17, anchor='start')
    s += mono(618, 844, '>_', 32, PAPER, 'start') + '</g>'
    return s + hand(590, 850, 14) + hand(811, 862, 14) + '</g>'


def start_the_clock():
    s = '<g id="start-gantry">' + ''.join(rect(x, 440, 20, 522, PAPER, INK, 6, 3) for x in (456, 796))
    s += label(436, 396, 400, 62, 'COMMAND STARTS HERE', 25, spacing=1) + '</g>'
    s += '<g id="start-line">' + rect(476, 958, 320, 24, PAPER, INK, 4)
    s += ''.join(rect(478 + 26.4 * i, 960 + 10 * (i % 2), 26.4, 10, INK, 'none', 0) for i in range(12) if 478 + 26.4 * i < 790) + '</g>'
    s += '<g id="old-way-crossed-out">' + circle(136, 394, 4, INK, 'none', 0) + path('M136 394 V426', sw=3)
    s += rect(127, 424, 18, 12, '#DDDAD0', INK, 3, 2) + circle(136, 477, 42, '#DDDAD0', INK, 4)
    s += path('M93 514 L179 440', stroke=RED, sw=5) + text(136, 487, '0:20', 26, anchor='middle', weight=600)
    s += text(140, 548, 'GETTING READY', 19, anchor='middle', weight=600) + '</g>'
    g = Gopher(70, 612, .9, 'right')
    s += '<g id="gopher-timekeeper">' + shadow(166, 980, 98) + g.legs(976) + g.core('gopher-core-3')
    s += g.reach('back_shoulder', 72, 872, .15) + hand(72, 872, 13)
    s += g.reach('front_shoulder', 354, 690, .22) + '</g>'
    s += '<g id="time-limit-stopwatch">' + rect(338, 500, 32, 24, RED, INK, 5, 4) + circle(354, 604, 82, PAPER, INK, 7)
    s += path('M354 534 V544 M354 660 V670 M284 604 H293 M415 604 H424', sw=4)
    s += text(354, 579, 'TIME LIMIT', 17, anchor='middle', weight=600) + text(354, 630, '0:00', 44, GREEN, anchor='middle', weight=600) + '</g>' + hand(354, 690, 14)
    s += '<g id="pi-on-the-start-line" transform="translate(-8 0)">' + path('M560 716 Q528 764 548 818', sw=6) + path('M722 696 Q764 738 750 800', sw=6)
    s += pi_body('M562 697 L728 679', 'M610 692 Q598 814 611 945', 'M682 683 Q703 817 689 945', [(616, 668, -5, 1), (678, 661, -5, 1)], 'M634 697 Q647 707 660 694', [(589, 700), (705, 686)])
    s += rect(586, 756, 126, 74, PAPER, INK, 5, 6) + circle(596, 766, 3, INK, 'none', 0) + circle(702, 766, 3, INK, 'none', 0) + mono(649, 802, 'go test', 24)
    s += hand(548, 818, 11, PAPER) + hand(750, 800, 11, PAPER) + '</g>'
    return s + bubble(552, 500, 180, 'Ready. Go!', 632, 632, 25)


poster(OUT, '01-all-here', TAG, VERSION, 'All here? Now save.', 'At a parcel desk for remote files, the Gopher holds a SAVED stamp in the air while pi hands over the last of four parcels of trip.mov. The old copy still hangs on the wall.', headline(['All here?', 'Now save.'], 91), all_here(), 1, ['Large remote files are saved whole, or not at all.', 'Connection drops midway? No half-written file.', 'Automatic for files over half a megabyte.'])
poster(OUT, '02-your-windows', TAG, VERSION, 'Keep your windows to yourself.', 'Pi reads notes.txt in peace on a computer screen. Beside it, under a sign saying ON WINDOWS, the Gopher holds an empty black console window against himself, off the screen.', headline(['Keep your', 'windows to', 'yourself.'], 84), your_windows(), 2, ['No more empty windows popping up.', 'On Windows, background work with other computers stays quiet.', 'Automatic. Nothing to switch on.'])
poster(OUT, '03-start-the-clock', TAG, VERSION, 'Start the clock at the start.', 'Pi stands on a start line with a go test bib, under a gantry that says COMMAND STARTS HERE. The Gopher holds up a time-limit stopwatch reading 0:00. A watch that ran while getting ready is crossed out.', headline(['Start the clock', 'at the start.'], 87), start_the_clock(), 3, ['Time limits start when the command does.', 'A slow start no longer eats into the limit.', 'For commands that have a time limit.'])
