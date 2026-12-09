//go:build darwin && amd64 && cgo

package twig

// #cgo LDFLAGS: -L${SRCDIR}/lib/darwin_amd64 -ltwig_ffi -lm -lresolv
import "C"
