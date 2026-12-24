package main

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

// joined replaces the joke line Discord posts for a new member ("X just slid
// into the server") with a greeting that says where to start. If the greeting
// cannot be posted, Discord's line stays.
func (b *bot) joined(m *discordgo.Message) {
	if m.Type != discordgo.MessageTypeGuildMemberJoin || m.GuildID != b.guild || m.Author == nil || m.Author.Bot {
		return
	}
	if _, err := b.s.ChannelMessageSendComplex(m.ChannelID, greeting(m.Author.ID, b.linked("{#welcome}"))); err != nil {
		log.Print("greeting: ", err)
		return
	}
	if err := b.s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
		log.Print("greeting: ", err)
	}
}

func greeting(user, welcome string) *discordgo.MessageSend {
	return &discordgo.MessageSend{
		Content: "Welcome, <@" + user + ">. The rules and links are in " + welcome +
			". You can choose your console, languages and notifications in <id:customize>.",
		AllowedMentions: &discordgo.MessageAllowedMentions{Users: []string{user}},
	}
}
