package main

import (
	"fmt"
	"os"
	"time"

	"github.com/mattn/go-isatty"
)

func liveBubble(r liveRenderer, t typing, delay time.Duration) {
	fmt.Print(r.start(t))
	for !t.done() {
		time.Sleep(delay)
		t = t.next()
		fmt.Print(r.step(t))
	}
}

func isTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd())
}

func runCLI(fetch func() (string, error), live, plain bool) error {
	fact, err := fetch()
	if err != nil {
		return fmt.Errorf("could not fetch a fact: %w", err)
	}
	switch {
	case plain || !isTerminal(os.Stdout):
		fmt.Println(fact)
	case live:
		liveBubble(cliLive{}, newTyping(greeting, fact), typeDelay)
	default:
		fmt.Println(bubble(greeting, fact))
	}
	return nil
}
