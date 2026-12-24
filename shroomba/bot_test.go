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
	f := hallLine.FindStringSubmatch("⭐ **12** · <@1> in <#2> · https://discord.com/channels/3/4/5")
	if f == nil || f[1] != "12" || f[2] != "5" {
		t.Fatal(f)
	}
}

func TestShortList(t *testing.T) {
	names := strings.Split(strings.Repeat("A Rather Long Title,", 100), ",")[:100]
	if s := shortList(names, 1000); len(s) > 1000 || !strings.HasSuffix(s, " more") {
		t.Fatal(len(s), s[len(s)-20:])
	}
	if s := shortList([]string{"A", "B"}, 1000); s != "A\nB" {
		t.Fatalf("%q", s)
	}
}

func TestWeeklyEmbed(t *testing.T) {
	d := weeklyDoc{New: true}
	d.Titles = append(d.Titles, struct{ Name, Category, Icon string }{"Pong", "games", ""}, struct{ Name, Category, Icon string }{"Zelda", "Virtual Console", ""})
	e := weeklyEmbed(d)
	if len(e.Fields) != 2 || e.Fields[0].Name != "Virtual Console" || e.Fields[1].Value != "Pong" {
		t.Fatalf("%+v", e.Fields)
	}
}
