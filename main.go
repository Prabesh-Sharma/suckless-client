package main

import (
	"fmt"

	"github.com/Prabesh-Sharma/suckless-client/handler"
	"github.com/Prabesh-Sharma/suckless-client/peer"
)

func main() {
	tf := handler.NewTorrentFile()
	err := tf.TorrentFileHandler("/home/albert/ssd/suckless-client/test-file/test.torrent")
	if err != nil {
		fmt.Println(err)
	}
	peers, err := peer.DiscoverPeers(tf)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("%+v", peers)
}
