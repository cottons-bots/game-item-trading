package commands

import (
	"fmt"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
)

func OnEraseUser(data discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	flags := discord.MessageFlagIsComponentsV2
	if ephemeral, ok := data.OptBool("ephemeral"); ok || ephemeral {
		flags = flags.Add(discord.MessageFlagEphemeral)
	}
	user, _ := data.OptMember("user")
	msg := fmt.Sprintf("**Username: **%v\n**UserID: **`%v`\n**Joined the server: **%v", user.Member.User.Username, user.User, user.JoinedAt.Format(time.RFC3339))

	return e.CreateMessage(discord.MessageCreate{
		Flags: flags,
		Components: []discord.LayoutComponent{
			discord.NewContainer(
				discord.NewSection(
					discord.NewTextDisplay("Are you sure you want to erase all data of this user?"),
					discord.NewTextDisplay(msg),
				).WithAccessory(discord.NewThumbnail(*user.Member.User.AvatarURL())),
				discord.NewActionRow(
					discord.NewDangerButton("Yes", "/erase/true"),
					discord.NewSuccessButton("No", "/player/false"),
				),
			).WithAccentColor(0xc43f3f),
		},
	})
}
