// Shroomba is the bot on Shroombrew's Discord server. It answers /status,
// greets new members, lets people pick their roles, gives moderators /restrict,
// copies well-liked messages to #hall-of-fame and posts the weekly update. It stores nothing: what it has to remember it
// reads back from its own messages. Outages are posted by the status monitor
// (status-worker), which still works when this computer does not.
package main

import (
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
)

const blue = 0x34BEED

type bot struct {
	s     *discordgo.Session
	guild string
	hall  hall
}

func main() {
	log.SetFlags(0)
	token, err := os.ReadFile(os.Getenv("SHROOMBA_TOKEN_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	s, err := discordgo.New("Bot " + strings.TrimSpace(string(token)))
	if err != nil {
		log.Fatal(err)
	}
	s.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages | discordgo.IntentsGuildMessageReactions
	b := &bot{s: s, guild: os.Getenv("SHROOMBA_GUILD")}
	s.AddHandler(b.interaction)
	s.AddHandler(func(_ *discordgo.Session, e *discordgo.MessageCreate) { b.joined(e.Message) })
	s.AddHandler(func(_ *discordgo.Session, e *discordgo.MessageReactionAdd) { b.starred(e.MessageReaction) })
	s.AddHandler(func(_ *discordgo.Session, e *discordgo.MessageReactionRemove) { b.starred(e.MessageReaction) })
	s.AddHandler(func(_ *discordgo.Session, e *discordgo.MessageDelete) { b.deleted(e.ID) })
	s.AddHandler(func(_ *discordgo.Session, e *discordgo.MessageDeleteBulk) { b.deleted(e.Messages...) })
	s.AddHandler(func(_ *discordgo.Session, e *discordgo.ChannelCreate) {
		if e.GuildID == b.guild {
			b.enforce(e.Channel)
		}
	})
	shown := make(chan struct{}, 1)
	s.AddHandler(func(*discordgo.Session, *discordgo.Ready) {
		select {
		case shown <- struct{}{}:
		default:
		}
	})
	if err := s.Open(); err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	if _, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, b.guild, append(commands, restrictCommands()...)); err != nil {
		log.Print("commands: ", err)
	}
	if err := b.posts(); err != nil {
		log.Print("posts: ", err)
	}
	if err := b.loadHall(); err != nil {
		log.Print("hall of fame: ", err)
	}
	if list, err := s.GuildChannels(b.guild); err != nil {
		log.Print("channels: ", err)
	} else {
		go b.enforce(list...) // slow the first time, Discord limits it
	}
	log.Print("Shroomba is online")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	minute := time.NewTicker(time.Minute)
	last, sent, fresh := "", time.Time{}, false
	for {
		select {
		case <-stop:
			return
		case <-shown: // a new connection starts without a status line
			last, fresh = "", true
		case <-minute.C:
			if err := b.weekly(time.Now()); err != nil {
				log.Print("weekly: ", err)
			}
		}
		line := presence()
		// Sent again now and then: right after connecting, Discord can lose it.
		if age := time.Since(sent); line == last && age < 10*time.Minute && !(age > 30*time.Second && fresh) {
			continue
		}
		if err := s.UpdateStatusComplex(discordgo.UpdateStatusData{Status: "online", Activities: []*discordgo.Activity{{Name: "Custom Status", Type: discordgo.ActivityTypeCustom, State: line}}}); err == nil {
			fresh = fresh && line != last // once more on the next round, then it is settled
			last, sent = line, time.Now()
		}
	}
}

// channel finds one of the server's channels by name.
func (b *bot) channel(name string) *discordgo.Channel {
	list, err := b.s.GuildChannels(b.guild)
	if err != nil {
		log.Print("channels: ", err)
		return nil
	}
	for _, c := range list {
		if c.Name == name && c.Type != discordgo.ChannelTypeGuildCategory {
			return c
		}
	}
	return nil
}

func (b *bot) mine(m *discordgo.Message) bool {
	return m.Author != nil && m.Author.ID == b.s.State.User.ID
}
