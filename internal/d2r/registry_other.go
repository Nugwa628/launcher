//go:build !windows

package d2r

// registryInstalls finds nothing outside Windows, where D2R doesn't run.
func registryInstalls() []string {
	return nil
}

// steamRoots finds nothing outside Windows.
func steamRoots() []string {
	return nil
}
