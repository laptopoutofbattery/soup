package scanner

import(
	"os"
	"log"
	"path/filepath"
)

type AudioFile struct {
	Path string
	Size int64
}

var audioExts = map[string]bool{
	".mp3": true,
	".wav": true,
	".flac": true,
	".m4a": true,
	".ogg": true,
	".aac": true,
	".aiff": true,
}

func Scan(path string) []AudioFile {
	entries, err := os.ReadDir(path)

	if err != nil {
		log.Fatal(err)
	}

	var ret []AudioFile
	for _, v := range entries {
		if v.IsDir() {
			ret = append(ret, Scan(path+"/"+v.Name())...)
		}

		if audioExts[filepath.Ext(v.Name())] {
			info, err := v.Info()
	
			if err != nil {
				log.Fatal(err)
			}
		
			ret = append(ret, AudioFile{info.Name(), info.Size()})
		}
	}

	return ret
}
