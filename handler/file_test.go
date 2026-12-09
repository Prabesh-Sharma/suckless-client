package handler

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTorrentFileHandler(t *testing.T) {
	pieces := make([]byte, 20)

	for i := range pieces {
		pieces[i] = byte(i)
	}

	torrent := append(
		[]byte("d8:announce19:http://tracker.com/4:infod6:lengthi123e4:name4:test12:piece lengthi20e6:pieces20:"),
		pieces...,
	)
	torrent = append(torrent, []byte("ee")...)

	dir := t.TempDir()
	path := filepath.Join(dir, "test.torrent")

	err := os.WriteFile(path, torrent, 0o644)
	if err != nil {
		t.Fatalf("failed to create torrent file: %v", err)
	}

	tf := NewTorrentFile()

	err = tf.TorrentFileHandler(path)
	if err != nil {
		t.Fatalf("TorrentFileHandler() error = %v", err)
	}

	if tf.Announce != "http://tracker.com/" {
		t.Errorf("Announce = %q, want %q", tf.Announce, "http://tracker.com/")
	}

	if tf.Length != 123 {
		t.Errorf("Length = %d, want 123", tf.Length)
	}

	if tf.Name != "test" {
		t.Errorf("Name = %q, want %q", tf.Name, "test")
	}

	if tf.PieceLength != 20 {
		t.Errorf("PieceLength = %d, want 20", tf.PieceLength)
	}

	if len(tf.PieceHashes) != 1 {
		t.Fatalf("got %d piece hashes, want 1", len(tf.PieceHashes))
	}

	for i := range 20 {
		if tf.PieceHashes[0][i] != byte(i) {
			t.Errorf("piece hash byte %d = %d, want %d",
				i, tf.PieceHashes[0][i], i)
		}
	}
}
