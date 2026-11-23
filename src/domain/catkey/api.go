package catkey

/*
-- this is for storing keywords and things that we could tag our things with
CREATE TABLE IF NOT EXISTS categories_or_keyword (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    is_keyword BOOL NOT NULL DEFAULT FALSE,
    content VARCHAR(255) NOT NULL UNIQUE
);
*/

type NewCatKey struct {
	IsKeyword bool   `json:"is_keyword" db:"is_keyword"`
	Content   string `json:"content" db:"content" validate:"max=255,min=1,required"`
}

type CatKeys struct {
	NewCatKey
	ID int `json:"id" db:"id"`
}
