package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := _main(os.Args); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func _main(args []string) error {
	if len(args) != 2 {
		return errors.New("Usage: hackasm <file>")
	}

	fileName := args[1]
	file, err := os.Open(fileName)
	if err != nil {
		return errors.New("failed to open file")
	}

	outPath := strings.TrimSuffix(fileName, filepath.Ext(fileName)) + ".hack"
	outFile, err := os.Create(outPath)
	if err != nil {
		return errors.New("failed to open out file")
	}

	return assemble(file, outFile)
}

func assemble(r io.ReadSeeker, w io.Writer) error {
	symTable := NewSymTable()
	if err := Resolve(r, symTable); err != nil {
		return err
	}

	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}

	parser := NewParser(r, symTable)
	writer := bufio.NewWriter(w)

	for {
		inst, err := parser.Next()
		if err == io.EOF {
			break
		} else if err != nil {
			return err
		}
		if inst._type != lInstruction {
			bin := buildBinary(inst)
			fmt.Fprintf(writer, "%016b\n", bin)
		}
	}
	writer.Flush()

	return nil
}

func buildBinary(inst Instruction) uint16 {
	switch inst._type {
	case aInstruction, lInstruction:
		return inst.symbol
	case cInstruction:
		var ret uint16 = 0b111<<13 + compTable[inst.comp]<<6 + destTable[inst.dest]<<3 + jumpTable[inst.jump]
		if strings.Contains(inst.comp, "M") {
			ret += 0b1 << 12
		}
		return ret
	default:
		return 0
	}
}
