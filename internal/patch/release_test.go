package patch_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	if id == "combined-next" {
		versions = append(versions, game.SourceVersion{ID: "rgl_german", Name: "RGL German", EXEHash: testutil.Hash("rgl german")})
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
		return release{id: download.PatchChannel, manifestID: id, digest: hex.EncodeToString(digest[:]), archive: data}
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
	metadataURL, err := url.Parse(server.URL + "/s/test/release")
	if err != nil {
		t.Fatal(err)
	}
	httpClient := server.Client()
	transport := httpClient.Transport
	httpClient.Transport = patchReleaseTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() == download.PatchURL+"/release" {
			req = req.Clone(req.Context())
			req.URL = metadataURL
			req.Host = metadataURL.Host
		}
		return transport.RoundTrip(req)
	})
	client := &download.Client{HTTP: httpClient}
	refresh := func(r release) (bool, error) {
		current.Store(&r)
		return patch.RefreshAssets(ctx, client, download.PatchURL, root, root, nil)
	}
	combined := newRelease(patch.RGLReleaseID, "combined payload")
	wrong := combined
	wrong.id = "different-channel"
	if updated, err := refresh(wrong); updated || err == nil || downloads.Load() != 0 {
		t.Fatalf("wrong channel accepted: updated=%v, err=%v, downloads=%d", updated, err, downloads.Load())
	}
	wrong = combined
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
	if updated, err := refresh(combined); updated || err != nil || downloads.Load() != before {
		t.Fatalf("unchanged archive was downloaded again: updated=%v, err=%v", updated, err)
	}
	localRGL := filepath.Join(t.TempDir(), "Patches")
	testutil.Write(t, localRGL, "gta_sa.exe", "combined payload")
	var rglOnly game.Manifest
	if err := json.Unmarshal([]byte(patchReleaseManifest(t, patch.RGLReleaseID, "combined payload")), &rglOnly); err != nil {
		t.Fatal(err)
	}
	rglOnly.SourceVersions = rglOnly.SourceVersions[2:]
	rglOnly.Files[0].SourceHash = rglOnly.SourceVersions[0].EXEHash
	rglOnly.Files[0].ApplicableVersions = []string{game.RGLGlobalEdition}
	rglOnly.Files[0].Sources = nil
	data, err := json.Marshal(rglOnly)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Write(t, localRGL, "manifest.json", string(data))
	if updated, err := patch.RefreshAssets(ctx, client, download.PatchURL, localRGL, localRGL, nil); !updated || err != nil {
		t.Fatalf("RGL-only install with a matching manifest ID was not upgraded: updated=%v, err=%v", updated, err)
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
	manifest, err := patch.ValidateReleaseAssets(root)
	if err != nil || len(manifest.SourceVersions) != 4 {
		t.Fatalf("expected all editions, including the new German edition: %+v, %v", manifest.SourceVersions, err)
	}

	local := filepath.Join(t.TempDir(), "Patches")
	testutil.Write(t, local, "gta_sa.exe", "next payload")
	testutil.Write(t, local, "manifest.json", patchReleaseManifest(t, "combined-next", "next payload"))
	before = downloads.Load()
	if updated, err := patch.RefreshAssets(ctx, client, download.PatchURL, local, local, nil); updated || err != nil || downloads.Load() != before {
		t.Fatalf("manually imported manifest was downloaded again: updated=%v, err=%v", updated, err)
	}
}

type patchReleaseTransport func(*http.Request) (*http.Response, error)

func (roundTrip patchReleaseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return roundTrip(req)
}

func TestHostedPatchResumesAfterCancellation(t *testing.T) {
	const payload = "verified executable"
	archivePath := testutil.Zip(t, map[string]string{
		"Patches/manifest.json": patchReleaseManifest(t, patch.RGLReleaseID, payload),
		"Patches/gta_sa.exe":    payload,
	})
	bundle, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(bundle))
	split := len(bundle) / 2
	var downloads atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/s/patch/release":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"release_id": download.PatchChannel, "manifest_release_id": patch.RGLReleaseID,
				"version": "2.1", "sha256": digest, "size": len(bundle), "download_url": "https://" + r.Host + "/bundle.zip",
			})
		case "/bundle.zip":
			if downloads.Add(1) == 1 {
				w.Header().Set("Content-Length", fmt.Sprint(len(bundle)))
				_, _ = w.Write(bundle[:split])
				w.(http.Flusher).Flush()
				<-r.Context().Done()
				return
			}
			if got, want := r.Header.Get("Range"), fmt.Sprintf("bytes=%d-", split); got != want {
				t.Errorf("resume Range = %q, want %q", got, want)
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", split, len(bundle)-1, len(bundle)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(bundle[split:])
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	target := filepath.Join(t.TempDir(), "Patches")
	testutil.Write(t, target, "manifest.json", patchReleaseManifest(t, patch.ReleaseID, "previous executable"))
	testutil.Write(t, target, "gta_sa.exe", "previous executable")
	share := server.URL + "/s/patch"
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := &download.Client{HTTP: server.Client()}
	updated, err := patch.RefreshAssets(ctx, client, share, target, target, func(done, _ int64) {
		if done > 0 {
			cancel()
		}
	})
	if updated || !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted update = %t, %v", updated, err)
	}
	if got := testutil.Read(t, target, "gta_sa.exe"); got != "previous executable" {
		t.Fatalf("interrupted update replaced the old patches: %q", got)
	}
	updated, err = patch.RefreshAssets(t.Context(), &download.Client{HTTP: server.Client()}, share, target, target, nil)
	if err != nil || !updated || downloads.Load() != 2 || !patch.IsHostedInstall(target) {
		t.Fatalf("resumed update = %t, %v, requests=%d", updated, err, downloads.Load())
	}
	if got := testutil.Read(t, target, "gta_sa.exe"); got != payload {
		t.Fatalf("resumed update installed %q", got)
	}
	partials, err := filepath.Glob(filepath.Join(filepath.Dir(target), ".patch-download-*", "*.part"))
	if err != nil || len(partials) != 0 {
		t.Fatalf("completed update left partial files: %v, %v", partials, err)
	}
}
