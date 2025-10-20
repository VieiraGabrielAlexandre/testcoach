package core

import (
	"os"
	"regexp"
	"strconv"
)

// internal/core/coverage.go
func ParseGoCover(path string) float64 {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	// aceita "total: (statements) X%".
	re := regexp.MustCompile(`total:\s+\(statements\)\s+([\d\.]+)%`)
	m := re.FindSubmatch(b)
	if len(m) < 2 {
		return 0
	}
	v, _ := strconv.ParseFloat(string(m[1]), 64)
	return v
}
