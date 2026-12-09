//go:build linux && amd64 && cgo

package twig

// #cgo LDFLAGS: -L${SRCDIR}/lib/linux_amd64 -ltwig_ffi -lm -ldl -lpthread
import "C"
