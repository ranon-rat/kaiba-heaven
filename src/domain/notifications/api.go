package notifications

type Search struct {
	AfterID    int    `query:"after-id"`
	Search     string `query:"search"`
	Page       int    `query:"page"`
	Seen       *bool  `query:"seen"`
	SearchedBy int
}
