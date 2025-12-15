package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// TypeHumanLike types text with human-like characteristics
// - Variable keystroke intervals
// - Occasional typos with corrections
// - Natural rhythm variations
func TypeHumanLike(element *rod.Element, text string, minDelay, maxDelay int) error {
	runes := []rune(text)
	typoChance := 0.05 // 5% chance of typo per character

	for i := 0; i < len(runes); i++ {
		char := runes[i]

		// Occasionally make a typo
		if rand.Float64() < typoChance && i < len(runes)-1 {
			// Type wrong character
			wrongChar := generateTypo(char)
			element.Input(string(wrongChar))

			// Short delay before realizing mistake
			time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)

			// Backspace to delete typo
			element.Input("\b")

			// Slight pause after correction
			time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)
		}

		// Type correct character
		element.Input(string(char))

		// Variable delay between keystrokes
		delay := minDelay + rand.Intn(maxDelay-minDelay)

		// Longer pauses at word boundaries (spaces)
		if char == ' ' {
			delay = delay * 2
		}

		// Occasional longer pauses (thinking time)
		if rand.Float64() < 0.1 {
			delay = delay * 3
		}

		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	return nil
}

// generateTypo returns a character close to the intended character on keyboard
func generateTypo(intended rune) rune {
	// Simplified keyboard layout mapping
	keyboardMap := map[rune][]rune{
		'a': {'s', 'q', 'w', 'z'},
		'b': {'v', 'g', 'h', 'n'},
		'c': {'x', 'd', 'f', 'v'},
		'd': {'s', 'e', 'r', 'f', 'c', 'x'},
		'e': {'w', 'r', 'd', 's'},
		'f': {'d', 'r', 't', 'g', 'v', 'c'},
		'g': {'f', 't', 'y', 'h', 'b', 'v'},
		'h': {'g', 'y', 'u', 'j', 'n', 'b'},
		'i': {'u', 'o', 'k', 'j'},
		'j': {'h', 'u', 'i', 'k', 'm', 'n'},
		'k': {'j', 'i', 'o', 'l', 'm'},
		'l': {'k', 'o', 'p'},
		'm': {'n', 'j', 'k'},
		'n': {'b', 'h', 'j', 'm'},
		'o': {'i', 'p', 'l', 'k'},
		'p': {'o', 'l'},
		'q': {'w', 'a'},
		'r': {'e', 't', 'f', 'd'},
		's': {'a', 'w', 'e', 'd', 'x', 'z'},
		't': {'r', 'y', 'g', 'f'},
		'u': {'y', 'i', 'j', 'h'},
		'v': {'c', 'f', 'g', 'b'},
		'w': {'q', 'e', 's', 'a'},
		'x': {'z', 's', 'd', 'c'},
		'y': {'t', 'u', 'h', 'g'},
		'z': {'a', 's', 'x'},
	}

	// Check if we have nearby keys for this character
	if nearbyKeys, exists := keyboardMap[intended]; exists {
		return nearbyKeys[rand.Intn(len(nearbyKeys))]
	}

	// If no mapping, return the intended character
	return intended
}

// SimulateThinkingPause adds a realistic pause as if user is thinking
func SimulateThinkingPause() {
	// Thinking pauses vary from 500ms to 3 seconds
	duration := 500 + rand.Intn(2500)
	time.Sleep(time.Duration(duration) * time.Millisecond)
}

// TypeWithBursts types in bursts with pauses (like real typing rhythm)
func TypeWithBursts(element *rod.Element, text string) error {
	runes := []rune(text)
	burstSize := 3 + rand.Intn(7) // Type 3-10 characters in a burst

	for i := 0; i < len(runes); i++ {
		element.Input(string(runes[i]))

		// Fast typing within burst
		time.Sleep(time.Duration(30+rand.Intn(70)) * time.Millisecond)

		// After burst, longer pause
		if (i+1)%burstSize == 0 {
			time.Sleep(time.Duration(200+rand.Intn(500)) * time.Millisecond)
			burstSize = 3 + rand.Intn(7) // Vary next burst size
		}
	}

	return nil
}
