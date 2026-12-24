package main

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/bwmarrin/discordgo"
)

// texts.json has the bot's texts in the shop's eleven languages. It is made
// by texts/make.py. A missing text falls back to English.

//go:embed texts.json
var textsJSON []byte

var texts = func() (m map[string]map[string]string) {
	if err := json.Unmarshal(textsJSON, &m); err != nil {
		panic(err)
	}
	return m
}()

var languages = []string{"en", "de", "fr", "es", "it", "pt", "nl", "ja", "ko", "zh-cn", "zh-tw"}

func tr(lang, key string) string {
	if s := texts[lang][key]; s != "" {
		return s
	}
	return texts["en"][key]
}

// langOf is the shop language for the language someone's Discord is set to.
func langOf(l discordgo.Locale) string {
	code := strings.ToLower(string(l))
	if texts[code] == nil {
		code, _, _ = strings.Cut(code, "-")
	}
	if texts[code] == nil {
		return "en"
	}
	return code
}

// inAll is a text in every language Discord knows, for command descriptions.
func inAll(key string) *map[discordgo.Locale]string {
	m := map[discordgo.Locale]string{}
	for l := range discordgo.Locales {
		if code := langOf(l); l != discordgo.Unknown && code != "en" {
			m[l] = tr(code, key)
		}
	}
	return &m
}

var channelTag = regexp.MustCompile(`\{#([a-z-]+)\}`)

// linked turns {#help} into a link to that channel.
func (b *bot) linked(s string) string {
	return channelTag.ReplaceAllStringFunc(s, func(tag string) string {
		if c := b.channel(tag[2 : len(tag)-1]); c != nil {
			return "<#" + c.ID + ">"
		}
		return tag[1 : len(tag)-1]
	})
}
