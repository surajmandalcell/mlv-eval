// Package examples carries the scaffolds that "mlv-eval init" copies out.
// They live at the top of the repo on purpose: a reader should be able to see
// a working project without installing anything.
package examples

import "embed"

//go:embed all:image2meta all:query2rank
var FS embed.FS
