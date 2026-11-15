package scanner

import(
	"os"
	"path/filepath"
	"strings"
	"errors"
	"github.com/laptopoutofbattery/soup/internal/audio"
)


// recursively scans a given directory for audio files, returning a list of audio files
func Scan(path string) ([]audio.File, error) {	
	entries, err := os.ReadDir(path)
	if errors.Is(err, os.ErrPermission) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var ret []audio.File
	for _, v := range entries {
		if v.IsDir() {
			dir, err := Scan(filepath.Join(path, v.Name()))
			if err != nil {
				return nil, err
			}

			ret = append(ret, dir...)
		}

		if audio.Exts[strings.ToLower(filepath.Ext(v.Name()))] {
			info, err := v.Info()
			if err != nil {
				return nil, err
			}
		
			ret = append(
				ret, 
				audio.File{
					Path: filepath.Join(path, info.Name()), 
					Size: info.Size(),
				},
			)
		}
	}

	return ret, nil
}
