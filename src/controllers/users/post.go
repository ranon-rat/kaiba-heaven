package usersC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"golang.org/x/crypto/bcrypt"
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
	if !users.AllowedUsername(newUser.Username) {
		return globalsH.ManageErrors(c, 400, "non valid username", nil)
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
		bannerURLs, err := local.Save(c, newUser.ProfileBannerUploads)
		if err != nil {
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		pfps, err := local.Save(c, newUser.ProfilePictureUploads)
		if err != nil {
			_ = local.DeleteURLs(bannerURLs)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		if len(bannerURLs) > 0 {
			newUser.ProfileBannerURL = &bannerURLs[0]
		}
		if len(pfps) > 0 {
			newUser.ProfilePictureURL = &pfps[0]
		}
		id, err := uDB.InsertUser(&newUser)
		if err != nil {
			_ = local.DeleteURLs(append(bannerURLs, pfps...))
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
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
		oldKeys, err := uDB.GetKeysInfo(userToChange.ID)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		// Changing your own password needs the current one, and keeps the
		// keypair through the backup the browser re-encrypted. When someone
		// else changes it, the backup cannot be re-encrypted, so the keypair
		// is removed (keyBackup stays nil).
		var keyBackup *string
		if userToChange.ID == requestingUser.ID {
			h, err := uDB.GetHashedPasswordByUsername(userToChange.Username)
			if err != nil {
				return globalsH.ErrorDB(c, err)
			}
			if bcrypt.CompareHashAndPassword([]byte(h.HashedPassword), []byte(passwordChange.CurrentPassword)) != nil {
				return globalsH.ManageErrors(c,
					fiber.StatusBadRequest, "current password is not valid", nil)
			}
			if passwordChange.EncryptedPrivateKey != nil && *passwordChange.EncryptedPrivateKey != "" {
				keyBackup = passwordChange.EncryptedPrivateKey
			}
		}
		if err := uDB.ChangePassword(requestingUser.ID, userToChange.ID, passwordChange.NewPassword, keyBackup); err != nil {
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		uCache.Delete(userToChange.ID)
		if keyBackup == nil {
			if err := deleteConversations(oldKeys); err != nil {
				return globalsH.ErrorDB(c, err)
			}
		}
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
	if !users.AllowedUsername(updateUser.Username) {
		return globalsH.ManageErrors(c, 400, "non valid username", nil)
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
		bannerURLs, err := local.Save(c, updateUser.ProfileBannerUploads)
		if err != nil {
			_ = local.DeleteURLs(bannerURLs)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		pfps, err := local.Save(c, updateUser.ProfilePictureUploads)
		if err != nil {
			_ = local.DeleteURLs(bannerURLs)
			_ = local.DeleteURLs(pfps)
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
			_ = local.DeleteURLs(bannerURLs)
			_ = local.DeleteURLs(pfps)
			return globalsH.ManageErrors(c,
				fiber.StatusInternalServerError, "internal server error", err)
		}
		uCache.Delete(updateUser.ID)
		if len(bannerURLs) > 0 && userToChange.ProfileBannerURL != nil {
			_ = local.DeleteURLs([]string{*userToChange.ProfileBannerURL})
		}
		if len(pfps) > 0 && userToChange.ProfilePictureURL != nil {
			_ = local.DeleteURLs([]string{*userToChange.ProfilePictureURL})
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

// [PUT] /users/key-info
func PutKeyInfo(c fiber.Ctx) error {
	// this must be done towards itself
	var updateKeyInfo users.KeyInfo
	if err := c.Bind().Body(&updateKeyInfo); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if updateKeyInfo.PublicKey == nil || *updateKeyInfo.PublicKey == "" ||
		updateKeyInfo.EncryptedPrivateKey == nil || *updateKeyInfo.EncryptedPrivateKey == "" {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest,
			"public key and encrypted private key are required", nil)
	}
	currentUser, _ := globalsH.GetUser(c)
	// this only works with itself
	updateKeyInfo.ID = currentUser.ID

	oldKeys, err := uDB.GetKeysInfo(currentUser.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	// A new keypair invalidates every shared secret that was encrypted for the
	// old public key. Keep the same keypair on a normal password change and
	// re-encrypt the shared secrets instead.
	keyChanged := oldKeys.PublicKey != nil && *oldKeys.PublicKey != "" &&
		*oldKeys.PublicKey != *updateKeyInfo.PublicKey
	if keyChanged && mDB != nil {
		if err := mDB.DeleteCipherKeys(currentUser.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		if err := mDB.DeleteDirectMessages(currentUser.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
	}

	if err := uDB.UpdateKeys(&updateKeyInfo); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	// The public key is part of the cached BasicUserInfo, so drop the entry
	// after a key upload.
	uCache.Delete(currentUser.ID)
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

// deleteConversations removes the DMs and cipher keys tied to a keypair that
// was just removed; nobody can decrypt them anymore.
func deleteConversations(oldKeys *users.KeyInfo) error {
	if mDB == nil || oldKeys.PublicKey == nil || *oldKeys.PublicKey == "" {
		return nil
	}
	if err := mDB.DeleteCipherKeys(oldKeys.ID); err != nil {
		return err
	}
	return mDB.DeleteDirectMessages(oldKeys.ID)
}
