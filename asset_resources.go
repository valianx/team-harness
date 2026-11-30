package teamharness

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const openCodeSkills = "installer-assets/opencode-skills"

// sharedResources overlays canonical resources at their original OpenCode paths.
// It keeps component sources and installed relative links stable across updates.
type sharedResources struct {
	base     fs.FS
	sources  map[string]string
	children map[string]map[string]string
}

func withSharedOpenCodeResources(base fs.FS) fs.FS {
	index, err := fs.ReadFile(base, "installer-assets/opencode-resources.json")
	if err != nil {
		panic(err)
	}
	var aliases map[string]string
	if err := json.Unmarshal(index, &aliases); err != nil {
		panic(err)
	}
	assets := sharedResources{base, make(map[string]string), make(map[string]map[string]string)}
	for relative, source := range aliases {
		if !fs.ValidPath(relative) || relative == "." || !fs.ValidPath(source) || !strings.HasPrefix(source, "skills/") {
			panic("invalid OpenCode resource alias")
		}
		for target := openCodeSkills + "/" + relative; target != openCodeSkills; target, source = path.Dir(target), path.Dir(source) {
			assets.sources[target] = source
			parent := path.Dir(target)
			if assets.children[parent] == nil {
				assets.children[parent] = make(map[string]string)
			}
			assets.children[parent][path.Base(target)] = target
		}
	}
	return assets
}

func (s sharedResources) open(name string) (fs.File, error) {
	file, err := s.base.Open(name)
	if source, ok := s.sources[name]; ok && errors.Is(err, fs.ErrNotExist) {
		return s.base.Open(source)
	}
	return file, err
}

func (s sharedResources) Open(name string) (fs.File, error) {
	file, err := s.open(name)
	if err != nil || len(s.children[name]) == 0 {
		return file, err
	}
	entries, err := s.ReadDir(name)
	if err != nil {
		file.Close()
		return nil, err
	}
	return &resourceDir{File: file, entries: entries}, nil
}

func (s sharedResources) Stat(name string) (fs.FileInfo, error) {
	file, err := s.open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return file.Stat()
}

func (s sharedResources) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(s.base, name)
	children := s.children[name]
	if len(children) == 0 || (err != nil && !errors.Is(err, fs.ErrNotExist)) {
		return entries, err
	}
	seen := make(map[string]bool, len(entries))
	for _, entry := range entries {
		seen[entry.Name()] = true
	}
	for child, target := range children {
		if seen[child] {
			continue
		}
		info, err := s.Stat(target)
		if err != nil {
			return nil, err
		}
		entries = append(entries, fs.FileInfoToDirEntry(info))
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}

type resourceDir struct {
	fs.File
	entries []fs.DirEntry
}

func (d *resourceDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if n > 0 && len(d.entries) == 0 {
		return nil, io.EOF
	}
	if n <= 0 || n > len(d.entries) {
		n = len(d.entries)
	}
	entries := d.entries[:n]
	d.entries = d.entries[n:]
	return entries, nil
}
