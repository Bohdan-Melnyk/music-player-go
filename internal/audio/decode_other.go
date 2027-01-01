//go:build !windows

package audio

import (
	"errors"

	"github.com/gopxl/beep/v2"
)

func decodeSystem(string) (beep.StreamSeekCloser, beep.Format, error) {
	return nil, beep.Format{}, errors.New("M4A та AAC підтримуються лише у Windows")
}
