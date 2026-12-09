package handler

import (
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// Get all playlists
//
// Returns all playlists in the world with their sounds. Each playlist
// includes its play state, its mode, and its volume.
// @tag Playlist
// @returns Array of playlists with their sounds
func playlistsGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-playlists",
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Play a playlist or specific sound
//
// Plays a full playlist, or one sound in it. Identify the playlist by
// ID or by name. To play one track only, also give the sound ID or the
// sound name.
// @tag Playlist
// @returns Playback status confirmation
func playlistPlay() helpers.APIRouteConfig {
	bq := []helpers.ParamSource{helpers.FromBody, helpers.FromQuery}
	return helpers.APIRouteConfig{
		Type: "playlist-play",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "playlistId", From: bq, Type: helpers.TypeString, Description: "ID of the playlist (optional if playlistName provided)"},
			{Name: "playlistName", From: bq, Type: helpers.TypeString, Description: "Name of the playlist (optional if playlistId provided)"},
			{Name: "soundId", From: bq, Type: helpers.TypeString, Description: "ID of a specific sound to play within the playlist"},
			{Name: "soundName", From: bq, Type: helpers.TypeString, Description: "Name of a specific sound to play (optional if soundId provided)"},
			userIDParam(),
		},
	}
}

// Stop a playlist
//
// Stops the specified playlist.
// @tag Playlist
// @returns Stop confirmation
func playlistStop() helpers.APIRouteConfig {
	bq := []helpers.ParamSource{helpers.FromBody, helpers.FromQuery}
	return helpers.APIRouteConfig{
		Type: "playlist-stop",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "playlistId", From: bq, Type: helpers.TypeString, Description: "ID of the playlist (optional if playlistName provided)"},
			{Name: "playlistName", From: bq, Type: helpers.TypeString, Description: "Name of the playlist (optional if playlistId provided)"},
			userIDParam(),
		},
	}
}

// Skip to next track in a playlist
//
// Moves to the next sound in the specified playlist.
// @tag Playlist
// @returns Next track information
func playlistNext() helpers.APIRouteConfig {
	bq := []helpers.ParamSource{helpers.FromBody, helpers.FromQuery}
	return helpers.APIRouteConfig{
		Type: "playlist-next",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "playlistId", From: bq, Type: helpers.TypeString, Description: "ID of the playlist (optional if playlistName provided)"},
			{Name: "playlistName", From: bq, Type: helpers.TypeString, Description: "Name of the playlist (optional if playlistId provided)"},
			userIDParam(),
		},
	}
}

// Set volume for a playlist or specific sound
//
// Sets the volume of a full playlist, or of one sound in it. Give the
// volume as a float from 0 (silent) to 1 (full volume).
// @tag Playlist
// @returns Updated volume level
func playlistVolume() helpers.APIRouteConfig {
	bq := []helpers.ParamSource{helpers.FromBody, helpers.FromQuery}
	return helpers.APIRouteConfig{
		Type: "playlist-volume",
		RequiredParams: []helpers.ParamDef{
			{Name: "volume", From: bq, Type: helpers.TypeNumber, Required: true, Description: "Volume level from 0.0 (silent) to 1.0 (full volume)"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "playlistId", From: bq, Type: helpers.TypeString, Description: "ID of the playlist (optional if playlistName provided)"},
			{Name: "playlistName", From: bq, Type: helpers.TypeString, Description: "Name of the playlist (optional if playlistId provided)"},
			{Name: "soundId", From: bq, Type: helpers.TypeString, Description: "ID of a specific sound to adjust volume for"},
			{Name: "soundName", From: bq, Type: helpers.TypeString, Description: "Name of a specific sound to adjust volume for (optional if soundId provided)"},
			userIDParam(),
		},
	}
}

// Stop a playing sound
//
// Stops one active sound, found by its source path. If you omit src, this
// endpoint stops all active sounds.
// @tag Playlist
// @returns Stop confirmation
func soundStop() helpers.APIRouteConfig {
	bq := []helpers.ParamSource{helpers.FromBody, helpers.FromQuery}
	return helpers.APIRouteConfig{
		Type: "stop-sound",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "src", From: bq, Type: helpers.TypeString, Description: "Path to the audio file to stop (omit to stop all sounds)"},
			userIDParam(),
		},
	}
}

// Play a one-shot sound effect
//
// Plays an audio file one time by its path. Use this endpoint for sound
// effects, ambient sounds, or any audio that is not part of a playlist.
// @tag Playlist
// @returns Playback confirmation
func soundPlay() helpers.APIRouteConfig {
	bq := []helpers.ParamSource{helpers.FromBody, helpers.FromQuery}
	return helpers.APIRouteConfig{
		Type: "play-sound",
		RequiredParams: []helpers.ParamDef{
			{Name: "src", From: bq, Type: helpers.TypeString, Required: true, Description: "Path to the audio file (e.g., \"sounds/effect.mp3\")"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "volume", From: bq, Type: helpers.TypeNumber, Description: "Volume from 0.0 to 1.0 (default: 0.5)"},
			{Name: "loop", From: bq, Type: helpers.TypeBoolean, Description: "Whether to loop the sound (default: false)"},
			userIDParam(),
		},
	}
}
