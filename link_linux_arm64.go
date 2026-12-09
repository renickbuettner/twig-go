//go:build linux && arm64 && cgo

package twig

// #cgo LDFLAGS: -L${SRCDIR}/lib/linux_arm64 -ltwig_ffi -lm -ldl -lpthread
import "C"
