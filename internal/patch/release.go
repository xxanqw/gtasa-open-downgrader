package patch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/xxanqw/gtasa-open-downgrader/internal/download"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
)

const hostedReceipt = ".patch-release.json"

var releaseIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func validReleaseID(id string) bool { return releaseIDPattern.MatchString(id) }

type hostedRelease struct {
	ID         string `json:"release_id"`
	ManifestID string `json:"manifest_release_id"`
	Version    string `json:"version"`
	SHA256     string `json:"sha256"`
	Size       int64  `json:"size"`
	URL        string `json:"download_url"`
}

func fetchHostedRelease(ctx context.Context, c *download.Client, shareURL string) (hostedRelease, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	var release hostedRelease
	if err := c.JSON(ctx, shareURL+"/release", &release); err != nil {
		return release, err
	}
	digest, digestErr := hex.DecodeString(release.SHA256)
	location, urlErr := url.Parse(release.URL)
	if release.Version != "2.1" || !validReleaseID(release.ID) || !validReleaseID(release.ManifestID) ||
		digestErr != nil || len(digest) != sha256.Size || release.Size <= 0 ||
		urlErr != nil || location.Scheme != "https" || location.Host == "" || location.User != nil {
		return release, fmt.Errorf("invalid hosted patch release metadata")
	}
	if shareURL == download.PatchURL && (release.ID != download.PatchChannel || release.ManifestID == ReleaseID) {
		return release, fmt.Errorf("expected the %s patch channel with Steam and Rockstar editions", download.PatchChannel)
	}
	release.SHA256 = hex.EncodeToString(digest)
	return release, nil
}

func (r hostedRelease) recordInstall(root string, m game.Manifest) error {
	if m.Version != r.Version || m.ReleaseID != r.ManifestID {
		return fmt.Errorf("patch archive manifest does not match hosted release metadata")
	}
	if m.ReleaseID != ReleaseID && !hasCombinedEditions(m) {
		return fmt.Errorf("hosted patch release is missing a source edition")
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, hostedReceipt), data, 0644)
}

func hasCombinedEditions(m game.Manifest) bool {
	editions := make(map[string]bool)
	for _, version := range m.SourceVersions {
		editions[version.ID] = true
	}
	return editions["steam_r2_global"] && editions["steam_r2_german"] && editions[game.RGLGlobalEdition]
}

func readHostedReceipt(root string) (hostedRelease, bool) {
	data, err := os.ReadFile(filepath.Join(root, hostedReceipt))
	var release hostedRelease
	if err != nil || json.Unmarshal(data, &release) != nil || release.SHA256 == "" {
		return hostedRelease{}, false
	}
	return release, true
}

func IsHostedInstall(root string) bool {
	_, ok := readHostedReceipt(root)
	return ok
}

// RefreshAssets checks an existing installation against the stable share link.
// The caller can keep using current if the host or download is unavailable.
func RefreshAssets(ctx context.Context, c *download.Client, shareURL, current, target string, p download.Progress) (bool, error) {
	m, err := ValidateReleaseAssets(current)
	if err != nil {
		return false, err
	}
	release, err := fetchHostedRelease(ctx, c, shareURL)
	if err != nil {
		return false, err
	}
	if release.ManifestID == ReleaseID && m.ReleaseID != ReleaseID {
		return false, nil
	}
	if release.ManifestID == m.ReleaseID {
		installed, managed := readHostedReceipt(current)
		if (managed && installed.ManifestID == m.ReleaseID && installed.SHA256 == release.SHA256) ||
			(!managed && (m.ReleaseID == ReleaseID || hasCombinedEditions(m))) {
			return false, nil
		}
	}
	if err := downloadArchive(ctx, c, release.URL, target, p, &release); err != nil {
		return false, err
	}
	return true, nil
}
