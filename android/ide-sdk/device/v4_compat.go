package device

// VpnStatus reports whether a VPN connection is currently active.
func VpnStatus() bool { return false }

// SetVPNEnabled connects or disconnects an existing VPN configuration.
func SetVPNEnabled(enabled bool) bool { return false }

// SetWiFiEnabled enables or disables Wi-Fi.
func SetWiFiEnabled(enabled bool) bool { return false }
