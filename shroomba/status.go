package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	statusURL  = "https://shop.shroombrew.org/status.json"
	statusPage = "https://shroombrew.org/status"
)

// client gives up before Discord stops waiting for an answer (3 seconds).
var client = &http.Client{Timeout: 2500 * time.Millisecond}

type statusDoc struct {
	Status struct{ Indicator, Description string }
	Groups []struct {
		Name       string
		Components []struct{ ID, Name, Status string }
	}
}

func getJSON(url string, v any) error {
	r, err := client.Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, r.Status)
	}
	return json.NewDecoder(r.Body).Decode(v)
}

// presence is the line under the bot's name.
func presence() string {
	var d statusDoc
	if getJSON(statusURL, &d) != nil {
		return "shroombrew.org"
	}
	for _, g := range d.Groups {
		for _, c := range g.Components {
			if c.ID == "wii-shop" && c.Status != "operational" {
				return "Shop: " + tr("en", "st_c_"+c.Status)
			}
		}
	}
	return "The shop is open"
}

func statusEmbed(d statusDoc, lang string) *discordgo.MessageEmbed {
	colour := map[string]int{"none": 0x3BA55D, "minor": 0xFAA61A, "major": 0xF57731, "critical": 0xED4245}[d.Status.Indicator]
	e := &discordgo.MessageEmbed{Title: "Shroombrew: " + tr(lang, "st_title"), URL: statusPage, Color: colour, Timestamp: time.Now().UTC().Format(time.RFC3339)}
	for _, g := range d.Groups {
		lines := []string{}
		for _, c := range g.Components {
			lines = append(lines, "**"+either(tr(lang, "st_n_"+c.ID), c.Name)+"**: "+either(tr(lang, "st_c_"+c.Status), c.Status))
		}
		name := either(tr(lang, "st_g_"+strings.ToLower(strings.ReplaceAll(g.Name, " ", ""))), g.Name)
		e.Fields = append(e.Fields, &discordgo.MessageEmbedField{Name: name, Value: strings.Join(lines, "\n")})
	}
	return e
}

func either(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var commands = []*discordgo.ApplicationCommand{
	{Name: "status", Description: tr("en", "cmd_status"), DescriptionLocalizations: inAll("cmd_status")},
	{Name: "roles", Description: tr("en", "cmd_roles"), DescriptionLocalizations: inAll("cmd_roles")},
	{Name: "rules", Description: tr("en", "cmd_rules"), DescriptionLocalizations: inAll("cmd_rules")},
	{Name: "error", Description: tr("en", "cmd_error"), DescriptionLocalizations: inAll("cmd_error"), Options: []*discordgo.ApplicationCommandOption{
		{Type: discordgo.ApplicationCommandOptionString, Name: "code", Description: tr("en", "cmd_error_code"), DescriptionLocalizations: *inAll("cmd_error_code"), Required: true, MaxLength: 40}}},
}

func (b *bot) interaction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.GuildID != b.guild || i.Member == nil {
		return
	}
	answer := func(kind discordgo.InteractionResponseType, d *discordgo.InteractionResponseData) {
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: kind, Data: d}); err != nil {
			fmt.Println("answer:", err)
		}
	}
	const reply, update = discordgo.InteractionResponseChannelMessageWithSource, discordgo.InteractionResponseUpdateMessage
	lang := langOf(i.Locale)
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		switch i.ApplicationCommandData().Name {
		case "roles":
			answer(reply, b.rolePicker(i.Member.Roles, lang))
		case "restrict", "unrestrict":
			answer(reply, &discordgo.InteractionResponseData{Content: b.restrict(i.Member, i.ApplicationCommandData()), Flags: discordgo.MessageFlagsEphemeral, AllowedMentions: &discordgo.MessageAllowedMentions{}})
		case "error":
			answer(reply, errorAnswer(lang, i.ApplicationCommandData().Options[0].StringValue()))
		case "rules":
			answer(reply, b.private("rules", lang))
		case "status":
			var d statusDoc
			if err := getJSON(statusURL, &d); err != nil {
				answer(reply, &discordgo.InteractionResponseData{Content: tr(lang, "no_status"), Flags: discordgo.MessageFlagsEphemeral})
				return
			}
			answer(reply, &discordgo.InteractionResponseData{Embeds: []*discordgo.MessageEmbed{statusEmbed(d, lang)}, Flags: discordgo.MessageFlagsEphemeral})
		}
	case discordgo.InteractionMessageComponent:
		data := i.MessageComponentData()
		if page, ok := strings.CutPrefix(data.CustomID, "read:"); ok {
			answer(reply, b.private(page, lang))
			return
		}
		if page, ok := strings.CutPrefix(data.CustomID, "lang:"); ok && len(data.Values) == 1 {
			answer(update, b.private(page, data.Values[0]))
			return
		}
		roles, err := b.pickRoles(i.Member, data.CustomID, data.Values)
		d := b.rolePicker(roles, lang)
		if err != nil {
			fmt.Println("roles:", err)
			d.Content = tr(lang, "failed")
		}
		answer(update, d)
	}
}
