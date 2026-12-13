package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sort"

	"github.com/laptopoutofbattery/soup/internal/audio"
)


type ScanResult struct {
	Files []audio.File
	Warnings []error
}


type ProcessResult struct {
	File *audio.File
	Warning error
}


type ProcessInput struct {
	entry os.DirEntry
	filepath string
}


func scanWorker(id int, entries <-chan ProcessInput, results chan<- ProcessResult, wg *sync.WaitGroup) {
	defer wg.Done()
	for entry := range entries {
		results <- ProcessFile(entry)
	}
}


func ProcessFile(processInput ProcessInput) ProcessResult {
	info, err := processInput.entry.Info()
	if err != nil {
		return ProcessResult{
			Warning: fmt.Errorf("get file info %q: %w", processInput.filepath, err),
		}
	}

	file := audio.File{
			Path: processInput.filepath, 
			Size: info.Size(),
		}
	if err = file.Probe(); err != nil {
		return ProcessResult{
			Warning: fmt.Errorf("probe %q: %w", processInput.filepath, err),
		}
	}

	return ProcessResult{
		File: &file,
		Warning: nil,
	}
}


// scan a directory recursively, adding to a list of entries for processing
func ScanDir(path string, processInputs *[]ProcessInput, result *ScanResult) {
	entries, err := os.ReadDir(path)
	if err != nil {
		result.Warnings = append(
			result.Warnings, 
			fmt.Errorf("read directory %q: %w", path, err),
		)
		return
	}

	for _, v := range entries {
		filepath := filepath.Join(path, v.Name())

		if v.IsDir() {
			ScanDir(filepath, processInputs, result)
			continue
		}

		if audio.IsSupported(filepath) {
			*processInputs = append(
				*processInputs, 
				ProcessInput{
					entry: v,
					filepath: filepath,
				},
			)
		}
	}
}


// recursively scans a given directory for audio files, returning a list of audio files
// use goroutines to process many files at once
func Scan(path string, numWorkers int) (ScanResult, error) {
	if numWorkers < 1 {
		return ScanResult{}, fmt.Errorf("worker count must be at least 1")
	}
	if numWorkers > 30 {
		return ScanResult{}, fmt.Errorf("worker count greater than 30")
	}

	info, err := os.Stat(path)
    if err != nil {
        return ScanResult{}, fmt.Errorf("scan root %q: %w", path, err)
    }
    if !info.IsDir() {
        return ScanResult{}, fmt.Errorf("%q is not a directory", path)
    }

	result := ScanResult{
		Files: []audio.File{},
		Warnings: []error{},
	}

	var processInputs []ProcessInput
	ScanDir(path, &processInputs, &result)

	var wg sync.WaitGroup
	workerEntries := make(chan ProcessInput, numWorkers)
	workerResults := make(chan ProcessResult, numWorkers)

	for i := range numWorkers {
		wg.Add(1)
		go scanWorker(i, workerEntries, workerResults, &wg)
	}

	go func() {
		wg.Wait()
		close(workerResults)
	}()

	go func() {
		defer close(workerEntries)
		for _, i := range processInputs {
			workerEntries <- i
		}
	}()

	for r := range workerResults {
		if r.Warning != nil {
			result.Warnings = append(
				result.Warnings,
				r.Warning,
			)
			continue
		}

		result.Files = append(
			result.Files, 
			*r.File,
		)
	}

	sort.Slice(result.Files, func(i, j int) bool {
        return result.Files[i].Path < result.Files[j].Path
    })
	
	return result, nil
}