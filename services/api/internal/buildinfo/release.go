package buildinfo

import (
	_ "embed"
	"encoding/json"
)

// The Docker build copies the frontend's manifest here before compilation.
// Runtime environment variables cannot override the identity of the image.
//
//go:embed release.json
var manifest []byte

var Release = func() struct {
	GitSHA    string `json:"git_sha"`
	ReleaseID string `json:"release_id"`
} {
	var value struct {
		GitSHA    string `json:"git_sha"`
		ReleaseID string `json:"release_id"`
	}
	if err := json.Unmarshal(manifest, &value); err != nil || value.GitSHA == "" || value.ReleaseID == "" {
		panic("invalid embedded release metadata")
	}
	return value
}()
