package env

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Ported from upstream's packages/env/test/paths.test.ts (69804c86d) and the
// fixture test of daemon/src/paths.rs: testdata/paths/platform-paths.json is
// upstream's docs/platform-paths.json, the layout's shared fixture
// (docs/paths.md), which p4's and pi-env's own tests check too.

type pathsFixture struct {
	Cases []struct {
		Name     string            `json:"name"`
		Platform string            `json:"platform"`
		Home     string            `json:"home"`
		Env      map[string]string `json:"env"`
		Expect   struct {
			Pi struct {
				Config string `json:"config"`
				Data   string `json:"data"`
				State  string `json:"state"`
				Cache  string `json:"cache"`
			} `json:"pi"`
			Env struct {
				Data  string `json:"data"`
				State string `json:"state"`
			} `json:"env"`
			Tools   string `json:"tools"`
			Uploads string `json:"uploads"`
		} `json:"expect"`
	} `json:"cases"`
}

func TestPathsOnEveryPlatformOfTheSharedFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/paths/platform-paths.json")
	mustDo(t, err)
	var fixture pathsFixture
	mustDo(t, json.Unmarshal(raw, &fixture))
	if len(fixture.Cases) == 0 {
		t.Fatal("the fixture has no cases")
	}
	for _, c := range fixture.Cases {
		t.Run(c.Name, func(t *testing.T) {
			// pi-env's folders exactly.
			want := EnvPaths{Data: c.Expect.Env.Data, State: c.Expect.Env.State, Tools: c.Expect.Tools, Uploads: c.Expect.Uploads}
			if got := EnvPathsOn(c.Platform, c.Env, c.Home); got != want {
				t.Errorf("EnvPathsOn = %+v, want %+v", got, want)
			}
			// A Pi's folders one name below the family folder of their kind
			// (p4 checks the names below).
			folders := PiFoldersOn(c.Platform, c.Env, c.Home)
			separator := "/"
			if c.Platform == "win32" {
				separator = `\`
			}
			pi := c.Expect.Pi
			for kind, pair := range map[string][2]string{
				"config": {pi.Config, folders.Config},
				"data":   {pi.Data, folders.Data},
				"state":  {pi.State, folders.State},
				"cache":  {pi.Cache, folders.Cache},
			} {
				path, folder := pair[0], pair[1]
				rest, ok := strings.CutPrefix(path, folder)
				// "", the Pis' folder, the Pi's name.
				if !ok || folder == "" || len(strings.Split(rest, separator)) != 3 {
					t.Errorf("%s: %q is not one Pi below %q", kind, path, folder)
				}
			}
		})
	}
}

func TestRemoteToolsDir(t *testing.T) {
	for _, c := range []struct {
		name   string
		remote RemotePlatform
		tools  string
	}{
		{"macOS", RemotePlatform{Platform: "darwin", Home: "/Users/ada"}, "/Users/ada/Library/Application Support/Pi/tools"},
		{"Linux", RemotePlatform{Platform: "linux", Home: "/home/ada"}, "/home/ada/.local/share/pi/tools"},
		{"Android", RemotePlatform{Platform: "android", Home: "/h"}, "/h/.local/share/pi/tools"},
		{"Windows", RemotePlatform{Platform: "windows", Home: `C:\Users\ada`}, `C:\Users\ada\AppData\Local\Pi\tools`},
		{"Windows, LOCALAPPDATA", RemotePlatform{Platform: "windows", Home: `C:\Users\ada`, DataHome: `D:\Local`}, `D:\Local\Pi\tools`},
	} {
		if got := RemoteToolsDir(c.remote); got != c.tools {
			t.Errorf("%s: %q, want %q", c.name, got, c.tools)
		}
	}
}

func TestRemoteUploadsDir(t *testing.T) {
	for _, c := range []struct {
		name    string
		info    RemoteInfo
		uploads string
	}{
		{"macOS", RemoteInfo{OS: "macos", Home: "/Users/ada"}, "/Users/ada/Library/Application Support/Pi/uploads"},
		{"Linux", RemoteInfo{OS: "linux", Home: "/home/ada"}, "/home/ada/.local/share/pi/uploads"},
		{"Android", RemoteInfo{OS: "android", Home: "/h"}, "/h/.local/share/pi/uploads"},
		{"Windows", RemoteInfo{OS: "windows", Home: `C:\Users\ada`}, `C:\Users\ada\AppData\Local\Pi\uploads`},
		{"Windows, LOCALAPPDATA", RemoteInfo{OS: "windows", Home: `C:\Users\ada`, DataHome: `D:\Local`}, `D:\Local\Pi\uploads`},
		{"Windows, LOCALAPPDATA not absolute", RemoteInfo{OS: "windows", Home: `C:\Users\ada`, DataHome: "Local"}, `C:\Users\ada\AppData\Local\Pi\uploads`},
		// Only Windows reads it: a dataHome elsewhere moves nothing.
		{"Linux, dataHome", RemoteInfo{OS: "linux", Home: "/home/ada", DataHome: "/data"}, "/home/ada/.local/share/pi/uploads"},
	} {
		if got := RemoteUploadsDir(c.info); got != c.uploads {
			t.Errorf("%s: %q, want %q", c.name, got, c.uploads)
		}
	}
}

// A Windows daemon's hello places the uploads by the LOCALAPPDATA it reports.
func TestRemoteUploadsDirOfAWindowsHello(t *testing.T) {
	var info RemoteInfo
	mustDo(t, json.Unmarshal([]byte(`{"protocol":1,"os":"windows","home":"C:\\Users\\ada","dataHome":"D:\\Local"}`), &info))
	if got, want := RemoteUploadsDir(info), `D:\Local\Pi\uploads`; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}
