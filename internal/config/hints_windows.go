//go:build windows

package config

// readableByService always reports true on Windows, where Unix ownership and
// the portman service user do not apply.
func readableByService(p string) bool {
	return true
}
