package main

import (
	"iter"
	"strings"

	"github.com/rs/zerolog/log"
)

type query_group = struct {
	track, tracks, user, users, mix string
}

type query_selector func(query_group) string

var (
	qtrack  query_selector = func(q query_group) string { return q.track }
	qtracks query_selector = func(q query_group) string { return q.tracks }
	quser   query_selector = func(q query_group) string { return q.user }
	qusers  query_selector = func(q query_group) string { return q.users }
	qmix    query_selector = func(q query_group) string { return q.mix }
)

var queries = struct {
	disp      query_group
	disp_desc query_group
	raw       query_group
	raw_desc  query_group
}{
	disp: query_group{
		track:  `import "sc_common" as sc; [.] | flatten | sc::lim | map(sc::track_nice) | sc::to_table`,
		tracks: `import "sc_common" as sc; [.] | flatten | sc::lim | map(sc::track_nice) | sc::to_table`,
		user:   `import "sc_common" as sc; [.] | flatten | sc::lim | map(sc::user_nice) | sc::to_table`,
		users:  `import "sc_common" as sc; [.] | flatten | sc::lim | map(sc::user_nice) | sc::to_table`,
		mix: `import "sc_common" as sc;
"type|name|desc\n" +
([.] | flatten | sc::lim | map(
  sc::switch(
    ["user", .username, .desc];
    ["track", .title,   .desc];
    ["plist", "", ""]
  ) | join("|")
) | join("\n"))`,
	},
	disp_desc: query_group{
		track:  `import "sc_common" as sc; . | sc::track_niced`,
		user:   `import "sc_common" as sc; . | sc::user_niced`,
		tracks: `import "sc_common" as sc; . | sc::lim | map(sc::track_niced) | join("\n")`,
		users:  `import "sc_common" as sc; . | sc::lim | map(sc::user_niced) | join("\n")`,
		mix:    ``,
	},
	raw: query_group{
		track:  `import "sc_common" as sc; . | sc::clean`,
		user:   `import "sc_common" as sc; . | sc::clean`,
		tracks: `import "sc_common" as sc; . | sc::lim | map(sc::track_raw) | join("\n")`,
		users:  `import "sc_common" as sc; . | sc::lim | map(sc::user_raw) | join("\n")`,
		mix:    `import "sc_common" as sc; . | sc::clean`,
	},
	raw_desc: query_group{
		track:  `import "sc_common" as sc; . | sc::clean`,
		user:   `import "sc_common" as sc; . | sc::clean`,
		tracks: `import "sc_common" as sc; [.] | flatten | unique | sc::lim | .[] | sc::clean`,
		users:  `import "sc_common" as sc; [.] | flatten | unique | sc::lim | .[] | sc::clean`,
		mix:    `import "sc_common" as sc; [.] | flatten | unique | sc::lim | .[] | sc::clean`,
	},
}

func jq(data string, flags ...string) string {
	res, _ := exec(data, "jq", flags...)
	return res
}

type jqOpts struct {
	query        []string
	compact, raw bool // TODO: max one of ?
	slurp        bool
	params       map[string]string
}

func jq_(sc_dirs Scdirs, data string, opts jqOpts) iter.Seq[string] {
	log.Debug().Str("data", data).Any("opts", opts).Msg("JQ")

	flags := []string{"--monochrome-output"}
	if opts.compact {
		flags = append(flags, "--compact-output")
	}
	if opts.raw {
		flags = append(flags, "--raw-output")
	}
	if opts.slurp {
		flags = append(flags, "--slurp")
	}

	if len(opts.query) == 1 {
		opts.query[0] = "import \"sc_common\" as sc; " + opts.query[0]
	} else {
		jq_query := sc_dirs.Jq + "/" + opts.query[1]
		if !does_file_exist(jq_query) {
			die(f("no such jq file %q", jq_query))
		}
		opts.query[1] = jq_query
	}
	log.Debug().Any("query", opts.query).Msg("JQ_QUERY")

	if opts.params == nil {
		opts.params = map[string]string{}
	}
	if _, ok := opts.params["dkind"]; !ok {
		if *is_stdout_tty {
			opts.params["dkind"] = "nice"
		} else {
			opts.params["dkind"] = "raw"
		}
	}
	log.Debug().Str("dkind", opts.params["dkind"]).Send()

	for k, v := range opts.params {
		flags = append(flags, "--arg", k, v)
	}

	//   if [[ ($param[dkind] = "nice" || ! $sc_tty) ]]; then
	//     args+="--raw-output"
	//   fi

	flags = append(flags, opts.query...)

	res := jq(data, flags...)
	// if err != nil {
	// 	die_("jq error in " + jq_query + "\nwhile parsing " + data)
	// 	log_debug_(data)
	// }

	return func(yield func(string) bool) {
		for _, line := range strings.Split(res, "\n") {
			if !yield(line) {
				return
			}
		}
	}
}
