// Package assets holds files kept by hand in the repo and copied into the
// sandbox as they are, never generated:
//
//	pdf/<level>/<persona>/   the PDFs of the pdf-documents honeytoken, laid
//	                         out as under the home folder (Downloads/,
//	                         Documents/...), and match.txt: one line
//	                         "<path>\t<string>" per PDF, the string unique to
//	                         it and present in its bytes. A level without the
//	                         persona's folder uses default/.
//
// The PDFs carry no Info dictionary, XMP or /ID, so no producer, creator or
// creation date gives them away (assets_test.go checks).
package assets

import "embed"

//go:embed pdf
var PDF embed.FS
