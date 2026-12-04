package filetypes

type FileType = int

const (
	_ FileType = iota
	Doc
	Image
	Video
	Audio
	Text
)
