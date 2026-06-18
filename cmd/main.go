package main

import (
	"fmt"
	"poker/internal/domain"

)

func main() {
	deck := domain.NewDeck()
	deck.Print()
	fmt.Println("Shuffling...")
	deck.Shuffle()
	deck.Print()

	cards, err := deck.Draw(5)
	if err != nil {
		panic(err)
	}
	fmt.Println("Берем 5 карт...")
	fmt.Print(cards)
	fmt.Println("Проверяем комбинацию...")
	hand:= domain.Evaluate5(cards)
	fmt.Println(hand)


	
	fmt.Print(deck.Remaining())
	fmt.Println("остаток колоды")
	deck.Print()
	
	
}
