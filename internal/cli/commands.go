package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/olujicz/macmix/internal/audio"
)

// outputs lists the live outputs in the same order as the mixer, so the
// numbers "macmix list" prints match the mixer's columns.
func (r *runner) outputs() ([]audio.Device, error) {
	devices, err := r.backend.List(r.ctx)
	if err != nil {
		return nil, fmt.Errorf("could not read audio outputs: %w", err)
	}
	outputs := audio.Outputs(devices)
	if len(outputs) == 0 {
		return nil, errors.New("no audio outputs found")
	}
	return outputs, nil
}

// target is the output a command acts on: the --device match, or else the
// current default output.
func (r *runner) target() (audio.Device, error) {
	outputs, err := r.outputs()
	if err != nil {
		return audio.Device{}, err
	}
	if r.device != "" {
		return findOutput(outputs, r.device)
	}
	for _, device := range outputs {
		if device.IsDefaultOutput {
			return device, nil
		}
	}
	return audio.Device{}, errors.New("no default output is set. Pick one with 'macmix use <output>'")
}

// findOutput resolves what a person typed to one output. It accepts the
// number from "macmix list", the exact UID or name, or words that all appear
// in exactly one name, so "airpods" or "pro speak" is enough. Two outputs can
// share a name, so a name that fits several is an error, never a guess.
func findOutput(outputs []audio.Device, query string) (audio.Device, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return audio.Device{}, usagef("which output? Run 'macmix list' to see them")
	}
	if n, err := strconv.Atoi(query); err == nil {
		if n >= 1 && n <= len(outputs) {
			return outputs[n-1], nil
		}
		return audio.Device{}, usagef("there is no output %d. Pick 1 to %d from 'macmix list'", n, len(outputs))
	}
	for _, device := range outputs {
		if device.UID == query {
			return device, nil
		}
	}
	var named []int
	for i, device := range outputs {
		if strings.EqualFold(device.Name, query) {
			named = append(named, i)
		}
	}
	if len(named) == 1 {
		return outputs[named[0]], nil
	}
	if len(named) > 1 {
		return audio.Device{}, sharedNameError(query, named)
	}

	words := strings.Fields(normalize(query))
	var matches []audio.Device
	for _, device := range outputs {
		name := normalize(device.Name)
		all := true
		for _, word := range words {
			if !strings.Contains(name, word) {
				all = false
				break
			}
		}
		if all {
			matches = append(matches, device)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return audio.Device{}, usagef("no output matches %q. Run 'macmix list' to see them", query)
	}
	names := make([]string, len(matches))
	for i, device := range matches {
		names[i] = device.Name
	}
	return audio.Device{}, usagef("%q matches %s. Be more specific, or use the number from 'macmix list'",
		query, strings.Join(names, ", "))
}

// sharedNameError lists the numbers of the outputs at indexes, which all have
// the same name.
func sharedNameError(name string, indexes []int) error {
	numbers := make([]string, len(indexes))
	for i, index := range indexes {
		numbers[i] = strconv.Itoa(index + 1)
	}
	last := len(numbers) - 1
	quantifier := "both"
	if len(numbers) > 2 {
		quantifier = "all"
	}
	return usagef("outputs %s and %s are %s named %q. Use the number from 'macmix list'",
		strings.Join(numbers[:last], ", "), numbers[last], quantifier, name)
}

// normalize folds case and the typographic apostrophe macOS puts in names
// such as "Zoran’s AirPods", so a typed ' still matches.
func normalize(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "’", "'"))
}

func volumeOf(device audio.Device) (int, bool) {
	if device.Output == nil {
		return 0, false
	}
	return audio.Percent(device.Output.Volume)
}

func mutedOf(device audio.Device) (muted, ok bool) {
	if device.Output == nil || device.Output.Muted == nil {
		return false, false
	}
	return *device.Output.Muted, true
}

func (r *runner) status(args []string) error {
	if err := noArgs("status", args); err != nil {
		return err
	}
	device, err := r.target()
	if err != nil {
		return err
	}
	return r.report(device)
}

func (r *runner) list(args []string) error {
	if err := noArgs("list", args); err != nil {
		return err
	}
	outputs, err := r.outputs()
	if err != nil {
		return err
	}
	switch {
	case r.names:
		for _, device := range outputs {
			fmt.Fprintln(r.out, device.Name)
		}
	case r.json:
		items := make([]deviceJSON, len(outputs))
		for i, device := range outputs {
			items[i] = toJSON(i+1, device)
		}
		return r.writeJSON(items)
	default:
		r.printList(outputs)
	}
	return nil
}

// volume handles every spelling of a volume change:
//
//	macmix volume          print the level, bare, for scripts
//	macmix volume 40       set 40%
//	macmix volume +10      up 10
//	macmix volume -10      down 10
//	macmix volume up [n]   up n, default 5
//	macmix volume down [n] down n
//	macmix volume max      100%
func (r *runner) volume(args []string) error {
	if len(args) == 0 {
		device, err := r.target()
		if err != nil {
			return err
		}
		if r.json {
			return r.writeJSON(toJSON(0, device))
		}
		percent, ok := volumeOf(device)
		if !ok {
			return fixedVolumeError(device)
		}
		fmt.Fprintln(r.out, percent)
		return nil
	}

	switch strings.ToLower(args[0]) {
	case "up", "louder":
		return r.up(args[1:])
	case "down", "quieter":
		return r.down(args[1:])
	case "max", "full":
		if err := noArgs("volume max", args[1:]); err != nil {
			return err
		}
		return r.changeVolume(func(int) int { return 100 })
	}
	if len(args) > 1 {
		return usagef("volume takes one level, got %q", strings.Join(args, " "))
	}

	arg := args[0]
	if strings.HasPrefix(arg, "+") || strings.HasPrefix(arg, "-") {
		delta, err := parsePercent(arg[1:])
		if err != nil {
			return err
		}
		if arg[0] == '-' {
			delta = -delta
		}
		return r.changeVolume(func(current int) int { return current + delta })
	}
	level, err := parsePercent(arg)
	if err != nil {
		return err
	}
	return r.changeVolume(func(int) int { return level })
}

func (r *runner) up(args []string) error   { return r.step(args, 1) }
func (r *runner) down(args []string) error { return r.step(args, -1) }

func (r *runner) step(args []string, sign int) error {
	step := defaultStep
	switch len(args) {
	case 0:
	case 1:
		var err error
		if step, err = parsePercent(strings.TrimPrefix(args[0], "+")); err != nil {
			return err
		}
	default:
		return usagef("expected one step, got %q", strings.Join(args, " "))
	}
	return r.changeVolume(func(current int) int { return current + sign*step })
}

func parsePercent(text string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(text), "%"))
	if err != nil || n < 0 || n > 100 {
		return 0, usagef("%q is not a volume. Use a number from 0 to 100", text)
	}
	return n, nil
}

// changeVolume sets the target output to next(current). Turning the volume
// up also unmutes, like the volume keys on a Mac keyboard, and does so at 100%
// too, where the level itself cannot rise.
func (r *runner) changeVolume(next func(current int) int) error {
	device, err := r.target()
	if err != nil {
		return err
	}
	current, ok := volumeOf(device)
	if !ok {
		return fixedVolumeError(device)
	}
	wanted := next(current)
	level := audio.ClampPercent(wanted)
	if err := r.backend.SetVolume(r.ctx, device.UID, level); err != nil {
		return fmt.Errorf("could not set the volume of %s: %w", device.Name, err)
	}
	volume := float64(level) / 100
	device.Output.Volume = &volume

	if muted, ok := mutedOf(device); ok && muted && wanted > current {
		if err := r.backend.SetMute(r.ctx, device.UID, false); err != nil {
			return fmt.Errorf("could not unmute %s: %w", device.Name, err)
		}
		unmuted := false
		device.Output.Muted = &unmuted
	}
	return r.report(device)
}

func fixedVolumeError(device audio.Device) error {
	return fmt.Errorf("%s has a fixed volume. Change it on the device itself", device.Name)
}

type muteChange int

const (
	muteOn muteChange = iota
	muteOff
	muteToggle
)

func (r *runner) mute(args []string) error   { return r.setMute("mute", args, muteOn) }
func (r *runner) unmute(args []string) error { return r.setMute("unmute", args, muteOff) }
func (r *runner) toggle(args []string) error { return r.setMute("toggle", args, muteToggle) }

// setMute writes the wanted state, never a toggle, so "macmix mute" leaves
// the output muted even if its state changed after it was read. It writes even
// when the state it read already matches: an output can have only some of its
// channels muted, which that one state cannot show.
func (r *runner) setMute(name string, args []string, change muteChange) error {
	if err := noArgs(name, args); err != nil {
		return err
	}
	device, err := r.target()
	if err != nil {
		return err
	}
	muted, ok := mutedOf(device)
	if !ok {
		return fmt.Errorf("%s cannot be muted from software", device.Name)
	}
	want := change == muteOn || (change == muteToggle && !muted)
	if err := r.backend.SetMute(r.ctx, device.UID, want); err != nil {
		return fmt.Errorf("could not %s %s: %w", name, device.Name, err)
	}
	device.Output.Muted = &want
	return r.report(device)
}

func (r *runner) use(args []string) error {
	query := strings.Join(args, " ")
	if query == "" {
		query = r.device
	}
	if query == "" {
		return usagef("which output? For example: macmix use airpods. Run 'macmix list' to see them")
	}
	outputs, err := r.outputs()
	if err != nil {
		return err
	}
	device, err := findOutput(outputs, query)
	if err != nil {
		return err
	}
	if !device.IsDefaultOutput {
		if err := r.backend.SetDefaultOutput(r.ctx, device.UID); err != nil {
			return fmt.Errorf("could not switch to %s: %w", device.Name, err)
		}
		device.IsDefaultOutput = true
	}
	return r.report(device)
}

// deviceJSON is the stable shape of --json output. Volume and muted are null
// when the output does not expose that control.
type deviceJSON struct {
	Index    int    `json:"index,omitempty"`
	Name     string `json:"name"`
	UID      string `json:"uid"`
	Default  bool   `json:"default"`
	Volume   *int   `json:"volume"`
	Muted    *bool  `json:"muted"`
	Channels int    `json:"channels"`
}

func toJSON(index int, device audio.Device) deviceJSON {
	item := deviceJSON{Index: index, Name: device.Name, UID: device.UID, Default: device.IsDefaultOutput}
	if percent, ok := volumeOf(device); ok {
		item.Volume = &percent
	}
	if muted, ok := mutedOf(device); ok {
		item.Muted = &muted
	}
	if device.Output != nil {
		item.Channels = device.Output.Channels
	}
	return item
}

func (r *runner) writeJSON(value any) error {
	encoder := json.NewEncoder(r.out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// report prints the state of one output after a command.
func (r *runner) report(device audio.Device) error {
	if r.json {
		return r.writeJSON(toJSON(0, device))
	}
	fmt.Fprintln(r.out, r.deviceLine(device, 0))
	return nil
}
