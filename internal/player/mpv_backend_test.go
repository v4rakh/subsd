package player

import (
	"testing"

	"varakh.de/subsd/internal/mpv"
)

// fakeIPC answers audio-device-list and records Set calls.
type fakeIPC struct {
	mpv.IPC
	set map[string]any
}

func (f *fakeIPC) Get(property string) (any, error) {
	if property == "audio-device-list" {
		return []any{map[string]any{"name": "auto"}, map[string]any{"name": "pulse/speakers"}}, nil
	}
	return nil, nil
}

func (f *fakeIPC) Set(property string, value any) error {
	f.set[property] = value
	return nil
}

func TestMPVBackend_SetAudioDevice_OnlyListed(t *testing.T) {
	ipc := &fakeIPC{set: map[string]any{}}
	b := &MPVBackend{conn: ipc}

	if err := b.SetAudioDevice("pulse/speakers"); err != nil {
		t.Fatalf("listed device rejected: %v", err)
	}
	if err := b.SetAudioDevice("alsa/file:'/tmp/x',raw"); err == nil {
		t.Fatal("unlisted device accepted")
	}
	if got := ipc.set["audio-device"]; got != "pulse/speakers" {
		t.Errorf("audio-device = %v, want pulse/speakers", got)
	}
}
