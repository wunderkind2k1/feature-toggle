package toggle

import (
	"encoding/json"
	"fmt"
	"os"
)

// FileFetcher fetches features from a local file
type FileFetcher struct {
	Path string
}

func NewFileFetcher(path string) *FileFetcher {
	return &FileFetcher{
		Path: path,
	}
}

func (f *FileFetcher) Fetch() (map[string]interface{}, error) {
	body, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var features map[string]interface{}
	if err := json.Unmarshal(body, &features); err != nil {
		return nil, fmt.Errorf("failed to parse json: %w", err)
	}

	return features, nil
}
