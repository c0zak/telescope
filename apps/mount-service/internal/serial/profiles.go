package serial

// Closed profiles deliberately pin version, board and capability schema. A BOOT
// version alone never permits heartbeat or motion: HELLO and INFO must agree
// exactly before PING; unknown boards/versions never become Ready.
func profileForBoot(marker string) (string, bool) {
	switch marker {
	case bootMarker:
		return "1.0.0", true
	case bootMarkerFocus:
		return "1.1.0", true
	case bootMarkerMega:
		return "1.2.1", true
	}
	return "", false
}
func profileBoard(version string) string {
	switch version {
	case "1.0.0", "1.1.0":
		return "UNO"
	case "1.2.1":
		return "MEGA2560"
	}
	return ""
}
func profileHasFocus(version string) bool { return version == "1.1.0" || version == "1.2.1" }
func bootMarkerFor(version string) string {
	switch version {
	case "1.0.0":
		return bootMarker
	case "1.1.0":
		return bootMarkerFocus
	case "1.2.1":
		return bootMarkerMega
	}
	return ""
}
