package main

import (
	_ "embed"
	"fmt"
	"io/fs"
	"iter"
	"math"
	"os"
	exec_ "os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/rprtr258/sc/fsmap"
)

var cmds = map[string]func(*Ctx) iter.Seq[string]{
	"art":     cmdArt,
	"count":   cmdCount,
	"env":     cmdEnv,
	"fetch":   cmdFetch,
	"help":    cmdHelp,
	"prune":   cmdPrune,
	"library": cmdLibrary,
	"query":   cmdQuery,
	"resolve": cmdResolve,

	"filter":   cmdFilter,
	"sort":     cmdSort,
	"describe": cmdDescribe,

	"track":  cmdTrack,
	"tracks": cmdTracks,
	"play":   cmdPlay,

	"user":       cmdUser,
	"users":      cmdUsers,
	"followers":  cmdFollowers,
	"followings": cmdFollowings,
}

var cmds_alias = map[byte]string{
	'f': "fetch",
	'F': "filter",
	's': "sort",
	'd': "describe",
	'u': "users",
	// '#': "followings",
	// '#': "followers",
	't': "tracks",
	'r': "resolve",
	'l': "library",
	'p': "play",
	'c': "count",
	// '#': "prune",
}

// display an object's art with feh
func cmdArt(ctx *Ctx) iter.Seq[string] {
	var artfilename string

	fetch_art_ := func(url, title string) {
		if url == "" {
			return
		}

		artfilename = ctx.Sc_dirs().Cache + "/" + title
		wcache_(
			url,
			wcacheOpts{
				O:     artfilename,
				cache: ctx.Sc_dirs().Cache,
			},
			"--best-by="+sc_expiration.cache.String(),
			"--link-output",
		)
	}

	for range eval_loop_(ctx, Callbacks{
		user: func(user User) iter.Seq[string] {
			fetch_art_(user.Img, user.Username)
			return none
		},
		track: func(track Track) iter.Seq[string] {
			fetch_art_(track.Img, track.Artist+" - "+track.Title)
			return none
		},
	}) {
	}

	exec("", "xdg-open", artfilename)
	return none
}

// count input objects
func cmdCount(ctx *Ctx) iter.Seq[string] {
	stdin := require_pipe()
	return jq_(ctx.Sc_dirs(), stdin, jqOpts{query: []string{". | length"}, slurp: true})
}

func split_(cacheDir, ep, data string) {
	cache := fsmap.New(cacheDir)
	id := jq(data, ".id")
	cache.SetValue(f("/%s/%s", ep, id), fromjson(data))
}

// get users from input
func cmdUsers(ctx *Ctx) iter.Seq[string] {
	encountered_users := []uint64{}

	osc_tty := false
	if *is_stdout_tty {
		osc_tty = *is_stdout_tty
		*is_stdout_tty = false
	}

	users := slices.Collect(eval_loop_(ctx, Callbacks{
		user: func(user User) iter.Seq[string] {
			return func(yield func(string) bool) {
				yield(to_json_(user))
			}
		},
		track: func(track Track) iter.Seq[string] {
			if slices.Contains(encountered_users, track.UserID) {
				return none
			}

			encountered_users = append(encountered_users, track.UserID)
			file := get_(f("users/%d", track.UserID), map[string]string{}, ctx.Sc_dirs().Cache, false)
			return output_(ctx.Sc_dirs(), file, quser)
		},
		query: func(q Query) iter.Seq[string] {
			for data := range search_(ctx, qusers, q.Query) {
				split_(ctx.Sc_dirs().Cache, "users", data)
			}
			return none
		},
	}))
	data := to_json_list(users)
	*is_stdout_tty = osc_tty
	return output_(ctx.Sc_dirs(), data, qusers)
}

// get a user by id
func cmdUser(ctx *Ctx) iter.Seq[string] {
	if len(sc_trailing) == 0 {
		die("please provide a user id")
	}

	id := sc_trailing[0]
	file := get_("users/"+id, map[string]string{}, ctx.Sc_dirs().Cache, false)
	return output_(ctx.Sc_dirs(), file, quser)
}

func extract_collection_(ctx *Ctx, data string) []string {
	return slices.Collect(jq_(ctx.Sc_dirs(), data, jqOpts{query: []string{".collection[]"}, compact: true}))
}

// get tracks from input
func cmdTracks(ctx *Ctx) iter.Seq[string] {
	osc_tty := false
	if *is_stdout_tty {
		osc_tty = *is_stdout_tty
		*is_stdout_tty = false
	}

	return func(yield func(string) bool) {
		tracks := slices.Collect(eval_loop_(ctx, Callbacks{
			user: func(user User) iter.Seq[string] {
				resp := get_(f("users/%d/tracks", user.ID), map[string]string{
					"order": "created_at",
					"limit": "100",
				}, ctx.Sc_dirs().Cache, false)
				tracks := extract_collection_(ctx, resp)

				for _, track := range tracks {
					split_(ctx.Sc_dirs().Cache, "tracks", track)
				}
				return output_(ctx.Sc_dirs(), to_json_list(tracks), qtracks)
			},
			track: func(track Track) iter.Seq[string] {
				return slices.Values([]string{to_json_(track)})
			},
			query: func(q Query) iter.Seq[string] {
				for track := range search_(ctx, qtracks, q.Query) {
					split_(ctx.Sc_dirs().Cache, "tracks", track)
				}
				return none
			},
		}))
		*is_stdout_tty = osc_tty
		output_(ctx.Sc_dirs(), to_json_list(tracks), qtracks)(yield)
	}
}

// get a track by id
func cmdTrack(ctx *Ctx) iter.Seq[string] {
	if len(sc_trailing) == 0 {
		die("please provide a track id")
	}

	id := sc_trailing[0]
	data := get_("tracks/"+id, map[string]string{}, ctx.Sc_dirs().Cache, false)
	return output_(ctx.Sc_dirs(), data, qtrack)
}

// resolve soundcloud permalink
func cmdResolve(ctx *Ctx) iter.Seq[string] {
	resolved := resolve_(ctx.Sc_dirs(), sc_trailing[0])
	var qs query_selector
	switch kind := fromjson(resolved).(map[string]any)["kind"].(string); kind {
	case "track":
		qs = qtrack
	case "user":
		qs = quser
	default:
		die(f("unknown kind %q", kind))
	}
	return output_(ctx.Sc_dirs(), resolved, qs)
}

// create a query object
func cmdQuery(ctx *Ctx) iter.Seq[string] {
	res := to_json_(map[string]any{
		"type":     "query",
		"query":    strings.Join(sc_trailing, " "),
		"_cleaned": true,
	})
	return func(yield func(string) bool) {
		if *is_stdout_tty {
			stdin := require_pipe()
			jq_(ctx.Sc_dirs(), stdin, jqOpts{query: []string{". | sc::query_nice | sc::to_table"}})(yield)
		} else {
			yield(res)
		}
	}
}

func prune_empty_() {
	exec("", "find", "data", "-empty", "-exec", "rm", "-rv", "{}", "+")
}

// remove files from the cache
func cmdPrune(ctx *Ctx) iter.Seq[string] {
	prune_links_ := func() {
		exec("", "find", "-L", ctx.Sc_dirs().Base, "-type", "l", "-exec", "rm", "-v", "{}", "+")
	}
	prune_stale_ := func() {
		const inf = math.MaxInt64
		if sc_expiration.cache != inf {
			exec("", "find", ctx.Sc_dirs().Cache, "-type", "f", "-not", "-name", "stream$",
				// "-not", "-mmin", f("-%d", sc_expiration.cache/time.Minute),
				"-exec", "rm", "-v", "{}", "+")
		}
		if sc_expiration.resolve != inf {
			exec("", "find", ctx.Sc_dirs().Cache, "-type", "l",
				// "-not", "-mmin", f("-%d", sc_expiration.resolve/time.Minute),
				"-exec", "rm", "-v", "{}", "+")
		}
		if sc_expiration.tracks != inf {
			exec("", "find", ctx.Sc_dirs().Cache, "-type", "f",
				"-name", "stream$",
				// "-not", "-mmin", f("-%d", sc_expiration.tracks/time.Minute),
				"-exec", "rm", "-v", "{}", "+")
		}
	}

	if len(sc_trailing) == 0 {
		die("what to prune?")
	}

	switch sc_trailing[0] {
	case "stale":
		prune_stale_()
	case "links", "broken":
		prune_links_()
	case "empty":
		prune_empty_()
	case "all":
		prune_stale_()
		prune_links_()
		prune_empty_()
	default:
		die("what to prune? Available options: links/broken, stale, empty, all")
	}
	return none
}

// play input files
func cmdPlay(ctx *Ctx) iter.Seq[string] {
	if !*is_stdin_not_tty {
		exec("", "mpv", append([]string{ctx.Sc_dirs().Tracks + "/"}, sc_trailing...)...)
	}

	plst := ctx.Sc_dirs().Tracks
	exec("", "mpv", "--playlist="+plst)
	return none
}

// display downloaded tracks
func cmdLibrary(ctx *Ctx) iter.Seq[string] {
	return func(yield func(string) bool) {
		x(filepath.WalkDir(ctx.Sc_dirs().Tracks, func(path string, d fs.DirEntry, err error) error {
			x(err)
			if ctx.Sc_dirs().Tracks == path {
				return nil
			}
			yield(d.Name())
			return nil
		}))
	}
}

//go:embed sc.1
var mandoc string

// display help
func cmdHelp(ctx *Ctx) iter.Seq[string] {
	res, ok := exec(mandoc, "man", "-l", "-")
	return func(yield func(string) bool) {
		_ = ok && yield(res)
	}
}

// get followings of input users
func cmdFollowings(ctx *Ctx) iter.Seq[string] {
	if !*is_stdin_not_tty {
		users, _ := exec("", "sh", "-c", f("%[1]s resolve %[2]s | %[1]s users | %[1]s followings", ctx.Sc_exec, strings.Join(sc_trailing, " ")))
		return output_(ctx.Sc_dirs(), to_json_list(strings.Split(users, "\n")), qusers)
	}

	return eval_loop_(ctx, Callbacks{user: func(user User) iter.Seq[string] {
		// need_pipe_()
		data := get_(f("users/%d/followings", user.ID), map[string]string{"limit": "200"}, ctx.Sc_dirs().Cache, false)
		users := extract_collection_(ctx, data)
		for _, user := range users {
			split_(ctx.Sc_dirs().Cache, "users", user)
		}
		return output_(ctx.Sc_dirs(), to_json_list(users), qusers)
	}})
}

// get followers of input users
func cmdFollowers(ctx *Ctx) iter.Seq[string] {
	if !*is_stdin_not_tty {
		users, _ := exec("", "sh", "-c", f("%[1]s resolve %[2]s | %[1]s users | %[1]s followers", ctx.Sc_exec, strings.Join(sc_trailing, " ")))
		return output_(ctx.Sc_dirs(), to_json_list(strings.Split(users, "\n")), qusers)
	}

	return eval_loop_(ctx, Callbacks{user: func(user User) iter.Seq[string] {
		data := get_(f("users/%d/followers", user.ID), map[string]string{"limit": "200"}, ctx.Sc_dirs().Cache, false)
		users := extract_collection_(ctx, data)
		for _, user := range users {
			split_(ctx.Sc_dirs().Cache, "users", user)
		}
		return output_(ctx.Sc_dirs(), to_json_list(users), qusers)
	}})
}

func safeFilename(s string) string {
	return strings.ReplaceAll(s, "/", "%")
}

// download input tracks
func cmdFetch(ctx *Ctx) iter.Seq[string] {
	progress := ""

	if *is_stdout_tty {
		progress = "--bar"
	}

	return eval_loop_(ctx, Callbacks{track: func(track Track) iter.Seq[string] {
		outd := filepath.Join(ctx.Sc_dirs().Tracks, safeFilename(track.Artist))
		outf := filepath.Join(outd, safeFilename(track.Title)+"."+track.Ext)

		x(os.MkdirAll(outd, 0700))

		url := build_url_(track.StreamURL, map[string]string{})

		if *is_stdout_tty {
			fmt.Println("fetching " + track.Artist + " - " + track.Title)
		}

		wcache_(url, wcacheOpts{
			O:     outf,
			cache: ctx.Sc_dirs().Cache,
		}, "-l",
			"--best-by="+sc_expiration.tracks.String(),
			progress) // || die_ "failed to get file"

		// if !sc_tty { fmt.Println("file://${outf:a}") }

		return none
	}})
}

// sort input objects
func cmdSort(ctx *Ctx) iter.Seq[string] {
	stdin := require_pipe()
	sort_col := "id"
	if len(sc_trailing) > 0 {
		sort_col = sc_trailing[0]
		sc_trailing = sc_trailing[1:]
	}
	sort_dir := "desc"
	if len(sc_trailing) > 0 {
		sort_dir = sc_trailing[0]
		sc_trailing = sc_trailing[1:]
	}
	// tmp := mktmp_()

	switch sort_dir {
	case "desc":
		sort_dir = "reverse"
	case "asc":
		sort_dir = "."
	default:
		die("invalid sort direction")
	}

	query := "[.] | flatten | sort_by(." + sort_col + ") | " + sort_dir
	rows := jq_(ctx.Sc_dirs(), stdin, jqOpts{query: []string{query}, slurp: true, compact: true})
	return func(yield func(string) bool) {
		for tmp := range rows {
			output_(ctx.Sc_dirs(), tmp, qmix)(yield)
		}
	}
}

// filter input using jq
func cmdFilter(ctx *Ctx) iter.Seq[string] {
	stdin := require_pipe()

	if len(sc_trailing) == 0 {
		return none
	}
	filter := sc_trailing[0]

	return func(yield func(string) bool) {
		for tmp := range jq_(ctx.Sc_dirs(), stdin, jqOpts{query: []string{"[.[] | select(" + filter + ")]"}, compact: true, slurp: true}) {
			output_(ctx.Sc_dirs(), tmp, qmix)(yield)
		}
	}
}

// print sc's execution environment.
func cmdEnv(ctx *Ctx) iter.Seq[string] {
	bins := []string{"find", "jq", "mktemp", "ln", "tree", "zsh", "column"}
	missing := []string{}

	fmt.Println("required commands\n---")

	for _, bin := range bins {
		if _, err := exec_.LookPath(bin); err == nil {
			ver, ok := exec("", "sh", "-c", bin+" --version | head -n 1")
			if ok {
				fmt.Println("\x1b[32m" + bin + "\x1b[0m found! (" + ver + ")")
			} else {
				fmt.Println("\x1b[32m" + bin + "\x1b[0m found, but doesn't have --version arg")
			}
		} else {
			fmt.Println("\x1b[31m" + bin + "\x1b[0m not found")
			missing = append(missing, bin)
		}
	}

	if len(missing) > 0 {
		fmt.Println()
		fmt.Println("\x1b[31muh-oh\x1b[0m missing commands: " + strings.Join(missing, " "))
	}

	fmt.Println("\ngit status\n---")
	h, _ := exec("", "git", "rev-parse", "HEAD")
	fmt.Println(" " + h + " sc")
	fmt.Println(exec("", "git", "submodule", "status", "--recursive"))

	fmt.Println("\nenvironment\n---")
	if sc_key != "" {
		sc_key = regexp.MustCompile("[a-zA-Z0-9]").ReplaceAllLiteralString(sc_key, "x")
	}
	fmt.Println("sc_version", sc_version)
	fmt.Println("sc_api_proto", sc_api_proto)
	fmt.Println("Sc_api_base", Sc_api_base)
	fmt.Println("sc_api", sc_api)
	fmt.Println("sc_key", sc_key)
	fmt.Println("sc_verbosity", sc_verbosity)
	fmt.Println("sc_expiration", sc_expiration.String())
	fmt.Println("sc_tmpfiles", sc_tmpfiles)
	fmt.Println("sc_tty", is_stdout_tty)
	fmt.Println("sc_pipe", is_stdin_not_tty)

	return none
}

// describe input objects
func cmdDescribe(ctx *Ctx) iter.Seq[string] {
	stdin := require_pipe()
	return jq_(ctx.Sc_dirs(), stdin, jqOpts{query: []string{". | sc::dstream"}, raw: true, params: map[string]string{"dlvl": "desc"}})
}
