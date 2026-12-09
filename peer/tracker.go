// Package peer handles peer discovery using trackerURL
package peer

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"

	"github.com/Prabesh-Sharma/suckless-client/decode"
	"github.com/Prabesh-Sharma/suckless-client/handler"
)

const PORT = 6969

type Peer struct {
	IP   net.IP
	Port uint16
}

func buildTrackerURL(tf *handler.TorrentFile) string {
	tf.PeerID = buildPeerID()
	trackerURL := tf.Announce + "?" +
		"info_hash=" + url.QueryEscape(string(tf.InfoHash[:])) + "&" +
		"peer_id=" + url.QueryEscape(string(tf.PeerID[:])) + "&" +
		"port=" + strconv.Itoa(PORT) + "&" +
		"left=" + strconv.Itoa(tf.Length) + "&" +
		"uploaded=0" + "&" +
		"downloaded=0" + "&" +
		"compact=1"
	return trackerURL
}

func buildPeerID() [20]byte {
	var peerID [20]byte
	copy(peerID[:], "-SC0001-") // suckless-client V0001
	rand.Read(peerID[8:])
	return peerID
}

func DiscoverPeers(tf *handler.TorrentFile) ([]Peer, error) {
	trackerURL := buildTrackerURL(tf)
	resp, err := http.Get(trackerURL)
	if err != nil {
		return nil, fmt.Errorf("error while getting tracker resp")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading resp.Body")
	}
	p := decode.NewBencodeParser(body)
	decoded, err := p.Decoder()
	if err != nil {
		return nil, fmt.Errorf("error while parsing tracker response into dict")
	}
	trackerRespDict := decoded.(map[string]any)
	peerBytes, ok := trackerRespDict["peers"].(string)
	if !ok {
		return nil, fmt.Errorf("type casting failed trackerRespDict")
	}
	peers, err := buildPeers([]byte(peerBytes))
	if err != nil {
		return nil, err
	}
	return peers, nil
}

// decodes IP-Port from 6 bytes(4bytes-IP,2bytes-Port)
func buildPeers(peerBytes []byte) ([]Peer, error) {
	if len(peerBytes)%6 != 0 {
		return nil, fmt.Errorf("received malformed peers")
	}
	peerLen := 6
	numPeers := len(peerBytes) / peerLen
	peers := make([]Peer, numPeers)
	for i := range numPeers {
		pos := i * peerLen
		peers[i].IP = net.IP(peerBytes[pos : pos+4])
		peers[i].Port = binary.BigEndian.Uint16(peerBytes[pos+4 : pos+6])
	}
	return peers, nil
}
