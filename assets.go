package vimops

import "embed"

//go:embed curriculum games internal/engine/lua/init.lua
var EmbeddedAssets embed.FS
