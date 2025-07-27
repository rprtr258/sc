package main

import (
	"encoding/json"
	"iter"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

func search_(ctx *Ctx, ep query_selector, query string) iter.Seq[string] {
	if query == "" {
		die("no query given")
	}

	query = url.QueryEscape(query)
	returned := get_( /*[]string{"-k", "?" + query}, */ "search", map[string]string{"q": query}, ctx.Sc_dirs().Cache, false)
	returned = jq(returned, ".collection")
	return output_(ctx.Sc_dirs(), returned, ep)
}

func is_symbolic_link(file string) bool {
	info, err := os.Lstat(file)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

func is_fresh_(file string, target time.Duration) bool {
	stat, _ := os.Stat(file)
	age := time.Since(stat.ModTime())

	log.Debug().Str("file", file).Dur("age", age).Dur("target", target).Msg("checking freshness")
	res := target == math.MaxInt64 || age < target
	if res {
		log.Debug().Msg("its fresh!")
	}

	return res
}

func resolve_(sc_dirs Scdirs, pl string) string {
	if pl == "" {
		die("no arguments to resolve_")
	}

	d := sc_dirs.Base
	ff := filepath.Join(d, "resolve", pl)

	if is_symbolic_link(ff) {
		if is_fresh_(ff, sc_expiration.resolve) {
			tmp := filepath.SplitList(ff)
			return strings.Join(tmp[len(tmp)-2:], " ")
		}
	}

	url := get_api_url_("resolve", map[string]string{"url": sc_api_proto + "://soundcloud.com/" + pl})

	rsv := wcache_(url, wcacheOpts{})
	if rsv == "" {
		if sc_expiration.resolve != 0 {
			sc_expiration.resolve = 0
			return pl
		} else {
			die(f("failed to resolve %s :(", pl))
		}
	}

	//   mkdir -p "${f:h}"

	// ln -fsr "$d/$rsv$" "$f"
	// get_(nil, rsv, map[string]string{})
	// typeset -a rsv=(${(s:/:)rsv})
	return rsv
}

func output_(sc_dirs Scdirs, data string, qs query_selector) iter.Seq[string] {
	params := map[string]string{"limit": *take}

	log.Debug().Bool("is_stdout_tty", *is_stdout_tty).Send()
	if *is_stdout_tty {
		f := qs(queries.disp)
		results := jq_(sc_dirs, data, jqOpts{query: []string{f}, raw: true, slurp: true, params: params})
		stdin := strings.Join(slices.Collect(results), "\n")
		res, ok := exec(stdin, "column", "-s", "|", "-t")
		return func(yield func(string) bool) {
			_ = ok && yield(res)
		}
	} else {
		query := qs(queries.raw_desc)
		return jq_(sc_dirs, data, jqOpts{query: []string{query}, compact: true, raw: true, params: params})
	}
}

type Track struct {
	ID            uint64 `json:"id"`
	UserID        uint64 `json:"user_id"`
	Permalink     string `json:"permalink"`
	StreamURL     string `json:"stream_url"`
	Plays         int    `json:"plays"`
	Favoritings   int    `json:"favoritings"`
	Comments      int    `json:"comments"`
	Reposts       int    `json:"reposts"`
	Desc          string `json:"desc"`
	Last_modified string `json:"last_modified"`
	Downloadable  bool   `json:"downloadable"`
	Artist        string `json:"artist"`
	Title         string `json:"title"`
	Go            bool   `json:"go"`
	Img           string `json:"img"`
	Dur           int    `json:"duration"`
	Ext           string `json:"ext"`
}

func (t Track) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{
		"type":          "track",
		"id":            t.ID,
		"user_id":       t.UserID,
		"permalink":     t.Permalink,
		"stream_url":    t.StreamURL,
		"plays":         t.Plays,
		"favoritings":   t.Favoritings,
		"comments":      t.Comments,
		"reposts":       t.Reposts,
		"desc":          t.Desc,
		"last_modified": t.Last_modified,
		"downloadable":  t.Downloadable,
		"artist":        t.Artist,
		"title":         t.Title,
		"go":            t.Go,
		"img":           t.Img,
		"dur":           t.Dur,
		"ext":           t.Ext,
		"_cleaned":      true,
	})
}

type User struct {
	ID           uint64    `json:"id"`
	Permalink    string    `json:"permalink"`
	Followers    string    `json:"followers"`
	Username     string    `json:"username"`
	Plan         string    `json:"plan"`
	Desc         string    `json:"desc"`
	Tracks       int       `json:"tracks"`
	Img          string    `json:"img"`
	LastModified time.Time `json:"last_modified"`
}

func (u User) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{
		"type":      "user",
		"id":        u.ID,
		"permalink": u.Permalink,
		"followers": u.Followers,
		"username":  u.Username,
		"plan":      u.Plan,
		"desc":      u.Desc,
		"tracks":    u.Tracks,
		"img":       u.Img,
		"_cleaned":  true,
	})
}

type Query struct {
	Query string `json:"query"`
}

type Callbacks struct {
	track func(Track) iter.Seq[string]
	user  func(User) iter.Seq[string]
	query func(Query) iter.Seq[string]
}

func eval_loop_(ctx *Ctx, callbacks Callbacks) iter.Seq[string] {
	stdin := require_pipe()

	return func(yield func(string) bool) {
		for line := range jq_(ctx.Sc_dirs(), stdin, jqOpts{query: []string{". | sc::zstream"}, raw: true, compact: true}) {
			data, _ := fromjson(line).(map[string]any)
			switch typ, _ := data["type"].(string); typ {
			case "track":
				callbacks.track(fromjson2[Track](line))(yield)
			case "user":
				callbacks.user(fromjson2[User](line))(yield)
			case "query":
				callbacks.query(fromjson2[Query](line))(yield)
			default:
				die(f("invalid datatype: %q", typ))
			}
		}
	}
}
