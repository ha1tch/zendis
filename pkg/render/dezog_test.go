// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package render

import (
	"strings"
	"testing"

	"github.com/ha1tch/zendis/pkg/disasm"
)

// A dezog list is an EQU block binding every label to its address, which DeZog's revEng parser
// resolves directly (no memory-model bank check), so labels load on a cspect-style remote.
func TestWriteDezogList(t *testing.T) {
	// 8000: CALL 0x8004 ; 8003: RET ; 8004: LD A,1 ; 8006: RET
	code := []byte{0xCD, 0x04, 0x80, 0xC9, 0x3E, 0x01, 0xC9}
	recs := DecodeBuffer(code, 0x8000, disasm.TargetZ80, nil)
	labels := map[uint16]string{0x8000: "start", 0x8004: "setA"}

	var b strings.Builder
	WriteDezogList(&b, recs, labels, nil)
	out := b.String()
	t.Logf("\n%s", out)

	if !strings.Contains(out, "start: EQU 0x8000") {
		t.Errorf("missing EQU for start:\n%s", out)
	}
	if !strings.Contains(out, "setA: EQU 0x8004") {
		t.Errorf("missing EQU for setA:\n%s", out)
	}
	// Ordered by address: start (8000) before setA (8004).
	if strings.Index(out, "start:") > strings.Index(out, "setA:") {
		t.Errorf("labels not in address order:\n%s", out)
	}
}

// Comments on a label's address ride along after its EQU, so WPMEM/ASSERTION/LOGPOINT reach DeZog.
func TestWriteDezogListCarriesComments(t *testing.T) {
	code := []byte{0xC9}
	recs := DecodeBuffer(code, 0x9000, disasm.TargetZ80, nil)
	hints := &disasm.Hints{
		Labels:   map[uint16]string{0x9000: "sentinel"},
		Comments: map[uint16]string{0x9000: "WPMEM"},
	}
	var b strings.Builder
	WriteDezogList(&b, recs, map[uint16]string{}, hints)
	out := b.String()
	t.Logf("\n%s", out)
	if !strings.Contains(out, "sentinel: EQU 0x9000  ; WPMEM") {
		t.Errorf("comment/WPMEM not carried:\n%s", out)
	}
}
