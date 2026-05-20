package main

import (
	"fmt"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	colorReset = "\033[0m"
	colorCyan  = "\033[36m"
	colorBold  = "\033[1m"
	colorDim   = "\033[2m"
	clearLine  = "\r\033[K"
)

type Spinner struct {
	message string
	done    chan struct{}
	once    sync.Once
}

func NewSpinner(message string) *Spinner {
	return &Spinner{
		message: message,
		done:    make(chan struct{}),
	}
}

func (s *Spinner) Start() {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

	go func() {
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()

		i := 0
		for {
			select {
			case <-s.done:
				fmt.Print(clearLine)
				return
			case <-ticker.C:
				frame := frames[i%len(frames)]
				fmt.Printf("%s%s%s %s...", clearLine, colorCyan, frame, s.message)
				i++
			}
		}
	}()
}

func (s *Spinner) Stop() {
	s.once.Do(func() {
		close(s.done)
		time.Sleep(90 * time.Millisecond)
		fmt.Print(clearLine)
	})
}

func typewrite(text string, delay time.Duration) {
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		if r == utf8.RuneError && size == 0 {
			return
		}

		fmt.Print(string(r))
		text = text[size:]
		time.Sleep(delay)
	}
}
