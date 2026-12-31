package utils

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// Progress renders a thread-safe single-line progress bar for batch work.
type Progress struct {
	out                             io.Writer
	total, current, success, failed int
	started                         time.Time
	mu                              sync.Mutex
}

func NewProgress(total int, out io.Writer) *Progress {
	return &Progress{out: out, total: total, started: time.Now()}
}

// Start renders the initial zero-progress state.
func (p *Progress) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.total > 0 {
		p.render("")
	}
}

// ClearLine removes the current progress line before writing command output.
func (p *Progress) ClearLine() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.total > 0 {
		fmt.Fprint(p.out, "\r\033[2K")
	}
}

func (p *Progress) Update(label string, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.total <= 0 {
		return
	}
	p.current++
	if err == nil {
		p.success++
	} else {
		p.failed++
	}
	p.render(label)
}

func (p *Progress) render(label string) {
	const width = 30
	completed := p.current * width / p.total
	bar := strings.Repeat("#", completed) + strings.Repeat("-", width-completed)
	elapsed := time.Since(p.started).Round(time.Second)
	fmt.Fprintf(p.out, "\r[%s] %d/%d | ok:%d failed:%d | %s | %s", bar, p.current, p.total, p.success, p.failed, elapsed, label)
}

func (p *Progress) Finish() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.total > 0 {
		fmt.Fprintln(p.out)
	}
}
