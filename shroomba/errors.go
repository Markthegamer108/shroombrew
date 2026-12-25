package main

import (
	"embed"
	"encoding/json"
	"regexp"
	"strconv"

	"github.com/bwmarrin/discordgo"
)

// /error looks up a code. codes/ is the same list the website's checker uses;
// tools/codes_site.py writes both.

//go:embed codes/*.json
var codeFiles embed.FS

type codeList struct {
	Rules []int             `json:"rules"` // code, first and last of the console's own numbers, and so on
	Text  map[string]string `json:"text"`
}

var codes = func() map[string]codeList {
	m := map[string]codeList{}
	for _, l := range languages {
		b, err := codeFiles.ReadFile("codes/codes-" + l + ".json")
		var c codeList
		if err != nil || json.Unmarshal(b, &c) != nil {
			panic("codes-" + l + ".json")
		}
		m[l] = c
	}
	return m
}()

var firstNumber = regexp.MustCompile(`\d+`)

// lookUp takes what someone typed (SB-405, 405, 209545) and gives the name of
// the code and its text, both empty if there is none.
func lookUp(lang, typed string) (string, string) {
	c, n := codes[lang], firstNumber.FindString(typed)
	if t := c.Text[n]; t != "" {
		return "SB-" + n, t
	}
	v, _ := strconv.Atoi(n)
	for i := 0; i+2 < len(c.Rules); i += 3 {
		if v >= c.Rules[i+1] && v <= c.Rules[i+2] {
			code := strconv.Itoa(c.Rules[i])
			return "SB-" + code + " (" + n + ")", c.Text[code]
		}
	}
	return "", ""
}

func errorAnswer(lang, typed string) *discordgo.InteractionResponseData {
	name, text := lookUp(lang, typed)
	if name == "" {
		return &discordgo.InteractionResponseData{Content: tr(lang, "e_none"), Flags: discordgo.MessageFlagsEphemeral}
	}
	return &discordgo.InteractionResponseData{Embeds: []*discordgo.MessageEmbed{{Title: name, Description: text, Color: blue, URL: "https://shroombrew.org/support"}}}
}
