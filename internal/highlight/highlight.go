package highlight

import (
	"slices"

	"github.com/alecthomas/chroma/v2/styles"
)

func StyleNames() []string {
	return styles.Names()
}

func StyleExists(name string) bool {
	return slices.Contains(StyleNames(), name)
}
