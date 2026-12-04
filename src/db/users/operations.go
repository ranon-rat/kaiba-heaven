package usersDB

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"golang.org/x/crypto/bcrypt"
)

// InsertUser implements [users.RepoDB].
func (u *UserDB) InsertUser(newUser *users.NewUser) (int, error) {
	hashedpassword, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	newUser.HashedPassword = string(hashedpassword)
	validNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return 0, err
	}
	newUser.ValidNumber = int(validNumber.Int64())
	query := `
	INSERT INTO users (
		role_id,
		username,
		name,
		profile_picture_url,
		profile_banner_url,
		hashed_password,
		valid_number,
		added_by,
		updated_by
	)
	VALUES (
		:role_id,
		:username,
		:name,
		:profile_picture_url,
		:profile_banner_url,
		:hashed_password,
		:valid_number,
		:added_by,
		:updated_by
	)
	RETURNING id
	`

	rows, err := u.DB.NamedQuery(query, newUser)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var id int
	if rows.Next() {
		err = rows.Scan(&id)
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}

// DeleteUser removes a user row. It is used to roll back a failed creation
// after the user was inserted but before its images could be stored.
func (u *UserDB) DeleteUser(id int) error {
	_, err := u.DB.Exec(`DELETE FROM users WHERE id=?1`, id)
	return err
}

var basicSelectColumns = `
	u.ID,
	u.role_id,
	u.username,
	u.valid_number,
	u.disabled_user,
	u.public_key,
	u.profile_picture_url
`

// there is multiple joins which i am going to be making here
var userSelectionColumns = `
	u.ID,
	u.username,
	u.name,	
	u.role_id,
	u.profile_picture_url,
	u.profile_banner_url,
	u.added_by,
	u.updated_by,
	u.disabled_user,
	u.disabled_at,
	u.disabled_description,
	u.disabled_by,
	u.last_login,
	u.created_at,
	u.updated_at,
	u.public_key,
	r.name as role_name,
	a_by.username as added_by_username,
	u_by.username as updated_by_username,
	d_by.username as disable_by_username
`

var baseUserSelect = `SELECT` +
	userSelectionColumns + `
FROM users u
LEFT JOIN roles r ON r.id=u.role_id
LEFT JOIN users a_by ON a_by.id=u.added_by
LEFT JOIN users u_by ON u_by.id=u.updated_by
LEFT JOIN users d_by ON d_by.id=u.disabled_by
`

// GetUserBasicInfo implements [users.RepoDB].
func (u *UserDB) GetUserBasicInfo(id int) (*users.BasicUserInfo, error) {
	query := `SELECT` + basicSelectColumns + `FROM users as u WHERE u.id=?1`
	out := new(users.BasicUserInfo)
	if err := u.DB.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}
func (u *UserDB) GetUserBasicInfoByUsername(username string) (*users.BasicUserInfo, error) {
	query := `SELECT` + basicSelectColumns + `FROM users as u WHERE u.username=?1`
	out := new(users.BasicUserInfo)
	if err := u.DB.Get(out, query, username); err != nil {
		return nil, err
	}
	return out, nil
}

// GetUserByID implements [users.RepoDB].
func (u *UserDB) GetUserByID(id int) (*users.User, error) {
	query := fmt.Sprintf("%s WHERE u.id=?1", baseUserSelect)
	out := new(users.User)
	if err := u.DB.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchUsers implements [users.RepoDB].
func (u *UserDB) SearchUsers(searchQueries *users.SearchUser) ([]users.User, error) {
	queryParts := make([]string, 0, 9)
	queryParts = append(queryParts, baseUserSelect)
	args := make([]any, 0, 3)
	where := "WHERE 1=1"
	if searchQueries.Search != "" {
		args = append(args, searchQueries.Search)
		where += fmt.Sprintf(" AND u.username LIKE ?%d", len(args))
	}
	if searchQueries.Role != nil {
		args = append(args, *searchQueries.Role)
		where += fmt.Sprintf(" AND u.role_id = ?%d", len(args))
	}
	if searchQueries.Disable != nil {
		args = append(args, *searchQueries.Disable)
		where += fmt.Sprintf(" AND u.disabled_user=?%d", len(args))
	}
	queryParts = append(queryParts, where)
	queryParts = append(queryParts, "ORDER BY")
	switch searchQueries.OrderBy {
	case users.ByUpdatedAt:
		queryParts = append(queryParts, "u.updated_at")
	case users.ByUsername:
		queryParts = append(queryParts, "u.username")
	default:
		queryParts = append(queryParts, "u.created_at")
	}
	ascDesc := "DESC"
	if searchQueries.Asc {
		ascDesc = "ASC"
	}
	queryParts = append(queryParts, ascDesc)
	queryParts = append(queryParts, fmt.Sprintf(" LIMIT %d OFFSET %d",
		consts.LimitElements,
		(searchQueries.Page-1)*consts.LimitElements))
	out := make([]users.User, 0, consts.LimitElements)
	if err := u.DB.Select(&out, strings.Join(queryParts, " "), args...); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateUser implements [users.RepoDB].
func (u *UserDB) UpdateUser(update *users.UpdateUser) error {
	query := `
	UPDATE users 
	SET
		updated_at=CURRENT_TIMESTAMP,
		role_id=:role_id,
		updated_by=:updated_by,
		name=:name,
		username=:username,
		profile_picture_url=:profile_picture_url,
		profile_banner_url=:profile_banner_url
	WHERE
		ID=:id
	`
	_, err := u.DB.NamedExec(query, update)
	return err
}
func (u *UserDB) GetAllIDs() ([]int, error) {
	query := `
	SELECT 
		u.id
	FROM users
	`
	var ids []int
	if err := u.DB.Select(&ids, query); err != nil {
		return nil, err
	}
	return ids, nil
}
