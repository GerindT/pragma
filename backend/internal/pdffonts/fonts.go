package pdffonts

import (
	_ "embed"

	"github.com/jung-kurt/gofpdf"
)

const Family = "DejaVu"

//go:embed DejaVuSansCondensed.ttf
var regular []byte

//go:embed DejaVuSansCondensed-Bold.ttf
var bold []byte

//go:embed DejaVuSansCondensed-Oblique.ttf
var oblique []byte

//go:embed DejaVuSansCondensed-BoldOblique.ttf
var boldOblique []byte

// Register adds UTF-8 DejaVu fonts to a PDF document.
// gofpdf mutates font byte slices, so each registration uses a copy.
func Register(pdf *gofpdf.Fpdf) {
	registerStyle := func(style string, data []byte) {
		cpy := make([]byte, len(data))
		copy(cpy, data)
		pdf.AddUTF8FontFromBytes(Family, style, cpy)
	}
	registerStyle("", regular)
	registerStyle("B", bold)
	registerStyle("I", oblique)
	registerStyle("BI", boldOblique)
}

// SetFont selects the embedded DejaVu family.
func SetFont(pdf *gofpdf.Fpdf, style string, size float64) {
	pdf.SetFont(Family, style, size)
}
