package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/binary"
	"fmt"
	"howett.net/plist"
	"os"
	"path/filepath"
	"sort"

	macho "github.com/blacktop/go-macho"
	"github.com/blacktop/go-macho/pkg/codesign"
	"github.com/blacktop/go-macho/pkg/codesign/types"
)

// Entitlements use a SET of key/value SEQUENCEs; arrays use SEQUENCE.
func entitlementDER(value any) ([]byte, error) {
	switch v := value.(type) {
	case bool:
		return asn1.Marshal(v)
	case string:
		return asn1.MarshalWithParams(v, "utf8")
	case []any:
		var data []byte
		for _, item := range v {
			encoded, err := entitlementDER(item)
			if err != nil {
				return nil, err
			}
			data = append(data, encoded...)
		}
		return asn1.Marshal(asn1.RawValue{Tag: 16, IsCompound: true, Bytes: data})
	case map[string]any:
		var entries [][]byte
		for key, item := range v {
			encodedKey, err := asn1.MarshalWithParams(key, "utf8")
			if err != nil {
				return nil, err
			}
			encodedValue, err := entitlementDER(item)
			if err != nil {
				return nil, err
			}
			entry, err := asn1.Marshal(asn1.RawValue{Tag: 16, IsCompound: true, Bytes: append(encodedKey, encodedValue...)})
			if err != nil {
				return nil, err
			}
			entries = append(entries, entry)
		}
		sort.Slice(entries, func(i, j int) bool { return bytes.Compare(entries[i], entries[j]) < 0 })
		return asn1.Marshal(asn1.RawValue{Tag: 17, IsCompound: true, Bytes: bytes.Join(entries, nil)})
	default:
		return nil, fmt.Errorf("unsupported entitlement value %T", value)
	}
}

func blobHash(magic uint32, payload []byte) []byte {
	blob := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(blob, magic)
	binary.BigEndian.PutUint32(blob[4:], uint32(len(blob)))
	copy(blob[8:], payload)
	sum := sha256.Sum256(blob)
	return sum[:]
}

func run() error {
	if len(os.Args) != 5 {
		return fmt.Errorf("usage: ios-sign executable entitlements Info.plist bundle-id")
	}
	path := os.Args[1]
	entitlements, err := os.ReadFile(os.Args[2])
	if err != nil {
		return err
	}
	info, err := os.ReadFile(os.Args[3])
	if err != nil {
		return err
	}
	f, err := macho.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	// go-macho v1.1.258 expects a complete prior slot layout when XML
	// entitlements are supplied, even when creating a new ad-hoc signature.
	slots := make([]types.SpecialSlot, 7)
	for i := range slots {
		slots[i].Hash = types.EmptySha256Slot
	}
	infoHash := sha256.Sum256(info)
	slots[6].Hash = infoHash[:]
	var values map[string]any
	if _, err := plist.Unmarshal(entitlements, &values); err != nil {
		return err
	}
	der, err := entitlementDER(values)
	if err != nil {
		return err
	}
	slots[0].Hash = blobHash(0xfade7172, der)
	slots[2].Hash = blobHash(0xfade7171, entitlements)
	config := &codesign.Config{
		ID: os.Args[4], Flags: types.ADHOC, InfoPlist: info,
		Entitlements:    entitlements,
		EntitlementsDER: der,
		SpecialSlots:    slots,
	}
	if err := f.CodeSign(config); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), "signed-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	temp.Close()
	defer os.Remove(name)
	if err := f.Save(name); err != nil {
		return err
	}
	check, err := macho.Open(name)
	if err != nil {
		return err
	}
	signature := check.CodeSignature()
	valid := signature != nil && bytes.Equal([]byte(signature.Entitlements), entitlements)
	check.Close()
	if !valid {
		return fmt.Errorf("signed Mach-O entitlements did not round-trip")
	}
	f.Close()
	return os.Rename(name, path)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
