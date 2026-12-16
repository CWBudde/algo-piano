package scripts

import _ "embed"

// Rhodes is the measured Mark I bank shared by the listening study and web demo.
// Embed it separately so the browser does not need the other study banks.
//
//go:embed struck-study/rhodes.json.gz
var Rhodes []byte
