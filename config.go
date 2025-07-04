package main

import (
	"fmt"
	"os"
)

func load_config_(sc_cfg_file string) {
	log_debug_("loading config file " + sc_cfg_file)
	if !does_file_exist(sc_cfg_file) {
		x(os.WriteFile(sc_cfg_file, []byte("export SOUNDCLOUD_CLIENT_ID=\"\""), 0666))
	}

	cfg, err := os.ReadFile(sc_cfg_file)
	x(err)
	fmt.Sscanf(string(cfg), "export SOUNDCLOUD_CLIENT_ID=%q", &sc_key)
}
