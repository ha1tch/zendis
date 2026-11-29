// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package render

import (
	"fmt"
	"io"
	"sort"

	"github.com/ha1tch/zendis/pkg/disasm"
)

// WriteDezogList renders a DeZog reverse-engineering list (the 'revEng' label parser's format): a
// block of EQU definitions binding every label to its address, so DeZog resolves the names, shows
// them in its live disassembly and Call Stack, and lets you set breakpoints by label. This is the
// format for debugging a binary over DZRP (ZenZX's cspect-style remote) when there is no original
// source.
//
// Why EQU lines and not address+bytes lines: DeZog's revEng parser also accepts an address-line
// form (`8000 F3  label:  DI`), but that form runs each address through the remote's memory model
// to resolve a bank, and a cspect-style remote defaults to a banked model at list-load time (before
// the connection reports the real machine). A flat 64K address then fails the bank check, and one
// failing line aborts the whole file -- taking the good labels with it. The EQU form
// (`name: EQU 0xADDR`, read from DeZog's own source: regexEqu with evalExpression) binds the number
// directly, with no bank resolution, so it loads cleanly on every remote and memory model. DeZog
// draws the disassembly itself from the bytes it reads live, so the listing adds nothing the EQU
// labels don't; the labels were the missing piece.
//
// labelFor maps an address to its label (the disassembler's auto-labels or an imported symbol
// file); hints may carry extra labels and per-address comments. Both may be nil. Comments on an
// address are emitted after the EQU for that address, so WPMEM/ASSERTION/LOGPOINT directives in a
// hints comment reach DeZog.
func WriteDezogList(w io.Writer, records []Record, labelFor map[uint16]string, hints *disasm.Hints) {
	if hints == nil {
		hints = &disasm.Hints{}
	}
	syms := CollectSymbols(labelFor, hints)
	if len(syms) == 0 {
		return
	}
	names := make([]string, 0, len(syms))
	for n := range syms {
		names = append(names, n)
	}
	// Address order, so the file reads like a memory map; ties broken by name for a stable output.
	sort.Slice(names, func(i, j int) bool {
		if syms[names[i]] != syms[names[j]] {
			return syms[names[i]] < syms[names[j]]
		}
		return names[i] < names[j]
	})
	for _, n := range names {
		addr := syms[n]
		fmt.Fprintf(w, "%s: EQU 0x%04X", n, addr)
		if c, ok := hints.Comments[addr]; ok {
			fmt.Fprintf(w, "  ; %s", c)
		}
		fmt.Fprintln(w)
	}
}
