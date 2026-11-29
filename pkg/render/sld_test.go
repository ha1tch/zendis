// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package render

import (
	"strings"
	"testing"

	"github.com/ha1tch/zendis/pkg/disasm"
)

// zendis generates a disassembly listing and an SLD mapping each listing line to its address, so a
// sourceless binary debugs in DeZog with labels and source-line stepping (CSpect parity). The SLD
// record format is identical to the one zenas emits.
func TestWriteSLD(t *testing.T) {
	// 8000: CALL 0x8004 ; 8003: RET ; 8004: LD A,1 ; 8006: RET
	code := []byte{0xCD, 0x04, 0x80, 0xC9, 0x3E, 0x01, 0xC9}
	recs := DecodeBuffer(code, 0x8000, disasm.TargetZ80, nil)
	labels := map[uint16]string{0x8000: "start", 0x8004: "setA"}

	var sld, asm strings.Builder
	if err := WriteSLD(&sld, &asm, recs, labels, nil, "prog.asm"); err != nil {
		t.Fatal(err)
	}
	t.Logf("ASM:\n%s\nSLD:\n%s", asm.String(), sld.String())

	// The generated listing has the labels and instructions.
	for _, line := range []string{"start:", "CALL setA", "setA:", "LD A,0x01"} {
		if !strings.Contains(asm.String(), line) {
			t.Errorf("generated listing missing %q:\n%s", line, asm.String())
		}
	}
	// The SLD has the header, device, label and trace records in the shared format.
	for _, line := range []string{
		"|SLD.data.version|1",
		"prog.asm|1||0|-1|-1|Z|pages.size:65536,pages.count:32,slots.count:1,slots.adr:0",
		"|0|32768|L|,start,",
		"|0|32772|L|,setA,",
		"|0|32768|T|",
	} {
		if !strings.Contains(sld.String(), line) {
			t.Errorf("SLD missing %q:\n%s", line, sld.String())
		}
	}
}
