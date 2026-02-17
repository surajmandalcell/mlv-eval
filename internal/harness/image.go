package harness

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
)

// maxImageBytes stops a stray path from pulling a video into memory.
const maxImageBytes = 32 << 20

// resolveImage rewrites an "image" input that names a file on disk. HTTP targets
// get the bytes base64 encoded, command targets get an absolute path, because
// a subprocess can open the file itself.
//
// A value that is not a file on disk is left alone, so datasets can also carry
// urls or inline base64.
func resolveImage(input map[string]any, dir string, encode bool) (map[string]any, error) {
	name, ok := input["image"].(string)
	if !ok || name == "" {
		return input, nil
	}
	path := name
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return input, nil
	}
	if info.Size() > maxImageBytes {
		return nil, fmt.Errorf("%s is %d bytes, over the %d byte limit", name, info.Size(), maxImageBytes)
	}

	out := make(map[string]any, len(input))
	for k, v := range input {
		out[k] = v
	}
	if !encode {
		out["image"] = path
		return out, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out["image"] = base64.StdEncoding.EncodeToString(raw)
	out["image_name"] = filepath.Base(path)
	return out, nil
}
