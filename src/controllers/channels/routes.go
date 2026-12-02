package channelsC

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/channels"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// [POST] /channels/new
func NewChannel(c fiber.Ctx) error {
	var newChannel channels.NewChannel
	if err := c.Bind().Body(&newChannel); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(newChannel); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	newChannel.CreatedBy = currentUser.ID
	newChannel.ChannelImageURL = nil
	channelImages, err := local.Save(c, newChannel.ChannelImageUpload)
	if err != nil {
		return globalsH.ManageErrors(c, 500, "error uploading image", err)
	}
	if len(channelImages) > 0 {
		newChannel.ChannelImageURL = &channelImages[0]
	}
	id, err := cDB.NewChannel(&newChannel)
	if err != nil {
		_ = local.DeleteURLs(channelImages)
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"id": id,
	})
}

// [PUT] /channels/update
func UpdateChannel(c fiber.Ctx) error {
	var updateChannel channels.UpdateChannel
	if err := c.Bind().Body(&updateChannel); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(updateChannel); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentPost, err := cDB.GetChannelByID(updateChannel.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}

	updateChannel.ChannelImageURL = currentPost.ChannelImageURL
	currentUser, _ := globalsH.GetUser(c)
	updateChannel.UpdatedBy = currentUser.ID

	channelImages, err := local.Save(c, updateChannel.ChannelImageUpload)
	if err != nil {
		return globalsH.ManageErrors(c, 500, "error uploading image", err)
	}
	if len(channelImages) > 0 {
		updateChannel.ChannelImageURL = &channelImages[0]
	}
	if err := cDB.UpdateChannel(&updateChannel); err != nil {
		_ = local.DeleteURLs(channelImages)
		return globalsH.ErrorDB(c, err)
	}
	if len(channelImages) > 0 && currentPost.ChannelImageURL != nil {
		_ = local.DeleteURLs([]string{*currentPost.ChannelImageURL})
	}
	return c.JSON(fiber.Map{"message": "done"})
}

// [GET] /channels/get-all-channels
func GetAllChannels(c fiber.Ctx) error {
	channels, err := cDB.GetAllChannels()
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(channels)
}

// [GET] /channels/full-info
func GetFullInfo(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	fullInfo, err := cDB.GetChannelByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fullInfo)
}
