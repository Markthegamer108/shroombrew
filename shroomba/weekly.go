package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

// The weekly update: the shop lists each Friday's titles (weekly.go there);
// the bot posts that list once in #new-this-week. A post that was missed is
// made up for within two days.

const weeklyURL = "https://shop.shroombrew.org/api/new-this-week.json"

type weeklyDoc struct {
	Friday time.Time
	New    bool
	Titles []struct{ Name, Category, Icon string }
}

var weeklyDone time.Time // the Friday known to be posted

func (b *bot) weekly(now time.Time) error {
	if now = now.UTC(); now.Weekday() != time.Friday && now.Weekday() != time.Saturday && now.Weekday() != time.Sunday || now.Sub(weeklyDone) < 5*24*time.Hour {
		return nil
	}
	var d weeklyDoc
	if err := getJSON(weeklyURL, &d); err != nil {
		return err
	}
	if len(d.Titles) == 0 || now.Sub(d.Friday) > 48*time.Hour {
		return nil
	}
	c := b.channel("new-this-week")
	if c == nil {
		return fmt.Errorf("no #new-this-week")
	}
	list, err := b.s.ChannelMessages(c.ID, 50, "", "", "")
	if err != nil {
		return err
	}
	for _, m := range list {
		if b.mine(m) && !m.Timestamp.Before(d.Friday) && len(m.Embeds) > 0 {
			weeklyDone = d.Friday
			return nil
		}
	}
	m, err := b.ping(c.ID, "New titles", &discordgo.MessageSend{Embeds: []*discordgo.MessageEmbed{weeklyEmbed(d)}})
	if err != nil {
		return err
	}
	weeklyDone = d.Friday
	if c.Type == discordgo.ChannelTypeGuildNews {
		_, err = b.s.ChannelMessageCrosspost(c.ID, m.ID)
	}
	return err
}

func weeklyEmbed(d weeklyDoc) *discordgo.MessageEmbed {
	e := &discordgo.MessageEmbed{Title: "New this week", URL: "https://shroombrew.org/titles", Color: blue,
		Description: fmt.Sprintf("%d new titles are in the Wii Shop Channel.", len(d.Titles)),
		Footer:      &discordgo.MessageEmbedFooter{Text: "Happy shopping! " + d.Friday.Format("2 January 2006")}}
	if len(d.Titles) == 1 {
		e.Description = "A new title is in the Wii Shop Channel."
	}
	if !d.New {
		e.Title, e.Description = "This week's picks", "Nothing new was added this week, so here are three titles worth a look."
	}
	if d.Titles[0].Icon != "" {
		e.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: d.Titles[0].Icon}
	}
	groups, order := map[string][]string{}, []string{"Virtual Console", "WiiWare", "Wii Channels", "Homebrew"}
	for _, t := range d.Titles {
		section := "Homebrew"
		switch t.Category {
		case "Virtual Console", "WiiWare":
			section = t.Category
		case "Channels":
			section = "Wii Channels"
		}
		groups[section] = append(groups[section], t.Name)
	}
	for _, section := range order {
		if names := groups[section]; len(names) > 0 {
			e.Fields = append(e.Fields, &discordgo.MessageEmbedField{Name: section, Value: shortList(names, 1000)})
		}
	}
	return e
}

// shortList is one name per line, cut to what fits into a field.
func shortList(names []string, max int) string {
	out := ""
	for i, name := range names {
		if len(out)+len(name)+30 > max {
			return out + fmt.Sprintf("and %d more", len(names)-i)
		}
		out += name + "\n"
	}
	return strings.TrimSpace(out)
}
