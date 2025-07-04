#!/usr/bin/env bash
set -e

go build -cover -o sc .
sc() {
    ./sc $@
}

run_tests() {
    sc track || true
    sc track 586673142
    sc track 586673142 | sc describe
    sc track 586673142 | cat
    sc track 586673142 | sc describe | cat
    sc resolve freddiedredd
    sc resolve freddiedredd | sc describe
    sc resolve freddiedredd | cat
    sc resolve freddiedredd | sc describe | cat
    sc user || true
    sc user 11524533
    sc user 11524533 | sc describe
    sc user 11524533 | cat
    sc user 11524533 | sc describe | cat
    sc r tennysonmusic | sc tracks
    sc r tennysonmusic | sc tracks | sc sort plays
    sc help
    sc r freddiedredd | sc followers
    sc r freddiedredd | sc followers | sc filter '.followers>10'
    sc followers freddiedredd
    sc r freddiedredd | sc followings
    sc r freddiedredd | sc followings | sc count
    sc followings freddiedredd
    sc r freddiedredd | sc users
    sc track 586673142 | sc art
    sc r freddiedredd | sc art
    sc track 586673142 | sc users
    sc track 586673142 | sc tracks
    sc r thecometiscoming/blood-of-the-past-feat-kate
    sc library
}

rm -rf coverage/
mkdir coverage
export GOCOVERDIR=coverage

rm -rf data/
# run w/o cache
run_tests
# run w/ cache
run_tests
sc prune stale
sc prune links
sc prune empty
sc prune all
sc env

go test ./...
rm -rf ./script-testdata/

go tool covdata textfmt -i ./coverage/ -o ./coverage/total.cover
go tool cover -html ./coverage/total.cover
