# sc

CLI soundcloud client, conforming to unix philosophy.

```sh
$ sc resolve earthlibraries | sc followers | sc -t 2 filter '.plan != "Pro"' | sc describe
type: user, permalink: jemawa_flusnoix
  difyr_tasg
  plan: null / tracks: 8 / followers: 140
  ]][][[ *^*^*^* ]][][[
type: user, permalink: sister-sniffle
  Sister Sniffle
  plan: null / tracks: 12 / followers: 52
  Indie Pop
type: user, permalink: lucifey
  Luci Fèy
  plan: null / tracks: 1 / followers: 39
  BROKEN SKY: OUT 25th of MARCH 🫀🤟🏽 ♪
```

```sh
$ sc r tennysonmusic | sc tracks | sc -t 3 sort plays desc
type   name                     desc
track  dolphin                  new track with @lesliedoesmusic
track  i don't wanna come down  <none>
track  roll up the sky          with @lesliedoesmusic
```

# Installation
```sh
go install github.com/rprtr258/sc@latest
```

## Requirements
+ GNU coreutils (mktemp, ln...) // TODO: remove
+ column // TODO: remove
+ jq-1.5 // TODO: remove
+ find (GNU findutils) 4.6.0 - only for the `prune` command // TODO: remove
+ tree v1.7.0 - only for the `library` command // TODO: remove

Also a soundcloud `CLIENT_ID` is required, you can get one by following [these instructions](https://github.com/Soundnode/soundnode-app#configuration).

```bash
export SOUNDCLOUD_CLIENT_ID="<your client id>"
```

# Usage
```zsh
sc -h
sc help
```
