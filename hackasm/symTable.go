package main

const (
	symAddrStart uint16 = 16
	symAddrEnd   uint16 = 16383
)

var initialSymTable = map[string]uint16{
	"R0":     0,
	"R1":     1,
	"R2":     2,
	"R3":     3,
	"R4":     4,
	"R5":     5,
	"R6":     6,
	"R7":     7,
	"R8":     8,
	"R9":     9,
	"R10":    10,
	"R11":    11,
	"R12":    12,
	"R13":    13,
	"R14":    14,
	"R15":    15,
	"SP":     0,
	"LCL":    1,
	"ARG":    2,
	"THIS":   3,
	"THAT":   4,
	"SCREEN": 16384,
	"KBD":    24576,
}

type SymTable struct {
	table   map[string]uint16
	nextVar uint16
}

func NewSymTable() SymTable {
	return SymTable{
		table:   initialSymTable,
		nextVar: symAddrStart,
	}
}

func (t *SymTable) ResolveAddress(sym string) uint16 {
	if addr, ok := t.table[sym]; ok {
		return addr
	}
	if t.nextVar > symAddrEnd {
		panic("too many variables")
	}
	t.table[sym] = t.nextVar
	ret := t.nextVar
	t.nextVar++
	return ret
}
