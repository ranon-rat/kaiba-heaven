package playlist

type OrderBy = int

const (
	ByCreatedAt OrderBy = iota
	ByUpdatedAt
)

type Search struct {
	Search     string   `query:"search" validate:"max=255"`
	Page       int      `query:"page"`
	OrderBy    OrderBy  `query:"order-by"`
	Asc        bool     `query:"desc"`
	Categories []string `query:"categories" validate:"max=10"`
	Keywords   []string `query:"keywords" validate:"max=20"`
	// this is just to check if they are disable;
}
