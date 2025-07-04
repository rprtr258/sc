package main

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"

	"github.com/rprtr258/sc/fsmap"
)

type wcacheOpts struct {
	O, cache string
}

func wcache_(url_ string, opts wcacheOpts, flags ...string) string {
	cache := fsmap.New(opts.cache)

	url__, err := url.Parse(url_)
	x(err)

	log_debug_(f("WCACHE %s %v", url_, flags))
	if opts.cache != "" {
		if v, ok := cache.TryGetValue(url__.Path + "$"); ok {
			return to_json_(v)
		}
	}
	resp, err := http.Get(url_)
	x(err)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	x(err)
	b = bytes.TrimSpace(b)
	if opts.O != "" {
		log_debug_(f("SAVING INTO %q", opts.O))
		x(os.WriteFile(opts.O, b, 0666))
	}
	if opts.cache != "" {
		cache.SetValue(url__.Path+"$", fromjson(string(b)))
	}
	return string(b)
}

func build_paramstr_(params map[string]string) string {
	i := 0
	ret := ""
	for key, val := range params {
		ret += key + "=" + val
		i++
		if i < len(params) {
			ret += "&"
		}
	}
	return ret
}

func build_url_(base string, params map[string]string) string {
	if sc_key == "" {
		die_("please set SOUNDCLOUD_CLIENT_ID")
	}
	params["client_id"] = sc_key

	return base + "?" + build_paramstr_(params)
}

func get_api_url_(endpoint string, params map[string]string) string {
	return build_url_(sc_api+"/"+endpoint, params)
}

func get_(
	// opts []string,
	endpoint string,
	params map[string]string,
	cacheDir string,
	optforce bool,
) string {
	// key := "force"

	if optforce {
		*force = true
	}

	// for i := 0; i < len(opts); i++ {
	// 	switch opts[i] {
	// 	case "-k":
	// 		key = opts[i+1]
	// 		i++
	// 	}
	// }

	url := get_api_url_(endpoint, params)

	// if key != "" {
	// 	key = "--key=" + key
	// }

	bb := sc_expiration.cache
	if *force {
		bb = 0
	}

	log_debug_("URL " + url)

	ret := wcache_(url,
		wcacheOpts{
			cache: cacheDir,
		},
		"--best-by="+bb.String(),
		// key,
		"--echo-output",
	)

	if ret == "" {
		die_("failed to get anything")
	}

	return ret
}
