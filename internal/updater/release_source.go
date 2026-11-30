package updater

import (
	"context"
	"fmt"
	"net/http"

	"github.com/xxanqw/gtasa-open-downgrader/internal/download"
	"github.com/xxanqw/gtasa-open-downgrader/internal/service"
)

// ReleaseSource reads the project's stable release feed.
type ReleaseSource struct {
	Client *download.Client
}

func (s ReleaseSource) Latest(ctx context.Context, build Build) (Update, error) {
	health, err := s.Client.Request(ctx, http.MethodHead, service.HealthURL, nil, "")
	if err != nil {
		return Update{}, fmt.Errorf("update service connectivity check: %w", err)
	}
	health.Body.Close()

	var release struct {
		Tag    string  `json:"tag_name"`
		Assets []Asset `json:"assets"`
	}
	if err := s.Client.JSON(ctx, service.LatestReleaseURL, &release); err != nil {
		return Update{}, fmt.Errorf("read managed update information: %w", err)
	}
	return Update{Tag: release.Tag, Asset: selectReleaseAsset(release.Assets, build)}, nil
}

func selectReleaseAsset(assets []Asset, build Build) *Asset {
	name := "gtasa-open-downgrader-" + build.OS
	if build.Offline {
		name += "-offline"
	}
	switch build.OS {
	case "windows":
		name += ".exe"
	case "linux":
		if build.AppImage {
			name += ".AppImage"
		}
	default:
		return nil
	}
	for _, asset := range assets {
		if asset.Name == name {
			return &asset
		}
	}
	return nil
}
