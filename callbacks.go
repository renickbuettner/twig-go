package twig

/*
#include <stdlib.h>
#include "twig.h"

extern int goTwigCall(uintptr_t handle, char *args, char **out, char **err);
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"runtime/cgo"
	"unsafe"
)

// Func implements a custom filter, function or test. For a filter, args[0] is the filtered
// value, followed by the declared parameters (a variadic parameter is flattened into the rest).
// With NeedsContext the template context (map[string]any) comes first. Arguments are decoded
// from JSON: numbers are float64, maps are map[string]any, lists are []any, null is nil. The result is encoded as JSON; a Twig test must return bool.
//
// The Func runs while the engine is rendering: do not call Engine methods that register or
// close from inside it, and avoid rendering with the same Engine (it may deadlock).
type Func func(args []any) (any, error)

// Param declares one parameter of a callable.
type Param struct {
	Name string
	// Optional parameters may be omitted in the template and then receive Default.
	Optional bool
	Default  any
}

// Spec describes a custom callable.
type Spec struct {
	// Params in declaration order. For a filter the first one is the filtered value.
	Params []Param
	// Variadic makes the last param collect all remaining (positional and named) arguments.
	Variadic bool
	// NeedsContext passes the template context as the first argument.
	NeedsContext bool
	// Safe lists escaping strategies for which the result needs no escaping (e.g. "html").
	Safe []string
}

type callableKind C.int

const (
	kindFilter   callableKind = 0
	kindFunction callableKind = 1
	kindTest     callableKind = 2
)

//export goTwigCall
func goTwigCall(h C.uintptr_t, args *C.char, out **C.char, errp **C.char) (rc C.int) {
	fail := func(msg string) C.int {
		cs := C.CString(msg)
		defer C.free(unsafe.Pointer(cs))
		*errp = C.twig_string_dup(cs)
		return 1
	}
	// A Go panic must not unwind through Rust frames.
	defer func() {
		if r := recover(); r != nil {
			rc = fail(fmt.Sprintf("panic in Go callback: %v", r))
		}
	}()

	fn := cgo.Handle(h).Value().(Func)
	var in []any
	if err := json.Unmarshal([]byte(C.GoString(args)), &in); err != nil {
		return fail("decode arguments: " + err.Error())
	}
	res, err := fn(in)
	if err != nil {
		return fail(err.Error())
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return fail("encode result: " + err.Error())
	}
	cs := C.CString(string(raw))
	defer C.free(unsafe.Pointer(cs))
	*out = C.twig_string_dup(cs)
	return 0
}

type wireParam struct {
	Name     string `json:"name"`
	Optional bool   `json:"optional,omitempty"`
	Default  any    `json:"default"`
}

func (e *Engine) register(kind callableKind, name string, spec Spec, fn Func) error {
	if fn == nil {
		return &Error{Kind: "api", Message: "callback is nil", RawMessage: "callback is nil"}
	}
	params := make([]wireParam, len(spec.Params))
	for i, p := range spec.Params {
		params[i] = wireParam{p.Name, p.Optional, p.Default}
	}
	raw, err := json.Marshal(map[string]any{
		"params":        params,
		"variadic":      spec.Variadic,
		"needs_context": spec.NeedsContext,
		"safe":          spec.Safe,
	})
	if err != nil {
		return fmt.Errorf("twig: encode spec: %w", err)
	}
	cn, cs := C.CString(name), C.CString(string(raw))
	defer C.free(unsafe.Pointer(cn))
	defer C.free(unsafe.Pointer(cs))

	e.mu.Lock() // registration mutates the environment: no concurrent renders
	defer e.mu.Unlock()
	if e.p == nil {
		return errClosed
	}
	h := cgo.NewHandle(fn)
	var cerr *C.char
	if C.twig_engine_register(e.p, C.int(kind), cn, cs, C.twig_callback_fn(C.goTwigCall), C.uintptr_t(h), &cerr) != 0 {
		h.Delete()
		return takeError(cerr)
	}
	e.handles = append(e.handles, h)
	return nil
}

// AddFilter registers a custom filter, usable as `{{ value|name(args) }}`.
func (e *Engine) AddFilter(name string, spec Spec, fn Func) error {
	return e.register(kindFilter, name, spec, fn)
}

// AddFunction registers a custom function, usable as `{{ name(args) }}`.
func (e *Engine) AddFunction(name string, spec Spec, fn Func) error {
	return e.register(kindFunction, name, spec, fn)
}

// AddTest registers a custom test, usable as `{% if value is name %}`. fn must return a bool.
func (e *Engine) AddTest(name string, spec Spec, fn Func) error {
	return e.register(kindTest, name, spec, fn)
}
