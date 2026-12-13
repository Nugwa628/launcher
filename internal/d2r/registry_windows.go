package d2r

import (
	"golang.org/x/sys/windows/registry"
)

// registryInstalls is where the registry says D2R is installed: Battle.net
// records it as an installed program, under the 32-bit view on 64-bit
// Windows.
func registryInstalls() []string {
	keys := []struct {
		path, value string
	}{
		{`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\` + FolderName, "InstallLocation"},
		{`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\` + FolderName, "InstallLocation"},
		{`SOFTWARE\WOW6432Node\Blizzard Entertainment\` + FolderName, "InstallPath"},
		{`SOFTWARE\Blizzard Entertainment\` + FolderName, "InstallPath"},
	}

	var out []string
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		for _, k := range keys {
			key, err := registry.OpenKey(root, k.path, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			v, _, err := key.GetStringValue(k.value)
			key.Close()
			if err == nil && v != "" {
				out = append(out, v)
			}
		}
	}
	return out
}
