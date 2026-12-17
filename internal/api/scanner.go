package api

import (
	"context"

	"github.com/laptopoutofbattery/soup/internal/audio"
	"github.com/laptopoutofbattery/soup/internal/scanner"
)


/*
type Scanner interface {
	Scan(ctx context.Context, path string, workers int) (files []audio.File, warnings []error, err error)
	// GetFile(ctx context.Context) (*audio.File, error)
}


type dirscanner struct{}


func (dirscanner) Scan(ctx context.Context, path string, workers int) ([]audio.File, []error, error) {
	scanResult, err := scanner.Scan(path, workers)
	if err != nil {
		return nil, nil, err
	}
	return scanResult.Files, scanResult.Warnings, err
}
*/

type scanFunc func(ctx context.Context, path string, workers int) ([]audio.File, []error, error)

func Scan(ctx context.Context, path string, workers int) ([]audio.File, []error, error) {
	scanResult, err := scanner.Scan(path, workers)
	if err != nil {
		return nil, nil, err
	}
	return scanResult.Files, scanResult.Warnings, err
}