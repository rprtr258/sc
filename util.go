package main

import (
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"os"
	exec_ "os/exec"
	"strings"

	"github.com/rs/zerolog/log"
)

var (
	l                     = log.Logger.With().Str("sc", "log").Logger()
	f                     = fmt.Sprintf
	none iter.Seq[string] = func(func(string) bool) {}
)

func die(s string) {
	cleanup_()
	if sc_verbosity {
		panic(s)
	} else {
		log.Error().Msg(s)
	}
	os.Exit(1)
}

func x(err error) {
	if err != nil {
		die(err.Error())
	}
}

func exec(in string, cmd string, args ...string) (string, bool) {
	l.Debug().Str("stdin", in).Str("cmd", cmd).Strs("args", args).Msg("EXEC")
	var sb strings.Builder
	c := exec_.Command(cmd, args...)
	c.Stdin = strings.NewReader(in)
	c.Stdout = &sb
	c.Stderr = os.Stderr
	err := c.Run()
	return strings.TrimSpace(sb.String()), err == nil
}

func require_pipe() string {
	if !*is_stdin_not_tty {
		die("no data")
	}

	stdin, err := io.ReadAll(os.Stdin)
	x(err)
	return string(stdin)
}

func cleanup_() {
	for _, dir := range sc_tmpfiles {
		x(os.Remove(dir))
	}
}

func initialize_dirs_(d Scdirs) {
	x(os.MkdirAll(d.Base, 0755))
	x(os.MkdirAll(d.Cache, 0755))
	x(os.MkdirAll(d.Config, 0755))
	x(os.MkdirAll(d.Jq, 0755))
	x(os.MkdirAll(d.Tracks, 0755))
}

func does_file_exist(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

func to_json_(obj any) string {
	b, err := json.Marshal(obj)
	x(err)
	return string(b)
}

func to_json_list(list []string) string {
	return "[" + strings.Join(list, ",") + "]"
}

func fromjson(s string) any {
	var m any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		die(fmt.Sprintf("parse json %q: %s", s, err.Error()))
	}
	return m
}

func fromjson2[T any](s string) T {
	var m T
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		die(fmt.Sprintf("parse json as %T %q: %s", m, s, err.Error()))
	}
	return m
}
