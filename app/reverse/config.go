package reverse

import (
	"crypto/rand"
	"io"

	"runtimed.local/core/module-v1/common/dice"
)

func (c *Control) FillInRandom() {
	randomLength := dice.Roll(64)
	randomLength++
	c.Random = make([]byte, randomLength)
	io.ReadFull(rand.Reader, c.Random)
}
