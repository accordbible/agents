package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const ManifestName = ".installed_manifest.json"

// signature is the GitHub blob SHA, or one SHA per zip part.
// List is true when the manifest stores a JSON array, which is how the
// database archives were recorded by biblematedata.
type signature struct {
	Parts []string
	List  bool
}

func loadManifest(dir string) map[string]signature {
	out := map[string]signature{}
	raw, err := os.ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		return out
	}
	var rawMap map[string]json.RawMessage
	if json.Unmarshal(raw, &rawMap) != nil {
		return out
	}
	for key, msg := range rawMap {
		var one string
		if json.Unmarshal(msg, &one) == nil {
			out[key] = signature{Parts: []string{one}}
			continue
		}
		var many []string
		if json.Unmarshal(msg, &many) == nil {
			out[key] = signature{Parts: many, List: true}
		}
	}
	return out
}

func saveManifest(dir string, manifest map[string]signature) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	payload := make(map[string]any, len(manifest))
	for key, sig := range manifest {
		if sig.List || len(sig.Parts) != 1 {
			parts := sig.Parts
			if parts == nil {
				parts = []string{}
			}
			payload[key] = parts
			continue
		}
		payload[key] = sig.Parts[0]
	}
	body, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, ManifestName+".tmp")
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, ManifestName))
}
