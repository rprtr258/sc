package main

import (
	"fmt"
	"os"

	"github.com/rs/zerolog/log"
)

func load_config_(sc_cfg_file string) {
	log.Debug().Str("sc_cfg_file", sc_cfg_file).Msg("loading config")
	if !does_file_exist(sc_cfg_file) {
		x(os.WriteFile(sc_cfg_file, []byte("export SOUNDCLOUD_CLIENT_ID=\"\""), 0666))
	}

	cfg, err := os.ReadFile(sc_cfg_file)
	x(err)
	_, err = fmt.Sscanf(string(cfg), "export SOUNDCLOUD_CLIENT_ID=%q", &sc_key)
	x(err)
}
