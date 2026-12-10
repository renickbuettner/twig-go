// Package twig renders Twig templates from Go. The engine is twig-rs (Rust), linked
// statically through cgo; no PHP and no shared library are needed at run time.
//
// # Setup
//
// The static library is not part of the Go module. If the build fails with
// "cannot find -ltwig_ffi", download it once for your version and platform:
//
//	eval "$(go run github.com/renickbuettner/twig-go/cmd/twig-fetch@<version>)"
//
// This installs libtwig_ffi.a into the user cache and exports CGO_LDFLAGS for the current shell
// (set it in your CI and Dockerfile too). See the README for details.
package twig

//go:generate go run ./cmd/twig-fetch

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <stdlib.h>
#include "twig.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"runtime/cgo"
	"sync"
	"unsafe"
)

// Options configures an Engine. The zero value gives an empty in-memory engine with HTML
// autoescaping.
type Options struct {
	// TemplatesDir loads templates from a directory. Mutually exclusive with Templates.
	TemplatesDir string
	// Templates are in-memory templates (name -> source); more can be added with SetTemplate.
	Templates map[string]string
	// Autoescape is "html" (default), "js", "css", "url", "html_attr", "name" or "off".
	Autoescape string
	// Debug enables debug features such as dump().
	Debug bool
	// StrictVariables turns undefined variables into errors.
	StrictVariables bool
	// AutoReload re-parses templates when the loader reports a change.
	AutoReload bool
	// RelativeTemplateNames resolves "./x" and "../x" against the requesting template.
	RelativeTemplateNames bool
}

// Error is a Twig failure: syntax, runtime, loader or security error, or a misuse of this API.
type Error struct {
	// Kind is "syntax", "runtime", "loader", "security", "unsupported", "api" or "panic".
	Kind string
	// Message is the full Twig message, e.g. `Unknown "x" filter in "a.twig" at line 3.`
	Message string
	// RawMessage is the message without template name and position.
	RawMessage string
	// TemplateName, Line and Column locate the failure (zero values when unknown).
	TemplateName string
	Line, Column int
	// MissingTemplate is set for loader errors about an unknown template.
	MissingTemplate string
}

func (e *Error) Error() string { return e.Message }

type wireError struct {
	Kind            string  `json:"kind"`
	Message         string  `json:"message"`
	RawMessage      string  `json:"raw_message"`
	TemplateName    *string `json:"template_name"`
	Line            *int    `json:"line"`
	Column          *int    `json:"column"`
	MissingTemplate *string `json:"missing_template"`
}

func takeError(p *C.char) error {
	if p == nil {
		return errors.New("twig: unknown error")
	}
	defer C.twig_string_free(p)
	var w wireError
	if err := json.Unmarshal([]byte(C.GoString(p)), &w); err != nil {
		return fmt.Errorf("twig: %s", C.GoString(p))
	}
	e := &Error{Kind: w.Kind, Message: w.Message, RawMessage: w.RawMessage}
	if w.TemplateName != nil {
		e.TemplateName = *w.TemplateName
	}
	if w.Line != nil {
		e.Line = *w.Line
	}
	if w.Column != nil {
		e.Column = *w.Column
	}
	if w.MissingTemplate != nil {
		e.MissingTemplate = *w.MissingTemplate
	}
	return e
}

// Engine is a Twig environment. It is safe for concurrent use.
type Engine struct {
	mu sync.RWMutex
	p  *C.TwigEngine
	// handles keep registered Go callbacks alive until Close.
	handles []cgo.Handle
}

// New creates an Engine. Call Close when done (a finalizer is a safety net, not a plan).
func New(opts Options) (*Engine, error) {
	if opts.TemplatesDir != "" && len(opts.Templates) > 0 {
		return nil, &Error{Kind: "api", Message: "TemplatesDir and Templates are mutually exclusive", RawMessage: "TemplatesDir and Templates are mutually exclusive"}
	}
	m := map[string]any{}
	if opts.TemplatesDir != "" {
		m["templates_dir"] = opts.TemplatesDir
	}
	if len(opts.Templates) > 0 {
		m["templates"] = opts.Templates
	}
	if opts.Autoescape != "" {
		m["autoescape"] = opts.Autoescape
	}
	for k, v := range map[string]bool{
		"debug":                   opts.Debug,
		"strict_variables":        opts.StrictVariables,
		"auto_reload":             opts.AutoReload,
		"relative_template_names": opts.RelativeTemplateNames,
	} {
		if v {
			m[k] = true
		}
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	cs := C.CString(string(raw))
	defer C.free(unsafe.Pointer(cs))
	var cerr *C.char
	p := C.twig_engine_new(cs, &cerr)
	if p == nil {
		return nil, takeError(cerr)
	}
	e := &Engine{p: p}
	runtime.SetFinalizer(e, (*Engine).Close)
	return e, nil
}

// Close releases the engine. It is idempotent.
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.p != nil {
		C.twig_engine_free(e.p)
		e.p = nil
		for _, h := range e.handles {
			h.Delete()
		}
		e.handles = nil
		runtime.SetFinalizer(e, nil)
	}
}

var errClosed = &Error{Kind: "api", Message: "engine is closed", RawMessage: "engine is closed"}

// SetTemplate adds or replaces an in-memory template. It fails for engines with TemplatesDir.
func (e *Engine) SetTemplate(name, source string) error {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.p == nil {
		return errClosed
	}
	cn, cs := C.CString(name), C.CString(source)
	defer C.free(unsafe.Pointer(cn))
	defer C.free(unsafe.Pointer(cs))
	var cerr *C.char
	if C.twig_engine_set_template(e.p, cn, cs, &cerr) != 0 {
		return takeError(cerr)
	}
	return nil
}

// Render renders the template name. The context is encoded as JSON: maps become Twig
// mappings, slices become lists, integers stay integers.
func (e *Engine) Render(name string, context map[string]any) (string, error) {
	var cctx *C.char
	if len(context) > 0 {
		raw, err := json.Marshal(context)
		if err != nil {
			return "", fmt.Errorf("twig: encode context: %w", err)
		}
		cctx = C.CString(string(raw))
		defer C.free(unsafe.Pointer(cctx))
	}
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))

	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.p == nil {
		return "", errClosed
	}
	var out, cerr *C.char
	if C.twig_engine_render(e.p, cn, cctx, &out, &cerr) != 0 {
		return "", takeError(cerr)
	}
	defer C.twig_string_free(out)
	return C.GoString(out), nil
}

// FFIVersion is the version of the Rust FFI layer linked into this build.
func FFIVersion() string { return C.GoString(C.twig_ffi_version()) }
