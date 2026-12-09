package peer

import (
	"encoding/binary"
	"fmt"
)

type Message struct {
	ID   byte
	Body []byte
}

// <length><id><body>
// MessageEncode() generates a message ordered in BigEndian
func (msg *Message) MessageEncode() []byte {
	if msg == nil {
		// keep-alive message
		return []byte{0, 0, 0, 0}
	}
	const lengthLenByte = 4
	const lengthIdByte = 1
	bufLen := uint32(lengthLenByte + lengthIdByte + len(msg.Body))
	buf := make([]byte, bufLen)
	binary.BigEndian.PutUint32(buf, bufLen-uint32(lengthLenByte))
	buf[4] = msg.ID
	copy(buf[5:], msg.Body)
	return buf
}

func MessageDecode(raw []byte) (*Message, error) {
	if len(raw) < 4 {
		return nil, fmt.Errorf("message too short")
	}
	msgLen := binary.BigEndian.Uint32(raw[0:4])
	if msgLen == 0 {
		return nil, nil
	}
	if len(raw) != int(4+msgLen) {
		return nil, fmt.Errorf("malformed msg")
	}
	return &Message{raw[4], raw[5 : 4+msgLen]}, nil
}
