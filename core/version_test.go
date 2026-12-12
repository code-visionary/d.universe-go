package core

import (
	"runtime/debug"
	"testing"
)

func TestVersionFromBuildInfo(t *testing.T) {
	tests := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{
			name: "nil build info falls back to dev",
			info: nil,
			want: "dev",
		},
		{
			name: "empty build info falls back to dev",
			info: &debug.BuildInfo{},
			want: "dev",
		},
		{
			name: "tagged dependency resolves without leading v",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    "example.com/consumer",
					Version: "(devel)",
				},
				Deps: []*debug.Module{
					{Path: "example.com/other", Version: "v9.9.9"},
					{Path: modulePath, Version: "v0.2.3"},
				},
			},
			want: "0.2.3",
		},
		{
			name: "tagged dependency takes precedence over main module",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    modulePath,
					Version: "v1.0.0",
				},
				Deps: []*debug.Module{
					{Path: modulePath, Version: "v0.2.3"},
				},
			},
			want: "0.2.3",
		},
		{
			name: "replaced dependency with tagged version uses replacement version",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    "example.com/consumer",
					Version: "(devel)",
				},
				Deps: []*debug.Module{
					{
						Path:    modulePath,
						Version: "v0.1.0",
						Replace: &debug.Module{
							Path:    "github.com/fork/d.universe-go",
							Version: "v0.4.0-rc.1",
						},
					},
				},
			},
			want: "0.4.0-rc.1",
		},
		{
			name: "replaced dependency with local path falls back to dev",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    "example.com/consumer",
					Version: "v2.0.0",
				},
				Deps: []*debug.Module{
					{
						Path:    modulePath,
						Version: "v0.1.0",
						Replace: &debug.Module{
							Path:    "../d.universe-go",
							Version: "",
						},
					},
				},
			},
			want: "dev",
		},
		{
			name: "tagged main module resolves without leading v",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    modulePath,
					Version: "v1.0.0",
				},
			},
			want: "1.0.0",
		},
		{
			name: "devel main module falls back to dev",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    modulePath,
					Version: "(devel)",
				},
			},
			want: "dev",
		},
		{
			name: "empty main module version falls back to dev",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    modulePath,
					Version: "",
				},
			},
			want: "dev",
		},
		{
			name: "unrelated tagged main module does not leak version",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    "example.com/other",
					Version: "v3.4.5",
				},
			},
			want: "dev",
		},
		{
			name: "bare v version falls back to dev",
			info: &debug.BuildInfo{
				Main: debug.Module{
					Path:    modulePath,
					Version: "v",
				},
			},
			want: "dev",
		},
		{
			name: "nil dependency entry is safely ignored",
			info: &debug.BuildInfo{
				Deps: []*debug.Module{nil, {Path: modulePath, Version: "v0.5.1"}},
			},
			want: "0.5.1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := versionFromBuildInfo(tc.info); got != tc.want {
				t.Fatalf("versionFromBuildInfo() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResolveVersion(t *testing.T) {
	if got := resolveVersion(nil); got != "dev" {
		t.Fatalf("resolveVersion(nil) = %q, want %q", got, "dev")
	}

	if got := resolveVersion(func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{
			Main: debug.Module{Path: modulePath, Version: "v1.2.3"},
		}, false
	}); got != "dev" {
		t.Fatalf("resolveVersion(ok=false) = %q, want %q", got, "dev")
	}

	if got := resolveVersion(func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{
			Deps: []*debug.Module{{Path: modulePath, Version: "v0.2.3"}},
		}, true
	}); got != "0.2.3" {
		t.Fatalf("resolveVersion(dep) = %q, want %q", got, "0.2.3")
	}
}

func TestDefaultUserAgent(t *testing.T) {
	if Version == "" {
		t.Fatal("Version must not be empty")
	}
	want := "code-visionary-d-universe-go/" + Version
	if got := DefaultUserAgent(); got != want {
		t.Fatalf("DefaultUserAgent() = %q, want %q", got, want)
	}
}
