package adapters

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type DotEnvAdapter struct {
	values map[string]string
}

func NewDotEnvAdapter(path string) (*DotEnvAdapter, error) {
	explicit := path != ""
	if !explicit {
		path = filepath.Join("infra", "environments", ".env")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) && !explicit {
			return &DotEnvAdapter{values: map[string]string{}}, nil
		}
		return nil, fmt.Errorf("config: could not read the dotenv plane %q (%v); %s", path, err, dotenvFix)
	}
	values, err := parseDotEnv(raw, path)
	if err != nil {
		return nil, err
	}
	return &DotEnvAdapter{values: values}, nil
}

func (a *DotEnvAdapter) Fetch() map[string]string {
	return a.values
}

func parseDotEnv(raw []byte, path string) (map[string]string, error) {
	values := map[string]string{}
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			return nil, fmt.Errorf("config: the dotenv plane %q is malformed at line %d: %q is not KEY=VALUE; %s", path, i+1, line, dotenvFix)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if key == "" || value == "" {
			continue
		}
		values[key] = value
	}
	return values, nil
}
