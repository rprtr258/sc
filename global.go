package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	isatty "github.com/mattn/go-isatty"
)

type Scdirs struct {
	Base, Cache, Tracks, Jq, Config string
}

type Scexpiration struct {
	cache, resolve, tracks time.Duration
}

func fmtDuration(d time.Duration) string {
	if d == math.MaxInt64 {
		return "inf"
	}
	res := d.String()
	res = strings.Replace(res, "m0s", "m", 1)
	res = strings.Replace(res, "h0m", "h", 1)
	return res
}

func (c Scexpiration) String() string {
	return fmt.Sprintf(
		"{cache: %s, resolve: %s, tracks: %s}",
		fmtDuration(c.cache),
		fmtDuration(c.resolve),
		fmtDuration(c.tracks),
	)
}

type Ctx struct {
	Sc_path, Sc_exec string
	Sc_cfg_file      string
}

func (ctx Ctx) Sc_dirs() Scdirs {
	base := ctx.Sc_path + "/data"
	return Scdirs{
		Base:   base,
		Cache:  base + "/cache",
		Tracks: base + "/tracks",
		Jq:     ctx.Sc_path + "/src/jq",
		Config: filepath.Dir(ctx.Sc_cfg_file),
	}
}

var (
	sc_version    = "0.0.1"
	sc_api_proto  = "https"
	Sc_api_base   = "api-v2.soundcloud.com"
	sc_api        = sc_api_proto + "://" + Sc_api_base
	sc_key        string
	sc_verbosity  = false
	sc_expiration = Scexpiration{
		cache:   time.Hour,
		resolve: 24 * time.Hour,
		tracks:  math.MaxInt64,
	}
	sc_tmpfiles []string

	is_stdout_tty    = &[]bool{isatty.IsTerminal(1)}[0]
	is_stdin_not_tty = &[]bool{!isatty.IsTerminal(0)}[0]
)
