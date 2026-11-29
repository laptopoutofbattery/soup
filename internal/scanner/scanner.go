package scanner

import(
	"os"
	"path/filepath"
	"github.com/laptopoutofbattery/soup/internal/audio"
	"fmt"
)


type ScanResult struct {
	Files []audio.File
	Warnings []error
}


// recursively scans a given directory for audio files, returning a list of audio files
func Scan(path string) (ScanResult, error) {
	info, err := os.Stat(path)
    if err != nil {
        return ScanResult{}, fmt.Errorf("scan root: %w", err)
    }
    if !info.IsDir() {
        return ScanResult{}, fmt.Errorf("%q is not a directory", path)
    }

	var files []audio.File
	var warnings []error
	result := ScanResult{
		Files: files,
		Warnings: warnings,
	}

	err = ScanDir(path, &result)
	if err != nil {
		return result, err
	}

	return result, nil
}

func ScanDir(path string, result *ScanResult) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		result.Warnings = append(
			result.Warnings, 
			fmt.Errorf("read directory: %w", err),
		)
		return nil
	}

	for _, v := range entries {
		entry := filepath.Join(path, v.Name())

		if v.IsDir() {
			err := ScanDir(entry, result)
			if err != nil {
				return err
			}
		}

		if audio.IsSupported(v.Name()) {
			info, err := v.Info()
			if err != nil {
				result.Warnings = append(
					result.Warnings, 
					fmt.Errorf("get file info: %w", err),
				)
				continue
			}
		
			file := audio.File{
					Path: entry, 
					Size: info.Size(),
				}
			err = file.Probe()
			if err != nil {
				result.Warnings = append(
					result.Warnings,
					fmt.Errorf("probe %q: %w", path, err),
				)
				continue
			}

			result.Files = append(
				result.Files, 
				file,
			)
		}
	}

	return nil
}