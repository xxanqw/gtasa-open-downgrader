package patch_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/download"
	"github.com/xxanqw/gtasa-open-downgrader/internal/game"
	"github.com/xxanqw/gtasa-open-downgrader/internal/patch"
	"github.com/xxanqw/gtasa-open-downgrader/internal/testutil"
)

func patchReleaseManifest(t *testing.T, id, executable string) string {
	t.Helper()
	versions := []game.SourceVersion{
		{ID: "steam_r2_global", Name: "Steam Global", EXEHash: testutil.Hash("steam global")},
		{ID: "steam_r2_german", Name: "Steam German", EXEHash: testutil.Hash("steam german")},
	}
	if id != patch.ReleaseID {
		versions = append(versions, game.SourceVersion{ID: "rgl_global", Name: "RGL Global", EXEHash: testutil.Hash("rgl global")})
	}
	file := game.File{Path: "gta_sa.exe", Action: "copy", Payload: "gta_sa.exe", SourceHash: versions[0].EXEHash, TargetHash: testutil.Hash(executable)}
	for _, v := range versions {
		file.ApplicableVersions = append(file.ApplicableVersions, v.ID)
		file.Sources = append(file.Sources, game.PatchSource{Hash: v.EXEHash})
	}
	data, err := json.Marshal(game.Manifest{Version: "2.1", ReleaseID: id, SourceVersions: versions, Files: []game.File{file}})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestHostedReleaseRefreshesAndPreservesPreviousAssetsOnFailure(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "Patches")
	testutil.Write(t, root, "gta_sa.exe", "previous payload")
	testutil.Write(t, root, "manifest.json", patchReleaseManifest(t, patch.ReleaseID, "previous payload"))
	type release struct {
		id, manifestID, digest string
		archive                []byte
	}
	newRelease := func(id, payload string) release {
		archive := testutil.Zip(t, map[string]string{
			"Patches/manifest.json": patchReleaseManifest(t, id, payload),
			"Patches/gta_sa.exe":    payload,
		})
		data, err := os.ReadFile(archive)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(data)
		return release{id: id, manifestID: id, digest: hex.EncodeToString(digest[:]), archive: data}
	}
	var current atomic.Pointer[release]
	var downloads atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		held := current.Load()
		switch r.URL.Path {
		case "/s/test/release":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"release_id": held.id, "manifest_release_id": held.manifestID, "version": "2.1",
				"sha256": held.digest, "size": len(held.archive), "download_url": "https://" + r.Host + "/bundle.zip",
			})
		case "/bundle.zip":
			downloads.Add(1)
			_, _ = w.Write(held.archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := &download.Client{HTTP: server.Client()}
	refresh := func(r release) (bool, error) {
		current.Store(&r)
		return patch.RefreshAssets(ctx, client, server.URL+"/s/test", root, root, nil)
	}
	combined := newRelease(patch.RGLReleaseID, "combined payload")
	wrong := combined
	wrong.digest = strings.Repeat("0", 64)
	if updated, err := refresh(wrong); updated || err == nil {
		t.Fatalf("checksum mismatch accepted: updated=%v, err=%v", updated, err)
	}
	wrong = combined
	wrong.manifestID = "other-release"
	if updated, err := refresh(wrong); updated || err == nil {
		t.Fatalf("manifest mismatch accepted: updated=%v, err=%v", updated, err)
	}
	if got := testutil.Read(t, root, "gta_sa.exe"); got != "previous payload" {
		t.Fatalf("failed refresh replaced the previous payload: %q", got)
	}
	if updated, err := refresh(combined); !updated || err != nil || !patch.IsHostedInstall(root) {
		t.Fatalf("refresh failed: updated=%v, err=%v", updated, err)
	}
	before := downloads.Load()
	combined.id = "edited-public-label"
	if updated, err := refresh(combined); updated || err != nil || downloads.Load() != before {
		t.Fatalf("unchanged archive was downloaded again: updated=%v, err=%v", updated, err)
	}
	if updated, err := refresh(newRelease(patch.RGLReleaseID, "repacked payload")); !updated || err != nil {
		t.Fatalf("new archive with the same manifest ID was skipped: updated=%v, err=%v", updated, err)
	}
	future := newRelease("combined-next", "next payload")
	if updated, err := refresh(future); !updated || err != nil {
		t.Fatalf("new release ID rejected: updated=%v, err=%v", updated, err)
	}
	if got := testutil.Read(t, root, "gta_sa.exe"); got != "next payload" {
		t.Fatalf("expected the new payload, got %q", got)
	}
}
