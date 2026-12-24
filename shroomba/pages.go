package main

import (
	"strings"

	"github.com/bwmarrin/discordgo"
)

// Posts for everyone are in English with a button under them that shows the
// same text, to that person only, in the language their Discord is set to.
// The menu below it switches to any other.

func (b *bot) page(name, lang string) []*discordgo.MessageEmbed {
	switch {
	case name == "welcome":
		link := func(key, url string) string { return "[" + tr(lang, key) + "](https://shroombrew.org" + url + ")" }
		return []*discordgo.MessageEmbed{{
			Title: tr(lang, "w_title"), Color: blue, Description: tr(lang, "w_text"),
			Fields: []*discordgo.MessageEmbedField{
				{Name: tr(lang, "w_links"), Inline: true, Value: strings.Join([]string{link("w_install", "/wad"), link("w_browse", "/titles"), "[shroombrew.org](https://shroombrew.org)"}, "\n")},
				{Name: tr(lang, "w_help"), Inline: true, Value: b.linked("{#help}\n{#bug-reports}\n{#title-requests}")},
				{Name: tr(lang, "w_news"), Inline: true, Value: b.linked("{#announcements}\n{#new-this-week}\n{#status}")},
			}}, b.rules(lang)}
	case name == "rules":
		return []*discordgo.MessageEmbed{b.rules(lang)}
	case name == "errors":
		return []*discordgo.MessageEmbed{{Title: tr(lang, "e_title"), Color: blue, Description: tr(lang, "e_text")}}
	case strings.HasPrefix(name, "weekly="):
		var d weeklyDoc
		if getJSON(weeklyURL+"?week="+strings.TrimPrefix(name, "weekly="), &d) == nil && len(d.Titles) > 0 {
			return []*discordgo.MessageEmbed{weeklyEmbed(d, lang)}
		}
	}
	return nil
}

func (b *bot) rules(lang string) *discordgo.MessageEmbed {
	return &discordgo.MessageEmbed{Title: tr(lang, "rules"), Color: blue, Description: b.linked(tr(lang, "rules_text"))}
}

// private is a page as shown to one person.
func (b *bot) private(name, lang string) *discordgo.InteractionResponseData {
	d := &discordgo.InteractionResponseData{Embeds: b.page(name, lang), Flags: discordgo.MessageFlagsEphemeral}
	if d.Embeds == nil {
		d.Content = tr(lang, "failed")
		return d
	}
	menu := discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "lang:" + name}
	for _, l := range languages {
		menu.Options = append(menu.Options, discordgo.SelectMenuOption{Label: tr(l, "name"), Value: l, Default: l == lang})
	}
	d.Components = []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{menu}}}
	return d
}

func readButton(name string) discordgo.Button {
	return discordgo.Button{Label: "Read in your language", Style: discordgo.SecondaryButton, CustomID: "read:" + name}
}

func row(buttons ...discordgo.MessageComponent) []discordgo.MessageComponent {
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: buttons}}
}

// posts puts the bot's standing posts in place and updates them when their
// English text or their number of buttons has changed.
func (b *bot) posts() error {
	if c := b.channel("welcome"); c != nil {
		m := &discordgo.MessageSend{Embeds: b.page("welcome", "en"), Components: row(readButton("welcome"))}
		list, err := b.s.ChannelMessages(c.ID, 50, "", "", "")
		if err != nil {
			return err
		}
		if err := b.keep(c.ID, list, m); err != nil {
			return err
		}
	}
	c := b.channel("help")
	if c == nil {
		return nil
	}
	m := &discordgo.MessageSend{Embeds: b.page("errors", "en"), Components: row(readButton("errors"))}
	threads, err := b.s.GuildThreadsActive(b.guild)
	if err != nil {
		return err
	}
	for _, t := range threads.Threads {
		if t.ParentID == c.ID && t.OwnerID == b.s.State.User.ID {
			first, err := b.s.ChannelMessage(t.ID, t.ID)
			if err != nil {
				return err
			}
			return b.keep(t.ID, []*discordgo.Message{first}, m)
		}
	}
	t, err := b.s.ForumThreadStartComplex(c.ID, &discordgo.ThreadStart{Name: tr("en", "e_title"), AutoArchiveDuration: 10080}, m)
	if err != nil {
		return err
	}
	pinned := discordgo.ChannelFlagPinned
	_, err = b.s.ChannelEditComplex(t.ID, &discordgo.ChannelEdit{Flags: &pinned})
	return err
}

func (b *bot) keep(channel string, list []*discordgo.Message, want *discordgo.MessageSend) error {
	for _, m := range list {
		if !b.mine(m) || len(m.Embeds) == 0 || len(m.Components) == 0 {
			continue
		}
		if plain(m.Embeds) == plain(want.Embeds) && buttons(m.Components) == buttons(want.Components) {
			return nil
		}
		_, err := b.s.ChannelMessageEditComplex(&discordgo.MessageEdit{Channel: channel, ID: m.ID, Embeds: &want.Embeds, Components: &want.Components})
		return err
	}
	_, err := b.s.ChannelMessageSendComplex(channel, want)
	return err
}

func buttons(rows []discordgo.MessageComponent) (n int) {
	for _, c := range rows {
		switch r := c.(type) {
		case discordgo.ActionsRow:
			n += len(r.Components)
		case *discordgo.ActionsRow: // as Discord sends it back
			n += len(r.Components)
		}
	}
	return n
}

func plain(embeds []*discordgo.MessageEmbed) string {
	var s strings.Builder
	for _, e := range embeds {
		s.WriteString(e.Title + "\n" + e.Description + "\n")
		for _, f := range e.Fields {
			s.WriteString(f.Name + "\n" + f.Value + "\n")
		}
	}
	return s.String()
}
