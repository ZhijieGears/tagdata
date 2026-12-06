// Package gs1engine calls the C library of the GS1 Barcode Syntax Engine 1.4.1
// (https://github.com/gs1/gs1-syntax-engine/tree/1.4.1/src/c-lib, Apache License 2.0, text in LICENSE), whose
// sources sit unchanged in this directory, with its embedded AI table of the GS1 Barcode Syntax Dictionary.
package gs1engine

/*
// GS1 Barcode Syntax Engine 1.4.1, https://github.com/gs1/gs1-syntax-engine/tree/1.4.1/src/c-lib
#cgo CFLAGS: -std=gnu99 -O2 -DGS1_LINTER_ERR_STR_EN -I${SRCDIR}/syntax
#include <stdlib.h>
#include "gs1encoders.h"
*/
import "C"

import (
	"strings"
	"unsafe"
)

type Engine struct{ ctx *C.gs1_encoder }

func New() *Engine { return &Engine{ctx: C.gs1_encoder_init_ex(nil, nil)} }

// The GS1 Barcode Syntax Engine 1.4.1 reads raw AI data with "^" for FNC1 (gs1encoders.h gs1_encoder_setDataStr);
// the Digital Link URI starts with stem, or with https://id.gs1.org when stem is empty (gs1_encoder_getDLuri).
func (e *Engine) Read(v, stem string) (bracketed, dl string, ok bool) {
	cs := (*C.char)(nil)
	var set func() C.bool
	switch {
	case strings.HasPrefix(v, "("):
		cs = C.CString(v)
		set = func() C.bool { return C.gs1_encoder_setAIdataStr(e.ctx, cs) }
	case strings.HasPrefix(v, "]"):
		cs = C.CString(v)
		set = func() C.bool { return C.gs1_encoder_setScanData(e.ctx, cs) }
	case strings.HasPrefix(strings.ToLower(v), "http"):
		cs = C.CString(v)
		set = func() C.bool { return C.gs1_encoder_setDataStr(e.ctx, cs) }
	default:
		cs = C.CString("^" + strings.ReplaceAll(v, "\x1d", "^"))
		set = func() C.bool { return C.gs1_encoder_setDataStr(e.ctx, cs) }
	}
	defer C.free(unsafe.Pointer(cs))
	if !set() {
		return "", "", false
	}
	if p := C.gs1_encoder_getAIdataStr(e.ctx); p != nil {
		bracketed = C.GoString(p)
	}
	var cstem *C.char
	if stem != "" {
		cstem = C.CString(stem)
		defer C.free(unsafe.Pointer(cstem))
	}
	if p := C.gs1_encoder_getDLuri(e.ctx, cstem); p != nil {
		dl = C.GoString(p)
	}
	return bracketed, dl, true
}
