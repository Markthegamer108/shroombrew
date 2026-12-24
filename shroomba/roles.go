package main

import (
	"slices"

	"github.com/bwmarrin/discordgo"
)

type roleChoice struct{ name, emoji, info string }

// roleGroups are the only roles the bot gives out. None has any permissions.
var roleGroups = []struct {
	id, label string
	choices   []roleChoice
}{
	{"console", "Where do you use the Wii Shop Channel?", []roleChoice{{"Wii", "🎮", ""}, {"Wii U", "📺", ""}, {"Dolphin", "🐬", ""}}},
	{"language", "Which of these languages do you speak?", []roleChoice{{"Deutsch", "🇩🇪", ""}, {"Français", "🇫🇷", ""}, {"Español", "🇪🇸", ""},
		{"Italiano", "🇮🇹", ""}, {"Português", "🇧🇷", ""}, {"Nederlands", "🇳🇱", ""}, {"日本語", "🇯🇵", ""}, {"한국어", "🇰🇷", ""}, {"中文", "🇨🇳", ""}}},
	{"pings", "What should we ping you for?", []roleChoice{{"New titles", "🆕", "What was added to the shop this week"}, {"Sneak peeks", "👀", "What is being worked on"},
		{"Shop status", "🛠️", "When the shop goes down or comes back"}, {"Events", "🎉", "Game nights and special days"}}},
}

// roleIDs maps role names to IDs. A role with permissions is left out, so
// renaming a staff role to "Wii" could never let people pick it.
func (b *bot) roleIDs() map[string]string {
	ids := map[string]string{}
	list, _ := b.s.GuildRoles(b.guild)
	for _, r := range list {
		if r.Permissions == 0 {
			ids[r.Name] = r.ID
		}
	}
	return ids
}

func (b *bot) rolePicker(has []string) *discordgo.InteractionResponseData {
	ids, none := b.roleIDs(), 0
	d := &discordgo.InteractionResponseData{Content: "Pick what fits. It is saved right away, and you can change it whenever you like.", Flags: discordgo.MessageFlagsEphemeral}
	for _, g := range roleGroups {
		menu := discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: g.id, Placeholder: g.label, MinValues: &none}
		for _, c := range g.choices {
			if id := ids[c.name]; id != "" {
				menu.Options = append(menu.Options, discordgo.SelectMenuOption{Label: c.name, Value: c.name, Description: c.info,
					Emoji: &discordgo.ComponentEmoji{Name: c.emoji}, Default: slices.Contains(has, id)})
			}
		}
		if menu.MaxValues = len(menu.Options); menu.MaxValues > 0 {
			d.Components = append(d.Components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{menu}})
		}
	}
	return d
}

// pickRoles gives the member the picked roles of a group and takes the others
// of that group away. It returns the member's roles afterwards.
func (b *bot) pickRoles(m *discordgo.Member, group string, picked []string) ([]string, error) {
	ids, has := b.roleIDs(), slices.Clone(m.Roles)
	for _, g := range roleGroups {
		if g.id != group {
			continue
		}
		for _, c := range g.choices {
			id, want := ids[c.name], slices.Contains(picked, c.name)
			if id == "" || want == slices.Contains(has, id) {
				continue
			}
			if want {
				if err := b.s.GuildMemberRoleAdd(b.guild, m.User.ID, id); err != nil {
					return has, err
				}
				has = append(has, id)
			} else {
				if err := b.s.GuildMemberRoleRemove(b.guild, m.User.ID, id); err != nil {
					return has, err
				}
				has = slices.DeleteFunc(has, func(r string) bool { return r == id })
			}
		}
	}
	return has, nil
}

// rolesMessage puts the button into #welcome once.
func (b *bot) rolesMessage() error {
	c := b.channel("welcome")
	if c == nil {
		return nil
	}
	list, err := b.s.ChannelMessages(c.ID, 50, "", "", "")
	if err != nil {
		return err
	}
	for _, m := range list {
		if b.mine(m) && len(m.Components) > 0 {
			return nil
		}
	}
	_, err = b.s.ChannelMessageSendComplex(c.ID, &discordgo.MessageSend{
		Embeds: []*discordgo.MessageEmbed{{Title: "Make yourself at home", Color: blue, Description: "Tell us which console you use, which languages you speak and what you would like to be pinged for."}},
		Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Choose your roles", Style: discordgo.PrimaryButton, CustomID: "roles"}}}},
	})
	return err
}

// ping posts a message that notifies a role. Members cannot ping these roles,
// so the role is opened for this one message and closed again.
func (b *bot) ping(channel, role string, m *discordgo.MessageSend) (*discordgo.Message, error) {
	id := b.roleIDs()[role]
	m.AllowedMentions = &discordgo.MessageAllowedMentions{}
	if id != "" {
		m.Content = "<@&" + id + "> " + m.Content
		m.AllowedMentions.Roles = []string{id}
		yes, no := true, false
		if _, err := b.s.GuildRoleEdit(b.guild, id, &discordgo.RoleParams{Mentionable: &yes}); err == nil {
			defer b.s.GuildRoleEdit(b.guild, id, &discordgo.RoleParams{Mentionable: &no})
		}
	}
	return b.s.ChannelMessageSendComplex(channel, m)
}
