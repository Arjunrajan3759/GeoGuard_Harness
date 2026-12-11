package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// Stamped by GoReleaser/Docker using -ldflags -X main.version/commit/buildDate.
var version, commit, buildDate string

type versionStamp struct{ version, commit, date string }

func buildVersion() string {
	info, _ := debug.ReadBuildInfo()
	return formatVersion(versionStamp{version, commit, buildDate}, info, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func buildCommit() string {
	if commit != "" {
		return commit
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				return setting.Value
			}
		}
	}
	return "unknown"
}

func formatVersion(stamp versionStamp, info *debug.BuildInfo, goVersion, goos, goarch string) string {
	v, c, d := stamp.version, stamp.commit, stamp.date
	if info != nil {
		if v == "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
		if info.GoVersion != "" {
			goVersion = info.GoVersion
		}
		for _, setting := range info.Settings {
			if c == "" && setting.Key == "vcs.revision" {
				c = setting.Value
			}
			if d == "" && setting.Key == "vcs.time" {
				d = setting.Value
			}
		}
	}
	if v == "" {
		v = "0.0.0-dev"
	}
	if c == "" {
		c = "unknown"
	}
	if d == "" {
		d = "unknown"
	}
	return fmt.Sprintf("geoguard v%s commit=%s date=%s go=%s target=%s/%s\n", strings.TrimPrefix(v, "v"), c, d, goVersion, goos, goarch)
}
