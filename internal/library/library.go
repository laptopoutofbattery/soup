package library

import (
	"github.com/laptopoutofbattery/soup/internal/audio"
)


type Track struct {
	Id int
	File audio.File
}


type Library struct {
	tracks []Track
}


func New() *Library {
	return &Library{}
}

func (lib *Library) Replace(files []audio.File) {
	for v, file := range files {
		lib.tracks = append(
			lib.tracks, 
			Track{
				Id: v + 1,
				File: file,
			},
		)
	}
}


func (lib *Library) Get(id int) (Track, bool) {
	if id < 1 || id > len(lib.tracks) {
		return Track{}, false
	}
	return lib.tracks[id-1], true
}