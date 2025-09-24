package ui

import (
	"github.com/fatih/color"
)

func BannerGray(message string) {
	color.
		New(color.FgBlack).Add(color.BgWhite).
		Println(message)
}

func BannerGreen(message string) {
	color.
		New(color.FgBlack).Add(color.BgGreen).
		Println(message)
}

func BannerRed(message error) {
	color.
		New(color.FgRed).Add(color.BgWhite).
		Println(message)
}
