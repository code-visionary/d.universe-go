package core

import (
	"runtime/debug"
	"strings"
)

const (
	modulePath = "github.com/code-visionary/d.universe-go"
	devVersion = "dev"
)

// Version is the semantic version of github.com/code-visionary/d.universe-go,
// resolved dynamically from Go module build info (or "dev" when unavailable).
var Version = resolveVersion(debug.ReadBuildInfo)

// DefaultUserAgent returns the honest machine-to-machine User-Agent header
// sent by d. Universe Go SDK requests.
func DefaultUserAgent() string {
	return "code-visionary-d-universe-go/" + Version
}

func resolveVersion(readBuildInfo func() (*debug.BuildInfo, bool)) string {
	if readBuildInfo == nil {
		return devVersion
	}
	info, ok := readBuildInfo()
	if !ok {
		return devVersion
	}
	return versionFromBuildInfo(info)
}

func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return devVersion
	}
	for _, dep := range info.Deps {
		if dep == nil || dep.Path != modulePath {
			continue
		}
		raw := dep.Version
		if dep.Replace != nil {
			raw = dep.Replace.Version
		}
		if v := normalizeModuleVersion(raw); v != "" {
			return v
		}
	}
	if info.Main.Path == modulePath {
		if v := normalizeModuleVersion(info.Main.Version); v != "" {
			return v
		}
	}
	return devVersion
}

func normalizeModuleVersion(raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" || v == "(devel)" {
		return ""
	}
	return strings.TrimPrefix(v, "v")
}
