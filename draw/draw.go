// Package draw helps with elements that an app draws itself.
package draw

import "unicode"

// Shorten cuts text to the longest part that fits with "…" after it. Line breaks and tabs become spaces.
func Shorten(text string, fits func(string) bool) string {
	const most = 500 // far more than any width holds, so that huge values are not measured
	runes := []rune(text)
	cut := len(runes) > most
	runes = runes[:min(len(runes), most)]
	for i, r := range runes {
		if unicode.IsControl(r) {
			runes[i] = ' '
		}
	}
	if !cut && fits(string(runes)) {
		return string(runes)
	}
	low, high := 0, len(runes) // low fits
	for low < high {
		if middle := (low + high + 1) / 2; fits(string(runes[:middle]) + "…") {
			low = middle
		} else {
			high = middle - 1
		}
	}
	return string(runes[:low]) + "…"
}
