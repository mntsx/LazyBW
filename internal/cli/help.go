package cli

import _ "embed"

// HelpText is embedded so the installed binary always carries its editable CLI documentation.
//
//go:embed help.txt
var HelpText string
