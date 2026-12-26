package command

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/2718e/skill-installer/internal/config"
)

func TestManifestMultipleDirectories(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "skills.toml")
	data := `[[skill]]
source = "owner/repo"
dirs = ["../one/skills", "../two/custom"]
`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Skills) != 1 || len(m.Skills[0].Dirs) != 2 {
		t.Fatalf("unexpected manifest: %+v", m.Skills)
	}
	if err := m.Save(); err != nil {
		t.Fatal(err)
	}
	m, err = config.Load(path)
	if err != nil || len(m.Skills[0].Dirs) != 2 {
		t.Fatalf("round trip: %+v, %v", m, err)
	}
}
