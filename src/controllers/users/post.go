package usersC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// [POST] /users/new-user
// this posts a new user
func PostUser(c fiber.Ctx) error {
	requestingUser, _ := globalsH.GetUser(c)
	var newUser users.NewUser
	if err := c.Bind().Body(&newUser); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(newUser); err != nil {
		return globalsH.ParsingError(c, err)
	}
	// These fields are managed by the server. Never accept them from the client.
	newUser.AddedBy = &requestingUser.ID
	newUser.UpdatedBy = nil
	newUser.ProfilePictureURL = nil
	newUser.ProfileBannerURL = nil

	switch requestingUser.RoleID {
	case roles.RoleAdmin:
		if newUser.RoleID != roles.RoleNormal {
			return globalsH.ManageErrors(c,
				fiber.StatusBadRequest, "what the fuck are you trying to do?", nil)
		}
		fallthrough
	case roles.RoleSuperAdmin:
		id, err := uDB.InsertUser(&newUser)
		if err != nil {
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}

		// Uploads belong to the newly created user, not to the admin who
		// created the account.
		bannerURLs, err := local.SaveFor(c, id, newUser.ProfileBannerUploads)
		if err != nil {
			_ = local.DeleteURLsFor(id, bannerURLs)
			_ = uDB.DeleteUser(id)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		pfps, err := local.SaveFor(c, id, newUser.ProfilePictureUploads)
		if err != nil {
			_ = local.DeleteURLsFor(id, bannerURLs)
			_ = local.DeleteURLsFor(id, pfps)
			_ = uDB.DeleteUser(id)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		if len(bannerURLs) > 0 || len(pfps) > 0 {
			update := users.UpdateUser{
				ID:                 id,
				BasicImportantInfo: newUser.BasicImportantInfo,
				Name:               newUser.Name,
				UpdatedBy:          &requestingUser.ID}
			if len(bannerURLs) > 0 {
				update.ProfileBannerURL = &bannerURLs[0]
			}
			if len(pfps) > 0 {
				update.ProfilePictureURL = &pfps[0]
			}
			if err := uDB.UpdateUser(&update); err != nil {
				_ = local.DeleteURLsFor(id, bannerURLs)
				_ = local.DeleteURLsFor(id, pfps)
				_ = uDB.DeleteUser(id)
				return globalsH.ManageErrors(c,
					fiber.StatusInternalServerError, "internal server error", err)
			}
		}
		return c.JSON(fiber.Map{
			"id": id,
		})
	default:
		return globalsH.ManageErrors(c,
			fiber.StatusBadRequest, "how the fuck did you got access to this?", nil)
	}

}

// [PUT] /users/password-change
// this changes the password
func PostPasswordChange(c fiber.Ctx) error {
	var passwordChange users.PasswordChange
	if err := c.Bind().Body(&passwordChange); err != nil {
		return globalsH.ParsingError(c, err)
	}

	requestingUser, _ := globalsH.GetUser(c)

	userToChange, err := uDB.GetUserBasicInfo(passwordChange.UserID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "The fuck are you trying to do?", nil)
	}
	switch requestingUser.RoleID {
	case roles.RoleNormal:
		if requestingUser.ID != userToChange.ID {
			return badUser()
		}
		fallthrough
	case roles.RoleAdmin:

		// for now only the superadmin can edit the username of others
		//if userToChange.RoleID == roles.RoleNormal {
		//	goto gotoNext
		//}
		if userToChange.ID == requestingUser.ID {
			goto gotoNext
		}
		return badUser()
	gotoNext:
		fallthrough
	case roles.RoleSuperAdmin:
		err := uDB.ChangePassword(requestingUser.ID, passwordChange.UserID, passwordChange.NewPassword)
		if err != nil {
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		uCache.Delete(passwordChange.UserID)
	}
	return c.JSON(fiber.Map{"message": "done"})
}

// [PUT] /users/individual
// superadmin can update everyone(cannot change his own role
// admin can only update normal users, they cannot update their roles
// normals can update only themselves
func PutUpdateUser(c fiber.Ctx) error {
	var updateUser users.UpdateUser
	if err := c.Bind().Body(&updateUser); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(updateUser); err != nil {
		return globalsH.ParsingError(c, err)
	}
	requestingUser, _ := globalsH.GetUser(c)
	userToChange, err := uDB.GetUserByID(updateUser.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	updateUser.UpdatedBy = &requestingUser.ID
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "The fuck are you trying to do?", nil)
	}
	switch requestingUser.RoleID {
	case roles.RoleNormal:
		if userToChange.ID != requestingUser.ID {
			return badUser()
		}
		fallthrough
	case roles.RoleAdmin:
		if updateUser.RoleID != userToChange.RoleID {
			return badUser()
		}
		if userToChange.RoleID != roles.RoleNormal {
			return badUser()
		}
		fallthrough
	case roles.RoleSuperAdmin:
		if requestingUser.ID == updateUser.ID && updateUser.RoleID != userToChange.RoleID {
			// you cannot change your own role
			return badUser()
		}
		ownerID := userToChange.ID
		bannerURLs, err := local.SaveFor(c, ownerID, updateUser.ProfileBannerUploads)
		if err != nil {
			_ = local.DeleteURLsFor(ownerID, bannerURLs)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		pfps, err := local.SaveFor(c, ownerID, updateUser.ProfilePictureUploads)
		if err != nil {
			_ = local.DeleteURLsFor(ownerID, bannerURLs)
			_ = local.DeleteURLsFor(ownerID, pfps)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}

		updateUser.ProfileBannerURL = userToChange.ProfileBannerURL
		if len(bannerURLs) > 0 {
			updateUser.ProfileBannerURL = &bannerURLs[0]
		}
		updateUser.ProfilePictureURL = userToChange.ProfilePictureURL
		if len(pfps) > 0 {
			updateUser.ProfilePictureURL = &pfps[0]
		}

		err = uDB.UpdateUser(&updateUser)
		if err != nil {
			_ = local.DeleteURLsFor(ownerID, bannerURLs)
			_ = local.DeleteURLsFor(ownerID, pfps)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		uCache.Delete(updateUser.ID)
		if len(bannerURLs) > 0 && userToChange.ProfileBannerURL != nil {
			_ = local.DeleteURLsFor(ownerID, []string{*userToChange.ProfileBannerURL})
		}
		if len(pfps) > 0 && userToChange.ProfilePictureURL != nil {
			_ = local.DeleteURLsFor(ownerID, []string{*userToChange.ProfilePictureURL})
		}

		return c.JSON(fiber.Map{
			"message": "done",
		})
	default:
		return globalsH.ManageErrors(c,
			fiber.StatusBadRequest, "how the fuck did you got access to this?", nil)
	}
}

// [POST] /disable
// this can either reactivate or not a user
// it depends on what it was selected
// superadmins can apply this with everyone except for themselves
// NO NORMAL HERE
func PostDisableUser(c fiber.Ctx) error {
	var disableUser users.DisableUser
	if err := c.Bind().Body(&disableUser); err != nil {
		return globalsH.ParsingError(c, err)
	}
	requestingUser, _ := globalsH.GetUser(c)
	userToDisable, err := uDB.GetUserByID(disableUser.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if userToDisable.DisableUser == disableUser.DisableUser {
		return c.JSON(fiber.Map{
			"message": "done",
		})
	}
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "the fuck are you trying to do", nil)
	}
	disableUser.DisableBy = &requestingUser.ID
	switch requestingUser.RoleID {
	case roles.RoleAdmin:
		if userToDisable.RoleID != roles.RoleNormal {
			return badUser()
		}
		fallthrough
	case roles.RoleSuperAdmin:
		if userToDisable.ID == requestingUser.ID {
			return badUser()
		}
		if err := uDB.DisableUser(&disableUser); err != nil {
			return globalsH.ErrorDB(c, err)
		}

		uCache.Delete(disableUser.ID)

		return c.JSON(fiber.Map{
			"message": "done",
		})
	default:
		return globalsH.ManageErrors(c,
			fiber.StatusBadRequest, "how the fuck did you got access to this?", nil)

	}
}
