package main

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
)

var symbolPattern = regexp.MustCompile(`^[a-zA-Z_.$:][a-zA-Z0-9_.$:]*$`)

func Resolve(r io.Reader, symTable SymTable) error {
	scanner := bufio.NewScanner(r)

	var i uint16 = 0
	for scanner.Scan() {
		line := scanner.Text()
		line, _, _ = strings.Cut(line, commentPrefix)
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		symbol, ok := parseLInstruction(line)
		if !ok {
			i++
			continue
		}
		if ok = validateSymbol(symbol); !ok {
			return fmt.Errorf("invalid L instruction: %s", line)
		}
		symTable.table[symbol] = i
	}

	return scanner.Err()
}

func parseLInstruction(symbol string) (string, bool) {
	symbol, found := strings.CutPrefix(symbol, "(")
	if !found {
		return "", false
	}
	symbol, found = strings.CutSuffix(symbol, ")")
	if !found {
		return "", false
	}
	return symbol, true
}

func validateSymbol(symbol string) bool {
	return symbolPattern.MatchString(symbol)
}
