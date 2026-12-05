package satellite

import (
	"errors"
	"testing"
	"time"
)

func TestRegistry_SetActiveDevice_OnlyReported(t *testing.T) {
	reg := NewRegistry()
	rs := newRemoteSatellite("kitchen", []AudioDevice{{ID: "auto", Name: "Autoselect"}, {ID: "pulse/speakers", Name: "Speakers"}}, nil, time.Minute, time.Minute)
	t.Cleanup(rs.Close)
	if err := reg.Register(rs); err != nil {
		t.Fatal(err)
	}

	if err := reg.SetActiveDevice("kitchen", "pulse/speakers"); err != nil {
		t.Errorf("reported device rejected: %v", err)
	}
	if err := reg.SetActiveDevice("kitchen", "alsa/file:'/tmp/x'"); !errors.Is(err, ErrUnknownDevice) {
		t.Errorf("got %v, want ErrUnknownDevice", err)
	}
	if n := len(rs.cmdCh); n != 1 {
		t.Errorf("%d commands sent, want 1", n)
	}
}

func TestRegistry_SetActiveDevice_NoListYet(t *testing.T) {
	reg := NewRegistry()
	rs := newRemoteSatellite("kitchen", nil, nil, time.Minute, time.Minute)
	t.Cleanup(rs.Close)
	if err := reg.Register(rs); err != nil {
		t.Fatal(err)
	}
	if err := reg.SetActiveDevice("kitchen", "anything"); err != nil {
		t.Errorf("without a reported list the satellite decides, got %v", err)
	}
}
