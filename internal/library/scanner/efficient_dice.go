package scanner

import (
	"slices"
	"strings"
	"sync"
)

// EfficientDice is Sorensen-Dice implementation that minimizes allocs
type EfficientDice struct {
	caseSensitive bool
	ngramBufferA  []uint64
	ngramBufferB  []uint64
}

var EfficientDicePool = sync.Pool{
	New: func() interface{} {
		return &EfficientDice{
			caseSensitive: false,
			ngramBufferA:  make([]uint64, 0, 64),
			ngramBufferB:  make([]uint64, 0, 64),
		}
	},
}

func GetEfficientDice() *EfficientDice {
	return EfficientDicePool.Get().(*EfficientDice)
}
func PutEfficientDice(d *EfficientDice) {
	d.reset()
	EfficientDicePool.Put(d)
}

// reset clears internal state for reuse
func (d *EfficientDice) reset() {
	d.ngramBufferA = d.ngramBufferA[:0]
	d.ngramBufferB = d.ngramBufferB[:0]
}

// Compare calculates the Sorensen-Dice coefficient between two strings
func (d *EfficientDice) Compare(a, b string) float64 {
	if a == "" && b == "" {
		return 1.0
	}
	if a == "" || b == "" {
		return 0.0
	}

	// normalize case
	if !d.caseSensitive {
		a = strings.ToLower(a)
		b = strings.ToLower(b)
	}

	// bigrams for both strings
	d.ngramBufferA = appendSortedBigrams(d.ngramBufferA[:0], a)
	d.ngramBufferB = appendSortedBigrams(d.ngramBufferB[:0], b)

	if len(d.ngramBufferA) == 0 && len(d.ngramBufferB) == 0 {
		return 1.0
	}
	if len(d.ngramBufferA) == 0 || len(d.ngramBufferB) == 0 {
		return 0.0
	}

	// calculate the size of the multiset intersection by walking both sorted lists
	intersection := 0
	for i, j := 0, 0; i < len(d.ngramBufferA) && j < len(d.ngramBufferB); {
		switch ngramA, ngramB := d.ngramBufferA[i], d.ngramBufferB[j]; {
		case ngramA == ngramB:
			intersection++
			i++
			j++
		case ngramA < ngramB:
			i++
		default:
			j++
		}
	}

	// coefficient
	totalA := len(d.ngramBufferA)
	totalB := len(d.ngramBufferB)

	return float64(2*intersection) / float64(totalA+totalB)
}

// appendSortedBigrams appends the bigrams of s to buffer, encoded as uint64, and sorts them.
// Titles are short, so sorting is much cheaper than counting the bigrams in a map.
func appendSortedBigrams(buffer []uint64, s string) []uint64 {
	var prev rune
	count := 0
	for _, r := range s {
		if count > 0 {
			// first rune in high 32 bits, second in low 32 bits
			buffer = append(buffer, uint64(prev)<<32|uint64(r))
		}
		prev = r
		count++
	}
	// single character strings
	if count == 1 {
		return append(buffer, uint64(prev))
	}
	slices.Sort(buffer)
	return buffer
}

func CompareStrings(a, b string) float64 {
	d := GetEfficientDice()
	defer PutEfficientDice(d)
	return d.Compare(a, b)
}
