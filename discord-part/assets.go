// Package assets contains the bot's public command and translation catalogues.
package assets

import "embed"

//go:embed locales/*.json tools/interaction_args.json
var Files embed.FS
