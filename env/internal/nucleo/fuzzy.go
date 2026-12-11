package nucleo

// The optimal fuzzy match (fuzzy_optimal.rs, matrix.rs) and its greedy
// fallback (fuzzy_greedy.rs).

const (
	maxMatrixSize  = 100 * 1024
	maxHaystackLen = 2048
	maxNeedleLen   = 2048
	// matcherDataSize is size_of::<MatcherData>(): the slab every match's
	// matrix must fit in.
	matcherDataSize = maxHaystackLen*4 + maxHaystackLen + maxNeedleLen*2 + maxHaystackLen*8 + maxMatrixSize
)

// scoreCell is matrix.rs's ScoreCell.
type scoreCell struct {
	score            uint16
	consecutiveBonus uint8
	matched          bool
}

// unmatched can never occur naturally: a matched cell's consecutive bonus is
// at least bonusConsecutive.
var unmatched = scoreCell{score: 0, consecutiveBonus: 0, matched: true}

// matrixCell is matrix.rs's MatrixCell: whether the P and the M matrix
// matched there.
type matrixCell uint8

func (c *matrixCell) set(pMatch, mMatch bool) {
	var v matrixCell
	if pMatch {
		v |= 1
	}
	if mMatch {
		v |= 2
	}
	*c = v
}

func (c matrixCell) get(mMatrix bool) bool {
	mask := matrixCell(1)
	if mMatrix {
		mask = 2
	}
	return c&mask != 0
}

// matrixFits is MatrixSlab::alloc's test: whether a match of needleLen
// characters in haystackLen characters (of hSize bytes each) fits the slab.
func matrixFits(haystackLen, needleLen, hSize int) bool {
	if haystackLen*needleLen > maxMatrixSize || haystackLen > 0xffff || needleLen > maxNeedleLen {
		return false
	}
	// MatrixLayout: haystack, bonus, row offsets, score cells and matrix
	// cells, each aligned.
	align := func(offset, to int) int { return (offset + to - 1) / to * to }
	size := haystackLen * hSize
	size += haystackLen
	size = align(size, 2) + needleLen*2
	size = align(size, 8) + (haystackLen+1-needleLen)*8
	size += (haystackLen + 1 - needleLen) * needleLen
	return size <= matcherDataSize
}

// resize is s with n zero elements, reusing its memory when it fits.
func resize[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	s = s[:n]
	clear(s)
	return s
}

// matrix is matrix.rs's MatcherDataView; the Matcher's slab (MatrixSlab)
// holds one, its slices reused by every match.
type matrix struct {
	haystack    []rune
	bonus       []uint8
	currentRow  []scoreCell
	rowOffs     []uint16
	matrixCells []matrixCell
}

// fuzzyMatchOptimal is Matcher::fuzzy_match_optimal.
func (m *Matcher) fuzzyMatchOptimal(hASCII, nASCII bool, haystack, needle []rune, start, greedyEnd, end int, indices *[]uint32) (uint16, bool) {
	hSize := 4
	if hASCII {
		hSize = 1
	}
	if !matrixFits(end-start, len(needle), hSize) {
		return m.fuzzyMatchGreedyImpl(hASCII, nASCII, haystack, needle, start, greedyEnd, indices)
	}
	width := end - start + 1 - len(needle)
	mx := &m.slab
	mx.haystack = append(mx.haystack[:0], haystack[start:end]...)
	mx.bonus = resize(mx.bonus, end-start)
	mx.currentRow = resize(mx.currentRow, width)
	mx.rowOffs = resize(mx.rowOffs, len(needle))
	mx.matrixCells = resize(mx.matrixCells, width*len(needle))
	prevClass := m.config.initialCharClass
	if start > 0 {
		prevClass = m.config.class(hASCII, haystack[start-1])
	}
	if !mx.setup(hASCII, indices != nil, needle, prevClass, &m.config, uint32(start)) {
		return 0, false
	}
	matrixLen := mx.populateMatrix(indices != nil, needle)
	lastRowOff := mx.rowOffs[len(needle)-1]
	relativeLastRowOff := int(lastRowOff) + 1 - len(needle)
	// max_by_key: the last of equal maxima.
	matchEnd, best := 0, mx.currentRow[relativeLastRowOff]
	for i, cell := range mx.currentRow[relativeLastRowOff:] {
		if cell.score >= best.score {
			matchEnd, best = i, cell
		}
	}
	if indices != nil {
		mx.reconstructOptimalPath(uint16(matchEnd), indices, matrixLen, uint32(start))
	}
	return best.score, true
}

func nextMCell(pScore, bonus uint16, mCell scoreCell) scoreCell {
	if mCell == unmatched {
		return scoreCell{score: pScore + bonus + scoreMatch, matched: false, consecutiveBonus: uint8(bonus)}
	}
	consecutiveBonus := max(uint16(mCell.consecutiveBonus), bonusConsecutive)
	if bonus >= bonusBoundary && bonus > consecutiveBonus {
		consecutiveBonus = bonus
	}
	scoreMatch_ := mCell.score + max(consecutiveBonus, bonus)
	scoreSkip := pScore + bonus
	if scoreMatch_ > scoreSkip {
		return scoreCell{score: scoreMatch_ + scoreMatch, matched: true, consecutiveBonus: uint8(consecutiveBonus)}
	}
	return scoreCell{score: scoreSkip + scoreMatch, matched: false, consecutiveBonus: uint8(bonus)}
}

func pScore(prevPScore, prevMScore uint16) (uint16, bool) {
	scoreMatch := saturatingSub(prevMScore, penaltyGapStart)
	scoreSkip := saturatingSub(prevPScore, penaltyGapExtension)
	if scoreMatch > scoreSkip {
		return scoreMatch, true
	}
	return scoreSkip, false
}

// setup normalizes the haystack copy, computes each character's bonus, finds
// where each needle character first matches in order, and scores the first
// row. It reports false when the needle does not match.
func (mx *matrix) setup(hASCII, withIndices bool, needle []rune, prevClass charClass, config *Config, start uint32) bool {
	row := 0
	needleChar := needle[0]
	matched := false
	for i, c := range mx.haystack {
		c, class := config.classAndNormalize(hASCII, c)
		mx.haystack[i] = c
		bonus := config.bonusFor(prevClass, class)
		mx.bonus[i] = uint8(bonus)
		prevClass = class
		if c == needleChar {
			if row+1 < len(needle) {
				mx.rowOffs[row] = uint16(i)
				row++
				needleChar = needle[row]
			} else if !matched {
				mx.rowOffs[row] = uint16(i)
				matched = true
			}
		}
	}
	if !matched {
		return false
	}
	var prefixBonus uint16
	if config.preferPrefix {
		if start == 0 {
			prefixBonus = maxPrefixBonus * prefixBonusScale
		} else {
			prefixBonus = saturatingSub(maxPrefixBonus*prefixBonusScale-penaltyGapStart, uint16(min(start-1, 0xffff))*penaltyGapExtension)
		}
	}
	mx.scoreRow(true, withIndices, mx.matrixCells, 0, mx.rowOffs[1], 0, needle[0], needle[1], prefixBonus)
	return true
}

// scoreRow is MatcherDataView::score_row: one needle character's row.
func (mx *matrix) scoreRow(firstRow, withIndices bool, matrixCells []matrixCell, rowOff, nextRowOff, needleIdx uint16, needleChar, nextNeedleChar rune, prefixBonus uint16) {
	nextRowOff--
	relativeRowOff := rowOff - needleIdx
	nextRelativeRowOff := nextRowOff - needleIdx
	var prevPScore, prevMScore uint16
	firstCell := func(c rune, bonus uint8) scoreCell {
		var cell scoreCell
		if c == needleChar {
			cell = scoreCell{score: uint16(bonus)*bonusFirstCharMult + scoreMatch + prefixBonus/prefixBonusScale, matched: false, consecutiveBonus: bonus}
		} else {
			cell = unmatched
		}
		prefixBonus = saturatingSub(prefixBonus, penaltyGapExtension)
		return cell
	}
	// The columns before the next row starts: only the P matrix moves on.
	skipped := int(nextRowOff) - int(rowOff)
	skipped = min(skipped, int(nextRelativeRowOff)-int(relativeRowOff), len(matrixCells))
	for k := 0; k < skipped; k++ {
		col := int(rowOff) + k
		p, pMatched := pScore(prevPScore, prevMScore)
		var mCell scoreCell
		if firstRow {
			mCell = firstCell(mx.haystack[col], mx.bonus[col])
		} else {
			mCell = mx.currentRow[int(relativeRowOff)+k]
		}
		if withIndices {
			matrixCells[k].set(pMatched, mCell.matched)
		}
		prevPScore = p
		prevMScore = mCell.score
	}
	// The rest: each column also scores the next row's M cell.
	cells := matrixCells[nextRelativeRowOff-relativeRowOff:]
	count := min(len(mx.haystack)-int(nextRowOff)-1, len(mx.currentRow)-int(nextRelativeRowOff), len(cells))
	for k := 0; k < count; k++ {
		col := int(nextRowOff) + k
		p, pMatched := pScore(prevPScore, prevMScore)
		var mCell scoreCell
		if firstRow {
			mCell = firstCell(mx.haystack[col], mx.bonus[col])
		} else {
			mCell = mx.currentRow[int(nextRelativeRowOff)+k]
		}
		if mx.haystack[col+1] == nextNeedleChar {
			mx.currentRow[int(nextRelativeRowOff)+k] = nextMCell(p, uint16(mx.bonus[col+1]), mCell)
		} else {
			mx.currentRow[int(nextRelativeRowOff)+k] = unmatched
		}
		if withIndices {
			cells[k].set(pMatched, mCell.matched)
		}
		prevPScore = p
		prevMScore = mCell.score
	}
}

// populateMatrix is MatcherDataView::populate_matrix: the rows after the
// first; it returns the matrix cells used.
func (mx *matrix) populateMatrix(withIndices bool, needle []rune) int {
	matrixCells := mx.matrixCells[len(mx.currentRow):]
	used := len(mx.currentRow)
	needleIdx := 0
	needleChar, rowOff := needle[1], mx.rowOffs[1]
	for next := 1; next < len(needle)-1; next++ {
		nextNeedleChar, nextRowOff := needle[next+1], mx.rowOffs[next+1]
		mx.scoreRow(false, withIndices, matrixCells, rowOff, nextRowOff, uint16(needleIdx)+1, needleChar, nextNeedleChar, 0)
		length := len(mx.currentRow) + needleIdx + 1 - int(rowOff)
		matrixCells = matrixCells[length:]
		used += length
		needleIdx, needleChar, rowOff = next, nextNeedleChar, nextRowOff
	}
	return used
}

// reconstructOptimalPath is MatcherDataView::reconstruct_optimal_path: the
// matched positions, walking the matrix back from the best end.
func (mx *matrix) reconstructOptimalPath(maxScoreEnd uint16, indices *[]uint32, matrixLen int, start uint32) {
	indicesStart := len(*indices)
	*indices = append(*indices, make([]uint32, len(mx.rowOffs))...)
	out := (*indices)[indicesStart:]
	lastRowOff := mx.rowOffs[len(mx.rowOffs)-1]
	out[len(mx.rowOffs)-1] = start + uint32(maxScoreEnd) + uint32(lastRowOff)

	matrixCells := mx.matrixCells[:matrixLen]
	width := len(mx.currentRow)
	type rowView struct {
		idx int
		off uint16
		row []matrixCell
	}
	nextRowIdx := len(mx.rowOffs) - 2
	nextRow := func() (rowView, bool) {
		if nextRowIdx < 0 {
			return rowView{}, false
		}
		i, off := nextRowIdx, mx.rowOffs[nextRowIdx]
		nextRowIdx--
		relativeOff := int(off) - i
		split := len(matrixCells) - (width - relativeOff)
		row := matrixCells[split:]
		matrixCells = matrixCells[:split]
		return rowView{i, off, row}, true
	}
	current, _ := nextRow()
	col := maxScoreEnd
	relativeLastRowOff := int(lastRowOff) + 1 - len(mx.rowOffs)
	matched := mx.currentRow[int(col)+relativeLastRowOff].matched
	col += lastRowOff - current.off - 1
	for {
		if matched {
			out[current.idx] = start + uint32(col) + uint32(current.off)
		}
		nextMatched := current.row[col].get(matched)
		if matched {
			next, ok := nextRow()
			if !ok {
				break
			}
			col += current.off - next.off
			current = next
		}
		col--
		matched = nextMatched
	}
}

// fuzzyMatchGreedyImpl is Matcher::fuzzy_match_greedy_: a linear match that
// may not find the best score.
func (m *Matcher) fuzzyMatchGreedyImpl(hASCII, nASCII bool, haystack, needle []rune, start, end int, indices *[]uint32) (uint16, bool) {
	firstCharEnd := end
	if hASCII && nASCII {
		firstCharEnd = start + 1
	}
	if !hASCII || !nASCII {
		if len(needle) > 1 {
			rest := needle[1:]
			next := 0
			needleChar := rest[next]
			next++
			found := false
			for i, c := range haystack[firstCharEnd:] {
				if m.config.normalizeChar(hASCII, c) == needleChar {
					if next >= len(rest) {
						// Matched: the state the prefilter would produce.
						end = firstCharEnd + i + 1
						found = true
						break
					}
					needleChar = rest[next]
					next++
				}
			}
			if !found {
				return 0, false
			}
		}
	}
	// Minimize the greedy match by matching in reverse.
	next := len(needle) - 1
	needleChar := needle[next]
	for i := end - 1; i >= start; i-- {
		c := m.config.normalizeChar(hASCII, haystack[i])
		if c == needleChar {
			if next == 0 {
				start = i
				break
			}
			next--
			needleChar = needle[next]
		}
	}
	return m.calculateScore(hASCII, nASCII, haystack, needle, start, end, indices), true
}
