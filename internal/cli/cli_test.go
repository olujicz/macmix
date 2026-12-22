package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/olujicz/macmix/internal/audio"
)

type fakeBackend struct {
	devices []audio.Device
	listErr error
	setErr  error
	calls   []string
	// afterList, when set, runs after List has handed out its copies, to
	// change the audio state behind a command's back.
	afterList func(*fakeBackend)
}

func (f *fakeBackend) List(context.Context) ([]audio.Device, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	if f.afterList != nil {
		defer f.afterList(f)
	}
	// Hand out copies so a command's local edits cannot leak back.
	out := make([]audio.Device, len(f.devices))
	for i, d := range f.devices {
		state := *d.Output
		d.Output = &state
		out[i] = d
	}
	return out, nil
}

func (f *fakeBackend) find(uid string) *audio.Device {
	for i := range f.devices {
		if f.devices[i].UID == uid {
			return &f.devices[i]
		}
	}
	return nil
}

func (f *fakeBackend) SetDefaultOutput(_ context.Context, uid string) error {
	f.calls = append(f.calls, "default "+uid)
	for i := range f.devices {
		f.devices[i].IsDefaultOutput = f.devices[i].UID == uid
	}
	return f.setErr
}

func (f *fakeBackend) SetVolume(_ context.Context, uid string, percent int) error {
	f.calls = append(f.calls, "volume "+uid+" "+itoa(percent))
	if f.setErr != nil {
		return f.setErr
	}
	v := float64(percent) / 100
	f.find(uid).Output.Volume = &v
	return nil
}

func (f *fakeBackend) SetMute(_ context.Context, uid string, muted bool) error {
	f.calls = append(f.calls, "mute "+uid+" "+strconv.FormatBool(muted))
	f.find(uid).Output.Muted = &muted
	return nil
}

func itoa(n int) string { return strconv.Itoa(n) }

func output(uid, name string, isDefault bool, volume int, muted bool) audio.Device {
	v := float64(volume) / 100
	m := muted
	return audio.Device{UID: uid, Name: name, IsDefaultOutput: isDefault, IsAlive: true,
		Output: &audio.OutputState{Channels: 2, Volume: &v, Muted: &m}}
}

func newFake() *fakeBackend {
	tv := audio.Device{UID: "tv", Name: "LG TV", IsAlive: true, Output: &audio.OutputState{Channels: 2}}
	f := &fakeBackend{devices: []audio.Device{
		output("mbp", "MacBook Pro Speakers", true, 50, false),
		output("pods", "Zoran’s AirPods Pro", false, 30, true),
		tv,
		output("gone", "Unplugged DAC", false, 10, false),
	}}
	// A device that went away must never be listed or matched.
	f.devices[3].IsAlive = false
	return f
}

func run(t *testing.T, f *fakeBackend, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(context.Background(), f, args, &out, &errOut, Options{Version: "v1.2.3", Environ: []string{"NO_COLOR=1"}})
	return code, out.String(), errOut.String()
}

func volumeOfUID(f *fakeBackend, uid string) int {
	v, _ := volumeOf(*f.find(uid))
	return v
}

func mutedOfUID(f *fakeBackend, uid string) bool {
	m, _ := mutedOf(*f.find(uid))
	return m
}

func TestVolumeChanges(t *testing.T) {
	cases := []struct {
		args []string
		uid  string
		want int
	}{
		{[]string{"up"}, "mbp", 55},
		{[]string{"down"}, "mbp", 45},
		{[]string{"up", "20"}, "mbp", 70},
		{[]string{"down", "80"}, "mbp", 0},
		{[]string{"up", "+60"}, "mbp", 100},
		{[]string{"volume", "40"}, "mbp", 40},
		{[]string{"volume", "40%"}, "mbp", 40},
		{[]string{"vol", "+10"}, "mbp", 60},
		{[]string{"volume", "-10"}, "mbp", 40},
		{[]string{"volume", "up", "3"}, "mbp", 53},
		{[]string{"volume", "down"}, "mbp", 45},
		{[]string{"volume", "max"}, "mbp", 100},
		{[]string{"volume", "-10", "-d", "airpods"}, "pods", 20},
		{[]string{"-d", "2", "volume", "70"}, "pods", 70},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			f := newFake()
			code, _, stderr := run(t, f, tc.args...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			if got := volumeOfUID(f, tc.uid); got != tc.want {
				t.Fatalf("volume of %s = %d, want %d", tc.uid, got, tc.want)
			}
		})
	}
}

func TestVolumePrintsBareLevel(t *testing.T) {
	code, stdout, _ := run(t, newFake(), "volume")
	if code != 0 || stdout != "50\n" {
		t.Fatalf("got exit %d, %q", code, stdout)
	}
}

func TestUpUnmutesButDownDoesNot(t *testing.T) {
	f := newFake()
	run(t, f, "down", "-d", "airpods")
	if !mutedOfUID(f, "pods") {
		t.Fatal("down unmuted the output")
	}
	run(t, f, "up", "-d", "airpods")
	if mutedOfUID(f, "pods") {
		t.Fatal("up left the output muted")
	}
}

// At full volume there is no higher level to reach, but turning it up still
// asks for sound.
func TestUpUnmutesAtFullVolume(t *testing.T) {
	for _, args := range [][]string{{"up"}, {"volume", "+10"}} {
		f := &fakeBackend{devices: []audio.Device{output("mbp", "MacBook Pro Speakers", true, 100, true)}}
		run(t, f, args...)
		if mutedOfUID(f, "mbp") || volumeOfUID(f, "mbp") != 100 {
			t.Errorf("%v at 100%%: muted=%t volume=%d, want unmuted at 100", args, mutedOfUID(f, "mbp"), volumeOfUID(f, "mbp"))
		}
	}
	f := &fakeBackend{devices: []audio.Device{output("mbp", "MacBook Pro Speakers", true, 100, true)}}
	run(t, f, "up", "0")
	if !mutedOfUID(f, "mbp") {
		t.Error("up 0 unmuted the output")
	}
}

func TestMuteIsIdempotent(t *testing.T) {
	f := newFake()
	run(t, f, "mute")
	run(t, f, "mute")
	if !mutedOfUID(f, "mbp") {
		t.Fatalf("mute twice left the output unmuted; calls=%v", f.calls)
	}
	run(t, f, "unmute")
	run(t, f, "unmute")
	if mutedOfUID(f, "mbp") {
		t.Fatalf("unmute twice left the output muted; calls=%v", f.calls)
	}
	run(t, f, "toggle")
	if !mutedOfUID(f, "mbp") {
		t.Fatal("toggle did not mute")
	}
}

// An output without a main mute control can have only some channels muted. It
// reads as one state, so matching that state does not prove every channel is
// there: mute and unmute must reach the backend either way.
func TestMuteAndUnmuteWriteEvenWhenTheStateAlreadyMatches(t *testing.T) {
	for command, uid := range map[string]string{"unmute": "mbp", "mute": "pods"} {
		t.Run(command, func(t *testing.T) {
			f := newFake()
			want := "mute " + uid + " " + strconv.FormatBool(command == "mute")
			if code, _, stderr := run(t, f, command, "-d", uid); code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			if len(f.calls) != 1 || f.calls[0] != want {
				t.Fatalf("calls = %v, want [%s]", f.calls, want)
			}
		})
	}
}

func TestMuteWritesTheWantedStateWhenItChangedAfterTheRead(t *testing.T) {
	// Another app flips mute between the command's read and its write. A
	// toggle would then undo what was asked; writing the wanted state cannot.
	for _, tc := range []struct {
		command string
		want    bool
	}{
		{command: "mute", want: true},
		{command: "unmute", want: false},
	} {
		t.Run(tc.command, func(t *testing.T) {
			f := newFake()
			listed := !tc.want
			f.find("mbp").Output.Muted = &listed
			f.afterList = func(f *fakeBackend) {
				flipped := tc.want
				f.find("mbp").Output.Muted = &flipped
			}
			if code, _, stderr := run(t, f, tc.command); code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			if got := mutedOfUID(f, "mbp"); got != tc.want {
				t.Fatalf("muted = %t after %s, want %t", got, tc.command, tc.want)
			}
		})
	}
}

func TestUseFindsOutputs(t *testing.T) {
	cases := map[string]string{
		"airpods":              "pods",
		"AIRPODS":              "pods",
		"zoran's airpods":      "pods",
		"pro speak":            "mbp",
		"3":                    "tv",
		"MacBook Pro Speakers": "mbp",
		"tv":                   "tv",
	}
	for query, uid := range cases {
		t.Run(query, func(t *testing.T) {
			f := newFake()
			code, _, stderr := run(t, f, append([]string{"use"}, strings.Fields(query)...)...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			if !f.find(uid).IsDefaultOutput {
				t.Fatalf("%q did not switch to %s; calls %v", query, uid, f.calls)
			}
		})
	}
}

func TestOutputsSharingANameMustBePickedByNumberOrUID(t *testing.T) {
	twins := func() *fakeBackend {
		f := newFake()
		f.devices[2].Name = "MacBook Pro Speakers"
		return f
	}

	f := twins()
	code, _, stderr := run(t, f, "use", "macbook pro speakers")
	if code != exitUsage || !strings.Contains(stderr, "outputs 1 and 3 are both named") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if len(f.calls) != 0 {
		t.Fatalf("an ambiguous name still wrote: %v", f.calls)
	}

	for _, query := range []string{"3", "tv"} {
		f := twins()
		if code, _, stderr := run(t, f, "use", query); code != 0 || !f.find("tv").IsDefaultOutput {
			t.Fatalf("use %s: exit %d, stderr %q, calls %v", query, code, stderr, f.calls)
		}
	}
}

func TestExactUIDBeatsAnotherOutputsName(t *testing.T) {
	f := newFake()
	f.devices[1].Name = "tv" // listed before the output whose UID is "tv"
	if code, _, stderr := run(t, f, "use", "tv"); code != 0 || !f.find("tv").IsDefaultOutput {
		t.Fatalf("exit %d, stderr %q, calls %v", code, stderr, f.calls)
	}
}

func TestUseAlreadyDefaultDoesNotWrite(t *testing.T) {
	f := newFake()
	if code, _, _ := run(t, f, "use", "macbook"); code != 0 || len(f.calls) != 0 {
		t.Fatalf("exit %d, calls %v", code, f.calls)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := map[string]struct {
		args []string
		want string
	}{
		"ambiguous":       {[]string{"use", "pro"}, "matches MacBook Pro Speakers, Zoran’s AirPods Pro"},
		"no match":        {[]string{"use", "hdmi"}, "no output matches"},
		"dead device":     {[]string{"use", "dac"}, "no output matches"},
		"bad number":      {[]string{"use", "9"}, "there is no output 9"},
		"no output named": {[]string{"use"}, "which output?"},
		"typo":            {[]string{"volme"}, `Did you mean "volume"?`},
		"bad level":       {[]string{"volume", "loud"}, "is not a volume"},
		"too loud":        {[]string{"volume", "150"}, "is not a volume"},
		"empty level":     {[]string{"volume", ""}, "is not a volume"},
		"empty step":      {[]string{"up", ""}, "is not a volume"},
		"unknown flag":    {[]string{"up", "--fast"}, "unknown flag"},
		"extra args":      {[]string{"mute", "now"}, "takes no arguments"},
		"device no value": {[]string{"up", "-d"}, "needs an output name"},
		"no shell":        {[]string{"completion", "tcsh"}, "no completion"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFake()
			code, _, stderr := run(t, f, tc.args...)
			if code != exitUsage || !strings.Contains(stderr, tc.want) {
				t.Fatalf("exit %d, stderr %q, want %q", code, stderr, tc.want)
			}
			if len(f.calls) != 0 {
				t.Fatalf("a usage error still wrote: %v", f.calls)
			}
		})
	}
}

func TestFixedVolumeFailsClearly(t *testing.T) {
	f := newFake()
	code, _, stderr := run(t, f, "up", "-d", "tv")
	if code != exitError || !strings.Contains(stderr, "LG TV has a fixed volume") || len(f.calls) != 0 {
		t.Fatalf("exit %d, stderr %q, calls %v", code, stderr, f.calls)
	}
	code, _, stderr = run(t, f, "mute", "-d", "tv")
	if code != exitError || !strings.Contains(stderr, "cannot be muted") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

func TestBackendErrorsExitOne(t *testing.T) {
	f := newFake()
	f.setErr = errors.New("kAudioHardwareUnknownPropertyError")
	code, _, stderr := run(t, f, "volume", "20")
	if code != exitError || !strings.Contains(stderr, "could not set the volume of MacBook Pro Speakers") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}

	f = newFake()
	f.listErr = errors.New("boom")
	if code, _, stderr := run(t, f, "status"); code != exitError || !strings.Contains(stderr, "could not read audio outputs") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

func TestNoDefaultOutput(t *testing.T) {
	f := newFake()
	f.devices[0].IsDefaultOutput = false
	code, _, stderr := run(t, f, "up")
	if code != exitError || !strings.Contains(stderr, "macmix use") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

func TestStatusAndList(t *testing.T) {
	_, stdout, _ := run(t, newFake(), "status")
	if want := "MacBook Pro Speakers  ██████████░░░░░░░░░░  50%\n"; stdout != want {
		t.Fatalf("status = %q, want %q", stdout, want)
	}

	_, stdout, _ = run(t, newFake(), "ls")
	want := "1 ● MacBook Pro Speakers  ██████████░░░░░░░░░░  50%\n" +
		"2   Zoran’s AirPods Pro   ██████░░░░░░░░░░░░░░  30%  muted\n" +
		"3   LG TV                 fixed volume\n"
	if stdout != want {
		t.Fatalf("list =\n%s\nwant\n%s", stdout, want)
	}

	_, stdout, _ = run(t, newFake(), "list", "--names")
	if stdout != "MacBook Pro Speakers\nZoran’s AirPods Pro\nLG TV\n" {
		t.Fatalf("names = %q", stdout)
	}
}

func TestDeviceNamesCannotEscapeTheTerminal(t *testing.T) {
	csi := string(rune(0x9b))       // the one-byte C1 form of ESC [
	rlo := string(rune(0x202e))     // right-to-left override
	lineSep := string(rune(0x2028)) // Unicode line separator
	f := newFake()
	f.devices[1].Name = "Evil\x1b]0;pwned\x07\nPods" + csi + "2J" + rlo + lineSep
	for _, args := range [][]string{{"list"}, {"list", "--names"}, {"status", "-d", "evil"}, {"use", "pro"}} {
		_, stdout, stderr := run(t, f, args...)
		for _, text := range []string{stdout, stderr} {
			if strings.ContainsAny(text, "\x1b\x07"+csi+rlo+lineSep) || strings.Contains(text, "Evil\n") {
				t.Fatalf("%v leaked a control character: %q", args, text)
			}
		}
	}
	if _, stdout, _ := run(t, f, "status", "-d", "evil pods"); !strings.HasPrefix(stdout, "Evil]0;pwnedPods2J") {
		t.Fatalf("cleaned name did not match: %q", stdout)
	}
}

func TestJSON(t *testing.T) {
	_, stdout, _ := run(t, newFake(), "--json")
	var item deviceJSON
	if err := json.Unmarshal([]byte(stdout), &item); err != nil {
		t.Fatal(err)
	}
	if item.Name != "MacBook Pro Speakers" || !item.Default || item.Volume == nil || *item.Volume != 50 {
		t.Fatalf("status json = %+v", item)
	}

	_, stdout, _ = run(t, newFake(), "list", "-j")
	var items []deviceJSON
	if err := json.Unmarshal([]byte(stdout), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[2].Volume != nil || items[2].Muted != nil || items[1].Index != 2 {
		t.Fatalf("list json = %+v", items)
	}
}

func TestQuietPrintsNothing(t *testing.T) {
	for _, args := range [][]string{
		{"up", "-q"},
		{"status", "-q"},
		{"volume", "-q"},
		{"volume", "-q", "--json"},
		{"list", "-q"},
		{"list", "-q", "--names"},
		{"list", "-q", "--json"},
		{"version", "-q"},
	} {
		if code, stdout, stderr := run(t, newFake(), args...); code != 0 || stdout != "" || stderr != "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
}

func TestQuietStillPrintsErrorsAndHelp(t *testing.T) {
	if code, _, stderr := run(t, newFake(), "volume", "-q", "-d", "tv"); code != exitError || !strings.Contains(stderr, "fixed volume") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if _, stdout, _ := run(t, newFake(), "-q", "--help"); !strings.Contains(stdout, "use <output>") {
		t.Fatalf("help = %q", stdout)
	}
}

func TestCompletionScriptsOfferNames(t *testing.T) {
	for shell, want := range map[string]string{"fish": "-l names", "zsh": "'--names[", "bash": "--names"} {
		script := ""
		_, script, _ = run(t, newFake(), "completion", shell)
		found := false
		for line := range strings.Lines(script) {
			// Every script also calls "macmix list --names" to fill in outputs.
			if strings.Contains(line, want) && !strings.Contains(line, "macmix list") {
				found = true
			}
		}
		if !found {
			t.Errorf("%s completion does not offer --names", shell)
		}
	}
}

// The script is loaded the way its own comment and the README say to.
func TestBashCompletionLoadsAndCompletes(t *testing.T) {
	bash, err := exec.LookPath("/bin/bash")
	if err != nil {
		t.Skip("no /bin/bash on this host")
	}
	_, script, _ := run(t, newFake(), "completion", "bash")
	if !strings.Contains(script, `eval "$(macmix completion bash)"`) {
		t.Error("the bash script does not document the eval form, the only one bash 3.2 can load")
	}
	for line, want := range map[string]string{
		"macmix vol":      "volume",
		"macmix list --n": "--names",
		"macmix up --n":   "",
	} {
		words := strings.Fields(line)
		test := `eval "$1"; shift; COMP_WORDS=("$@"); COMP_CWORD=$(($# - 1)); _macmix; echo "${COMPREPLY[*]}"`
		out, err := exec.Command(bash, append([]string{"--norc", "-c", test, "bash", script}, words...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%q: %v: %s", line, err, out)
		}
		if got := strings.TrimSpace(string(out)); got != want {
			t.Errorf("completing %q = %q, want %q", line, got, want)
		}
	}
}

func TestHelpVersionCompletion(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"-h"}, {"up", "--help"}} {
		if code, stdout, _ := run(t, newFake(), args...); code != 0 || !strings.Contains(stdout, "use <output>") {
			t.Fatalf("%v: exit %d, %q", args, code, stdout)
		}
	}
	for _, args := range [][]string{{"version"}, {"--version"}, {"-version"}} {
		if _, stdout, _ := run(t, newFake(), args...); stdout != "macmix v1.2.3\n" {
			t.Fatalf("%v: %q", args, stdout)
		}
	}
	for shell, want := range map[string]string{"fish": "complete -c macmix", "zsh": "#compdef macmix", "bash": "complete -F _macmix macmix"} {
		if code, stdout, _ := run(t, newFake(), "completion", shell); code != 0 || !strings.Contains(stdout, want) {
			t.Fatalf("%s: exit %d", shell, code)
		}
	}
}
