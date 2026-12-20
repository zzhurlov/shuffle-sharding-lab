package utils

import (
	"github.com/zeebo/xxh3"
)

func Hash(value string) uint64 {
	return xxh3.HashString(value)
}
