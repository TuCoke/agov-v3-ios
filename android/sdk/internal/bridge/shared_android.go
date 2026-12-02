//go:build android && (android)

package bridge

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"syscall"
)

func init() { socketFrameReply = readSharedFrame }

func readSharedFrame(conn io.Reader, id uint32) (_ []byte, failure error) {
	socket, ok := conn.(*net.UnixConn)
	if !ok {
		return readReply(conn, id)
	}
	var first [1]byte
	control := make([]byte, syscall.CmsgSpace(4))
	n, controlSize, flags, _, err := socket.ReadMsgUnix(first[:], control)
	if err != nil {
		return nil, err
	}
	var fds []int
	if controlSize > 0 {
		messages, err := syscall.ParseSocketControlMessage(control[:controlSize])
		if err != nil {
			return nil, err
		}
		for _, message := range messages {
			if message.Header.Level != syscall.SOL_SOCKET || message.Header.Type != syscall.SCM_RIGHTS {
				continue
			}
			rights, err := syscall.ParseUnixRights(&message)
			if err != nil {
				break
			}
			fds = append(fds, rights...)
		}
	}
	defer func() {
		for _, fd := range fds {
			_ = syscall.Close(fd)
		}
	}()
	if flags&syscall.MSG_CTRUNC != 0 {
		return nil, errors.New("truncated shared frame descriptor")
	}
	if n != 1 {
		return nil, io.ErrUnexpectedEOF
	}
	if first[0] != 0xff {
		if len(fds) != 0 {
			return nil, errors.New("unexpected shared frame descriptor")
		}
		return readReply(io.MultiReader(bytes.NewReader(first[:]), socket), id)
	}
	defer func() {
		if failure != nil {
			preferInlineFrames = true
		}
	}()
	var header [11]byte
	if _, err := io.ReadFull(socket, header[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header[7:])
	if !bytes.Equal(header[:3], []byte{0xff, 0xff, 0xff}) ||
		binary.BigEndian.Uint32(header[3:7]) != id || size < 8 || size > maxFrame || len(fds) != 1 {
		return nil, errors.New("invalid shared frame reply")
	}
	var stat syscall.Stat_t
	if err := syscall.Fstat(fds[0], &stat); err != nil {
		return nil, err
	}
	capacity := stat.Size
	if stat.Mode&syscall.S_IFMT == syscall.S_IFCHR {
		// Android's ashmem driver exposes a character device with st_size=0.
		const ashmemGetSize = 0x7704 // _IO(0x77, 4), Android ashmem UAPI
		n, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fds[0]), ashmemGetSize, 0)
		if errno != 0 {
			return nil, errno
		}
		capacity = int64(n)
	}
	if capacity < int64(size) {
		return nil, errors.New("short shared frame")
	}
	mapped, err := syscall.Mmap(fds[0], 0, int(size), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	defer syscall.Munmap(mapped)
	frame := bytes.Clone(mapped)
	sharedFrames.Add(1)
	return frame, nil
}
