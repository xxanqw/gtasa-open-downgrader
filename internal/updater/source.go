package updater

import "context"

// Build describes the installed build so a source can select its matching download.
type Build struct {
	OS       string
	Offline  bool
	AppImage bool
}

type Asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

type Update struct {
	Tag   string
	Asset *Asset // nil when the release has no compatible asset
}

// Source discovers releases for installations that use the in-app updater.
type Source interface {
	Latest(ctx context.Context, build Build) (Update, error)
}
