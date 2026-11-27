package notifications

type Search struct {
	Search     string `query:"search"`
	Page       int    `query:"page"`
	Seen       *bool  `query:"seen"`
	SearchedBy int
}
