package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	commentPrefix       = "//"
	aInstructionPrefix  = "@"
	lInstructionPrefix  = "("
	lInstructionSuffix  = ")"
	assignmentDelimiter = "="
	jumpDelimiter       = ";"
)

type InstructionType int

const (
	aInstruction InstructionType = iota
	cInstruction
	lInstruction
)

type Instruction struct {
	_type  InstructionType
	symbol uint16
	dest   string
	comp   string
	jump   string
}

type Parser struct {
	scanner  *bufio.Scanner
	symTable SymTable
}

func NewParser(r io.Reader, symTable SymTable) Parser {
	return Parser{
		scanner:  bufio.NewScanner(r),
		symTable: symTable,
	}
}

func (p *Parser) Next() (Instruction, error) {
	for p.scanner.Scan() {
		line := p.scanner.Text()
		line, _, _ = strings.Cut(line, commentPrefix)
		line = strings.TrimSpace(line)
		if len(line) != 0 {
			return p.parseLine(line)
		}
	}
	if err := p.scanner.Err(); err != nil {
		return Instruction{}, err
	}
	return Instruction{}, io.EOF
}

func (p *Parser) parseLine(line string) (Instruction, error) {
	switch {
	case strings.HasPrefix(line, aInstructionPrefix):
		return p.parseAInstruction(line)
	case strings.HasPrefix(line, lInstructionPrefix):
		return p.parseLInstruction(line)
	default:
		return p.parseCInstruction(line)
	}
}

func (p *Parser) parseAInstruction(line string) (Instruction, error) {
	if after, found := strings.CutPrefix(line, aInstructionPrefix); found {
		if c, ok := p.resolveSymbol(after); ok {
			return Instruction{
				_type:  aInstruction,
				symbol: c,
			}, nil
		}
	}
	return Instruction{}, fmt.Errorf("invalid A instruction: %s", line)
}

func (p *Parser) parseLInstruction(line string) (Instruction, error) {
	if after, found := strings.CutPrefix(line, lInstructionPrefix); found {
		if after, found = strings.CutSuffix(after, lInstructionSuffix); found {
			if c, ok := p.resolveSymbol(after); ok {
				return Instruction{
					_type:  lInstruction,
					symbol: c,
				}, nil
			}
		}
	}
	return Instruction{}, fmt.Errorf("invalid L instruction: %s", line)
}

func (p *Parser) parseCInstruction(line string) (Instruction, error) {
	assignment, jump, hasJump := strings.Cut(line, jumpDelimiter)
	if hasJump && len(jump) == 0 {
		return Instruction{}, fmt.Errorf("invalid C instruction: %s", line)
	}
	dest, comp, hasAssignment := strings.Cut(assignment, assignmentDelimiter)
	if hasAssignment && len(dest) == 0 {
		return Instruction{}, fmt.Errorf("invalid C instruction: %s", line)
	} else if !hasAssignment {
		comp = dest
		dest = ""
	}

	if !(isValidDest(dest) && isValidComp(comp) && isValidJump(jump)) {
		return Instruction{}, fmt.Errorf("invalid C instruction: %s", line)
	}

	return Instruction{
		_type: cInstruction,
		dest:  dest,
		comp:  comp,
		jump:  jump,
	}, nil
}

func (p *Parser) resolveSymbol(value string) (uint16, bool) {
	if c, ok := parseConstant(value); ok {
		return c, true
	}
	if ok := validateSymbol(value); !ok {
		return 0, false
	}
	return p.symTable.ResolveAddress(value), true
}

func parseConstant(value string) (uint16, bool) {
	i, err := strconv.ParseUint(value, 10, 15)
	if err != nil {
		return 0, false
	}
	return uint16(i), true
}

func isValidDest(dest string) bool {
	_, ok := destTable[dest]
	return ok
}

func isValidComp(comp string) bool {
	_, ok := compTable[comp]
	return ok
}

func isValidJump(jump string) bool {
	_, ok := jumpTable[jump]
	return ok
}
