package peer

import (
	"testing"
)

func TestHandshakeEncode(t *testing.T) {
	h := Handshake{
		Pstrlen:  19,
		Pstr:     "BitTorrent protocol",
		Reserved: [8]byte{0, 1, 2, 3, 4, 5, 6, 7},
		InfoHash: [20]byte{
			0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
			10, 11, 12, 13, 14, 15, 16, 17, 18, 19,
		},
		PeerID: [20]byte{
			20, 21, 22, 23, 24, 25, 26, 27, 28, 29,
			30, 31, 32, 33, 34, 35, 36, 37, 38, 39,
		},
	}

	got := h.HandshakeEncode()

	if len(got) != 68 {
		t.Fatalf("expected 68 bytes, got %d", len(got))
	}

	// Check each field against the encoded bytes.
	if got[0] != h.Pstrlen {
		t.Errorf("pstrlen: expected %d, got %d", h.Pstrlen, got[0])
	}

	if string(got[1:20]) != h.Pstr {
		t.Errorf("pstr: expected %q, got %q", h.Pstr, string(got[1:20]))
	}

	if string(got[20:28]) != string(h.Reserved[:]) {
		t.Errorf("reserved bytes don't match")
	}

	if string(got[28:48]) != string(h.InfoHash[:]) {
		t.Errorf("info hash doesn't match")
	}

	if string(got[48:68]) != string(h.PeerID[:]) {
		t.Errorf("peer ID doesn't match")
	}
}

func TestHandshakeDecode(t *testing.T) {
	input := []byte{
		19,
		'B', 'i', 't', 'T', 'o', 'r', 'r', 'e', 'n', 't',
		' ', 'p', 'r', 'o', 't', 'o', 'c', 'o', 'l',

		0, 1, 2, 3, 4, 5, 6, 7,

		0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
		10, 11, 12, 13, 14, 15, 16, 17, 18, 19,

		20, 21, 22, 23, 24, 25, 26, 27, 28, 29,
		30, 31, 32, 33, 34, 35, 36, 37, 38, 39,
	}

	h, err := HandshakeDecode(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if h.Pstrlen != 19 {
		t.Errorf("pstrlen: expected 19, got %d", h.Pstrlen)
	}

	if h.Pstr != "BitTorrent protocol" {
		t.Errorf("pstr: expected %q, got %q", "BitTorrent protocol", h.Pstr)
	}

	expectedReserved := [8]byte{0, 1, 2, 3, 4, 5, 6, 7}
	if h.Reserved != expectedReserved {
		t.Errorf("reserved: expected %v, got %v", expectedReserved, h.Reserved)
	}

	expectedInfoHash := [20]byte{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
		10, 11, 12, 13, 14, 15, 16, 17, 18, 19,
	}
	if h.InfoHash != expectedInfoHash {
		t.Errorf("info hash: expected %v, got %v", expectedInfoHash, h.InfoHash)
	}

	expectedPeerID := [20]byte{
		20, 21, 22, 23, 24, 25, 26, 27, 28, 29,
		30, 31, 32, 33, 34, 35, 36, 37, 38, 39,
	}
	if h.PeerID != expectedPeerID {
		t.Errorf("peer ID: expected %v, got %v", expectedPeerID, h.PeerID)
	}
}
