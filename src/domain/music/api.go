package music

type OrderBy = int

const (
	ByCreatedAt = iota
	ByUpdatedAt
	ByUsername
	ByTitle
)

type Search struct {
	SearchTitle string   `query:"search_title"`
	Author      string   `query:"author"`
	Categories  []string `query:"categories"`
	Keywords    []string `query:"keywords"`
	OrderBy     OrderBy  `query:"order_by"`
	Asc         bool     `query:"asc"`
	SearchedBy  int      `query:"searched_by"`
	Page        int      `query:"page"`
}
