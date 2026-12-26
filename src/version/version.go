package version

import (
	"cmp"
	"fmt"
	"log/slog"
	"runtime/debug"
)
package version

import (
	"cmp"
	"encoding/json"
	"fmt"
	"runtime/debug"
)

// HINT: go build -v -buildvcs
type VersionInfo struct {
	Application string `json:"app"`
	Version     string `json:"version"`
	CommitSHA   string `json:"commit_sha"`
	BuildDate   string `json:"build_date"`
	GOARCH      string `json:"arch"`
	GOOS        string `json:"os"`
	GoVersion   string `json:"go_version"`
	Sum         string `json:"sum"`
	Compiler    string `json:"compiler"`
}

func (v VersionInfo) ToJson() ([]byte, error) {
	return json.Marshal(v)
}

func orNone(field string) string {
	return cmp.Or[string](field, "N/A")
}
func (v VersionInfo) Print() {
	fmt.Printf("Application: %s\n", v.Application)
	fmt.Printf("Version: %s\n", v.Version)
	fmt.Printf("Sum: %s\n", orNone(v.Sum))
	fmt.Printf("Go Version: %s\n", v.GoVersion)
	fmt.Printf("Go compiler: %s\n", v.Compiler)
	fmt.Printf("Platform: %s/%s\n", v.GOOS, v.GOARCH)
	fmt.Sprintf("Commit SHA: %s\n", orNone(v.CommitSHA))
	fmt.Printf("Build Date: %s\n", orNone(v.BuildDate))
}
func NewVersionInfo() *VersionInfo {
	v := &VersionInfo{
		Application: "app",
		Version:     "dev",
	}
	if buildInfo, ok := debug.ReadBuildInfo(); ok {
		v.GoVersion = buildInfo.GoVersion
		v.Version = cmp.Or(buildInfo.Main.Version, v.Version)
		v.Sum = buildInfo.Main.Sum
		for _, setting := range buildInfo.Settings {
			switch setting.Key {
			case "vcs.revision":
				v.CommitSHA = setting.Value
			case "vcs.time":
				v.BuildDate = setting.Value
			case "GOOS":
				v.GOOS = setting.Value
			case "GOARCH":
				v.GOARCH = setting.Value
			case "-compiler":
				v.Compiler = setting.Value
			}
		}
	}
	return v
}
