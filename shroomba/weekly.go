package main

import (
	"fmt"
	"strconv"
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
	m, err := b.ping(c.ID, "New titles", &discordgo.MessageSend{Embeds: []*discordgo.MessageEmbed{weeklyEmbed(d, "en")},
		Components: row(readButton("weekly=" + d.Friday.Format(time.DateOnly)))})
	if err != nil {
		return err
	}
	weeklyDone = d.Friday
	if c.Type == discordgo.ChannelTypeGuildNews {
		_, err = b.s.ChannelMessageCrosspost(c.ID, m.ID)
	}
	return err
}

func weeklyEmbed(d weeklyDoc, lang string) *discordgo.MessageEmbed {
	e := &discordgo.MessageEmbed{Title: tr(lang, "n_title"), URL: "https://shroombrew.org/titles", Color: blue, Timestamp: d.Friday.Format(time.RFC3339)}
	if !d.New {
		e.Title, e.Description = tr(lang, "n_picks"), tr(lang, "n_picks_d")
	}
	if d.Titles[0].Icon != "" {
		e.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: d.Titles[0].Icon}
	}
	groups := map[string][]string{}
	for _, t := range d.Titles {
		section := "Homebrew"
		if t.Category == "Virtual Console" || t.Category == "WiiWare" || t.Category == "Channels" {
			section = t.Category
		}
		groups[section] = append(groups[section], t.Name)
	}
	for _, section := range []string{"Virtual Console", "WiiWare", "Channels", "Homebrew"} {
		if names := groups[section]; len(names) > 0 {
			if section == "Channels" {
				section = tr(lang, "n_channels")
			}
			e.Fields = append(e.Fields, &discordgo.MessageEmbedField{Name: section, Value: shortList(names, 1000, tr(lang, "n_more"))})
		}
	}
	return e
}

// shortList is one name per line, cut to what fits into a field.
func shortList(names []string, max int, more string) string {
	out := ""
	for i, name := range names {
		if len(out)+len(name)+40 > max {
			return out + strings.ReplaceAll(more, "{n}", strconv.Itoa(len(names)-i))
		}
		out += name + "\n"
	}
	return strings.TrimSpace(out)
}
