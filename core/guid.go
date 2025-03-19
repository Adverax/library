package core

import (
	"crypto/rand"
)

type UUID [16]byte

func NewGUID() UUID {
	u := UUID{}
	if _, err := rand.Read(u[:]); err != nil {
		panic(err)
	}
	// version
	u[6] = (u[6] & 0x0f) | (4 << 4)
	// variant
	u[8] = (u[8]&(0xff>>2) | (0x02 << 6))
	return u
}
