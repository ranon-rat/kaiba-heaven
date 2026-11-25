package catkey

type RepoDB interface {
	InsertCatKey(*NewCatKey) (int, error)
	GetByID(ID int) (*CatKeys, error)
	GetByContentAndType(content string, isKey bool) (*CatKeys, error)

	GetAllCatkeys() ([]CatKeys, error)
	DeleteCatKey(ID int) error
}

type CatKeyCache interface {
	// this saves on memory and on db
	Set(v *NewCatKey) error
	// this search on memory if not then it returns a false
	GetByID(id int) (*CatKeys, bool)
	// this checks memory and
	GetByContentAndType(content string, isKey bool) (*CatKeys, bool)
	// this also calls the db
	Delete(id int) error
	SetKeys(isKey bool, values []string) ([]int, error)
}
