package player

type Player interface {
	State() (*State, error)
}

type State struct {
	// ID of the current track.
	ID string `json:"id"`
	// Artist is the name of the artist(s).
	Artist string `json:"artist"`
	// Track is the name of the track.
	Track string `json:"track"`
	// Position of the current track in ms.
	Position int `json:"position"`
	// Playing means whether the track is playing at the moment.
	Playing bool `json:"playing"`
}
