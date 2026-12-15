package webos

// registrationPayload builds the LG webOS SSAP pairing/registration payload.
// It uses an unsigned manifest (no signatures block) so modern LG webOS
// firmwares (C2/webOS 22+) accept prompt pairing without rejecting blacklisted
// legacy certificates.
func registrationPayload(clientKey string) map[string]any {
	payload := map[string]any{
		"forcePairing": false,
		"pairingType":  "PROMPT",
		"manifest": map[string]any{
			"manifestVersion": 1,
			"appVersion":      "1.0.0",
			"permissions": []string{
				"LAUNCH",
				"LAUNCH_WEBAPP",
				"APP_TO_APP",
				"CLOSE",
				"TEST_OPEN",
				"TEST_PROTECTED",
				"CONTROL_AUDIO",
				"CONTROL_DISPLAY",
				"CONTROL_INPUT_JOYSTICK",
				"CONTROL_INPUT_MEDIA_RECORDING",
				"CONTROL_INPUT_MEDIA_PLAYBACK",
				"CONTROL_INPUT_TV",
				"CONTROL_POWER",
				"READ_APP_STATUS",
				"READ_CURRENT_CHANNEL",
				"READ_INPUT_DEVICE_LIST",
				"READ_NETWORK_STATE",
				"READ_RUNNING_APPS",
				"READ_TV_CHANNEL_LIST",
				"WRITE_NOTIFICATION_TOAST",
				"WRITE_NOTIFICATION_ALERT",
				"READ_POWER_STATE",
				"READ_COUNTRY_INFO",
				"READ_SETTINGS",
				"WRITE_SETTINGS",
				"CONTROL_TV_SCREEN",
				"CONTROL_TV_STANBY",
				"CONTROL_FAVORITE_GROUP",
				"CONTROL_USER_INFO",
				"CHECK_BLUETOOTH_DEVICE",
				"CONTROL_BLUETOOTH",
				"CONTROL_TIMER_INFO",
				"STB_INTERNAL_CONNECTION",
				"CONTROL_RECORDING",
				"READ_RECORDING_STATE",
				"WRITE_RECORDING_LIST",
				"READ_RECORDING_LIST",
				"READ_RECORDING_SCHEDULE",
				"WRITE_RECORDING_SCHEDULE",
				"READ_STORAGE_DEVICE_LIST",
				"READ_TV_PROGRAM_INFO",
				"CONTROL_BOX_CHANNEL",
				"READ_TV_ACR_AUTH_TOKEN",
				"READ_TV_CONTENT_STATE",
				"READ_TV_CURRENT_TIME",
				"ADD_LAUNCHER_CHANNEL",
				"SET_CHANNEL_SKIP",
				"RELEASE_CHANNEL_SKIP",
				"CONTROL_CHANNEL_BLOCK",
				"DELETE_SELECT_CHANNEL",
				"CONTROL_CHANNEL_GROUP",
				"SCAN_TV_CHANNELS",
				"CONTROL_TV_POWER",
				"CONTROL_WOL",
				"READ_INSTALLED_APPS",
				"READ_UPDATE_INFO",
			},
		},
	}
	if clientKey != "" {
		payload["client-key"] = clientKey
	}
	return payload
}
