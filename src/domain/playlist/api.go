package playlist

type OrderBy = int

const (
	ByCreatedAt OrderBy = iota
	ByUpdatedAt
)

type Search struct {
	Search  string  `query:"search" validate:"max=255"`
	Page    int     `query:"page"`
	OrderBy OrderBy `query:"order-by"`
	Asc     bool    `query:"desc"`
	// this is just to check if they are disable;
}
