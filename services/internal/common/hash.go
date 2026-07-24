package common

import (
	"encoding/binary"
	"slices"
	"strings"

	"github.com/zeebo/xxh3"
)

const (
	hashMessagePrefix = "message:v2|"
)

func BuildMessageHash(s string, orderInsensitive bool) uint64 {
	words := strings.Fields(s)
	mode := byte('o')
	if orderInsensitive {
		slices.Sort(words)
		mode = 's'
	}
	capacity := len(hashMessagePrefix) + 1
	for _, word := range words {
		capacity += binary.MaxVarintLen64 + len(word)
	}

	var stack [1024]byte
	var buf []byte

	if capacity <= len(stack) {
		buf = stack[:0]
	} else {
		buf = make([]byte, 0, capacity)
	}

	buf = append(buf, hashMessagePrefix...)
	buf = append(buf, mode)

	for _, word := range words {
		// Length prefix avoids separator ambiguity.
		buf = binary.AppendUvarint(buf, uint64(len(word)))
		buf = append(buf, word...)
	}

	return xxh3.Hash(buf)
}
