package ui

import (
	"io/fs"
	"log"
	"path"
	"strings"

	"github.com/dschmidt/go-layerfs"
)

type LayerFS struct {
	fs []fs.FS
}

func (m *LayerFS) Register(s fs.FS) {
	m.fs = append(m.fs, s)
}

func (m *LayerFS) Filesystem() fs.FS {
	return layerfs.New(m.fs...)
}

var _ fs.FS = (*RemovePathElementFS)(nil)

type RemovePathElementFS struct {
	element  string
	fs       fs.FS
	position int
}

func NewRemovePathElementFS(element string, position int, base fs.FS) *RemovePathElementFS {
	return &RemovePathElementFS{
		element:  element,
		position: position,
		fs:       base,
	}
}

func (s *RemovePathElementFS) Open(name string) (fs.File, error) {
	pieces := strings.Split(name, "/")

	if len(pieces)-1 < s.position {
		return nil, fs.ErrNotExist
	}

	if pieces[s.position] != s.element {
		return nil, fs.ErrNotExist
	}

	fh, err := s.fs.Open(path.Join(append(pieces[0:s.position], pieces[s.position+1:]...)...))
	if err != nil {
		log.Println("Jason... " + err.Error())
		if strings.Contains(err.Error(), "could not Open") {
			err = fs.ErrNotExist
		}
	}

	return fh, err
}
