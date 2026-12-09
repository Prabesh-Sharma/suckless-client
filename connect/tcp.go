// Package connect implements p2p tcp connection
package connect

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/Prabesh-Sharma/suckless-client/handler"
	"github.com/Prabesh-Sharma/suckless-client/peer"
)

type Node struct {
	conn net.Conn
}

func SetupTCPConn(peers []peer.Peer, tf handler.TorrentFile) (*[]Node, error) {
	var Nodes []Node
	for _, peer := range peers {
		conn, err := net.DialTimeout("tcp", string(peer.IP), 3*time.Second)
		if err != nil {
			fmt.Print("error connecting to peer", peer)
		}
		n, err := PeerHandshake(conn, tf.InfoHash, tf.PeerID)
		if err != nil {
			log.Fatal(err)
			conn.Close()
		}
	}
	return &Nodes, nil
}

	conn.SetDeadline(time.Now().Add(3 * time.Second))
func PeerHandshake(conn net.Conn, infoHash [20]byte, peerID [20]byte) (*peer.Handshake, error) {
	defer conn.SetDeadline(time.Time{})
	h := peer.NewHandshake(peerID, infoHash)
	req := h.HandshakeEncode()
	_, err := conn.Write(req)
	if err != nil {
		return nil, err
	}
	var buf []byte
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	res := peer.HandshakeDecode()
	return res, nil
}
