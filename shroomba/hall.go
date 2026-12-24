package main

import (
	"fmt"
	"log"
	"regexp"
	"sync"

	"github.com/bwmarrin/discordgo"
)

// The hall of fame: a message with enough stars from other people is
// forwarded to #hall-of-fame, under a line with its author and stars. The
// entry goes when the original is deleted.

const (
	star      = "⭐"
	starsWant = 3
)

type hallEntry struct {
	line, copy string // the bot's two messages
	stars      int
}

type hall struct {
	sync.Mutex
	channel string
	entries map[string]*hallEntry // by original message
}

var hallLine = regexp.MustCompile(`^⭐ \*\*(\d+)\*\* .*https://discord\.com/channels/\d+/\d+/(\d+)`)

func (b *bot) loadHall() error {
	b.hall.Lock()
	defer b.hall.Unlock()
	b.hall.entries = map[string]*hallEntry{}
	c := b.channel("hall-of-fame")
	if c == nil {
		return fmt.Errorf("no #hall-of-fame")
	}
	before, newer := "", ""
	for {
		list, err := b.s.ChannelMessages(c.ID, 100, before, "", "")
		if err != nil {
			return err
		}
		for _, m := range list { // newest first, so the copy comes before its line
			if !b.mine(m) {
				continue
			}
			if f := hallLine.FindStringSubmatch(m.Content); f != nil {
				e := &hallEntry{line: m.ID, copy: newer}
				fmt.Sscan(f[1], &e.stars)
				b.hall.entries[f[2]] = e
				newer = ""
			} else {
				newer = m.ID
			}
		}
		if len(list) < 100 {
			break
		}
		before = list[len(list)-1].ID
	}
	b.hall.channel = c.ID
	return nil
}

// public reports whether everyone on the server can read the channel. Posts
// in the help and request forums are left out: there, a star is a vote.
func (b *bot) public(c *discordgo.Channel) bool {
	if c.Type != discordgo.ChannelTypeGuildText && c.Type != discordgo.ChannelTypeGuildNews {
		return false
	}
	hidden := func(c *discordgo.Channel) bool {
		for _, o := range c.PermissionOverwrites {
			if o.ID == b.guild && o.Deny&discordgo.PermissionViewChannel != 0 {
				return true
			}
		}
		return false
	}
	if hidden(c) {
		return false
	}
	if c.ParentID != "" {
		parent, err := b.s.Channel(c.ParentID)
		return err == nil && !hidden(parent)
	}
	return true
}

func (b *bot) starred(r *discordgo.MessageReaction) {
	if r.GuildID != b.guild || r.Emoji.Name != star {
		return
	}
	b.hall.Lock()
	defer b.hall.Unlock()
	if b.hall.channel == "" || r.ChannelID == b.hall.channel {
		return
	}
	if err := b.star(r.ChannelID, r.MessageID); err != nil {
		log.Print("hall of fame: ", err)
	}
}

func (b *bot) star(channel, message string) error {
	e := b.hall.entries[message]
	c, err := b.s.Channel(channel)
	if err != nil || e == nil && !b.public(c) {
		return err
	}
	m, err := b.s.ChannelMessage(channel, message)
	if err != nil {
		return err
	}
	if e == nil && m.Author.Bot {
		return nil
	}
	who, err := b.s.MessageReactions(channel, message, star, 100, "", "")
	if err != nil {
		return err
	}
	n := countStars(who, m.Author.ID)
	if e == nil && n < starsWant || e != nil && e.stars == n {
		return nil
	}
	line := fmt.Sprintf("%s **%d** · <@%s> in <#%s> · https://discord.com/channels/%s/%s/%s", star, n, m.Author.ID, channel, b.guild, channel, message)
	quiet := &discordgo.MessageAllowedMentions{}
	if e != nil { // in once is in for good, only the number changes
		if _, err = b.s.ChannelMessageEditComplex(&discordgo.MessageEdit{Channel: b.hall.channel, ID: e.line, Content: &line, AllowedMentions: quiet}); err == nil {
			e.stars = n
		}
		return err
	}
	top, err := b.s.ChannelMessageSendComplex(b.hall.channel, &discordgo.MessageSend{Content: line, AllowedMentions: quiet, Flags: discordgo.MessageFlagsSuppressEmbeds})
	if err != nil {
		return err
	}
	e = &hallEntry{line: top.ID, stars: n}
	b.hall.entries[message] = e
	fwd, err := b.s.ChannelMessageSendComplex(b.hall.channel, &discordgo.MessageSend{Reference: &discordgo.MessageReference{
		Type: discordgo.MessageReferenceTypeForward, MessageID: message, ChannelID: channel, GuildID: b.guild}})
	if err != nil {
		delete(b.hall.entries, message)
		b.s.ChannelMessageDelete(b.hall.channel, top.ID)
		return err
	}
	e.copy = fwd.ID
	return nil
}

func countStars(who []*discordgo.User, author string) (n int) {
	for _, u := range who {
		if u.ID != author && !u.Bot {
			n++
		}
	}
	return n
}

func (b *bot) deleted(ids ...string) {
	b.hall.Lock()
	defer b.hall.Unlock()
	for _, id := range ids {
		if e := b.hall.entries[id]; e != nil {
			delete(b.hall.entries, id)
			for _, m := range []string{e.line, e.copy} {
				if m != "" {
					b.s.ChannelMessageDelete(b.hall.channel, m)
				}
			}
		}
	}
}
