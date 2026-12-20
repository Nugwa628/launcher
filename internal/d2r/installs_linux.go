package d2r

import (
	"os"
	"path/filepath"
)

// systemInstalls is where a Windows install of D2R may be on Linux, which
// has no registry recording it: in a Wine prefix, or on a Windows drive
// mounted here.
func systemInstalls() []string {
	home, _ := os.UserHomeDir()
	drives := globAll(append(prefixDrives(home, steamLibraries(steamRoots())), mountRoots(os.Getenv("USER"))...))
	return onDrives(drives)
}

// steamRoots is where Steam keeps its own folder on Linux: natively, as a
// Flatpak and as a Snap. ~/.steam/steam is a link to the native one.
func steamRoots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(home, ".local", "share", "Steam"),
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
		filepath.Join(home, "snap", "steam", "common", ".local", "share", "Steam"),
	}
}

// prefixDrives is patterns for the drive C: of the Wine prefixes Battle.net
// is commonly run from: the default ~/.wine, Lutris's under ~/Games,
// Bottles' (native and Flatpak), and Proton's in each of steamLibs, for
// Battle.net added to Steam as a game of its own.
func prefixDrives(home string, steamLibs []string) []string {
	var prefixes []string
	if home != "" {
		prefixes = append(prefixes,
			filepath.Join(home, ".wine"),
			filepath.Join(home, "Games", "*"),
			filepath.Join(home, ".local", "share", "bottles", "bottles", "*"),
			filepath.Join(home, ".var", "app", "com.usebottles.bottles", "data", "bottles", "bottles", "*"),
		)
	}
	for _, lib := range steamLibs {
		prefixes = append(prefixes, filepath.Join(lib, "steamapps", "compatdata", "*", "pfx"))
	}
	out := make([]string, len(prefixes))
	for i, p := range prefixes {
		out[i] = filepath.Join(p, "drive_c")
	}
	return out
}

// mountRoots is patterns for the drives Linux desktops mount, such as a
// Windows partition: under /media and /run/media for the user, and /mnt.
func mountRoots(user string) []string {
	var roots []string
	if user != "" {
		roots = append(roots, filepath.Join("/media", user, "*"), filepath.Join("/run/media", user, "*"))
	}
	return append(roots, "/mnt/*")
}

// globAll is every folder matching any of patterns.
func globAll(patterns []string) []string {
	var out []string
	for _, p := range patterns {
		m, _ := filepath.Glob(p)
		out = append(out, m...)
	}
	return out
}

// onDrives is where Battle.net installs D2R by default on each of drives,
// the root of a Windows drive.
func onDrives(drives []string) []string {
	var out []string
	for _, d := range drives {
		out = append(out,
			filepath.Join(d, "Program Files (x86)", FolderName),
			filepath.Join(d, "Program Files", FolderName),
		)
	}
	return out
}
