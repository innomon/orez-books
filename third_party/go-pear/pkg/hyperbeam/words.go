package hyperbeam

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

// DefaultWordCount is the standard number of words generated for a beam phrase.
const DefaultWordCount = 3

// DefaultWordList is a curated list of easily memorable, non-ambiguous English words.
var DefaultWordList = []string{
	"amber", "anchor", "apple", "archer", "arrow", "atlas", "autumn", "badge",
	"beacon", "berry", "bison", "blaze", "bloom", "breeze", "bridge", "cabin",
	"canyon", "cedar", "cliff", "clover", "comet", "coral", "crane", "creek",
	"crest", "crystal", "delta", "drift", "eagle", "echo", "ember", "falcon",
	"feather", "fern", "finch", "flame", "flint", "forest", "fossil", "fox",
	"frost", "galaxy", "glade", "glacier", "grain", "granite", "grove", "harbor",
	"haven", "hawk", "hazel", "helix", "heron", "horizon", "hound", "island",
	"jasper", "jupiter", "kayak", "kelp", "lark", "laurel", "leaf", "ledge",
	"light", "lotus", "lunar", "maple", "marsh", "meadow", "meteor", "mist",
	"monarch", "moss", "mountain", "nebula", "nest", "nova", "oak", "oasis",
	"ocean", "olive", "onyx", "orbit", "orca", "otter", "owl", "palm",
	"panther", "peak", "pebble", "pine", "planet", "plaza", "polar", "pond",
	"prairie", "pulse", "quarry", "quartz", "quasar", "radiant", "raptor", "raven",
	"reef", "ridge", "river", "robin", "sage", "sail", "salmon", "sand",
	"sapphire", "scale", "shadow", "shell", "shield", "sierra", "silver", "sol",
	"solar", "spark", "spruce", "star", "stone", "storm", "summit", "sun",
	"surge", "talisman", "talon", "timber", "torch", "trail", "tundra", "valley",
	"vapor", "velvet", "vessel", "vortex", "wave", "whisper", "willow", "wind",
	"wolf", "zenith", "zephyr",
}

// GeneratePassphrase generates a random memorable passphrase with count words.
func GeneratePassphrase(count int) (string, error) {
	if count <= 0 {
		count = DefaultWordCount
	}

	totalWords := big.NewInt(int64(len(DefaultWordList)))
	words := make([]string, count)

	for i := 0; i < count; i++ {
		idx, err := rand.Int(rand.Reader, totalWords)
		if err != nil {
			return "", fmt.Errorf("failed to generate random word index: %w", err)
		}
		words[i] = DefaultWordList[idx.Int64()]
	}

	return strings.Join(words, "-"), nil
}

// NormalizePassphrase normalizes a passphrase to lower-case, trimmed, dash-separated tokens.
func NormalizePassphrase(phrase string) string {
	cleaned := strings.ToLower(strings.TrimSpace(phrase))
	// Replace spaces, underscores, dots with hyphens
	f := func(c rune) bool {
		return c == ' ' || c == '_' || c == '.' || c == '-' || c == ','
	}
	parts := strings.FieldsFunc(cleaned, f)
	return strings.Join(parts, "-")
}
