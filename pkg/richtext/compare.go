// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package richtext

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.probo.inc/probo/pkg/prosemirror"
)

type (
	// BlockChange tells how a block of the compared content relates to the
	// base content.
	BlockChange string

	// TextChange tells how a run of text relates to the base content.
	TextChange string

	// TextSegment is a run of block text with one change.
	TextSegment struct {
		Change TextChange
		Text   string
	}

	// ComparedBlock is one block of the redline, in document order. Type is
	// the ProseMirror node the text sits in (paragraph, heading, listItem,
	// taskItem, tableCell, tableHeader, blockquote, codeBlock, image, file or
	// horizontalRule). HeadingLevel is set for headings only.
	ComparedBlock struct {
		Change       BlockChange
		Type         string
		HeadingLevel int
		Segments     []TextSegment
	}

	// ContentComparison is the block redline of two ProseMirror documents.
	ContentComparison struct {
		Blocks            []ComparedBlock
		ChangedBlockCount int
	}

	contentBlock struct {
		kind  prosemirror.NodeType
		level int
		text  string
		// key tells apart media blocks that carry the same text.
		key string
	}

	diffOpKind uint8

	diffOp struct {
		kind diffOpKind
		a    int
		b    int
	}

	blockPair struct {
		deleted  int
		inserted int
	}

	tokenClass uint8

	wordCounts map[string]int
)

const (
	BlockChangeUnchanged BlockChange = "UNCHANGED"
	BlockChangeInserted  BlockChange = "INSERTED"
	BlockChangeDeleted   BlockChange = "DELETED"
	BlockChangeChanged   BlockChange = "CHANGED"

	TextChangeEqual    TextChange = "EQUAL"
	TextChangeInserted TextChange = "INSERTED"
	TextChangeDeleted  TextChange = "DELETED"
)

const (
	diffEqual diffOpKind = iota
	diffDelete
	diffInsert
)

const (
	tokenWord tokenClass = iota
	tokenSpace
	tokenSymbol
	tokenIdeograph
)

const (
	// maxBlockEdits bounds the block diff. The trace kept to rebuild the
	// edit script grows with the square of the edit count, so a rewrite
	// past this bound pairs the remaining blocks by position instead.
	maxBlockEdits = 1000

	// maxTextEdits bounds the word diff of one changed block. Past it the
	// block shows its old text deleted and its new text inserted.
	maxTextEdits = 1000

	// maxTextTokens skips the word diff of a very long block pair.
	maxTextTokens = 20_000

	// maxAlignmentCells bounds the table used to pair the deleted and
	// inserted blocks of one change. Larger changes pair by position.
	maxAlignmentCells = 4096

	// minPairSimilarity is the share of words, in thousandths, that a
	// deleted and an inserted block must have in common to show as one
	// changed block rather than a deletion and an insertion.
	minPairSimilarity = 300
)

// CompareContent compares two ProseMirror documents block by block. Blocks
// are equal when their type and text match. A deleted block that pairs with
// a similar inserted block at the same place shows as one changed block,
// with its text compared word by word. Marks are not compared.
func CompareContent(base string, target string) (*ContentComparison, error) {
	baseBlocks, err := contentBlocks(base)
	if err != nil {
		return nil, fmt.Errorf("cannot read base content: %w", err)
	}

	targetBlocks, err := contentBlocks(target)
	if err != nil {
		return nil, fmt.Errorf("cannot read compared content: %w", err)
	}

	return compareBlocks(baseBlocks, targetBlocks), nil
}

func compareBlocks(base []contentBlock, target []contentBlock) *ContentComparison {
	ids := make(map[string]uint32, len(base)+len(target))
	baseIDs := internBlocks(ids, base)
	targetIDs := internBlocks(ids, target)

	ops, ok := diffSequences(baseIDs, targetIDs, maxBlockEdits)
	if !ok {
		ops = replaceMiddle(baseIDs, targetIDs)
	}

	comparison := &ContentComparison{
		Blocks: make([]ComparedBlock, 0, max(len(base), len(target))),
	}

	var deleted, inserted []int

	for _, op := range ops {
		switch op.kind {
		case diffDelete:
			deleted = append(deleted, op.a)
		case diffInsert:
			inserted = append(inserted, op.b)
		case diffEqual:
			comparison.addHunk(base, target, deleted, inserted)
			deleted, inserted = deleted[:0], inserted[:0]

			block := target[op.b]
			comparison.add(BlockChangeUnchanged, block, textSegments(TextChangeEqual, block.text))
		}
	}

	comparison.addHunk(base, target, deleted, inserted)

	return comparison
}

func (c *ContentComparison) add(change BlockChange, block contentBlock, segments []TextSegment) {
	c.Blocks = append(
		c.Blocks,
		ComparedBlock{
			Change:       change,
			Type:         string(block.kind),
			HeadingLevel: block.level,
			Segments:     segments,
		},
	)

	if change != BlockChangeUnchanged {
		c.ChangedBlockCount++
	}
}

// addHunk writes the blocks of one change: the deleted and inserted blocks
// found between two unchanged ones.
func (c *ContentComparison) addHunk(base []contentBlock, target []contentBlock, deleted []int, inserted []int) {
	pairs := pairBlocks(base, target, deleted, inserted)

	d, i := 0, 0

	for _, pair := range pairs {
		for ; d < pair.deleted; d++ {
			block := base[deleted[d]]
			c.add(BlockChangeDeleted, block, textSegments(TextChangeDeleted, block.text))
		}

		for ; i < pair.inserted; i++ {
			block := target[inserted[i]]
			c.add(BlockChangeInserted, block, textSegments(TextChangeInserted, block.text))
		}

		before := base[deleted[pair.deleted]]
		after := target[inserted[pair.inserted]]
		c.add(BlockChangeChanged, after, compareText(before.text, after.text))

		d, i = pair.deleted+1, pair.inserted+1
	}

	for ; d < len(deleted); d++ {
		block := base[deleted[d]]
		c.add(BlockChangeDeleted, block, textSegments(TextChangeDeleted, block.text))
	}

	for ; i < len(inserted); i++ {
		block := target[inserted[i]]
		c.add(BlockChangeInserted, block, textSegments(TextChangeInserted, block.text))
	}
}

func textSegments(change TextChange, text string) []TextSegment {
	if text == "" {
		return []TextSegment{}
	}

	return []TextSegment{{Change: change, Text: text}}
}

func contentBlocks(content string) ([]contentBlock, error) {
	if strings.TrimSpace(content) == "" {
		return nil, nil
	}

	root, err := prosemirror.Parse(content)
	if err != nil {
		return nil, err
	}

	var blocks []contentBlock

	collectBlocks(root, "", &blocks)

	return blocks, nil
}

// collectBlocks flattens the document into the blocks that hold text, in
// document order. A paragraph takes the type of the list item, table cell
// or quote it sits in. Blocks with no visible text are left out.
func collectBlocks(n prosemirror.Node, container prosemirror.NodeType, blocks *[]contentBlock) {
	switch n.Type {
	case prosemirror.NodeParagraph, prosemirror.NodeHeading, prosemirror.NodeCodeBlock:
		text := inlineText(n)
		if strings.TrimSpace(text) == "" {
			return
		}

		block := contentBlock{kind: n.Type, text: text}

		switch {
		case n.Type == prosemirror.NodeHeading:
			block.level = 1
			if attrs, err := n.HeadingAttrs(); err == nil {
				block.level = attrs.Level
			}
		case n.Type == prosemirror.NodeParagraph && container != "":
			block.kind = container
		}

		*blocks = append(*blocks, block)
	case prosemirror.NodeImage:
		block := contentBlock{kind: n.Type}

		if attrs, err := n.ImageAttrs(); err == nil {
			block.key = attrs.Src
			if attrs.FileID != nil {
				block.key = *attrs.FileID
			}

			switch {
			case attrs.Alt != nil && strings.TrimSpace(*attrs.Alt) != "":
				block.text = *attrs.Alt
			case attrs.Title != nil:
				block.text = *attrs.Title
			}
		}

		*blocks = append(*blocks, block)
	case prosemirror.NodeFile:
		block := contentBlock{kind: n.Type}

		if attrs, err := n.FileAttrs(); err == nil {
			block.key = attrs.FileID
			block.text = attrs.FileName
		}

		*blocks = append(*blocks, block)
	case prosemirror.NodeHorizontalRule:
		*blocks = append(*blocks, contentBlock{kind: n.Type})
	case prosemirror.NodeListItem,
		prosemirror.NodeTaskItem,
		prosemirror.NodeTableCell,
		prosemirror.NodeTableHeader,
		prosemirror.NodeBlockquote:
		for _, child := range n.Content {
			collectBlocks(child, n.Type, blocks)
		}
	default:
		for _, child := range n.Content {
			collectBlocks(child, container, blocks)
		}
	}
}

func inlineText(n prosemirror.Node) string {
	var b strings.Builder

	writeInlineText(&b, n)

	return b.String()
}

func writeInlineText(b *strings.Builder, n prosemirror.Node) {
	for _, child := range n.Content {
		switch child.Type {
		case prosemirror.NodeText:
			b.WriteString(child.Text)
		case prosemirror.NodeHardBreak:
			b.WriteByte('\n')
		case prosemirror.NodeMention:
			if attrs, err := child.MentionAttrs(); err == nil && attrs.Label != "" {
				b.WriteByte('@')
				b.WriteString(attrs.Label)
			}
		default:
			writeInlineText(b, child)
		}
	}
}

func internBlocks(ids map[string]uint32, blocks []contentBlock) []uint32 {
	interned := make([]uint32, len(blocks))

	for i, block := range blocks {
		var key strings.Builder

		key.WriteString(string(block.kind))
		key.WriteByte(0)
		key.WriteString(strconv.Itoa(block.level))
		key.WriteByte(0)
		key.WriteString(block.key)
		key.WriteByte(0)
		key.WriteString(block.text)

		interned[i] = intern(ids, key.String())
	}

	return interned
}

func intern(ids map[string]uint32, key string) uint32 {
	id, ok := ids[key]
	if !ok {
		id = uint32(len(ids))
		ids[key] = id
	}

	return id
}

// pairBlocks picks the deleted and inserted blocks of one change that show
// as changed blocks. Small changes keep the pairs that share the most words,
// in order. Larger ones pair blocks at the same position when they are
// similar enough.
func pairBlocks(base []contentBlock, target []contentBlock, deleted []int, inserted []int) []blockPair {
	if len(deleted) == 0 || len(inserted) == 0 {
		return nil
	}

	baseWords := make([]wordCounts, len(deleted))
	for i, index := range deleted {
		baseWords[i] = countWords(base[index].text)
	}

	targetWords := make([]wordCounts, len(inserted))
	for i, index := range inserted {
		targetWords[i] = countWords(target[index].text)
	}

	similarity := func(d int, i int) int {
		return blockSimilarity(base[deleted[d]], target[inserted[i]], baseWords[d], targetWords[i])
	}

	if len(deleted)*len(inserted) > maxAlignmentCells {
		var pairs []blockPair

		for i := range min(len(deleted), len(inserted)) {
			if similarity(i, i) >= minPairSimilarity {
				pairs = append(pairs, blockPair{deleted: i, inserted: i})
			}
		}

		return pairs
	}

	return alignBlocks(len(deleted), len(inserted), similarity)
}

// alignBlocks keeps the ordered set of pairs with the highest total
// similarity. Ties keep the earliest pairs.
func alignBlocks(deleted int, inserted int, similarity func(int, int) int) []blockPair {
	width := inserted + 1
	scores := make([]int, (deleted+1)*width)

	for d := 1; d <= deleted; d++ {
		for i := 1; i <= inserted; i++ {
			best := max(scores[(d-1)*width+i], scores[d*width+i-1])

			if s := similarity(d-1, i-1); s >= minPairSimilarity {
				best = max(best, scores[(d-1)*width+i-1]+s)
			}

			scores[d*width+i] = best
		}
	}

	var pairs []blockPair

	d, i := deleted, inserted
	for d > 0 && i > 0 {
		switch scores[d*width+i] {
		case scores[d*width+i-1]:
			i--
		case scores[(d-1)*width+i]:
			d--
		default:
			pairs = append(pairs, blockPair{deleted: d - 1, inserted: i - 1})
			d--
			i--
		}
	}

	slices.Reverse(pairs)

	return pairs
}

func isMedia(kind prosemirror.NodeType) bool {
	switch kind {
	case prosemirror.NodeImage, prosemirror.NodeFile, prosemirror.NodeHorizontalRule:
		return true
	}

	return false
}

// blockSimilarity returns the share of words two blocks have in common, in
// thousandths.
func blockSimilarity(a contentBlock, b contentBlock, aWords wordCounts, bWords wordCounts) int {
	if (isMedia(a.kind) || isMedia(b.kind)) && a.kind != b.kind {
		return 0
	}

	aTotal, bTotal := 0, 0
	for _, count := range aWords {
		aTotal += count
	}

	for _, count := range bWords {
		bTotal += count
	}

	if aTotal == 0 || bTotal == 0 {
		if a.text != "" && a.text == b.text {
			return 1000
		}

		return 0
	}

	small, large := aWords, bWords
	if len(small) > len(large) {
		small, large = large, small
	}

	common := 0
	for word, count := range small {
		common += min(count, large[word])
	}

	return 2000 * common / (aTotal + bTotal)
}

func countWords(text string) wordCounts {
	counts := wordCounts{}

	for _, token := range tokenize(text) {
		r, _ := utf8.DecodeRuneInString(token)
		if class := classOf(r); class == tokenWord || class == tokenIdeograph {
			counts[strings.ToLower(token)]++
		}
	}

	return counts
}

// compareText compares the text of two blocks word by word. Tokens are
// words and the spaces and punctuation between them.
func compareText(base string, target string) []TextSegment {
	if base == target {
		return textSegments(TextChangeEqual, target)
	}

	baseTokens := tokenize(base)
	targetTokens := tokenize(target)

	if len(baseTokens)+len(targetTokens) > maxTextTokens {
		return replaceText(base, target)
	}

	ids := make(map[string]uint32, len(baseTokens)+len(targetTokens))

	baseIDs := make([]uint32, len(baseTokens))
	for i, token := range baseTokens {
		baseIDs[i] = intern(ids, token)
	}

	targetIDs := make([]uint32, len(targetTokens))
	for i, token := range targetTokens {
		targetIDs[i] = intern(ids, token)
	}

	ops, ok := diffSequences(baseIDs, targetIDs, maxTextEdits)
	if !ok {
		return replaceText(base, target)
	}

	var segments []TextSegment

	for _, op := range ops {
		switch op.kind {
		case diffEqual:
			segments = appendSegment(segments, TextChangeEqual, targetTokens[op.b])
		case diffDelete:
			segments = appendSegment(segments, TextChangeDeleted, baseTokens[op.a])
		case diffInsert:
			segments = appendSegment(segments, TextChangeInserted, targetTokens[op.b])
		}
	}

	return mergeChanges(segments)
}

func replaceText(base string, target string) []TextSegment {
	segments := textSegments(TextChangeDeleted, base)

	return append(segments, textSegments(TextChangeInserted, target)...)
}

func appendSegment(segments []TextSegment, change TextChange, text string) []TextSegment {
	if last := len(segments) - 1; last >= 0 && segments[last].Change == change {
		segments[last].Text += text
		return segments
	}

	return append(segments, TextSegment{Change: change, Text: text})
}

// mergeChanges joins the changes that only whitespace keeps apart, so a
// rewritten sentence reads as one deletion and one insertion. Each run of
// changes then shows its deleted text before its inserted text.
func mergeChanges(segments []TextSegment) []TextSegment {
	merged := make([]TextSegment, 0, len(segments))

	var deleted, inserted strings.Builder

	flush := func() {
		if deleted.Len() > 0 {
			merged = append(merged, TextSegment{Change: TextChangeDeleted, Text: deleted.String()})
			deleted.Reset()
		}

		if inserted.Len() > 0 {
			merged = append(merged, TextSegment{Change: TextChangeInserted, Text: inserted.String()})
			inserted.Reset()
		}
	}

	for i, segment := range segments {
		switch segment.Change {
		case TextChangeDeleted:
			deleted.WriteString(segment.Text)
		case TextChangeInserted:
			inserted.WriteString(segment.Text)
		case TextChangeEqual:
			between := i > 0 && i < len(segments)-1 &&
				segments[i-1].Change != TextChangeEqual &&
				segments[i+1].Change != TextChangeEqual

			if between && strings.TrimSpace(segment.Text) == "" {
				deleted.WriteString(segment.Text)
				inserted.WriteString(segment.Text)

				continue
			}

			flush()

			merged = append(merged, segment)
		}
	}

	flush()

	return merged
}

func classOf(r rune) tokenClass {
	switch {
	case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana):
		return tokenIdeograph
	case unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsMark(r):
		return tokenWord
	case unicode.IsSpace(r):
		return tokenSpace
	}

	return tokenSymbol
}

// tokenize splits text into words, runs of whitespace, and single
// punctuation marks or ideographs. The tokens join back into the text.
func tokenize(text string) []string {
	var tokens []string

	start := 0
	previous := tokenSymbol

	for i, r := range text {
		class := classOf(r)

		if i > start && (class != previous || class == tokenSymbol || class == tokenIdeograph) {
			tokens = append(tokens, text[start:i])
			start = i
		}

		previous = class
	}

	if start < len(text) {
		tokens = append(tokens, text[start:])
	}

	return tokens
}

func commonAffixes(a []uint32, b []uint32) (int, int) {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}

	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}

	return prefix, suffix
}

// diffSequences returns the edit script from a to b, or false when it needs
// more than maxEdits insertions and deletions.
func diffSequences(a []uint32, b []uint32, maxEdits int) ([]diffOp, bool) {
	prefix, suffix := commonAffixes(a, b)

	middle, ok := myers(a[prefix:len(a)-suffix], b[prefix:len(b)-suffix], maxEdits)
	if !ok {
		return nil, false
	}

	ops := make([]diffOp, 0, prefix+len(middle)+suffix)

	for i := range prefix {
		ops = append(ops, diffOp{kind: diffEqual, a: i, b: i})
	}

	for _, op := range middle {
		ops = append(ops, diffOp{kind: op.kind, a: op.a + prefix, b: op.b + prefix})
	}

	for i := range suffix {
		ops = append(ops, diffOp{kind: diffEqual, a: len(a) - suffix + i, b: len(b) - suffix + i})
	}

	return ops, true
}

// replaceMiddle deletes everything between the common prefix and suffix and
// inserts the new middle, for a rewrite too large for the diff.
func replaceMiddle(a []uint32, b []uint32) []diffOp {
	prefix, suffix := commonAffixes(a, b)

	ops := make([]diffOp, 0, len(a)+len(b))

	for i := range prefix {
		ops = append(ops, diffOp{kind: diffEqual, a: i, b: i})
	}

	for i := prefix; i < len(a)-suffix; i++ {
		ops = append(ops, diffOp{kind: diffDelete, a: i})
	}

	for i := prefix; i < len(b)-suffix; i++ {
		ops = append(ops, diffOp{kind: diffInsert, b: i})
	}

	for i := range suffix {
		ops = append(ops, diffOp{kind: diffEqual, a: len(a) - suffix + i, b: len(b) - suffix + i})
	}

	return ops
}

// myers finds the shortest edit script with Myers' algorithm. It keeps the
// diagonals of every step to rebuild the script, so memory grows with the
// square of the edit count; maxEdits bounds it.
func myers(a []uint32, b []uint32, maxEdits int) ([]diffOp, bool) {
	n, m := len(a), len(b)

	switch {
	case n == 0 && m == 0:
		return nil, true
	case n == 0:
		ops := make([]diffOp, m)
		for i := range ops {
			ops[i] = diffOp{kind: diffInsert, b: i}
		}

		return ops, true
	case m == 0:
		ops := make([]diffOp, n)
		for i := range ops {
			ops[i] = diffOp{kind: diffDelete, a: i}
		}

		return ops, true
	}

	limit := min(n+m, maxEdits)
	offset := limit + 1
	frontier := make([]int, 2*limit+3)
	trace := make([][]int32, 0, min(limit+1, 64))

	for d := 0; d <= limit; d++ {
		snapshot := make([]int32, 2*d+3)
		for i := range snapshot {
			snapshot[i] = int32(frontier[offset-d-1+i])
		}

		trace = append(trace, snapshot)

		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && frontier[offset+k-1] < frontier[offset+k+1]) {
				x = frontier[offset+k+1]
			} else {
				x = frontier[offset+k-1] + 1
			}

			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}

			frontier[offset+k] = x

			if x >= n && y >= m {
				return backtrack(trace, n, m), true
			}
		}
	}

	return nil, false
}

func backtrack(trace [][]int32, n int, m int) []diffOp {
	ops := make([]diffOp, 0, n+m)
	x, y := n, m

	for d, snapshot := range slices.Backward(trace) {
		at := func(k int) int {
			return int(snapshot[k+d+1])
		}

		k := x - y

		previousK := k - 1
		if k == -d || (k != d && at(k-1) < at(k+1)) {
			previousK = k + 1
		}

		previousX := at(previousK)
		previousY := previousX - previousK

		for x > previousX && y > previousY {
			x--
			y--

			ops = append(ops, diffOp{kind: diffEqual, a: x, b: y})
		}

		if d > 0 {
			if x == previousX {
				ops = append(ops, diffOp{kind: diffInsert, a: x, b: previousY})
			} else {
				ops = append(ops, diffOp{kind: diffDelete, a: previousX, b: y})
			}
		}

		x, y = previousX, previousY
	}

	slices.Reverse(ops)

	return ops
}
