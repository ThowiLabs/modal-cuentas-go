//go:build darwin

package modalapi

import (
	"os"
	"regexp"
)

// versionSO es platform.mac_ver()[0] de Python en macOS (la version
// de macOS, por ejemplo "14.5", no la del kernel Darwin). Se lee del
// plist del sistema.
func versionSO() string {
	datos, err := os.ReadFile("/System/Library/CoreServices/SystemVersion.plist")
	if err != nil {
		return "0"
	}
	m := regexp.MustCompile(`<key>ProductVersion</key>\s*<string>([^<]+)</string>`).FindSubmatch(datos)
	if m == nil {
		return "0"
	}
	return string(m[1])
}
