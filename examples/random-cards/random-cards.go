package main

import (
	"fmt"

	"github.com/kn-lim/go-yugioh"
)

func main() {
	client := yugioh.NewClient()

	card, _, err := client.RandomCards.One()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Name: %v\nType: %v\nRace: %v\n%v\n",
		card.Name, card.Type, card.Race, card.Description)
}
