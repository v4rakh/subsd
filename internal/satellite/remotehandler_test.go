package satellite

import (
	"sync"
	"testing"

	"varakh.de/subsd/internal/player"
)

// recordingBackend records loaded URLs; unused methods are no-ops.
type recordingBackend struct {
	mu     sync.Mutex
	loaded []string
}

func (b *recordingBackend) IsLocal() bool { return true }
func (b *recordingBackend) PlayURL(t player.Track, _ float64) {
	b.mu.Lock()
	b.loaded = append(b.loaded, t.StreamURL)
	b.mu.Unlock()
}
func (b *recordingBackend) Pause()                                         {}
func (b *recordingBackend) Resume(player.Track, float64)                   {}
func (b *recordingBackend) Seek(float64)                                   {}
func (b *recordingBackend) SetVolume(int)                                  {}
func (b *recordingBackend) SetReplayGain(string)                           {}
func (b *recordingBackend) GetAudioDevices() ([]player.AudioDevice, error) { return nil, nil }
func (b *recordingBackend) GetAudioDevice() string                         { return "" }
func (b *recordingBackend) SetAudioDevice(string) error                    { return nil }
func (b *recordingBackend) Stop()                                          {}
func (b *recordingBackend) Close()                                         {}

func TestRemoteHandler_PlayOnlyHTTP(t *testing.T) {
	backend := &recordingBackend{}
	h := NewRemoteHandler(player.New(backend))

	for _, u := range []string{"file:///etc/passwd", "edl://x", "/etc/passwd", "https://music.example/rest/stream?id=1"} {
		h.HandleCommand(Command{Type: CmdPlay, ID: "1", URL: u})
	}

	backend.mu.Lock()
	defer backend.mu.Unlock()
	if len(backend.loaded) != 1 || backend.loaded[0] != "https://music.example/rest/stream?id=1" {
		t.Errorf("loaded %v, want only the https URL", backend.loaded)
	}
}
