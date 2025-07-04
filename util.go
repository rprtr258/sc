package main

import (
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"math"
	"os"
	exec_ "os/exec"
	"slices"
	"strings"
	"time"

	"github.com/rprtr258/sc/fsmap"
)

var f = fmt.Sprintf

func die_(s string) {
	if sc_verbosity {
		panic(s)
	} else {
		log_err_(s)
	}
	cleanup_()
	os.Exit(1)
}

func x(err error) {
	if err != nil {
		die_(err.Error())
	}
}

func exec(in string, cmd string, args ...string) (string, bool) {
	log_debug_(f("EXEC stdin=%q cmd=%s args=%v", in, cmd, args))
	var sb strings.Builder
	c := exec_.Command(cmd, args...)
	c.Stdin = strings.NewReader(in)
	c.Stdout = &sb
	c.Stderr = os.Stderr
	err := c.Run()
	return strings.TrimSpace(sb.String()), err == nil
}

func jq(data string, flags ...string) string {
	res, _ := exec(data, "jq", flags...)
	return res
}

func echo(s string) {
	fmt.Println(s)
}

func log_(s string) {
	fmt.Fprintf(os.Stderr, "[sc log] %s\n", s)
}

func log_debug_(s string) {
	if !sc_verbosity {
		return
	}
	log_(f("[debug] %s", s))
}

func log_err_(s string) {
	log_(f("[error] %s", s))
}

func need_pipe_() string {
	if !*is_stdin_not_tty {
		die_("no data")
	}

	stdin, err := io.ReadAll(os.Stdin)
	x(err)
	return string(stdin)
}

func cleanup_() {
	for _, dir := range sc_tmpfiles {
		os.RemoveAll(dir)
		// if [[ -f $dir ]]; then
		//   rm "$dir"
		// else [[ -d $dir ]]; then
		//   rm -r "$dir"
		// fi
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

func split_(cacheDir, ep, data string) {
	cache := fsmap.New(cacheDir)
	id := jq(data, ".id")
	cache.SetValue(f("/%s/%s", ep, id), fromjson(data))
}

func extract_collection_(ctx *Ctx, data string) []string {
	return slices.Collect(jq_(ctx.Sc_dirs(), data, jqOpts{query: []string{".collection[]"}, compact: true}))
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
	_ = json.Unmarshal([]byte(s), &m)
	return m
}

func fromjson2[T any](s string) T {
	var m T
	_ = json.Unmarshal([]byte(s), &m)
	return m
}

func is_fresh_(file string, target time.Duration) bool {
	stat, _ := os.Stat(file)
	age := time.Since(stat.ModTime())

	log_debug_("checking $file (${age}s old), best-by $tgt")
	res := target == math.MaxInt64 || age < target
	if res {
		log_debug_("its fresh!")
	}

	return res
}

var none iter.Seq[string] = func(func(string) bool) {}
