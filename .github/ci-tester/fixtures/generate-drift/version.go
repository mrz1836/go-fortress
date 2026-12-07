// Package version is the module of the generate-drift Guardian fixture. Its
// Version constant lives in version_gen.go, which internal/gen generates from
// version.txt.
package version

//go:generate go run ./internal/gen

// String returns the version with a "v" prefix, e.g. "v1.2.0".
func String() string {
	return "v" + Version
}
