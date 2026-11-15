package audio


// audio file
type File struct {
	Path string
	Size int64
}


func (f *File) SizeMB() float64 {
	return float64(f.Size) / 1000000.0
}


// valid extensions
var Exts = map[string]bool{
	".mp3": true,
	".wav": true,
	".flac": true,
	".m4a": true,
	".ogg": true,
	".aac": true,
	".aiff": true,
}