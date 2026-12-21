//go:build darwin && cgo

package coreaudio

/*
#cgo darwin LDFLAGS: -framework CoreAudio -framework CoreFoundation
#include <CoreAudio/CoreAudio.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdarg.h>

typedef struct {
	char *uid;
	char *name;
	int is_alive;
	int is_default_output;
	int output_channels;
	int has_volume;
	float volume;
	int volume_settable;
	int has_mute;
	int muted;
	int mute_settable;
} macmix_device_info;

void macmix_free_devices(macmix_device_info *devices, size_t count);

static int macmix_set_error(char **error_message, const char *format, ...) {
	va_list args;
	va_list copy;
	int length;

	if (error_message == NULL) {
		return -1;
	}
	*error_message = NULL;
	va_start(args, format);
	va_copy(copy, args);
	length = vsnprintf(NULL, 0, format, args);
	va_end(args);
	if (length < 0) {
		va_end(copy);
		return -1;
	}
	*error_message = (char *)malloc((size_t)length + 1);
	if (*error_message == NULL) {
		va_end(copy);
		return -1;
	}
	vsnprintf(*error_message, (size_t)length + 1, format, copy);
	va_end(copy);
	return -1;
}

static int macmix_set_status_error(
		char **error_message, const char *operation, OSStatus status) {
	return macmix_set_error(error_message, "%s failed with OSStatus %d",
		operation, (int)status);
}

static AudioObjectPropertyAddress macmix_address(
		AudioObjectPropertySelector selector,
		AudioObjectPropertyScope scope,
		AudioObjectPropertyElement element) {
	AudioObjectPropertyAddress address;
	address.mSelector = selector;
	address.mScope = scope;
	address.mElement = element;
	return address;
}

static bool macmix_has_property(
		AudioObjectID object, AudioObjectPropertyAddress address) {
	return AudioObjectHasProperty(object, &address);
}

static bool macmix_is_settable(
		AudioObjectID object, AudioObjectPropertyAddress address) {
	Boolean settable = false;
	OSStatus status = AudioObjectIsPropertySettable(
		object, &address, &settable);
	return status == noErr && settable;
}

static OSStatus macmix_read_device_ids(
		AudioDeviceID **ids, uint32_t *count) {
	AudioObjectPropertyAddress address = macmix_address(
		kAudioHardwarePropertyDevices,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain);
	UInt32 data_size = 0;
	OSStatus status = AudioObjectGetPropertyDataSize(
		kAudioObjectSystemObject, &address, 0, NULL, &data_size);
	if (status != noErr) {
		return status;
	}
	if (data_size % sizeof(AudioDeviceID) != 0) {
		return kAudioHardwareBadPropertySizeError;
	}

	*count = data_size / sizeof(AudioDeviceID);
	*ids = NULL;
	if (data_size == 0) {
		return noErr;
	}
	*ids = (AudioDeviceID *)malloc(data_size);
	if (*ids == NULL) {
		return kAudioHardwareUnspecifiedError;
	}
	status = AudioObjectGetPropertyData(
		kAudioObjectSystemObject, &address, 0, NULL, &data_size, *ids);
	if (status != noErr) {
		free(*ids);
		*ids = NULL;
		*count = 0;
	}
	return status;
}

static OSStatus macmix_read_default(AudioDeviceID *device) {
	AudioObjectPropertyAddress address = macmix_address(
		kAudioHardwarePropertyDefaultOutputDevice,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain);
	UInt32 data_size = sizeof(*device);
	return AudioObjectGetPropertyData(
		kAudioObjectSystemObject, &address, 0, NULL, &data_size, device);
}

static OSStatus macmix_read_string(
		AudioObjectID object,
		AudioObjectPropertyAddress address,
		char **value) {
	CFStringRef string = NULL;
	UInt32 data_size = sizeof(string);
	OSStatus status = AudioObjectGetPropertyData(
		object, &address, 0, NULL, &data_size, &string);
	if (status != noErr) {
		return status;
	}
	if (string == NULL) {
		return kAudioHardwareUnspecifiedError;
	}

	CFIndex maximum = CFStringGetMaximumSizeForEncoding(
		CFStringGetLength(string), kCFStringEncodingUTF8) + 1;
	*value = (char *)malloc((size_t)maximum);
	if (*value == NULL) {
		CFRelease(string);
		return kAudioHardwareUnspecifiedError;
	}
	if (!CFStringGetCString(
			string, *value, maximum, kCFStringEncodingUTF8)) {
		free(*value);
		*value = NULL;
		CFRelease(string);
		return kAudioHardwareUnspecifiedError;
	}
	CFRelease(string);
	return noErr;
}

static OSStatus macmix_read_output_channels(
		AudioDeviceID device, int *channels) {
	AudioObjectPropertyAddress address = macmix_address(
		kAudioDevicePropertyStreamConfiguration,
		kAudioObjectPropertyScopeOutput,
		kAudioObjectPropertyElementMain);
	UInt32 data_size = 0;
	OSStatus status = AudioObjectGetPropertyDataSize(
		device, &address, 0, NULL, &data_size);
	if (status != noErr) {
		return status;
	}
	if (data_size == 0) {
		*channels = 0;
		return noErr;
	}
	if (data_size < sizeof(UInt32)) {
		return kAudioHardwareBadPropertySizeError;
	}
	AudioBufferList *list = (AudioBufferList *)malloc(data_size);
	if (list == NULL) {
		return kAudioHardwareUnspecifiedError;
	}
	status = AudioObjectGetPropertyData(
		device, &address, 0, NULL, &data_size, list);
	if (status == noErr) {
		int total = 0;
		for (UInt32 index = 0; index < list->mNumberBuffers; index++) {
			total += (int)list->mBuffers[index].mNumberChannels;
		}
		*channels = total;
	}
	free(list);
	return status;
}

static OSStatus macmix_read_alive(AudioDeviceID device, int *alive) {
	AudioObjectPropertyAddress address = macmix_address(
		kAudioDevicePropertyDeviceIsAlive,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain);
	if (!macmix_has_property(device, address)) {
		*alive = 1;
		return noErr;
	}
	UInt32 value = 0;
	UInt32 data_size = sizeof(value);
	OSStatus status = AudioObjectGetPropertyData(
		device, &address, 0, NULL, &data_size, &value);
	if (status == noErr) {
		*alive = value != 0;
	}
	return status;
}

static OSStatus macmix_read_volume(
		AudioDeviceID device,
		int channels,
		float *value,
		int *has_property,
		int *settable) {
	AudioObjectPropertyAddress address = macmix_address(
		kAudioDevicePropertyVolumeScalar,
		kAudioObjectPropertyScopeOutput,
		kAudioObjectPropertyElementMain);
	*has_property = 0;
	*settable = 0;
	bool has_main = false;

	for (UInt32 element = 0; element <= (UInt32)channels; element++) {
		address.mElement = element;
		if (!macmix_has_property(device, address)) {
			continue;
		}
		Float32 scalar = 0;
		UInt32 data_size = sizeof(scalar);
		OSStatus status = AudioObjectGetPropertyData(
			device, &address, 0, NULL, &data_size, &scalar);
		if (status != noErr) {
			return status;
		}
		// The main element is the device's volume. Without one, report the
		// loudest channel, which is the channel macmix_set_volume targets.
		if (!*has_property) {
			*value = scalar;
			*has_property = 1;
		} else if (element != kAudioObjectPropertyElementMain &&
				!has_main && scalar > *value) {
			*value = scalar;
		}
		if (element == kAudioObjectPropertyElementMain) {
			has_main = true;
		}
		if (macmix_is_settable(device, address)) {
			*settable = 1;
		}
	}
	return noErr;
}

static OSStatus macmix_read_mute(
		AudioDeviceID device,
		int channels,
		int *value,
		int *has_property,
		int *settable) {
	AudioObjectPropertyAddress address = macmix_address(
		kAudioDevicePropertyMute,
		kAudioObjectPropertyScopeOutput,
		kAudioObjectPropertyElementMain);
	*has_property = 0;
	*settable = 0;

	for (UInt32 element = 0; element <= (UInt32)channels; element++) {
		address.mElement = element;
		if (!macmix_has_property(device, address)) {
			continue;
		}
		UInt32 muted = 0;
		UInt32 data_size = sizeof(muted);
		OSStatus status = AudioObjectGetPropertyData(
			device, &address, 0, NULL, &data_size, &muted);
		if (status != noErr) {
			return status;
		}
		if (!*has_property) {
			*value = muted != 0;
			*has_property = 1;
		}
		if (macmix_is_settable(device, address)) {
			*settable = 1;
		}
	}
	return noErr;
}

static int macmix_find_device(
		const char *uid,
		AudioDeviceID *device,
		char **error_message) {
	AudioDeviceID *ids = NULL;
	uint32_t count = 0;
	OSStatus status = macmix_read_device_ids(&ids, &count);
	if (status != noErr) {
		return macmix_set_status_error(error_message, "list devices", status);
	}

	for (uint32_t index = 0; index < count; index++) {
		AudioObjectPropertyAddress address = macmix_address(
			kAudioDevicePropertyDeviceUID,
			kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain);
		char *candidate = NULL;
		status = macmix_read_string(ids[index], address, &candidate);
		if (status != noErr || candidate == NULL) {
			// Another device may be mid-teardown (e.g. just unplugged); it
			// cannot be the one we are looking for, so skip it.
			free(candidate);
			continue;
		}
		bool matches = strcmp(candidate, uid) == 0;
		free(candidate);
		if (matches) {
			int alive = 0;
			int channels = 0;
			status = macmix_read_alive(ids[index], &alive);
			if (status != noErr) {
				free(ids);
				return macmix_set_status_error(error_message, "read device state", status);
			}
			status = macmix_read_output_channels(ids[index], &channels);
			if (status != noErr) {
				free(ids);
				return macmix_set_status_error(error_message, "read output channels", status);
			}
			if (!alive || channels < 1) {
				free(ids);
				return macmix_set_error(error_message,
					"output device '%s' is unavailable", uid);
			}
			*device = ids[index];
			free(ids);
			return 0;
		}
	}

	free(ids);
	return macmix_set_error(error_message, "output device '%s' was not found", uid);
}

int macmix_list_devices(
		macmix_device_info **devices,
		size_t *count,
		char **error_message) {
	AudioDeviceID *ids = NULL;
	uint32_t device_count = 0;
	AudioDeviceID default_device = kAudioObjectUnknown;
	OSStatus status;

	*devices = NULL;
	*count = 0;
	*error_message = NULL;

	status = macmix_read_device_ids(&ids, &device_count);
	if (status != noErr) {
		return macmix_set_status_error(error_message, "list devices", status);
	}
	status = macmix_read_default(&default_device);
	if (status != noErr) {
		free(ids);
		return macmix_set_status_error(
			error_message, "read default output", status);
	}
	if (device_count == 0) {
		free(ids);
		return 0;
	}

	macmix_device_info *result = (macmix_device_info *)calloc(
		device_count, sizeof(macmix_device_info));
	if (result == NULL) {
		free(ids);
		return macmix_set_error(error_message, "allocate device list");
	}

	for (uint32_t index = 0; index < device_count; index++) {
		int alive = 0;
		int channels = 0;
		char *uid = NULL;
		char *name = NULL;
		AudioObjectPropertyAddress uid_address = macmix_address(
			kAudioDevicePropertyDeviceUID,
			kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain);
		AudioObjectPropertyAddress name_address = macmix_address(
			kAudioObjectPropertyName,
			kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain);

		// A device that fails a per-device read is usually being torn down
		// (e.g. just unplugged). Skip it rather than failing the whole list,
		// so the remaining outputs stay usable.
		status = macmix_read_alive(ids[index], &alive);
		if (status != noErr || !alive) {
			continue;
		}
		status = macmix_read_output_channels(ids[index], &channels);
		if (status != noErr || channels < 1) {
			continue;
		}
		status = macmix_read_string(ids[index], uid_address, &uid);
		if (status != noErr || uid == NULL || uid[0] == '\0') {
			// Without a persistent UID the device cannot be targeted safely.
			free(uid);
			continue;
		}
		status = macmix_read_string(ids[index], name_address, &name);
		if (status != noErr || name == NULL || name[0] == '\0') {
			free(name);
			name = strdup("Unknown output");
			if (name == NULL) {
				free(uid);
				macmix_free_devices(result, device_count);
				free(ids);
				return macmix_set_error(error_message, "allocate device name");
			}
		}

		macmix_device_info *item = &result[*count];
		item->uid = uid;
		item->name = name;
		item->is_alive = alive;
		item->is_default_output = ids[index] == default_device;
		item->output_channels = channels;
		status = macmix_read_volume(
			ids[index], channels, &item->volume,
			&item->has_volume, &item->volume_settable);
		if (status != noErr) {
			// Show the output with an unavailable volume rather than dropping it.
			item->has_volume = 0;
			item->volume_settable = 0;
		}
		if (!item->volume_settable) {
			item->has_volume = 0;
		}
		status = macmix_read_mute(
			ids[index], channels, &item->muted,
			&item->has_mute, &item->mute_settable);
		if (status != noErr) {
			item->has_mute = 0;
			item->mute_settable = 0;
		}
		if (!item->mute_settable) {
			item->has_mute = 0;
		}
		(*count)++;
	}

	free(ids);
	*devices = result;
	return 0;
}

void macmix_free_devices(macmix_device_info *devices, size_t count) {
	if (devices == NULL) {
		return;
	}
	for (size_t index = 0; index < count; index++) {
		free(devices[index].uid);
		free(devices[index].name);
	}
	free(devices);
}

int macmix_set_default_output(const char *uid, char **error_message) {
	AudioDeviceID device = kAudioObjectUnknown;
	AudioObjectPropertyAddress address = macmix_address(
		kAudioHardwarePropertyDefaultOutputDevice,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain);
	int status = macmix_find_device(uid, &device, error_message);
	if (status != 0) {
		return status;
	}
	if (!macmix_has_property(kAudioObjectSystemObject, address) ||
			!macmix_is_settable(kAudioObjectSystemObject, address)) {
		return macmix_set_error(error_message,
			"default output property is not writable");
	}
	OSStatus os_status = AudioObjectSetPropertyData(
		kAudioObjectSystemObject, &address, 0, NULL, sizeof(device), &device);
	if (os_status != noErr) {
		return macmix_set_status_error(error_message, "set default output", os_status);
	}
	return 0;
}

// macmix_balanced_level scales one channel so the loudest channel lands on
// target and the ratios between channels are kept. When every channel is
// silent there is no balance to keep, so each channel gets the target.
static Float32 macmix_balanced_level(Float32 current, Float32 loudest, Float32 target) {
	if (loudest <= 0) {
		return target;
	}
	Float32 level = current / loudest * target;
	if (level < 0) {
		return 0;
	}
	if (level > 1) {
		return 1;
	}
	return level;
}

int macmix_set_volume(
		const char *uid, int percent, char **error_message) {
	AudioDeviceID device = kAudioObjectUnknown;
	int status;
	if (percent < 0 || percent > 100) {
		return macmix_set_error(error_message,
			"volume must be an integer from 0 to 100");
	}
	status = macmix_find_device(uid, &device, error_message);
	if (status != 0) {
		return status;
	}

	int channels = 0;
	OSStatus os_status = macmix_read_output_channels(device, &channels);
	if (os_status != noErr) {
		return macmix_set_status_error(error_message, "read output channels", os_status);
	}
	AudioObjectPropertyAddress address = macmix_address(
		kAudioDevicePropertyVolumeScalar,
		kAudioObjectPropertyScopeOutput,
		kAudioObjectPropertyElementMain);
	Float32 scalar = (Float32)percent / 100.0f;

	address.mElement = kAudioObjectPropertyElementMain;
	if (macmix_has_property(device, address) &&
			macmix_is_settable(device, address)) {
		os_status = AudioObjectSetPropertyData(
			device, &address, 0, NULL, sizeof(scalar), &scalar);
		if (os_status != noErr) {
			return macmix_set_status_error(error_message, "set volume", os_status);
		}
		return 0;
	}

	// No main volume: the device has per-channel volume only. Move the loudest
	// channel to the target and scale the others with it, so a left/right
	// balance set elsewhere (e.g. Audio MIDI Setup) survives the change.
	if (channels < 1) {
		return macmix_set_error(error_message,
			"device '%s' does not expose writable software volume", uid);
	}
	UInt32 *elements = calloc((size_t)channels, sizeof(UInt32));
	Float32 *levels = calloc((size_t)channels, sizeof(Float32));
	if (elements == NULL || levels == NULL) {
		free(elements);
		free(levels);
		return macmix_set_error(error_message, "allocate channel volumes");
	}
	int writable = 0;
	Float32 loudest = 0;
	for (UInt32 element = 1; element <= (UInt32)channels; element++) {
		address.mElement = element;
		if (!macmix_has_property(device, address) ||
				!macmix_is_settable(device, address)) {
			continue;
		}
		Float32 level = 0;
		UInt32 data_size = sizeof(level);
		os_status = AudioObjectGetPropertyData(
			device, &address, 0, NULL, &data_size, &level);
		if (os_status != noErr) {
			free(elements);
			free(levels);
			return macmix_set_status_error(error_message, "read volume", os_status);
		}
		elements[writable] = element;
		levels[writable] = level;
		writable++;
		if (level > loudest) {
			loudest = level;
		}
	}
	for (int index = 0; index < writable; index++) {
		Float32 level = macmix_balanced_level(levels[index], loudest, scalar);
		address.mElement = elements[index];
		os_status = AudioObjectSetPropertyData(
			device, &address, 0, NULL, sizeof(level), &level);
		if (os_status != noErr) {
			free(elements);
			free(levels);
			return macmix_set_status_error(error_message, "set volume", os_status);
		}
	}
	free(elements);
	free(levels);
	if (writable > 0) {
		return 0;
	}
	return macmix_set_error(error_message,
		"device '%s' does not expose writable software volume", uid);
}

int macmix_toggle_mute(const char *uid, char **error_message) {
	AudioDeviceID device = kAudioObjectUnknown;
	int status = macmix_find_device(uid, &device, error_message);
	if (status != 0) {
		return status;
	}

	int channels = 0;
	OSStatus os_status = macmix_read_output_channels(device, &channels);
	if (os_status != noErr) {
		return macmix_set_status_error(error_message, "read output channels", os_status);
	}
	AudioObjectPropertyAddress address = macmix_address(
		kAudioDevicePropertyMute,
		kAudioObjectPropertyScopeOutput,
		kAudioObjectPropertyElementMain);
	UInt32 current = 0;
	bool found_readable = false;

	for (UInt32 element = 0; element <= (UInt32)channels; element++) {
		address.mElement = element;
		if (!macmix_has_property(device, address)) {
			continue;
		}
		UInt32 data_size = sizeof(current);
		os_status = AudioObjectGetPropertyData(
			device, &address, 0, NULL, &data_size, &current);
		if (os_status != noErr) {
			return macmix_set_status_error(error_message, "read mute", os_status);
		}
		found_readable = true;
		current = current == 0 ? 1 : 0;
		break;
	}
	if (!found_readable) {
		return macmix_set_error(error_message,
			"device '%s' does not expose readable mute", uid);
	}

	address.mElement = kAudioObjectPropertyElementMain;
	if (macmix_has_property(device, address) &&
			macmix_is_settable(device, address)) {
		os_status = AudioObjectSetPropertyData(
			device, &address, 0, NULL, sizeof(current), &current);
		if (os_status != noErr) {
			return macmix_set_status_error(error_message, "toggle mute", os_status);
		}
		return 0;
	}

	bool found_writable = false;
	for (UInt32 element = 1; element <= (UInt32)channels; element++) {
		address.mElement = element;
		if (!macmix_has_property(device, address) ||
				!macmix_is_settable(device, address)) {
			continue;
		}
		os_status = AudioObjectSetPropertyData(
			device, &address, 0, NULL, sizeof(current), &current);
		if (os_status != noErr) {
			return macmix_set_status_error(error_message, "toggle mute", os_status);
		}
		found_writable = true;
	}
	if (!found_writable) {
		return macmix_set_error(error_message,
			"device '%s' does not expose writable mute", uid);
	}
	return 0;
}

void macmix_free_error(char *error_message) {
	free(error_message);
}

// macmixNotifyChange is implemented in Go. It is called from a Core Audio
// thread, so it must never block.
extern void macmixNotifyChange(void);

static OSStatus macmix_listener_proc(
		AudioObjectID object,
		UInt32 count,
		const AudioObjectPropertyAddress *addresses,
		void *client_data) {
	(void)object;
	(void)count;
	(void)addresses;
	(void)client_data;
	macmixNotifyChange();
	return noErr;
}

typedef struct {
	AudioObjectPropertySelector selector;
	AudioObjectPropertyScope scope;
} macmix_watch_target;

// The properties that change when something moves the level or the device
// list outside MacMix.
static const macmix_watch_target macmix_system_targets[] = {
	{ kAudioHardwarePropertyDevices, kAudioObjectPropertyScopeGlobal },
	{ kAudioHardwarePropertyDefaultOutputDevice, kAudioObjectPropertyScopeGlobal },
};

static const macmix_watch_target macmix_device_targets[] = {
	{ kAudioDevicePropertyVolumeScalar, kAudioObjectPropertyScopeOutput },
	{ kAudioDevicePropertyMute, kAudioObjectPropertyScopeOutput },
	{ kAudioDevicePropertyDeviceIsAlive, kAudioObjectPropertyScopeGlobal },
};

#define MACMIX_TARGET_COUNT(targets) (sizeof(targets) / sizeof((targets)[0]))
#define MACMIX_MAX_WATCHED_DEVICES 128

// Guarded by registryMu on the Go side. The listener callback never touches
// this state, so a Core Audio thread cannot contend on it.
static AudioDeviceID macmix_watched_devices[MACMIX_MAX_WATCHED_DEVICES];
static size_t macmix_watched_device_count = 0;
static bool macmix_system_watched = false;

void macmix_stop_watching(void);

static OSStatus macmix_apply_listeners(
		AudioObjectID object,
		const macmix_watch_target *targets,
		size_t target_count,
		bool add) {
	OSStatus first_error = noErr;
	for (size_t index = 0; index < target_count; index++) {
		AudioObjectPropertyAddress address = macmix_address(
			targets[index].selector,
			targets[index].scope,
			kAudioObjectPropertyElementMain);
		if (!AudioObjectHasProperty(object, &address)) {
			continue;
		}
		OSStatus status;
		if (add) {
			status = AudioObjectAddPropertyListener(
				object, &address, macmix_listener_proc, NULL);
		} else {
			status = AudioObjectRemovePropertyListener(
				object, &address, macmix_listener_proc, NULL);
		}
		if (status != noErr && first_error == noErr) {
			first_error = status;
		}
	}
	return first_error;
}

static bool macmix_contains_device(
		const AudioDeviceID *ids, size_t count, AudioDeviceID device) {
	for (size_t index = 0; index < count; index++) {
		if (ids[index] == device) {
			return true;
		}
	}
	return false;
}

// macmix_sync_device_watches brings the per-device listeners in line with the
// devices that currently exist, adding listeners for new devices and removing
// them for devices that went away.
OSStatus macmix_sync_device_watches(void) {
	AudioDeviceID *ids = NULL;
	uint32_t count = 0;
	OSStatus status = macmix_read_device_ids(&ids, &count);
	if (status != noErr) {
		return status;
	}

	for (size_t index = 0; index < macmix_watched_device_count; ) {
		AudioDeviceID watched = macmix_watched_devices[index];
		if (macmix_contains_device(ids, count, watched)) {
			index++;
			continue;
		}
		OSStatus listener_status = macmix_apply_listeners(
			watched, macmix_device_targets,
			MACMIX_TARGET_COUNT(macmix_device_targets), false);
		if (listener_status != noErr) {
			free(ids);
			return listener_status;
		}
		macmix_watched_devices[index] =
			macmix_watched_devices[macmix_watched_device_count - 1];
		macmix_watched_device_count--;
	}

	for (uint32_t index = 0; index < count; index++) {
		if (macmix_contains_device(macmix_watched_devices,
				macmix_watched_device_count, ids[index])) {
			continue;
		}
		if (macmix_watched_device_count >= MACMIX_MAX_WATCHED_DEVICES) {
			break;
		}
		OSStatus listener_status = macmix_apply_listeners(
			ids[index], macmix_device_targets,
			MACMIX_TARGET_COUNT(macmix_device_targets), true);
		if (listener_status != noErr) {
			// A device may have accepted some targets before rejecting another;
			// remove the partial registration before reporting the failure.
			macmix_apply_listeners(ids[index], macmix_device_targets,
				MACMIX_TARGET_COUNT(macmix_device_targets), false);
			free(ids);
			return listener_status;
		}
		macmix_watched_devices[macmix_watched_device_count++] = ids[index];
	}

	free(ids);
	return noErr;
}

OSStatus macmix_start_watching(char **error_message) {
	if (!macmix_system_watched) {
		OSStatus listener_status = macmix_apply_listeners(
			kAudioObjectSystemObject, macmix_system_targets,
			MACMIX_TARGET_COUNT(macmix_system_targets), true);
		if (listener_status != noErr) {
			macmix_apply_listeners(kAudioObjectSystemObject, macmix_system_targets,
				MACMIX_TARGET_COUNT(macmix_system_targets), false);
			macmix_set_status_error(error_message, "watch devices", listener_status);
			return listener_status;
		}
		macmix_system_watched = true;
	}
	OSStatus status = macmix_sync_device_watches();
	if (status != noErr) {
		macmix_stop_watching();
		macmix_set_status_error(error_message, "watch devices", status);
	}
	return status;
}

void macmix_stop_watching(void) {
	for (size_t index = 0; index < macmix_watched_device_count; index++) {
		macmix_apply_listeners(macmix_watched_devices[index],
			macmix_device_targets,
			MACMIX_TARGET_COUNT(macmix_device_targets), false);
	}
	macmix_watched_device_count = 0;

	if (macmix_system_watched) {
		macmix_apply_listeners(kAudioObjectSystemObject, macmix_system_targets,
			MACMIX_TARGET_COUNT(macmix_system_targets), false);
		macmix_system_watched = false;
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"unsafe"

	"github.com/olujicz/macmix/internal/audio"
)

type coreAudioBackend struct{}

// NewBackend returns the native Core Audio backend.
func NewBackend() audio.Backend { return coreAudioBackend{} }

func usableSoftwareControl(hasProperty, settable int) bool {
	return hasProperty != 0 && settable != 0
}

func (coreAudioBackend) List(ctx context.Context) ([]audio.Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var records *C.macmix_device_info
	var count C.size_t
	var message *C.char
	status := C.macmix_list_devices(&records, &count, &message)
	if status != 0 {
		return nil, takeCoreAudioError("list devices", message)
	}
	defer C.macmix_free_devices(records, count)

	items := unsafe.Slice(records, int(count))
	devices := make([]audio.Device, 0, len(items))
	for _, item := range items {
		device := audio.Device{
			UID:             C.GoString(item.uid),
			Name:            C.GoString(item.name),
			IsAlive:         item.is_alive != 0,
			IsDefaultOutput: item.is_default_output != 0,
			Output:          &audio.OutputState{Channels: int(item.output_channels)},
		}
		if usableSoftwareControl(int(item.has_volume), int(item.volume_settable)) {
			volume := float64(item.volume)
			device.Output.Volume = &volume
		}
		if usableSoftwareControl(int(item.has_mute), int(item.mute_settable)) {
			muted := item.muted != 0
			device.Output.Muted = &muted
		}
		devices = append(devices, device)
	}
	// The device list just changed shape; bring the per-device listeners in
	// line with it.
	if syncDeviceWatches() != 0 {
		// Watching is optional. If a later device-list sync cannot register a
		// listener, close the subscription and let the model fall back to its
		// faster polling interval.
		disableCoreAudioWatches()
	}
	return devices, nil
}

func takeCoreAudioError(operation string, message *C.char) error {
	defer func() {
		if message != nil {
			C.macmix_free_error(message)
		}
	}()
	// The C message names the operation and carries the real OSStatus.
	if message != nil {
		if text := C.GoString(message); text != "" {
			return errors.New(text)
		}
	}
	return fmt.Errorf("%s failed", operation)
}

// mutateDevice runs a Core Audio write against the output with the given UID.
// It honors a canceled ctx before entering Core Audio, and frees the C string
// and any error message on every path.
func mutateDevice(ctx context.Context, operation, uid string, call func(uid *C.char, message **C.char) C.int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	uidPtr := C.CString(uid)
	defer C.free(unsafe.Pointer(uidPtr))
	var message *C.char
	if call(uidPtr, &message) == 0 {
		if message != nil {
			C.macmix_free_error(message)
		}
		return nil
	}
	return takeCoreAudioError(operation, message)
}

func (coreAudioBackend) SetDefaultOutput(ctx context.Context, uid string) error {
	return mutateDevice(ctx, "set default output", uid, func(uid *C.char, message **C.char) C.int {
		return C.macmix_set_default_output(uid, message)
	})
}

func (coreAudioBackend) SetVolume(ctx context.Context, uid string, percent int) error {
	percent = audio.ClampPercent(percent)
	return mutateDevice(ctx, "set volume", uid, func(uid *C.char, message **C.char) C.int {
		return C.macmix_set_volume(uid, C.int(percent), message)
	})
}

func (coreAudioBackend) ToggleMute(ctx context.Context, uid string) error {
	return mutateDevice(ctx, "toggle mute", uid, func(uid *C.char, message **C.char) C.int {
		return C.macmix_toggle_mute(uid, message)
	})
}
