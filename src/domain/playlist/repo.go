package playlist

type RepoDB interface {
	NewPlaylist(*NewPlaylist) (int, error)
	DeletePlaylist(id int) error
	UpdatePlaylist(*UpdatePlaylist) error
	//
	GetPlaylistByID(id int) (*Playlist, error)
	GetPlaylistsByMusicID(int) ([]Playlist, error)
	Search(*Search) ([]Playlist, error)
	// music playlist
	NewMusicPlaylist(*MusicPlaylist) error
	DeleteMusicPlaylist(*MusicPlaylist) error
	//

	SaveCatKeys(playlistID int, catkeysIDs []int) error
	SaveCatKey(*SetCatKey) error
	DeleteCatKeysByID(id int) error
}
