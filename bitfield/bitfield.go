// Package bitfield does bitfield operations
package bitfield

import "fmt"

type BitMap []byte

func (b BitMap) GetHave(pos int) (bool, error) {
	idx := pos / 8
	off := pos % 8
	if idx > len(b) {
		return false, fmt.Errorf("index out of range")
	}
	return b[idx]>>(7-off)&1 != 0, nil
}

func (b BitMap) SetHave(pos int) error {
	idx := pos / 8
	off := pos % 8
	if idx > len(b) {
		return fmt.Errorf("index out of range")
	}
	b[idx] = b[idx] | 1<<(7-off)
	return nil
}
