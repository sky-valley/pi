"""The approved v1.9.37 edition. references.py renders it.

See ../v1.10.38/draw.py, which is the one to read for construction.
"""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from series import *  # noqa: E402,F403

OUT = Path(sys.argv[1])
VERSION, TAG = 'v1.9.37', 'v1.9.37 · tracking pi 1.9.1'


def few_letters():
    s = '<g id="remote-lost-and-found">'
    s += rect(546, 925, 93, 36, PAPER, INK, 6, 2)
    s += path('M548 958 L514 979 H672 L639 958 Z', PAPER, INK, 6)
    s += rect(345, 379, 492, 556, PAPER, INK, 7, 13)
    s += text(591, 422, 'REMOTE FILES', 25, INK, anchor='middle', weight=600, spacing=2)
    s += rect(359, 444, 464, 475, '#FFF1B7', INK, 4, 2)
    s += path('M376 480 H806', stroke='#E1D097', sw=3)
    s += '</g>'

    s += '<g id="gopher-finds-the-item">'
    s += gopher_core(595, 607, .85, core_id='gopher-core-1')
    s += arm('M754 790 Q790 801 787 842', width=14) + hand(787, 842, 13)
    s += arm('M606 785 Q548 813 463 803', width=14)
    s += '</g>'

    s += '<g id="blue-umbrella">'
    s += path('M463 495 V822 Q463 848 487 848 Q511 848 511 825', stroke=INK, sw=9)
    s += path('M463 488 V505', stroke=INK, sw=7)
    s += path('M329 600 Q349 516 463 507 Q577 516 597 600 Q564 582 531 602 Q497 580 463 602 Q429 580 396 602 Q363 582 329 600 Z', '#578EBE', INK, 6)
    s += path('M463 509 Q420 539 396 602 M463 509 Q505 540 531 602', stroke='#2E608C', sw=4)
    s += '</g>' + hand(463, 803, 13)

    s += '<g id="highlighted-item-tag">'
    s += path('M463 662 Q438 658 433 686', stroke=INK, sw=3)
    s += path('M335 686 H468 Q478 686 478 697 V766 Q478 777 468 777 H335 Q324 777 324 766 V697 Q324 686 335 686 Z', PAPER, INK, 5)
    s += circle(432, 694, 3, INK, 'none', 0)
    s += rect(339, 700, 48, 28, YELLOW, 'none', 0, 3)
    s += '<text x="342" y="723" font-size="26" fill="'+INK+'"><tspan font-weight="600">BLU</tspan><tspan>E</tspan></text>'
    s += rect(339, 737, 65, 28, YELLOW, 'none', 0, 3)
    s += '<text x="342" y="760" font-size="24" fill="'+INK+'"><tspan font-weight="600">UMBR</tspan><tspan>ELLA</tspan></text>'
    s += '</g>'

    s += '<g id="lost-and-found-counter">'
    s += rect(359, 860, 464, 59, '#ECA51B', INK, 5)
    s += rect(354, 848, 474, 18, PAPER, INK, 5, 3)
    s += text(591, 902, 'LOST & FOUND', 23, INK, anchor='middle', weight=600, spacing=2)
    s += '</g>'

    s += '<g id="pi-asks-with-a-few-letters">'
    s += ellipse(183, 969, 101, 10, '#D9A020', 'none', 0)
    s += path('M91 724 Q68 763 88 798', sw=6)
    s += path('M273 694 Q311 706 314 749', sw=6)
    s += pi_body('M87 699 L274 679', 'M135 694 Q126 807 137 936', 'M220 685 Q233 807 217 936', [(156,674,5,-1),(214,668,5,-1)], 'M174 699 Q187 710 200 696', [(118,701),(246,684)])
    s += hand(88, 798, 11, PAPER) + hand(314, 749, 11, PAPER)
    s += '</g>'
    s += bubble(64, 492, 249, 'blu umbr…', 226, 625, 29)
    return s


def step_away():
    s = '<g id="kept-program-locker">'
    s += rect(337, 396, 270, 524, PAPER, INK, 7, 10)
    s += rect(358, 418, 228, 96, INK, INK, 4, 5)
    s += text(472, 450, 'REMOTE PROGRAM', 17, PAPER, anchor='middle', weight=600, spacing=1)
    s += circle(389, 485, 8, GREEN, 'none', 0) + text(482, 491, 'RUNNING', 24, '#78D5A6', anchor='middle', weight=600)
    s += rect(358, 536, 228, 362, '#FFF1B7', INK, 5, 4)
    s += text(472, 576, '27', 32, INK, anchor='middle', weight=600)
    s += rect(407, 598, 130, 39, GREEN, 'none', 0, 6) + text(472, 625, 'KEPT', 24, PAPER, anchor='middle', weight=600, spacing=1)
    s += path('M586 537 L625 563 V920 L586 899 Z', PAPER, INK, 5)
    s += path('M606 690 V744', sw=5)
    s += rect(253, 914, 375, 20, PAPER, INK, 6, 3)
    s += '</g>'

    s += '<g id="gopher-returns-the-kept-bag">'
    s += ellipse(180, 974, 105, 10, '#D9A020', 'none', 0)
    s += path('M128 902 V933 M225 904 L235 934', stroke=INK, sw=27) + path('M128 902 V933 M225 904 L235 934', stroke=CYAN, sw=16)
    s += gopher_core(85, 600, .9, 'right', core_id='gopher-core-2')
    s += ellipse(128, 948, 30, 13, CREAM, INK, 5) + ellipse(237, 949, 31, 13, CREAM, INK, 5)
    s += arm('M103 816 Q103 847 127 861', width=15) + hand(127, 862, 13)
    s += '</g>'

    s += '<g id="kept-luggage">'
    s += path('M312 779 V756 Q349 728 386 756 V779', stroke=INK, sw=10)
    s += rect(260, 774, 177, 130, RED, INK, 6, 17)
    s += path('M281 777 V902 M415 777 V902', stroke='#A73322', sw=4)
    s += rect(304, 808, 89, 34, PAPER, INK, 3, 4) + text(348.5, 832, 'KEPT', 20, INK, anchor='middle', weight=600)
    s += path('M406 854 L411 868', stroke=INK, sw=3) + rect(387, 864, 42, 32, PAPER, INK, 3, 3) + text(408, 887, '27', 19, INK, anchor='middle', weight=600)
    s += '</g>'
    s += arm('M269 780 Q311 785 349 744', width=15) + hand(349, 744, 14)

    s += '<g id="output-from-while-away">'
    s += path('M386 755 Q418 721 449 726', stroke=INK, sw=3)
    s += path('M449 724 H536 V890 L525 884 L514 892 L503 884 L492 892 L481 884 L470 892 L459 884 L449 891 Z', PAPER, INK, 4)
    s += text(492.5, 754, 'OUTPUT', 15, INK, anchor='middle', weight=600, spacing=1)
    for y in [785,812,839]:
        s += path(f'M461 {y-4} L466 {y} L461 {y+4}', stroke='#7D8490', sw=2)
        s += path(f'M477 {y} H523', stroke='#A1A6AE', sw=3)
    s += path('M461 866 H514', stroke=GREEN, sw=3)
    s += '</g>'

    s += '<g id="pi-comes-back">'
    s += path('M751 908 L742 972 M821 908 L833 972', sw=7)
    s += rect(731, 888, 111, 19, RED, INK, 6, 7)
    s += '<g transform="translate(145 220) scale(0.8)">'
    s += pi_body('M676 584 L846 570', 'M732 580 V760 Q732 796 702 796 H680 Q656 796 656 820 V868', 'M804 574 V768 Q804 808 764 808 H714 Q688 808 688 834 V884 Q688 902 668 898', [(724,556,-6,3),(790,550,-6,3)], 'M738 584 Q750 598 763 582', [(704,592),(804,583)])
    s += '</g>'
    s += path('M691 703 Q713 728 684 748', sw=6) + path('M824 690 Q850 742 826 776', sw=6)
    s += '<g id="kept-ticket-stub">' + rect(574, 703, 113, 86, PAPER, INK, 4, 5)
    s += text(630.5, 724, 'KEPT', 14, GREEN, anchor='middle', weight=600, spacing=1) + text(630.5, 763, '27', 33, INK, anchor='middle', weight=600) + '</g>'
    s += hand(684, 748, 11, PAPER) + hand(826, 776, 11, PAPER)
    s += '</g>'
    s += bubble(64, 414, 262, 'Still running.', 223, 585, 26)
    return s


def own_name():
    s = '<g id="shift-change">'
    s += rect(64, 379, 240, 44, INK, 'none', 0, 6) + text(184, 409, 'SHIFT CHANGE', 20, PAPER, anchor='middle', weight=600, spacing=1)
    s += path('M184 423 V456 Q184 469 174 476', sw=4)
    s += '<g id="previous-model-badge" transform="rotate(-8 182 551)">'
    s += rect(106, 478, 152, 152, '#E3E2D9', INK, 4, 7)
    s += text(182, 502, 'PREVIOUS MODEL', 12, '#686E79', anchor='middle', weight=600)
    for y, word in [(535,'NAME'),(563,'VERSION'),(591,'PROVIDER')]:
        s += text(121, y, word, 13, '#8A8E96') + path(f'M204 {y-4} H241', stroke='#B4B5B6', sw=3)
    s += path('M118 610 L246 512', stroke=RED, sw=5)
    s += '</g></g>'

    s += '<g id="gopher-gets-current-identity">'
    s += ellipse(683, 986, 113, 10, '#D9A020', 'none', 0)
    s += path('M615 919 L611 958 M750 922 L759 958', stroke=INK, sw=30) + path('M615 919 L611 958 M750 922 L759 958', stroke=CYAN, sw=18)
    s += gopher_core(560, 545, 1.12, core_id='gopher-core-3')
    s += ellipse(611, 971, 34, 14, CREAM, INK, 6) + ellipse(760, 971, 34, 14, CREAM, INK, 6)
    s += arm('M788 794 Q818 853 815 912', width=18) + hand(815, 916, 14)
    s += path('M634 739 L649 759 M708 739 L698 759', stroke='#578EBE', sw=9)
    s += '</g>'

    s += '<g id="pi-swaps-the-badge">'
    s += ellipse(441, 984, 105, 9, '#D9A020', 'none', 0)
    s += rect(357, 952, 168, 17, PAPER, INK, 6, 2) + path('M373 969 L365 985 H518 L508 969', PAPER, INK, 5)
    s += path('M520 724 Q557 740 586 781', sw=6) + path('M502 790 Q544 825 586 853', sw=6)
    s += pi_body('M354 725 L520 708', 'M401 720 Q388 819 391 927', 'M480 713 Q496 815 482 927', [(407,696,5,2),(469,689,5,2)], 'M425 725 Q438 736 451 723', [(379,727),(496,714)])
    s += '</g>'

    s += '<g id="current-model-badge">'
    s += rect(587, 753, 192, 211, PAPER, INK, 6, 10)
    s += rect(590, 756, 186, 39, '#578EBE', 'none', 0, 6)
    s += text(683, 783, 'CURRENT MODEL', 18, PAPER, anchor='middle', weight=600)
    for y, word in [(829,'MODEL NAME'),(878,'VERSION'),(927,'PROVIDER')]:
        s += text(606, y, word, 17, INK, weight=600)
        s += path(f'M738 {y-6} L746 {y+2} L762 {y-16}', stroke=GREEN, sw=5)
        if word != 'PROVIDER':
            s += path(f'M603 {y+17} H762', stroke='#DEDED7', sw=2)
    s += '</g>' + hand(586, 781, 11, PAPER) + hand(586, 853, 11, PAPER)
    return s


poster(OUT, '01-few-letters', TAG, VERSION, 'A few letters will do.', 'Pi asks for blu umbr at a lost-and-found inside a remote-files screen. The Gopher immediately holds up a blue umbrella with matched letters highlighted on its tag.', text(60, 188, 'A few letters', 90, rounded=True) + text(60, 282, 'will do.', 90, RED, rounded=True), few_letters(), 1, ['Remote files: typos and partial names welcome.', 'Out of order is fine. Closest matches come first.', 'Matching letters light up. Search runs as you type.'])
poster(OUT, '02-step-away', TAG, VERSION, 'Step away. It will wait.', 'The Gopher returns kept luggage and an output log while the locker still shows the remote program running. A seated pi presents the matching kept-program ticket.', text(60, 188, 'Step away.', 90, rounded=True) + text(60, 282, 'It will wait.', 90, RED, rounded=True), step_away(), 2, ['Kept remote programs keep running.', 'Link dropped? Reconnect for everything they printed.', 'Only programs you choose to keep stay running.'])
poster(OUT, '03-own-name', TAG, VERSION, 'Please wear your own name.', 'At a shift change, pi pins a current-model badge onto the Gopher. The badge lists model name, version and provider; a crossed-out previous-model badge hangs on a hook.', text(60, 188, 'Please wear', 86, rounded=True) + text(60, 282, 'your own name.', 86, RED, rounded=True), own_name(), 3, ['The AI gets its name, version and provider.', 'Switch models? Its introduction updates too.', "No answering under the previous model's name."])
