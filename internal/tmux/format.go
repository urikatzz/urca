package tmux

import (
	"fmt"
	"strconv"
)

func itoa(n int) string { return strconv.Itoa(n) }

func hexBytes(s string) []string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = fmt.Sprintf("%02x", s[i])
	}
	return out
}
