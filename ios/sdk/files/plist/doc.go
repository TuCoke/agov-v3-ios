//go:build ios

// Package plist implements encoding and decoding of Apple's "property list" format.
// This embedded copy keeps the XML encoder plus XML and binary decoders needed by files.
// The mapping between property list and Go objects is described in the documentation for the Marshal and Unmarshal functions.
package plist
