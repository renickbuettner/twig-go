//go:build darwin && arm64 && cgo

package twig

// #cgo LDFLAGS: -L${SRCDIR}/lib/darwin_arm64 -ltwig_ffi -lm -lresolv
import "C"
