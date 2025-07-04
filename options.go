package main

import (
	"fmt"

	"github.com/spf13/pflag"
)

var (
	cmd         string
	sc_trailing []string
	force       *bool
	take        *string
)

func parseOpts(ctx *Ctx) {
	take = pflag.StringP("take", "t", "x", "set the limit on results")
	verbose := pflag.BoolP("verbose", "V", false, "enable verbose output")
	version := pflag.BoolP("version", "v", false, "show the version")
	force = pflag.BoolP("force", "f", false, "always download new files")
	cache := pflag.StringP("cache", "c", "", "set the cache dir")
	config := pflag.StringP("config", "C", "", "set the configuration file")
	is_stdout_tty = pflag.Bool("force-tty-out", *is_stdout_tty, "force sc to think it is outputting to a tty")
	is_stdin_not_tty = pflag.Bool("force-tty-in", *is_stdin_not_tty, "force sc to think it is reading from a tty")
	pflag.Parse()

	log_debug_("parsed options: ${(kv)sc_opt}")

	if *version {
		echo("sc version " + sc_version)
		return
	}

	if *cache != "" {
		ctx.Sc_path = *cache
		ctx.Sc_exec += "--cache=" + *cache
	}

	if *config != "" {
		log_debug_("setting config file to " + *config)
		ctx.Sc_cfg_file = *config
		ctx.Sc_exec += "--config=" + *config
	}

	if *take != "x" {
		ctx.Sc_exec += "--take=" + fmt.Sprint(take)
	}

	if *verbose {
		sc_verbosity = true
		ctx.Sc_exec += "--verbose"
	}

	optparse_trailing := pflag.Args()
	if len(optparse_trailing) == 0 {
		optparse_trailing = []string{""}
	}

	cmd = optparse_trailing[0]
	sc_trailing = optparse_trailing[1:]

	log_debug_("new sc_exec: " + ctx.Sc_exec)
}
