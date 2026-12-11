package updater

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xxanqw/gtasa-open-downgrader/internal/download"
	"github.com/xxanqw/gtasa-open-downgrader/internal/service"
)

func TestVersionComparison(t *testing.T) {
	for _, c := range []struct {
		candidate, current string
		want               bool
	}{{"v0.2.1", "v0.2.0", true}, {"v0.2.0", "v0.2.0", false}, {"v0.1.1", "v0.2.0", false}, {"latest", "v0.2.0", false}, {"v0.3.0-rc.1", "v0.3.0", false}, {"v0.3.0", "v0.3.0-rc.1", true}} {
		if Newer(c.candidate, c.current) != c.want {
			t.Fatal(c)
		}
	}
}

func TestManagedServiceEndpointsAreFirstParty(t *testing.T) {
	for _, endpoint := range []string{service.HealthURL, service.LatestReleaseURL, service.GitHubMetadataURL} {
		if !strings.HasPrefix(endpoint, "https://dwngrdr.xxanqw.me/api/v1/") || strings.Contains(endpoint, "1.1.1.1") || strings.Contains(endpoint, "api.github.com") {
			t.Fatalf("network service is not first-party: %s", endpoint)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func TestReleaseSourceVerifiesServiceBeforeReadingManagedRelease(t *testing.T) {
	var requests []string
	client := &download.Client{HTTP: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests = append(requests, request.Method+" "+request.URL.String())
		body := ""
		switch request.URL.String() {
		case service.HealthURL:
			if request.Method != http.MethodHead {
				t.Fatalf("health check used %s", request.Method)
			}
		case service.LatestReleaseURL:
			body = `{"tag_name":"v9.8.7","assets":[{"name":"gtasa-open-downgrader-linux.AppImage","browser_download_url":"https://example.com/downgrader","digest":"sha256:example","size":100}]}`
		default:
			t.Fatalf("unexpected update request: %s", request.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})}}
	var source Source = ReleaseSource{Client: client}
	release, err := source.Latest(context.Background(), Build{OS: "linux", AppImage: true})
	if err != nil || release.Tag != "v9.8.7" {
		t.Fatalf("managed update check failed: %+v, %v", release, err)
	}
	if len(requests) != 2 || !strings.HasPrefix(requests[0], "HEAD ") || !strings.HasPrefix(requests[1], "GET ") {
		t.Fatalf("unexpected update sequence: %v", requests)
	}
	if a := release.Asset; a == nil || a.URL != "https://example.com/downgrader" || a.Digest != "sha256:example" || a.Size != 100 {
		t.Fatalf("unexpected AppImage asset: %+v", a)
	}
}
func TestExactPlatformAndVariantSelection(t *testing.T) {
	assets := []Asset{{Name: "gtasa-open-downgrader-windows-offline.exe"}, {Name: "gtasa-open-downgrader-windows.exe"}, {Name: "gtasa-open-downgrader-linux-offline.AppImage"}, {Name: "gtasa-open-downgrader-linux.AppImage"}, {Name: "gtasa-open-downgrader-linux"}, {Name: "gtasa-open-downgrader-linux-x86_64.tar.gz"}}
	for _, c := range []struct {
		system            string
		offline, appimage bool
		want              string
	}{{"windows", false, false, "gtasa-open-downgrader-windows.exe"}, {"windows", true, false, "gtasa-open-downgrader-windows-offline.exe"}, {"linux", true, true, "gtasa-open-downgrader-linux-offline.AppImage"}, {"linux", false, false, "gtasa-open-downgrader-linux"}} {
		a := selectReleaseAsset(assets, Build{OS: c.system, Offline: c.offline, AppImage: c.appimage})
		if a == nil || a.Name != c.want {
			t.Fatal(a, c)
		}
	}
	if a := selectReleaseAsset([]Asset{{Name: "gtasa-open-downgrader-windows-offline.exe"}}, Build{OS: "windows"}); a != nil {
		t.Fatal("fell back to wrong variant")
	}
}
func TestPrepareChecksDigestAndPreservesRunningBinary(t *testing.T) {
	body := []byte("MZ\x00\x00new executable")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer s.Close()
	root := t.TempDir()
	target := filepath.Join(root, "app.exe")
	os.WriteFile(target, []byte("old"), 0755)
	a := Asset{URL: s.URL, Size: int64(len(body)), Digest: "sha256:bad"}
	if _, e := Prepare(context.Background(), download.New(), a, target, nil); e == nil {
		t.Fatal("bad digest accepted")
	}
	a.Digest = fmt.Sprintf("sha256:%x", sha256.Sum256(body))
	staged, e := Prepare(context.Background(), download.New(), a, target, nil)
	if runtime.GOOS == "darwin" {
		if e == nil || !strings.Contains(e.Error(), "replacing the application bundle") || staged != "" {
			t.Fatal("macOS allowed staging an executable-only update")
		}
		return
	}
	if e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(target)
	if string(b) != "old" {
		t.Fatal("running binary changed before helper")
	}
	b, _ = os.ReadFile(staged)
	if string(b) != string(body) {
		t.Fatal("bad staged update")
	}
}
