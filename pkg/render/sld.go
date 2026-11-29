// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package render

import (
	"fmt"
	"io"
	"sort"

	"github.com/ha1tch/zendis/pkg/disasm"
)

// WriteSLD writes an sjasmplus SLD (Source Level Debug) file for a disassembled binary, giving
// DeZog the same labels and source-line debugging it gets from a real SLD -- symbol parity with
// CSpect, for a binary that has no original source. The SLD record format is identical to the one
// an assembler (zenas) emits; the difference is only where the records come from.
//
// Because a disassembly has no original source, WriteSLD also writes a companion listing to asmW:
// one disassembled instruction per line, with labels. That listing IS the "source" DeZog opens and
// steps through; each SLD T record maps a listing line to the instruction's address, and each L
// record gives a label its address and listing line. asmFile is the listing's file name, which the
// SLD references and DeZog resolves against its srcDirs.
//
// The file targets a flat 64K address space (NOSLOT64K): one slot, 32 pages of 2K, matching
// sjasmplus's own output so DeZog recognises the all-RAM memory model.
//
// SLD record layout (eight pipe-delimited fields): source-file | src-line | def-file | def-line |
// page | value | type | data.
func WriteSLD(sldW, asmW io.Writer, records []Record, labelFor map[uint16]string, hints *disasm.Hints, asmFile string) error {
	if hints == nil {
		hints = &disasm.Hints{}
	}

	// First pass: write the disassembly listing and record each instruction's (line, address). A
	// label on a line is written above the instruction it names, as in an ordinary listing, and
	// occupies its own line -- so the line counter advances for it too.
	type trace struct {
		line int
		addr uint16
	}
	var traces []trace
	lineOf := make(map[uint16]int) // address -> listing line, for L records
	line := 0
	emit := func(s string) error {
		line++
		_, err := fmt.Fprintln(asmW, s)
		return err
	}
	emitLabel := func(addr uint16) error {
		if name, ok := labelFor[addr]; ok && name != "" {
			if err := emit(name + ":"); err != nil {
				return err
			}
			lineOf[addr] = line // the label's own line
		}
		return nil
	}
	for _, rec := range records {
		if rec.Instr != nil {
			in := rec.Instr
			if err := emitLabel(in.Address); err != nil {
				return err
			}
			text := "        " + resolvedText(in, labelFor)
			if c, ok := hints.Comments[in.Address]; ok {
				text += "  ; " + c
			}
			if err := emit(text); err != nil {
				return err
			}
			traces = append(traces, trace{line, in.Address})
			if _, ok := lineOf[in.Address]; !ok {
				lineOf[in.Address] = line
			}
			continue
		}
		// Data record: one listing line per data row; a trace maps the first row's line to the
		// range's start so a breakpoint can land there, matching how an assembler lists data.
		if rec.Truncated {
			if err := emitLabel(rec.Address); err != nil {
				return err
			}
			if err := emit(fmt.Sprintf("        DB %s", hexList(rec.Bytes))); err != nil {
				return err
			}
			traces = append(traces, trace{line, rec.Address})
			if _, ok := lineOf[rec.Address]; !ok {
				lineOf[rec.Address] = line
			}
			continue
		}
		for _, row := range DataRows(rec, DialectZenas, true, nil) {
			if err := emitLabel(row.Address); err != nil {
				return err
			}
			if err := emit("        " + row.Text); err != nil {
				return err
			}
			traces = append(traces, trace{line, row.Address})
			if _, ok := lineOf[row.Address]; !ok {
				lineOf[row.Address] = line
			}
		}
	}

	// Second pass: the SLD itself, in the same record format zenas emits.
	p := func(format string, args ...any) error {
		_, err := fmt.Fprintf(sldW, format, args...)
		return err
	}
	if err := p("|SLD.data.version|1\n"); err != nil {
		return err
	}
	if err := p("||K|KEYWORDS|WPMEM,LOGPOINT,ASSERTION\n"); err != nil {
		return err
	}
	if err := p("%s|1||0|-1|-1|Z|pages.size:65536,pages.count:32,slots.count:1,slots.adr:0\n", asmFile); err != nil {
		return err
	}
	// L records, address-sorted, page 0, with the label's listing line.
	syms := CollectSymbols(labelFor, hints)
	names := make([]string, 0, len(syms))
	for n := range syms {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if syms[names[i]] != syms[names[j]] {
			return syms[names[i]] < syms[names[j]]
		}
		return names[i] < names[j]
	})
	for _, n := range names {
		addr := syms[n]
		if err := p("%s|%d||0|0|%d|L|,%s,\n", asmFile, lineOf[addr], addr, n); err != nil {
			return err
		}
	}
	// T records: one per listing instruction line, mapping it to its address.
	for _, t := range traces {
		if err := p("%s|%d||0|0|%d|T|\n", asmFile, t.line, t.addr); err != nil {
			return err
		}
	}
	return nil
}
