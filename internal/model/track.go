// Package model містить дані, з якими працює плеєр.
package model

import (
	"path"
	"strings"
)

// Track — один аудіофайл у плейлисті.
type Track struct {
	Title    string
	Artist   string
	FilePath string
}

// NewTrack бере назву з імені файлу. ID3-теги поки не читаються.
func NewTrack(filePath string) Track {
	name := path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	if ext := path.Ext(name); len(ext) > 1 {
		name = strings.TrimSuffix(name, ext)
	}
	return Track{Title: name, Artist: "Unknown Artist", FilePath: filePath}
}

func (t Track) String() string {
	return t.Artist + " — " + t.Title
}
