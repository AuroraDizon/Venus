#!/usr/bin/env python3
"""Makes parts_windows_amd64.S: the speech engine's functions, to be found when Venus starts
instead of by Windows, so that Venus.exe can carry the engine inside itself.

    python3 tools/stubs.py path/to/sherpa-onnx-go-windows/sherpa_onnx.go
"""
import re, sys
# (the Callback names are types, not functions)
n = sorted(x for x in set(re.findall(r"C\.(SherpaO\w+)\(", open(sys.argv[1]).read())) if not x.endswith(("Callback", "CallbackWithArg")))
o = ["//go:build !fake", "", "// Made by tools/stubs.py. Each function jumps to where partsFind found it.", ".data", ".balign 8", ".globl venus_parts", "venus_parts:"]
o += [f"\t.quad 1f, __imp_{x}\n.section .rdata,\"dr\"\n1:\t.asciz \"{x}\"\n.data" for x in n] + ["\t.quad 0, 0"]
o += [f".globl __imp_{x}\n__imp_{x}:\t.quad 0" for x in n] + [".text"]
o += [f".globl {x}\n.def {x}; .scl 2; .type 32; .endef\n{x}:\tjmp *__imp_{x}(%rip)" for x in n]
open("parts_windows_amd64.S", "w").write("\n".join(o) + "\n"); print(len(n), "functions")
