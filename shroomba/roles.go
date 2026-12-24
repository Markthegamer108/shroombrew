package main

import (
	"slices"

	"github.com/bwmarrin/discordgo"
)

// roleChoice is a role people can pick. text is the key of its name in
// texts.json; a console or a language is called the same everywhere.
type roleChoice struct{ role, text string }

// roleGroups are the only roles the bot gives out. None has any permissions.
var roleGroups = []struct {
	id, label string
	choices   []roleChoice
}{
	{"console", "r_console", []roleChoice{{"Wii", ""}, {"Wii U", ""}, {"Dolphin", ""}}},
	{"language", "r_language", []roleChoice{{"English", ""}, {"Deutsch", ""}, {"Français", ""}, {"Español", ""}, {"Italiano", ""},
		{"Português", ""}, {"Nederlands", ""}, {"日本語", ""}, {"한국어", ""}, {"中文", ""}}},
	{"pings", "r_pings", []roleChoice{{"New titles", "p_titles"}, {"Sneak peeks", "p_peeks"}, {"Shop status", "p_status"}, {"Events", "p_events"}}},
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

func (b *bot) rolePicker(has []string, lang string) *discordgo.InteractionResponseData {
	ids, none := b.roleIDs(), 0
	d := &discordgo.InteractionResponseData{Content: tr(lang, "r_intro"), Flags: discordgo.MessageFlagsEphemeral}
	for _, g := range roleGroups {
		menu := discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: g.id, Placeholder: tr(lang, g.label), MinValues: &none}
		for _, c := range g.choices {
			if id := ids[c.role]; id != "" {
				o := discordgo.SelectMenuOption{Label: c.role, Value: c.role, Default: slices.Contains(has, id)}
				if c.text != "" {
					o.Label, o.Description = tr(lang, c.text), tr(lang, c.text+"_d")
				}
				menu.Options = append(menu.Options, o)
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
			id, want := ids[c.role], slices.Contains(picked, c.role)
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
