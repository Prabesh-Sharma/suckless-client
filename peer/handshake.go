package peer

type Handshake struct {
	Pstrlen  byte
	Pstr     string
	Reserved [8]byte
	InfoHash [20]byte
	PeerID   [20]byte
}

// HandshakeEncode takes in a Handshake
// then creates equivalent bittorrent client encoding
// handshake: <pstrlen><pstr><reserved><info_hash><peer_id> (source: Spec)
func (h *Handshake) HandshakeEncode() []byte {
	buff := make([]byte, 0, len(h.Pstr)+49)
	buff = append(buff, h.Pstrlen)
	buff = append(buff, []byte(h.Pstr)...)
	buff = append(buff, h.Reserved[:]...)
	buff = append(buff, h.InfoHash[:]...)
	buff = append(buff, h.PeerID[:]...)
	return buff
}

// HandshakeDecode returns a Handshake object from incoming raw buffer
func HandshakeDecode(buff []byte) (*Handshake, error) {
	h := Handshake{}
	h.Pstrlen = buff[0]
	curr := 1
	next := curr + int(h.Pstrlen)
	h.Pstr = string(buff[curr:next])
	curr = next
	next += 8
	h.Reserved = [8]byte(buff[curr:next])
	curr = next
	next += 20
	h.InfoHash = [20]byte(buff[curr:next])
	curr = next
	next += 20
	h.PeerID = [20]byte(buff[curr:next])
	return &h, nil
}

func NewHandshake(peerID [20]byte, infoHash [20]byte) *Handshake {
	return &Handshake{
		19,
		"Bittorrent protocol",
		[8]byte{},
		infoHash,
		peerID,
	}
}
