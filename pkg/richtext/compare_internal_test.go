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
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/prosemirror"
)

var comparisonWords = []string{"access", "review", "quarterly", "logs", "kept", "year", "backup", "tested"}

func randomSequence(rng *rand.Rand, length int, alphabet int) []uint32 {
	sequence := make([]uint32, length)
	for i := range sequence {
		sequence[i] = uint32(rng.IntN(alphabet))
	}

	return sequence
}

func lcsLength(a []uint32, b []uint32) int {
	previous := make([]int, len(b)+1)
	current := make([]int, len(b)+1)

	for i := range a {
		for j := range b {
			if a[i] == b[j] {
				current[j+1] = previous[j] + 1
			} else {
				current[j+1] = max(previous[j+1], current[j])
			}
		}

		previous, current = current, previous
	}

	return previous[len(b)]
}

func randomSentence(rng *rand.Rand) string {
	words := make([]string, 1+rng.IntN(6))
	for i := range words {
		words[i] = comparisonWords[rng.IntN(len(comparisonWords))]
	}

	return strings.Join(words, " ") + "."
}

func randomBlock(rng *rand.Rand) contentBlock {
	if rng.IntN(4) == 0 {
		return contentBlock{kind: prosemirror.NodeHeading, level: 1 + rng.IntN(3), text: randomSentence(rng)}
	}

	return contentBlock{kind: prosemirror.NodeParagraph, text: randomSentence(rng)}
}

func mutateBlocks(rng *rand.Rand, blocks []contentBlock) []contentBlock {
	mutated := slices.Clone(blocks)

	for range rng.IntN(5) {
		switch operation := rng.IntN(4); {
		case operation == 0 && len(mutated) > 0:
			i := rng.IntN(len(mutated))
			mutated = slices.Delete(mutated, i, i+1)
		case operation == 1 && len(mutated) > 0:
			i := rng.IntN(len(mutated))
			mutated[i].text = strings.Replace(
				mutated[i].text,
				comparisonWords[rng.IntN(len(comparisonWords))],
				comparisonWords[rng.IntN(len(comparisonWords))],
				1,
			)
		case operation == 2 && len(mutated) > 0:
			i := rng.IntN(len(mutated))
			mutated[i].kind = prosemirror.NodeListItem
			mutated[i].level = 0
		default:
			mutated = slices.Insert(mutated, rng.IntN(len(mutated)+1), randomBlock(rng))
		}
	}

	return mutated
}

func blockTexts(blocks []contentBlock) []string {
	texts := make([]string, len(blocks))
	for i, block := range blocks {
		texts[i] = block.text
	}

	return texts
}

func TestDiffSequences_ShortestScript(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewPCG(1, 2))

	for range 500 {
		a := randomSequence(rng, rng.IntN(40), 4)
		b := randomSequence(rng, rng.IntN(40), 4)

		ops, ok := diffSequences(a, b, len(a)+len(b))
		require.True(t, ok)

		x, y, edits := 0, 0, 0

		for _, op := range ops {
			switch op.kind {
			case diffEqual:
				require.Equal(t, x, op.a)
				require.Equal(t, y, op.b)
				require.Equal(t, a[x], b[y])

				x++
				y++
			case diffDelete:
				require.Equal(t, x, op.a)

				x++
				edits++
			case diffInsert:
				require.Equal(t, y, op.b)

				y++
				edits++
			}
		}

		assert.Equal(t, len(a), x)
		assert.Equal(t, len(b), y)
		assert.Equal(t, len(a)+len(b)-2*lcsLength(a, b), edits)
	}
}

func TestDiffSequences_EditBound(t *testing.T) {
	t.Parallel()

	a := []uint32{1, 2, 3, 9}
	b := []uint32{4, 5, 6, 9}

	_, ok := diffSequences(a, b, 5)
	assert.False(t, ok)

	ops, ok := diffSequences(a, b, 6)
	require.True(t, ok)
	assert.Len(t, ops, 7)
}

func TestCompareBlocks_RebuildsBothVersions(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewPCG(3, 4))

	for range 300 {
		base := make([]contentBlock, rng.IntN(12))
		for i := range base {
			base[i] = randomBlock(rng)
		}

		target := mutateBlocks(rng, base)

		comparison := compareBlocks(base, target)

		var (
			gotBase   []string
			gotTarget []string
			changed   int
		)

		for _, block := range comparison.Blocks {
			var before, after strings.Builder

			for _, segment := range block.Segments {
				switch segment.Change {
				case TextChangeEqual:
					before.WriteString(segment.Text)
					after.WriteString(segment.Text)
				case TextChangeDeleted:
					before.WriteString(segment.Text)
				case TextChangeInserted:
					after.WriteString(segment.Text)
				}
			}

			if block.Change != BlockChangeInserted {
				gotBase = append(gotBase, before.String())
			}

			if block.Change != BlockChangeDeleted {
				gotTarget = append(gotTarget, after.String())
			}

			if block.Change != BlockChangeUnchanged {
				changed++
			}
		}

		assert.Equal(t, blockTexts(base), append([]string{}, gotBase...))
		assert.Equal(t, blockTexts(target), append([]string{}, gotTarget...))
		assert.Equal(t, changed, comparison.ChangedBlockCount)
		assert.Equal(t, comparison, compareBlocks(base, target))
	}
}

func TestTokenize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "words, spaces and punctuation",
			text: "Access, reviewed  quarterly.",
			want: []string{"Access", ",", " ", "reviewed", "  ", "quarterly", "."},
		},
		{
			name: "numbers and accents stay in words",
			text: "Clé 2026-v2",
			want: []string{"Clé", " ", "2026", "-", "v2"},
		},
		{
			name: "ideographs are single tokens",
			text: "安全策略",
			want: []string{"安", "全", "策", "略"},
		},
		{
			name: "empty text",
			text: "",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				tokens := tokenize(tt.text)

				assert.Equal(t, tt.want, tokens)
				assert.Equal(t, tt.text, strings.Join(tokens, ""))
			},
		)
	}
}
