package audio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/wav"
)

// decode відкриває файл і обирає декодер за розширенням.
func decode(filePath string) (beep.StreamSeekCloser, beep.Format, error) {
	switch ext := strings.ToLower(filepath.Ext(filePath)); ext {
	case ".mp3":
		return decodeFile(filePath, func(f *os.File) (beep.StreamSeekCloser, beep.Format, error) {
			return mp3.Decode(f)
		})
	case ".wav":
		return decodeFile(filePath, func(f *os.File) (beep.StreamSeekCloser, beep.Format, error) {
			return wav.Decode(f)
		})
	case ".m4a", ".aac":
		return decodeSystem(filePath)
	default:
		return nil, beep.Format{}, fmt.Errorf("непідтримуваний формат: %q", ext)
	}
}

func decodeFile(
	filePath string,
	dec func(*os.File) (beep.StreamSeekCloser, beep.Format, error),
) (beep.StreamSeekCloser, beep.Format, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, beep.Format{}, err
	}
	s, format, err := dec(f)
	if err != nil {
		f.Close()
		return nil, beep.Format{}, err
	}
	return s, format, nil
}
