package commands

import (
	"github.com/disgoorg/disgo/discord"
)

var Commands = []discord.ApplicationCommandCreate{
	discord.SlashCommandCreate{
		Name:        "ping",
		Description: "Respond with Pong!",
	},
	discord.SlashCommandCreate{
		Name:        "collection",
		Description: "Edit own collection or check someone else's",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionUser{
				Name:        "user",
				Description: "Pick which users collection you wanna see",
			},
		},
	},
	discord.SlashCommandCreate{
		Name:        "syncjson",
		Description: "Sync items JSON with the database",
	},
	discord.SlashCommandCreate{
		Name:        "eraseuser",
		Description: "erase all data of selected user",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionUser{
				Name:        "user",
				Description: "pick the user of which data you want to erase",
				Required:    true,
			},
			discord.ApplicationCommandOptionBool{
				Name:        "ephemeral",
				Description: "if the message should be ephemeral",
				Required:    false,
			},
		},
		IntegrationTypes: []discord.ApplicationIntegrationType{
			discord.ApplicationIntegrationTypeGuildInstall,
			discord.ApplicationIntegrationTypeUserInstall,
		},
		Contexts: []discord.InteractionContextType{
			discord.InteractionContextTypeGuild,
			discord.InteractionContextTypeBotDM,
			discord.InteractionContextTypePrivateChannel,
		},
	},
}