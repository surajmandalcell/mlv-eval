package harness

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var envRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::-([^}]*))?\}`)

// LoadDotenv reads KEY=VALUE lines from dir/.env. Real environment variables win,
// so CI can override anything the file sets.
func LoadDotenv(dir string) error {
	f, err := os.Open(filepath.Join(dir, ".env"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, set := os.LookupEnv(key); !set {
			if err := os.Setenv(key, val); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

// expandEnv replaces ${VAR} and ${VAR:-fallback} in the raw config. Comments are
// left alone, so a commented out example line cannot fail the run.
func expandEnv(raw []byte) ([]byte, error) {
	missing := map[string]bool{}
	var out bytes.Buffer
	for i, line := range bytes.Split(raw, []byte("\n")) {
		if i > 0 {
			out.WriteByte('\n')
		}
		code, comment := splitComment(line)
		out.Write(expandLine(code, missing))
		out.Write(comment)
	}
	if len(missing) > 0 {
		names := make([]string, 0, len(missing))
		for n := range missing {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("unset variable(s): %s (set them in .env, see .env.example)",
			strings.Join(names, ", "))
	}
	return out.Bytes(), nil
}

// splitComment cuts a yaml line at an unquoted comment marker. A quote only
// opens where a yaml scalar can start, so the apostrophe in "it's" does not.
func splitComment(line []byte) (code, comment []byte) {
	quote := byte(0)
	for i, c := range line {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case (c == '\'' || c == '"') && (i == 0 || bytes.IndexByte([]byte(" \t[{,"), line[i-1]) >= 0):
			quote = c
		case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return line[:i], line[i:]
		}
	}
	return line, nil
}

func expandLine(raw []byte, missing map[string]bool) []byte {
	return envRef.ReplaceAllFunc(raw, func(m []byte) []byte {
		g := envRef.FindSubmatch(m)
		if v, ok := os.LookupEnv(string(g[1])); ok && v != "" {
			return []byte(v)
		}
		if g[2] != nil {
			return g[2]
		}
		missing[string(g[1])] = true
		return m
	})
}
