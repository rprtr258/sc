package main

import (
	"fmt"
	"log"
	"os"
)

func run() error {
	sc_exec, err := os.Executable()
	if err != nil {
		return err
	}

	sc_path := "."
	// fmt.Println("USING PATH", sc_path) // TODO: remove/use mktemp

	ctx := &Ctx{
		Sc_path:     sc_path,
		Sc_exec:     sc_exec,
		Sc_cfg_file: "HOME/.config/sc/config.zsh",
	}
	parseOpts(ctx)

	if cmd == "" {
		die_("no command provided")
	}

	if c, ok := cmds_alias[cmd[0]]; len(cmd) == 1 && ok {
		cmd = c
	}

	fn, ok := cmds[cmd]
	if !ok {
		die_(f("invalid command %q", cmd))
	}

	load_config_(ctx.Sc_cfg_file)
	initialize_dirs_(ctx.Sc_dirs())
	for v := range fn(ctx) {
		fmt.Println(v)
	}

	cleanup_()
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatalln(err.Error())
	}
}
