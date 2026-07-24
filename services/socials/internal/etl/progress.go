package etl

import (
	"fmt"
	"strings"
	"time"
)

// progress renders a single-line CLI progress bar with a running average time
// per item and an ETA. Suited to slow loops (CPU inference ~15-20s per item).
type progress struct {
	label string
	total int
	start time.Time
}

func newProgress(label string, total int) *progress {
	return &progress{label: label, total: total, start: time.Now()}
}

// update redraws the bar after `done` items have completed.
func (p *progress) totalProgressed() int {
	return p.total
}

func (p *progress) update(done int) {
	if p.total == 0 {
		return
	}
	elapsed := time.Since(p.start)
	avg := elapsed / time.Duration(max(done, 1))
	eta := time.Duration(p.total-done) * avg

	const width = 30
	filled := done * width / p.total
	bar := strings.Repeat("=", filled) + strings.Repeat(" ", width-filled)

	fmt.Printf("\r%s [%s] %d/%d %3d%%  avg %s  eta %s   ",
		p.label, bar, done, p.total, done*100/p.total,
		avg.Round(time.Second/10), eta.Round(time.Second))
}

// finish terminates the progress line so later output starts on a fresh row.
func (p *progress) finish() {
	if p.total == 0 {
		return
	}
	fmt.Println()
}
