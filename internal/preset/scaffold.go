package preset

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/surajmandalcell/mlv-eval/examples"
)

// Scaffold copies a preset's example project into dir. It never overwrites
// without being asked: losing a hand written dataset to a stray init would be
// a bad first impression.
func Scaffold(name, dir string, force bool) ([]string, error) {
	if _, ok := Get(name); !ok {
		return nil, fmt.Errorf("unknown preset %q, try one of: %s", name, strings.Join(Names(), ", "))
	}
	var written []string
	err := fs.WalkDir(examples.FS, name, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(path, name+"/")
		dst := filepath.Join(dir, rel)
		if _, err := os.Stat(dst); err == nil && !force {
			return fmt.Errorf("%s already exists, pass -force to overwrite", rel)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		body, err := examples.FS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, body, 0o644); err != nil {
			return err
		}
		written = append(written, rel)
		return nil
	})
	return written, err
}
