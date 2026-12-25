package main

import (
	"fmt"
	"log"
	"math"
	"net/url"
	"slices"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type restriction struct {
	role string
	deny int64
}

// restrictions are the roles moderators give to people who break the rules.
// The roles themselves have no permissions; what they forbid is set in every
// channel. For a mute that ends by itself, Discord's own timeout is better.
var restrictions = []restriction{
	{"No reactions", discordgo.PermissionAddReactions},
	{"No images", discordgo.PermissionAttachFiles | discordgo.PermissionEmbedLinks},
	{"No voice", discordgo.PermissionVoiceConnect | discordgo.PermissionVoiceSpeak | discordgo.PermissionVoiceStreamVideo},
	{"Muted", discordgo.PermissionSendMessages | discordgo.PermissionSendMessagesInThreads | discordgo.PermissionCreatePublicThreads |
		discordgo.PermissionAddReactions | discordgo.PermissionVoiceSpeak},
}

// restrictCommands are only shown to people who may time out members.
func restrictCommands() []*discordgo.ApplicationCommand {
	staff := int64(discordgo.PermissionModerateMembers)
	var kinds []*discordgo.ApplicationCommandOptionChoice
	for _, r := range restrictions {
		kinds = append(kinds, &discordgo.ApplicationCommandOptionChoice{Name: r.role, Value: r.role})
	}
	options := func(reason string) []*discordgo.ApplicationCommandOption {
		return []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionUser, Name: "member", Description: "Who", Required: true},
			{Type: discordgo.ApplicationCommandOptionString, Name: "restriction", Description: "Which restriction", Required: true, Choices: kinds},
			{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: reason, MaxLength: 200},
		}
	}
	return []*discordgo.ApplicationCommand{
		{Name: "restrict", Description: "Restrict a member who breaks the rules", DefaultMemberPermissions: &staff, Options: options("Why. Only the staff can see it.")},
		{Name: "unrestrict", Description: "Take a restriction away again", DefaultMemberPermissions: &staff, Options: options("Why. Only the staff can see it.")},
	}
}

// restrict carries out both commands and returns the answer for the moderator.
func (b *bot) restrict(by *discordgo.Member, d discordgo.ApplicationCommandInteractionData) string {
	if by.Permissions&(discordgo.PermissionModerateMembers|discordgo.PermissionAdministrator) == 0 {
		return "Only moderators can do this."
	}
	var user, role, reason string
	for _, o := range d.Options {
		switch o.Name {
		case "member":
			user, _ = o.Value.(string)
		case "restriction":
			role = o.StringValue()
		case "reason":
			reason = strings.Join(strings.Fields(o.StringValue()), " ")
		}
	}
	give := d.Name == "restrict"
	var target *discordgo.Member
	if d.Resolved != nil {
		target = d.Resolved.Members[user]
		if u := d.Resolved.Users[user]; u != nil && u.Bot {
			return "Bots cannot be restricted."
		}
	}
	if target == nil {
		return "This person is not on the server."
	}
	roles, err := b.s.GuildRoles(b.guild)
	if err != nil {
		log.Print("restrict: ", err)
		return "That did not work. Please try again."
	}
	owner := ""
	if g, err := b.s.State.Guild(b.guild); err == nil {
		owner = g.OwnerID
	}
	id := b.roleIDs()[role]
	switch {
	case user == by.User.ID:
		return "You cannot do this to yourself."
	case rank(roles, by.Roles, by.User.ID == owner) <= rank(roles, target.Roles, user == owner):
		return "Only someone with a higher role can do this to <@" + user + ">."
	case id == "" || !slices.ContainsFunc(restrictions, func(r restriction) bool { return r.role == role }):
		return "The role \"" + role + "\" does not exist any more."
	case give == slices.Contains(target.Roles, id):
		if give {
			return "<@" + user + "> already has this restriction."
		}
		return "<@" + user + "> does not have this restriction."
	}
	why := discordgo.WithAuditLogReason(auditReason(by.User.Username, reason))
	line := "<@" + by.User.ID + "> restricted <@" + user + ">: **" + role + "**"
	if give {
		err = b.s.GuildMemberRoleAdd(b.guild, user, id, why)
	} else {
		line = "<@" + by.User.ID + "> removed a restriction from <@" + user + ">: **" + role + "**"
		err = b.s.GuildMemberRoleRemove(b.guild, user, id, why)
	}
	if err != nil {
		log.Print("restrict: ", err)
		return "That did not work. Please try again."
	}
	if reason != "" {
		line += "\nReason: " + reason
	}
	if c := b.channel("mod-log"); c != nil {
		if _, err := b.s.ChannelMessageSendComplex(c.ID, &discordgo.MessageSend{Content: line, AllowedMentions: &discordgo.MessageAllowedMentions{}, Flags: discordgo.MessageFlagsSuppressEmbeds}); err != nil {
			log.Print("mod-log: ", err)
			return "Done, but it could not be written to #mod-log."
		}
	}
	return "Done."
}

// rank is how high someone stands: the place of their highest role in the
// server's role list, with the server owner above everyone. The roles people
// pick themselves and the restrictions do not count. Discord uses the same
// order for timeouts, kicks and bans.
func rank(all []*discordgo.Role, has []string, owner bool) int {
	if owner {
		return math.MaxInt
	}
	top := 0
	for _, r := range all {
		if r.Position > top && slices.Contains(has, r.ID) && !unranked(r.Name) {
			top = r.Position
		}
	}
	return top
}

func unranked(role string) bool {
	for _, g := range roleGroups {
		if slices.ContainsFunc(g.choices, func(c roleChoice) bool { return c.role == role }) {
			return true
		}
	}
	return slices.ContainsFunc(restrictions, func(r restriction) bool { return r.role == role })
}

// auditReason is the text for Discord's audit log, which allows 512 characters
// and must be encoded.
func auditReason(by, reason string) string {
	s := []rune(strings.TrimSuffix(by+": "+reason, ": "))
	for len(url.PathEscape(string(s))) > 512 {
		s = s[:len(s)-1]
	}
	return url.PathEscape(string(s))
}

// enforce makes the restriction roles work in the given channels. It runs at
// the start for all channels and later for every new one.
func (b *bot) enforce(channels ...*discordgo.Channel) {
	ids := b.roleIDs()
	for _, r := range restrictions {
		id := ids[r.role]
		if id == "" {
			log.Printf("restrict: the role %q is missing", r.role)
			continue
		}
		for _, c := range channels {
			deny := missing(c, id, b.guild, r.deny)
			if c.IsThread() || deny == 0 {
				continue
			}
			if err := b.s.ChannelPermissionSet(c.ID, id, discordgo.PermissionOverwriteTypeRole, 0, deny); err != nil {
				log.Print(fmt.Sprintf("restrict: %q in #%s: ", r.role, c.Name), err)
			}
		}
	}
}

// missing is what a channel has to forbid the role, or 0 if it already does.
// What the channel forbids everyone is left out: there the bot may not have
// the permission itself, and then Discord does not let it be set.
func missing(c *discordgo.Channel, role, everyone string, deny int64) int64 {
	var has, all int64
	for _, o := range c.PermissionOverwrites {
		switch o.ID {
		case role:
			has = o.Deny &^ o.Allow
		case everyone:
			all = o.Deny
		}
	}
	if deny&^(has|all) == 0 {
		return 0
	}
	return deny &^ all
}
