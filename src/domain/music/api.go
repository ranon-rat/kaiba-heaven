package music

type OrderBy = int

const (
	ByCreatedAt = iota
	ByUpdatedAt
	ByUsername
	ByTitle
)

type Search struct {
	SearchTitle string   `query:"search_title"  validate:"max=255"`
	Author      string   `query:"author"`
	Categories  []string `query:"categories" validate:"max=10"`
	Keywords    []string `query:"keywords" validate:"max=20"`
	OrderBy     OrderBy  `query:"order_by"`
	Asc         bool     `query:"asc"`
	SearchedBy  int      `query:"searched_by"`
	Page        int      `query:"page"`
}
