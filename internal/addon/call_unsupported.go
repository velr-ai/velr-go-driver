//go:build !cgo || !(darwin || linux || windows)

package addon

import "fmt"

// Call requires cgo on a supported platform.
func Call(library, prefix string, abi uint32, request []byte) ([]byte, error) {
	return nil, fmt.Errorf("%w: dynamic loading requires cgo on a supported platform", ErrUnavailable)
}
