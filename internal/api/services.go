package api

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/laptopoutofbattery/soup/internal/audio"
	"github.com/laptopoutofbattery/soup/internal/library"
)


var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)


type ScanRequest struct {
	Path string
	Workers int
}


type FileRequest struct {
	// path string
	id int //implement with db in the future
}


type AudioLibrary interface {
	Replace(files []audio.File)
	Get(id int) (library.Track, bool)
}


type Services interface {
	Scan(ctx context.Context, req ScanRequest) (error)
	Get(ctx context.Context, req FileRequest) (library.Track, error)
}


type services struct {
	lib AudioLibrary
	scanFunc scanFunc
}


func NewServices(lib AudioLibrary, scanFunc scanFunc) *services {
	return &services{
		lib: lib,
		scanFunc: scanFunc,
	}
}


func (s *services) Scan(ctx context.Context, req ScanRequest) (error) {
	if len(req.Path) == 0 {
		return fmt.Errorf("%w: path is required", ErrInvalidInput)
	}
	if req.Workers < 1 || req.Workers > 30 {
		return fmt.Errorf("%w: number of workers must be between 1 and 30", ErrInvalidInput)
	}

	files, warnings, err := s.scanFunc(ctx, req.Path, req.Workers)
	if err != nil {
		return err
	}

	s.lib.Replace(files)

	if len(warnings) > 0 {
		log.Printf("scan warnings:\n")
		for _, v := range warnings {
			log.Printf("%v\n", v)
		}
	}

	return nil
}

func (s *services) Get(ctx context.Context, req FileRequest) (library.Track, error) {
	track, ok := s.lib.Get(req.id)
	if !ok {
		return library.Track{}, fmt.Errorf("%v: track %d", ErrNotFound, req.id)
	}
	return track, nil
}