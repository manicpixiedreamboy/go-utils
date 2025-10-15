package hash__test

import (
	"fmt"
	"testing"

	"github.com/manicpixiedreamboy/go-utils/hash"
)

func TestHashSimple(t *testing.T) {
	h := hash.Hash(123, 123, 32453245, "234234")
	fmt.Println(h)
}
