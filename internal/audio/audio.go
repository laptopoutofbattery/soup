package audio


import(
	"path/filepath"
	"strings"
	"os/exec"
	"context"
	"time"
	"encoding/json"
	"fmt"
	"errors"
)

// audio file
type File struct {
	Path string
	Size int64
	Metadata Metadata
}


func (f File) SizeMB() float64 {
	return float64(f.Size) / 1000000.0
}


type Metadata struct {
	Duration float64
	BitRate int
	Encoder string
	Streams []Stream
}


type Stream struct {
	CodecName string `json:"codec_name"`
	CodecType string `json:"codec_type"`
	SampleRate int `json:"sample_rate,string"`
	Channels int `json:"channels"`
	BitRate int64 `json:"bit_rate,string"`
}

// ffprobe results
type ProbeResults struct {
	Streams []Stream `json:"streams"`
	Format struct {
		Duration float64 `json:"duration,string"`
		Size int `json:"size,string"`
		BitRate int `json:"bit_rate,string"`
		ProbeScore int `json:"probe_score"`
		Tags struct {
			Encoder string `json:"encoder"`
		} `json:"tags"`
	} `json:"format"`
}


// ffprobe to find metadata
func (f *File) Probe() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-select_streams", "a",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		f.Path,
	)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return fmt.Errorf("run ffprobe (timeout): %w", ctx.Err())
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return fmt.Errorf("run ffprobe: %w: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
		return fmt.Errorf("run ffprobe: %w", err)
	}

	var results ProbeResults
	err = json.Unmarshal(out, &results)
	if err != nil {
		return fmt.Errorf("parse probe results: %w", err)
	}

	f.Metadata = Metadata{
		Duration: results.Format.Duration,
		BitRate: results.Format.BitRate,
		Encoder: results.Format.Tags.Encoder,
	}

	for _, v := range results.Streams {
		f.Metadata.Streams = append(
			f.Metadata.Streams,
			v,
		)
	}

	return nil
}


// valid extensions
var exts = map[string]bool{
	".mp3": true,
	".wav": true,
	".flac": true,
	".m4a": true,
	".ogg": true,
	".aac": true,
	".aiff": true,
}


var ErrUnsupportedAudioFile = errors.New("unsupported audio file type")


func IsSupported(path string) bool {
	return exts[strings.ToLower(filepath.Ext(path))]
}