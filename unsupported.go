//go:build cgo && !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)))

package twig

// #error twig-go ships a static library only for linux/darwin on amd64/arm64.
import "C"
