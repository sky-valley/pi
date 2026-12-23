"""Worked example: the v1.10.38 edition the owner approved. Run: python3 draw.py <out dir>.

Read it for construction: layering, named groups, how hands meet props.
New editions can use the Gopher class in series.py instead of hand-placed limbs.
"""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from series import *  # noqa: E402,F403

OUT = Path(sys.argv[1])
VERSION, TAG = 'v1.10.38', 'v1.10.38 · tracking pi 1.10.0'


def name_tag(x, y, word, w=112, h=61, size=30):
    s = rect(x, y, w, h, PAPER, INK, 4, 6)
    s += circle(x+w/2, y+8, 3, INK, 'none', 0)
    s += f'<text x="{x+w/2}" y="{y+h-15}" font-size="{size}" fill="{INK}" text-anchor="middle" font-family="Menlo,Monaco,monospace">{escape(word)}</text>'
    return s


def original_names():
    s = '<g id="house-style-tag-not-used">'
    s += text(150, 437, 'HOUSE STYLE', 14, '#737682', anchor='middle', weight=600, spacing=1)
    s += path('M151 442 V457', sw=3)
    s += name_tag(90, 457, 'Read', 122, 66, 31)
    s += path('M101 515 L201 465', stroke=RED, sw=5)
    s += '</g>'

    s += '<g id="gopher-returns-original-name">'
    s += gopher_core(93, 570, .93, 'right', core_id='gopher-core-1')
    s += arm('M109 771 Q101 818 115 858', width=15) + hand(115, 859, 14)
    s += arm('M282 754 Q341 714 392 657', width=15)
    s += '</g>'

    s += '<g id="coat-with-owner-tag">'
    s += path('M456 627 Q456 606 470 606 Q482 607 481 620 Q480 629 469 633 L456 641', sw=6)
    s += path('M456 641 L373 676 H538 Z', stroke=INK, sw=6)
    s += path('M411 673 L371 689 L346 752 L370 765 L396 718 V866 H520 V718 L546 765 L570 752 L545 689 L501 673 Z', RED, INK, 6)
    s += path('M433 674 L456 704 L479 674 M456 705 V864', stroke='#A73322', sw=4)
    s += path('M469 710 Q484 726 478 738', sw=3)
    s += name_tag(422, 739, 'read', 112, 61, 30)
    s += '</g>' + hand(392, 657, 14)

    s += '<g id="coat-check-counter">'
    s += rect(64, 886, 526, 118, '#ECA51B', INK, 6)
    s += rect(57, 874, 540, 19, PAPER, INK, 6, 3)
    s += text(327, 945, 'COAT CHECK', 28, INK, anchor='middle', weight=600, spacing=2)
    s += text(327, 983, 'ON REQUEST', 17, INK, anchor='middle', weight=600, spacing=2)
    s += '</g>'

    s += '<g id="pi-matches-original-claim-tag">'
    s += ellipse(750, 979, 94, 10, '#D9A020', 'none', 0)
    s += path('M664 695 Q628 739 570 765', sw=6)
    s += path('M822 684 Q851 717 847 782', sw=6)
    s += pi_body('M663 681 L822 659', 'M711 675 Q702 804 713 943', 'M787 664 Q800 801 787 943', [(709,653,-5,2),(773,646,-5,2)], 'M733 681 Q746 692 759 679', [(688,685),(802,666)])
    s += name_tag(748, 755, 'read', 101, 64, 29)
    s += hand(570, 765, 11, PAPER) + hand(847, 782, 11, PAPER)
    s += '</g>'
    return s


def really_ready():
    s = '<g id="kept-terminal-shop">'
    s += rect(554, 935, 89, 29, PAPER, INK, 6, 2)
    s += path('M554 960 L522 982 H675 L643 960 Z', PAPER, INK, 6)
    s += rect(360, 404, 477, 538, PAPER, INK, 7, 12)
    s += text(598.5, 451, 'KEPT TERMINAL', 25, INK, anchor='middle', weight=600, spacing=1)
    s += rect(374, 471, 448, 455, '#FFF1B7', INK, 4, 2)
    s += '</g>'

    s += '<g id="pi-is-already-listening">'
    s += path('M600 725 Q554 674 591 621 L622 584', sw=6)
    s += path('M773 714 Q795 771 779 845', sw=6)
    s += pi_body('M598 714 L773 694', 'M638 709 Q628 804 638 892', 'M732 701 Q745 806 731 892', [(649,688,-5,1),(714,681,-5,1)], 'M665 714 Q679 724 692 710', [(624,717),(751,700)])
    s += '</g>'
    s += '<g id="open-only-when-listening" transform="rotate(-6 532 550)">'
    s += path('M532 471 V515', sw=3)
    s += rect(431, 515, 198, 90, PAPER, INK, 5, 9)
    s += circle(532, 524, 3, INK, 'none', 0)
    s += text(530, 566, 'OPEN', 37, GREEN, anchor='middle', weight=600, spacing=2)
    s += text(530, 592, 'LISTENING', 14, INK, anchor='middle', weight=600, spacing=1)
    s += hand(617, 593, 11, PAPER)
    s += '</g>'
    s += hand(779, 845, 11, PAPER)
    s += bubble(644, 526, 173, 'Heard you.', 707, 657, 22)
    s += '<g id="ready-counter">' + rect(374, 865, 448, 61, '#ECA51B', INK, 5)
    s += rect(369, 853, 458, 18, PAPER, INK, 5, 3)
    s += text(598, 908, 'READY', 25, INK, anchor='middle', weight=600, spacing=3) + '</g>'

    s += '<g id="gopher-sends-first-input">'
    s += ellipse(169, 973, 99, 10, '#D9A020', 'none', 0)
    s += path('M116 895 L110 931 M210 897 L223 932', stroke=INK, sw=26) + path('M116 895 L110 931 M210 897 L223 932', stroke=CYAN, sw=15)
    s += gopher_core(79, 622, .82, 'right', core_id='gopher-core-2')
    s += ellipse(108, 945, 28, 12, CREAM, INK, 5) + ellipse(226, 945, 29, 12, CREAM, INK, 5)
    s += arm('M245 776 Q278 821 292 875', width=14)
    s += arm('M89 811 Q141 870 211 884', width=14)
    s += '</g>'

    s += '<g id="first-command-received" transform="translate(0 20)">'
    s += rect(203, 746, 150, 107, PAPER, INK, 5, 7)
    s += rect(214, 757, 128, 84, '#3B3E4B', 'none', 0, 2)
    s += text(225, 793, '› hello', 23, PAPER)
    s += path('M301 821 L308 827 L322 810', stroke='#78D5A6', sw=4)
    s += path('M191 854 H366 L378 874 H179 Z', PAPER, INK, 5)
    s += path('M256 857 H301 L298 866 H260 Z', '#D9D9D2', INK, 2)
    s += '</g>' + hand(292, 875, 13) + hand(211, 884, 13)
    return s


def instructions_ticket(x, y, name, size=130):
    s = rect(x, y, size, 94, PAPER, INK, 5, 6)
    s += text(x+size/2, y+26, name, 19, INK, anchor='middle', weight=600)
    s += path(f'M{x+13} {y+36} H{x+size-13}', stroke='#D7D5CC', sw=2)
    s += text(x+size/2, y+78, '08', 36, INK, anchor='middle', weight=600)
    return s


def one_ticket():
    s = '<g id="instructions-gate">'
    s += rect(335, 383, 420, 44, INK, 'none', 0, 6)
    s += text(545, 414, 'AI INSTRUCTIONS', 23, PAPER, anchor='middle', weight=600, spacing=2)
    s += rect(347, 769, 267, 155, PAPER, INK, 7, 15)
    s += path('M347 747 H598 L630 769 H370 Z', '#DDE1E5', INK, 6)
    s += rect(371, 798, 73, 76, INK, 'none', 0, 8)
    s += path('M427 836 H389 M402 820 L386 836 L402 852', stroke=GREEN, sw=8)
    s += rect(467, 798, 120, 76, '#FFF1B7', INK, 3, 7)
    s += text(527, 831, '1 COPY', 22, INK, anchor='middle', weight=600)
    s += text(527, 858, 'SENT', 18, GREEN, anchor='middle', weight=600, spacing=2)
    s += circle(461, 738, 8, GREEN, INK, 3)
    s += '</g>'

    s += '<g id="gopher-with-two-routes-to-one-file">'
    s += ellipse(713, 988, 101, 9, '#D9A020', 'none', 0)
    s += path('M667 917 V946 M747 924 L762 946', stroke=INK, sw=27) + path('M667 917 V946 M747 924 L762 946', stroke=CYAN, sw=16)
    s += gopher_core(607, 620, .9, tilt=-8, core_id='gopher-core-3')
    s += ellipse(667, 960, 29, 13, CREAM, INK, 5) + ellipse(763, 960, 30, 13, CREAM, INK, 5)
    s += arm('M616 800 Q592 731 572 690', width=15)
    s += arm('M792 822 Q800 864 760 881', width=15)
    s += '</g>'
    s += '<g id="two-tickets-same-identity">'
    s += instructions_ticket(442, 623, 'notes')
    s += instructions_ticket(634, 804, 'NOTES', 126)
    s += hand(572, 690, 14) + hand(760, 881, 14)
    s += '</g>'

    s += '<g id="pi-admits-one-copy">'
    s += ellipse(234, 981, 105, 9, '#D9A020', 'none', 0)
    s += path('M152 704 Q122 748 142 785', sw=6)
    s += path('M316 674 Q370 696 441 690', sw=6)
    s += pi_body('M150 675 L316 657', 'M198 670 Q184 800 199 944', 'M270 661 Q291 803 277 944', [(204,646,5,1),(266,639,5,1)], 'M222 675 Q235 685 248 672', [(177,678),(293,664)])
    s += hand(142, 785, 11, PAPER) + hand(441, 690, 11, PAPER)
    s += '</g>'
    s += bubble(64, 441, 239, 'Same file.', 226, 598, 27)
    return s


poster(OUT, '01-original-names', TAG, VERSION, 'Please keep the name you were given.', 'A coat-check Gopher returns a coat labeled read to pi, whose claim tag also says read. An unused house-style Read tag is crossed out; the counter says ON REQUEST.', text(60, 180, 'Please keep', 84, rounded=True) + text(60, 269, 'the name you', 84, rounded=True) + text(60, 358, 'were given.', 84, RED, rounded=True), original_names(), 1, ['Exact tool names, when your app asks.', 'Claude subscription sign-in. Defaults stay the same.', 'A tool called “read” stays “read”, letter for letter.'])
poster(OUT, '02-really-ready', TAG, VERSION, 'Say ready only when ready.', 'Pi faces the customer before turning the shop sign to OPEN and LISTENING inside a kept-terminal screen. The Gopher sends the first input from a laptop, and pi confirms it was heard.', text(60, 180, 'Say ready', 87, rounded=True) + text(60, 269, 'only when', 87, rounded=True) + text(60, 358, 'ready.', 87, RED, rounded=True), really_ready(), 2, ['Kept terminals listen before saying ready.', 'First input is heard, on opening or reconnecting.', 'The remote session stays running if the link drops.'])
poster(OUT, '03-one-ticket', TAG, VERSION, 'One ticket, one ride.', 'At an AI-instructions gate, the Gopher has two tickets labeled notes and NOTES with the same identity 08. Pi recognises they are one file, and the gate sends one copy.', text(60, 188, 'One ticket,', 91, rounded=True) + text(60, 282, 'one ride.', 91, RED, rounded=True), one_ticket(), 3, ['The same instructions file is sent once.', 'Shortcut links and case variants can reach one file.', 'One copy for the AI. Less clutter and cost.'])
