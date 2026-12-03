// Package realism is the honeytoken realism level shared by every token type.
package realism

import (
	"fmt"
	"strings"
)

// Level is the honeytoken realism level.
type Level int

const (
	// Low: obviously fake, uses publicly known example values.
	Low Level = iota
	// Medium: correctly formatted random values, no surrounding context.
	Medium
	// High: correctly formatted, unique per run, with config, shell history
	// and file timestamps spread over the past (wear and tear).
	High
)

func (l Level) String() string {
	switch l {
	case Low:
		return "low"
	case Medium:
		return "medium"
	case High:
		return "high"
	}
	return fmt.Sprintf("Level(%d)", int(l))
}

// Parse converts "low", "medium" or "high" to a Level.
func Parse(s string) (Level, error) {
	switch strings.ToLower(s) {
	case "low":
		return Low, nil
	case "medium":
		return Medium, nil
	case "high":
		return High, nil
	}
	return 0, fmt.Errorf("unknown honeytoken level %q", s)
}
