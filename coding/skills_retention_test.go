package coding

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestLoadedSkillDoesNotRetainFile pins pi fad055892 (#12649): a loaded skill
// keeps only its name and description, never the SKILL.md they were parsed
// from. A Go substring shares its parent's backing array exactly as a V8 slice
// does, so a plain or quoted scalar would keep the whole file (body included)
// alive for as long as the skill lives.
func TestLoadedSkillDoesNotRetainFile(t *testing.T) {
	const loads = 40
	body := strings.Repeat("filler line of a large skill body\n", 1<<15) // ~1 MiB
	for _, tc := range []struct{ name, frontmatter string }{
		{"plain", "name: big-skill\ndescription: A skill with a very large body.\n"},
		{"quoted", "name: \"big-skill\"\ndescription: 'A skill with a very large body.'\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "big-skill", "SKILL.md")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("---\n"+tc.frontmatter+"---\n"+body), 0o644); err != nil {
				t.Fatal(err)
			}

			var before, after runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			kept := make([]*Skill, 0, loads)
			for range loads {
				skill, _ := loadSkillFromFile(path)
				if skill == nil {
					t.Fatal("skill did not load")
				}
				kept = append(kept, skill)
			}
			runtime.GC()
			runtime.ReadMemStats(&after)
			runtime.KeepAlive(kept)

			if kept[0].Name != "big-skill" || kept[0].Description != "A skill with a very large body." {
				t.Fatalf("loaded %q / %q", kept[0].Name, kept[0].Description)
			}
			retained := int64(after.HeapAlloc) - int64(before.HeapAlloc)
			if limit := int64(len(body)) * loads / 4; retained > limit {
				t.Fatalf("%d loaded skills retain %d bytes of heap (limit %d): each keeps its SKILL.md alive", loads, retained, limit)
			}
		})
	}
}
