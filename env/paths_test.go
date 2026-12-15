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
			Tools string `json:"tools"`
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
			want := EnvPaths{Data: c.Expect.Env.Data, State: c.Expect.Env.State, Tools: c.Expect.Tools}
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
		{"macOS", RemotePlatform{Platform: "darwin", Home: "/Users/ada"}, "/Users/ada/Library/Application Support/Pi/Tools"},
		{"Linux", RemotePlatform{Platform: "linux", Home: "/home/ada"}, "/home/ada/.local/share/pi/tools"},
		{"Android", RemotePlatform{Platform: "android", Home: "/h"}, "/h/.local/share/pi/tools"},
		{"Windows", RemotePlatform{Platform: "windows", Home: `C:\Users\ada`}, `C:\Users\ada\AppData\Local\Pi\Tools`},
		{"Windows, LOCALAPPDATA", RemotePlatform{Platform: "windows", Home: `C:\Users\ada`, DataHome: `D:\Local`}, `D:\Local\Pi\Tools`},
	} {
		if got := RemoteToolsDir(c.remote); got != c.tools {
			t.Errorf("%s: %q, want %q", c.name, got, c.tools)
		}
	}
}
