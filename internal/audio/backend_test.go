package audio

import "testing"

func TestClampPercent(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{input: -5, want: 0},
		{input: 0, want: 0},
		{input: 45, want: 45},
		{input: 100, want: 100},
		{input: 105, want: 100},
	}

	for _, test := range tests {
		if got := ClampPercent(test.input); got != test.want {
			t.Errorf("ClampPercent(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestDeviceVolume(t *testing.T) {
	tests := []struct {
		volume float64
		want   int
	}{
		{volume: -0.2, want: 0},
		{volume: 0, want: 0},
		{volume: 0.004, want: 0},
		{volume: 0.005, want: 1},
		{volume: 0.456, want: 46},
		{volume: 1, want: 100},
		{volume: 1.3, want: 100},
	}
	for _, test := range tests {
		device := Device{Output: &OutputState{Volume: &test.volume}}
		if got, ok := device.Volume(); !ok || got != test.want {
			t.Errorf("Volume() of %v = %d, %t, want %d, true", test.volume, got, ok, test.want)
		}
	}
	for name, device := range map[string]Device{"no output": {}, "fixed level": {Output: &OutputState{}}} {
		if _, ok := device.Volume(); ok {
			t.Errorf("%s: Volume() reported a volume", name)
		}
	}
}

func TestDeviceMuted(t *testing.T) {
	for _, want := range []bool{true, false} {
		device := Device{Output: &OutputState{Muted: &want}}
		if got, ok := device.Muted(); !ok || got != want {
			t.Errorf("Muted() = %t, %t, want %t, true", got, ok, want)
		}
	}
	for name, device := range map[string]Device{"no output": {}, "no mute": {Output: &OutputState{}}} {
		if _, ok := device.Muted(); ok {
			t.Errorf("%s: Muted() reported a state", name)
		}
	}
}

func TestOutputsKeepsLiveOutputsAndCleansNames(t *testing.T) {
	devices := []Device{
		{UID: "speakers", Name: "Speakers\x1b[31m", IsAlive: true, Output: &OutputState{}},
		{UID: "mic", Name: "Mic", IsAlive: true},
		{UID: "gone", Name: "Gone", Output: &OutputState{}},
		{UID: "phones", Name: "Phones", IsAlive: true, Output: &OutputState{}},
	}
	got := Outputs(devices)
	if len(got) != 2 || got[0].UID != "speakers" || got[1].UID != "phones" {
		t.Fatalf("Outputs = %#v, want speakers then phones", got)
	}
	if got[0].Name != "Speakers[31m" {
		t.Fatalf("name = %q, want the escape stripped", got[0].Name)
	}
	if devices[0].Name != "Speakers\x1b[31m" {
		t.Fatal("Outputs changed the caller's slice")
	}
}
