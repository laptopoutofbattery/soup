package audio

import(
	"testing"
	"os/exec"
	"path/filepath"
	"context"
	"strings"
	"errors"
	"time"
	"fmt"
)

// helper function to generate test audio files using ffmpeg
func touchAudioFile(t *testing.T, path string, sampleRate int, duration int) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-f", "lavfi",
		"-i", fmt.Sprintf("\"sine=frequency=440:sample_rate=%d:duration=%d\"", sampleRate, duration),
		path,
	)
	_, err := cmd.Output()
	if ctx.Err() != nil {
		t.Fatalf("touch audio file (timeout): %v", ctx.Err())
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("touch audio file: %v: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
		t.Fatalf("touch audio file: %v", err)
	}
}

func TestProbe(t *testing.T) {
	// test cases
	dir := t.TempDir()
	touchAudioFile(t, filepath.Join(dir, "output.wav"), 44100, 5)

	var want = Metadata{
		Duration: 5,
		BitRate: 705724,
		Encoder: "Lavf59.27.100",
		Streams: []Stream{{
			CodecName: "pcm_s16le",
			CodecType: "audio",
			SampleRate: 44100,
			Channels: 1,
			BitRate: 705600,
		}},
	}

	var out = File{
		Path: filepath.Join(dir, "output.wav"),
	}
	err := out.Probe()
	if err != nil {
		t.Errorf("error: %v", err)
	}

	if out.Metadata.Duration != want.Duration {
		t.Errorf("got  %+v\nwant %+v", out.Metadata, want)
	}
	if out.Metadata.BitRate != want.BitRate {
		t.Errorf("got  %+v\nwant %+v", out.Metadata, want)
	}
	if out.Metadata.Encoder != want.Encoder {
		t.Errorf("got  %+v\nwant %+v", out.Metadata, want)
	}
	if out.Metadata.Streams[0] != want.Streams[0] {
		t.Errorf("got  %+v\nwant %+v", out.Metadata, want)
	}
}