package scanner

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// referenceDice is the textbook definition: twice the bigrams in common over the bigrams in total.
func referenceDice(a, b string) float64 {
	count := func(s string) (map[string]int, int) {
		runes := []rune(strings.ToLower(s))
		if len(runes) == 1 {
			return map[string]int{string(runes): 1}, 1
		}
		counts := make(map[string]int)
		for i := 0; i+1 < len(runes); i++ {
			counts[string(runes[i:i+2])]++
		}
		return counts, max(len(runes)-1, 0)
	}
	countsA, totalA := count(a)
	countsB, totalB := count(b)
	if totalA == 0 && totalB == 0 {
		return 1
	}
	common := 0
	for bigram, n := range countsA {
		common += min(n, countsB[bigram])
	}
	return float64(2*common) / float64(totalA+totalB)
}

func TestEfficientDiceMatchesDefinition(t *testing.T) {
	require.InDelta(t, 0.25, CompareStrings("night", "nacht"), 1e-9)
	require.Equal(t, 1.0, CompareStrings("", ""))
	require.Equal(t, 0.0, CompareStrings("a", ""))
	require.Equal(t, 1.0, CompareStrings("A", "a"))

	// A small alphabet, so that bigrams repeat and overlap
	alphabet := []rune("abAB é進撃")
	rng := rand.New(rand.NewPCG(1, 2))
	random := func() string {
		runes := make([]rune, rng.IntN(20))
		for i := range runes {
			runes[i] = alphabet[rng.IntN(len(alphabet))]
		}
		return string(runes)
	}
	for range 5000 {
		a, b := random(), random()
		require.Equal(t, referenceDice(a, b), CompareStrings(a, b), "%q and %q", a, b)
	}
}
