package vimmaster

import "embed"

//go:embed curriculum/*.json games/*.json internal/engine/lua/init.lua
var EmbeddedAssets embed.FS
