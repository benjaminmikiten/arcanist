package tui

import "strings"

var blocks = []rune("▁▂▃▄▅▆▇█")

// Histogram renders counts as one row of block characters, resampled to
// width columns and scaled to the largest count. All-zero renders blank.
func Histogram(counts []int, width int) string {
	if width <= 0 || len(counts) == 0 {
		return ""
	}
	peak := 0
	for _, c := range counts {
		peak = max(peak, c)
	}
	if peak == 0 {
		return strings.Repeat(" ", width)
	}
	var b strings.Builder
	for col := 0; col < width; col++ {
		c := counts[col*len(counts)/width]
		level := int(float64(c)/float64(peak)*float64(len(blocks)-1) + 0.5)
		b.WriteRune(blocks[level])
	}
	return b.String()
}
