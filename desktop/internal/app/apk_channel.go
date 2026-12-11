package app

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// AGOVChannelBlockID is the custom APK Signing Block ID ("AGOV" in ASCII) for dynamic config injection.
	// Android APK Signature Scheme v2/v3 verification ignores unknown block IDs, keeping signatures 100% valid.
	// AGOVChannelBlockID 为自定义 APK v2/v3 签名块扩展 ID（ASCII "AGOV"），Android 验签会忽略未知块，不破坏原签名。
	AGOVChannelBlockID uint32 = 0x41474F56

	apkSigBlockMagic = "APK Sig Block 42"
	eocdSignature    = uint32(0x06054b50)
	eocdMinLen       = 22
	eocdMaxComment   = 65535
)

type apkSigPair struct {
	id    uint32
	value []byte
}

// findEOCD locates the ZIP End of Central Directory record offset in raw APK bytes.
// findEOCD 在 APK 字节流尾部定位 ZIP 中央目录结束记录（EOCD）的起始偏移。
func findEOCD(apk []byte) (int, error) {
	if len(apk) < eocdMinLen {
		return -1, errors.New("apk too small for EOCD")
	}
	maxSearch := len(apk) - eocdMinLen
	minOffset := maxSearch - eocdMaxComment
	if minOffset < 0 {
		minOffset = 0
	}
	for off := maxSearch; off >= minOffset; off-- {
		if binary.LittleEndian.Uint32(apk[off:off+4]) == eocdSignature {
			commentLen := int(binary.LittleEndian.Uint16(apk[off+20 : off+22]))
			if off+eocdMinLen+commentLen == len(apk) {
				return off, nil
			}
		}
	}
	return -1, errors.New("ZIP EOCD not found")
}

// locateSigningBlock parses the APK Signing Block positioned immediately before the ZIP Central Directory.
// locateSigningBlock 解析位于 ZIP 中央目录之前的 APK Signing Block 偏移与所有键值对。
func locateSigningBlock(apk []byte) (eocdOff, cdOff, blockStart int, pairs []apkSigPair, err error) {
	eocdOff, err = findEOCD(apk)
	if err != nil {
		return
	}
	cdOff = int(binary.LittleEndian.Uint32(apk[eocdOff+16 : eocdOff+20]))
	if cdOff < 32 || cdOff > eocdOff {
		err = fmt.Errorf("invalid central directory offset: %d", cdOff)
		return
	}
	if string(apk[cdOff-16:cdOff]) != apkSigBlockMagic {
		err = errors.New("APK Signing Block magic not found (APK must be v2/v3 signed)")
		return
	}
	footerSize := binary.LittleEndian.Uint64(apk[cdOff-24 : cdOff-16])
	totalSize := int(footerSize) + 8
	if totalSize < 32 || totalSize > cdOff {
		err = fmt.Errorf("invalid APK Signing Block size: %d", footerSize)
		return
	}
	blockStart = cdOff - totalSize
	headerSize := binary.LittleEndian.Uint64(apk[blockStart : blockStart+8])
	if headerSize != footerSize {
		err = fmt.Errorf("APK Signing Block size mismatch: header=%d footer=%d", headerSize, footerSize)
		return
	}

	pos := blockStart + 8
	pairsEnd := cdOff - 24
	for pos < pairsEnd {
		if pos+12 > pairsEnd {
			err = errors.New("truncated APK Signing Block pair")
			return
		}
		pairLen := int(binary.LittleEndian.Uint64(apk[pos : pos+8]))
		pos += 8
		if pairLen < 4 || pos+pairLen > pairsEnd {
			err = fmt.Errorf("invalid APK Signing Block pair length: %d", pairLen)
			return
		}
		id := binary.LittleEndian.Uint32(apk[pos : pos+4])
		val := make([]byte, pairLen-4)
		copy(val, apk[pos+4:pos+pairLen])
		pairs = append(pairs, apkSigPair{id: id, value: val})
		pos += pairLen
	}
	return eocdOff, cdOff, blockStart, pairs, nil
}

// InjectAPKChannelConfig injects (or replaces) payload under AGOVChannelBlockID in an APK v2/v3 Signing Block
// without invalidating APK Signature Scheme v2/v3 signatures.
// InjectAPKChannelConfig 将动态配置字节注入（或替换）到 APK v2/v3 签名块的自定义扩展区，无需重签名。
func InjectAPKChannelConfig(apk []byte, payload []byte) ([]byte, error) {
	if len(payload) == 0 {
		return apk, nil
	}
	eocdOff, cdOff, blockStart, pairs, err := locateSigningBlock(apk)
	if err != nil {
		return nil, err
	}

	replaced := false
	for i := range pairs {
		if pairs[i].id == AGOVChannelBlockID {
			pairs[i].value = append([]byte(nil), payload...)
			replaced = true
			break
		}
	}
	if !replaced {
		pairs = append(pairs, apkSigPair{id: AGOVChannelBlockID, value: append([]byte(nil), payload...)})
	}

	// Rebuild Signing Block body: [pairs...][uint64 sizeOfBlock][16-byte magic]
	// 重建签名块内容：[键值对列表][尾部长 8 字节][16 字节魔数]
	var pairsBuf bytes.Buffer
	var u64 [8]byte
	var u32 [4]byte
	for _, p := range pairs {
		binary.LittleEndian.PutUint64(u64[:], uint64(4+len(p.value)))
		pairsBuf.Write(u64[:])
		binary.LittleEndian.PutUint32(u32[:], p.id)
		pairsBuf.Write(u32[:])
		pairsBuf.Write(p.value)
	}
	newSizeOfBlock := uint64(pairsBuf.Len() + 8 + 16)
	newTotalBlockLen := int(newSizeOfBlock) + 8
	oldTotalBlockLen := cdOff - blockStart
	delta := newTotalBlockLen - oldTotalBlockLen

	out := make([]byte, 0, len(apk)+delta)
	out = append(out, apk[:blockStart]...)
	binary.LittleEndian.PutUint64(u64[:], newSizeOfBlock)
	out = append(out, u64[:]...)
	out = append(out, pairsBuf.Bytes()...)
	out = append(out, u64[:]...)
	out = append(out, apkSigBlockMagic...)

	// Append Central Directory + EOCD, patching EOCD's cd_offset by delta.
	// 追加中央目录与 EOCD，并按字节偏移增量修正 EOCD 中的中央目录起始偏移。
	cdAndEocd := make([]byte, len(apk)-cdOff)
	copy(cdAndEocd, apk[cdOff:])
	eocdRel := eocdOff - cdOff
	newCDOff := uint32(cdOff + delta)
	binary.LittleEndian.PutUint32(cdAndEocd[eocdRel+16:eocdRel+20], newCDOff)
	out = append(out, cdAndEocd...)
	return out, nil
}

// ExtractAPKChannelConfig reads the injected payload under AGOVChannelBlockID from an APK byte slice.
// ExtractAPKChannelConfig 从 APK 字节流中提取自定义扩展块（AGOVChannelBlockID）的动态配置内容。
func ExtractAPKChannelConfig(apk []byte) ([]byte, error) {
	_, _, _, pairs, err := locateSigningBlock(apk)
	if err != nil {
		return nil, err
	}
	for _, p := range pairs {
		if p.id == AGOVChannelBlockID {
			return p.value, nil
		}
	}
	return nil, errors.New("AGOV channel config block not present")
}
