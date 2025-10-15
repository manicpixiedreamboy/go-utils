package rand__test

import (
	"fmt"
	"testing"

	"github.com/manicpixiedreamboy/go-utils/crand"
)

func TestRandomSimple(t *testing.T) {
	n := crand.Random(10)
	fmt.Println(n)
}
