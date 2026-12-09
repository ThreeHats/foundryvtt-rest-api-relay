package ws

import (
	"github.com/rs/zerolog/log"
)

type ModuleNotifyEvent struct {
	ClientID  string
	APIKey    string // the API key hash of the account, not a key
	EventName string // "settings-change" | "execute-js" | "macro-execute"
	Details   string // Free-form details (e.g., script content for execute-js)
	Actor     string // GM/user that triggered the event
	World     string // World title
}

// A callback, not a direct call, to avoid an import cycle with database.
type ModuleNotifyHandler func(event ModuleNotifyEvent)

// RegisterModuleNotifyHandler receives in-Foundry events the relay cannot
// observe directly: settings changes, execute-js, macro-execute.
func RegisterModuleNotifyHandler(manager *ClientManager, handler ModuleNotifyHandler) {
	manager.OnMessageType("module-notify", func(client *Client, data map[string]any) {
		eventName, _ := data["event"].(string)
		details, _ := data["details"].(string)
		actor, _ := data["actor"].(string)
		world, _ := data["world"].(string)

		if eventName == "" {
			log.Warn().Str("clientId", client.ID()).Msg("module-notify missing event field")
			return
		}

		if handler == nil {
			return
		}

		handler(ModuleNotifyEvent{
			ClientID:  client.ID(),
			APIKey:    client.APIKey(),
			EventName: eventName,
			Details:   details,
			Actor:     actor,
			World:     world,
		})
	})

	log.Info().Msg("Registered module-notify handler")
}
