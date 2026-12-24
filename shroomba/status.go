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

var stateText = map[string]string{
	"operational": "🟢 Working", "degraded_performance": "🟡 Slow", "partial_outage": "🟠 Partly down",
	"major_outage": "🔴 Down", "under_maintenance": "🔧 Maintenance",
}

// presence is the line under the bot's name.
func presence() string {
	var d statusDoc
	if getJSON(statusURL, &d) != nil {
		return "Happy shopping!"
	}
	for _, g := range d.Groups {
		for _, c := range g.Components {
			if c.ID == "wii-shop" && c.Status != "operational" {
				return "The shop: " + stateText[c.Status]
			}
		}
	}
	return "The shop is open. Happy shopping!"
}

func statusEmbed(d statusDoc) *discordgo.MessageEmbed {
	colour := map[string]int{"none": 0x3BA55D, "minor": 0xFAA61A, "major": 0xF57731, "critical": 0xED4245}[d.Status.Indicator]
	e := &discordgo.MessageEmbed{Title: d.Status.Description, URL: statusPage, Color: colour, Timestamp: time.Now().UTC().Format(time.RFC3339)}
	for _, g := range d.Groups {
		lines := []string{}
		for _, c := range g.Components {
			lines = append(lines, stateText[c.Status]+" · "+c.Name)
		}
		e.Fields = append(e.Fields, &discordgo.MessageEmbedField{Name: g.Name, Value: strings.Join(lines, "\n")})
	}
	return e
}

var commands = []*discordgo.ApplicationCommand{
	{Name: "status", Description: "Is the Wii Shop Channel working right now?"},
	{Name: "roles", Description: "Pick your console, your languages and your pings"},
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
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		if i.ApplicationCommandData().Name == "roles" {
			answer(reply, b.rolePicker(i.Member.Roles))
			return
		}
		var d statusDoc
		if err := getJSON(statusURL, &d); err != nil {
			answer(reply, &discordgo.InteractionResponseData{Content: "The status could not be loaded. Please look at " + statusPage, Flags: discordgo.MessageFlagsEphemeral})
			return
		}
		answer(reply, &discordgo.InteractionResponseData{Embeds: []*discordgo.MessageEmbed{statusEmbed(d)}})
	case discordgo.InteractionMessageComponent:
		data := i.MessageComponentData()
		if data.CustomID == "roles" {
			answer(reply, b.rolePicker(i.Member.Roles))
			return
		}
		roles, err := b.pickRoles(i.Member, data.CustomID, data.Values)
		d := b.rolePicker(roles)
		if err != nil {
			fmt.Println("roles:", err)
			d.Content = "That did not work. Please try again."
		}
		answer(update, d)
	}
}
