package main

import (
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestCountStars(t *testing.T) {
	who := []*discordgo.User{{ID: "a"}, {ID: "b"}, {ID: "author"}, {ID: "bot", Bot: true}}
	if n := countStars(who, "author"); n != 2 {
		t.Fatal(n)
	}
}

func TestHallLine(t *testing.T) {
	f := hallLine.FindStringSubmatch("⭐ 12  <@1>  https://discord.com/channels/3/4/5")
	if f == nil || f[1] != "12" || f[2] != "5" {
		t.Fatal(f)
	}
}

func TestShortList(t *testing.T) {
	names := strings.Split(strings.Repeat("A Rather Long Title,", 100), ",")[:100]
	if s := shortList(names, 1000, "and {n} more"); len(s) > 1000 || !strings.HasSuffix(s, " more") {
		t.Fatal(len(s), s[len(s)-20:])
	}
	if s := shortList([]string{"A", "B"}, 1000, ""); s != "A\nB" {
		t.Fatalf("%q", s)
	}
}

func TestWeeklyEmbed(t *testing.T) {
	d := weeklyDoc{New: true}
	d.Titles = append(d.Titles, struct{ Name, Category, Icon string }{"Pong", "games", ""}, struct{ Name, Category, Icon string }{"Zelda", "Virtual Console", ""})
	e := weeklyEmbed(d, "de")
	if len(e.Fields) != 2 || e.Fields[0].Name != "Virtual Console" || e.Fields[1].Value != "Pong" {
		t.Fatalf("%+v", e.Fields)
	}
}

func TestTexts(t *testing.T) {
	limits := map[string]int{"cmd_status": 100, "cmd_roles": 100, "cmd_rules": 100, "r_console": 150, "r_language": 150, "r_pings": 150}
	for _, l := range languages {
		for key, en := range texts["en"] {
			s := tr(l, key)
			if max := limits[key]; s == "" || max > 0 && len([]rune(s)) > max {
				t.Errorf("%s %s: %q", l, key, s)
			}
			if strings.Count(s, "{#help}") != strings.Count(en, "{#help}") || strings.Count(s, "{n}") != strings.Count(en, "{n}") || strings.Count(s, "**") != strings.Count(en, "**") {
				t.Errorf("%s %s differs in its placeholders", l, key)
			}
		}
	}
	for l, want := range map[discordgo.Locale]string{"de": "de", "es-419": "es", "pt-BR": "pt", "zh-TW": "zh-tw", "en-GB": "en", "pl": "en"} {
		if got := langOf(l); got != want {
			t.Errorf("%s: %s, want %s", l, got, want)
		}
	}
}

func TestGreeting(t *testing.T) {
	g := greeting("42", "<#7>")
	if !strings.Contains(g.Content, "<@42>") || !strings.Contains(g.Content, "<#7>") || len(g.AllowedMentions.Users) != 1 || g.AllowedMentions.Parse != nil {
		t.Fatal(g.Content, g.AllowedMentions)
	}
	b := &bot{guild: "1"} // no session: anything but a join must return before using it
	b.joined(&discordgo.Message{GuildID: "1", Author: &discordgo.User{ID: "42"}})
	b.joined(&discordgo.Message{GuildID: "1", Type: discordgo.MessageTypeGuildMemberJoin, Author: &discordgo.User{ID: "9", Bot: true}})
}

// Nobody can pick (or take away) a punishment themselves.
func TestRestrictionsAreNotPickable(t *testing.T) {
	for _, g := range roleGroups {
		for _, c := range g.choices {
			for _, r := range restrictions {
				if c.role == r.role {
					t.Fatal(c.role)
				}
			}
		}
	}
	for _, c := range restrictCommands() {
		if c.DefaultMemberPermissions == nil || *c.DefaultMemberPermissions != discordgo.PermissionModerateMembers {
			t.Fatal(c.Name, "is open to everyone")
		}
	}
}

func TestRestrictRefuses(t *testing.T) {
	b := &bot{}
	if s := b.restrict(&discordgo.Member{User: &discordgo.User{ID: "1"}}, discordgo.ApplicationCommandInteractionData{Name: "restrict"}); s != "Only moderators can do this." {
		t.Fatal(s)
	}
}

func TestAuditReason(t *testing.T) {
	if s := auditReason("m", ""); s != "m" {
		t.Fatal(s)
	}
	if s := auditReason("m", strings.Repeat("日本", 100)); len(s) > 512 {
		t.Fatal(len(s))
	}
}

func TestMissing(t *testing.T) {
	o := func(id string, deny int64) *discordgo.PermissionOverwrite {
		return &discordgo.PermissionOverwrite{ID: id, Deny: deny}
	}
	for i, c := range []struct {
		has  []*discordgo.PermissionOverwrite
		want int64
	}{
		{nil, 7},
		{[]*discordgo.PermissionOverwrite{o("role", 7)}, 0},
		{[]*discordgo.PermissionOverwrite{o("role", 1)}, 7},
		{[]*discordgo.PermissionOverwrite{o("all", 3)}, 4},
		{[]*discordgo.PermissionOverwrite{o("all", 3), o("role", 4)}, 0},
	} {
		if got := missing(&discordgo.Channel{PermissionOverwrites: c.has}, "role", "all", 7); got != c.want {
			t.Error(i, got)
		}
	}
}

func TestRank(t *testing.T) {
	all := []*discordgo.Role{{ID: "o", Name: "Owner", Position: 22}, {ID: "m", Name: "Moderator", Position: 21}, {ID: "h", Name: "Helper", Position: 2},
		{ID: "w", Name: "Wii", Position: 19}, {ID: "x", Name: "Muted", Position: 30}}
	r := func(has ...string) int { return rank(all, has, false) }
	if !(rank(all, nil, true) > r("o") && r("o") > r("m") && r("m") > r("h") && r("h") > r()) {
		t.Fatal("order")
	}
	if r("m") != r("m", "w", "x") || r() != r("w", "x") {
		t.Fatal("picked roles and punishments must not count")
	}
}

func TestErrorCodes(t *testing.T) {
	for typed, want := range map[string]string{"SB-405": "SB-405", "sb 201": "SB-201", "405": "SB-405", "209545": "SB-405 (209545)", "SB-405 (209545)": "SB-405", "051330": "SB-402 (051330)", "999": "", "help": "", "": ""} {
		if got, text := lookUp("en", typed); got != want || (got == "") != (text == "") {
			t.Errorf("%q: %q %q", typed, got, text)
		}
	}
	for _, l := range languages {
		if len(codes[l].Text) != len(codes["en"].Text) {
			t.Errorf("%s has %d codes", l, len(codes[l].Text))
		}
	}
}
