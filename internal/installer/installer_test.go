package installer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProtectSkillSymlinks(t *testing.T) {
	dest, src := t.TempDir(), t.TempDir()
	for _, name := range []string{"live", "dangling"} {
		target := t.TempDir()
		if name == "dangling" {
			target = filepath.Join(target, "missing")
		}
		link := filepath.Join(dest, name)
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if err := Install(dest, name, src); err == nil {
			t.Fatal("installed over", name)
		}
		if err := Remove(dest, name); err == nil {
			t.Fatal("removed", name)
		}
		if got, err := os.Readlink(link); err != nil || got != target {
			t.Fatalf("link changed: %q, %v", got, err)
		}
	}
}

func TestUpdateCopiedSkill(t *testing.T) {
	dest, src := t.TempDir(), t.TempDir()
	for _, version := range []string{"first", "second"} {
		if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte(version), 0644); err != nil {
			t.Fatal(err)
		}
		if err := Install(dest, "example", src); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dest, "example", "SKILL.md"))
		if err != nil || string(got) != version {
			t.Fatalf("got %q, %v", got, err)
		}
	}
}
