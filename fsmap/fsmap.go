package fsmap

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
)

func check(err error) {
	if err != nil {
		log.Fatal(err.Error())
	}
}

type Kind uint8

const (
	KindValue Kind = iota
	KindMap
)

type FSMap struct {
	fs afero.Fs
}

type Entry struct {
	Kind Kind
}

var osFs = afero.NewOsFs()

func New(dir string) FSMap {
	return FSMap{
		fs: afero.NewBasePathFs(osFs, dir),
	}
}

func (m FSMap) Get(key string) Entry {
	stat, err := m.fs.Stat(key)
	check(err)
	if stat.IsDir() {
		return Entry{
			Kind: KindMap,
		}
	} else {
		return Entry{
			Kind: KindValue,
		}
	}
}

func (m FSMap) TryGet(key string) (Entry, bool) {
	stat, err := m.fs.Stat(key)
	if err != nil {
		return Entry{}, false
	}
	if stat.IsDir() {
		return Entry{
			Kind: KindMap,
		}, true
	} else {
		return Entry{
			Kind: KindValue,
		}, true
	}
}

func (m FSMap) GetMap(key string) FSMap {
	return FSMap{
		fs: afero.NewBasePathFs(m.fs, key),
	}
}

func (m FSMap) GetValue(key string) any {
	f, err := m.fs.Open(key)
	if err != nil {
		return nil
	}
	defer f.Close()
	var res any
	if err := json.NewDecoder(f).Decode(&res); err != nil {
		return nil
	}
	return res
}

func (m FSMap) TryGetValue(key string) (any, bool) {
	f, err := m.fs.Open(key)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	var res any
	check(json.NewDecoder(f).Decode(&res))
	return res, true
}

func (m FSMap) SetValue(key string, value any) {
	check(m.fs.MkdirAll(filepath.Dir(key), 0700))
	f, err := m.fs.OpenFile(key, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	check(err)
	defer f.Close()
	check(json.NewEncoder(f).Encode(value))
}

func (m FSMap) Delete(key string) {
	check(m.fs.Remove(key))
}
