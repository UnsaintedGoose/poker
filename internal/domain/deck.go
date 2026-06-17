package domain

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

type Deck struct {
	cards []Card
}

// создание колоды
func NewDeck() *Deck {
	cards := make([]Card, 0, 52)
	for i := 2; i < 15; i++ {
		for j := 0; j < 4; j++ {
			cards = append(cards, Card{Suit: Suit(j), Rank: Rank(i)})
		}
	}
	return &Deck{cards: cards}
}

// перетасовка колоды
func (d *Deck) Shuffle() {

	for pos := 51; pos > 0; pos-- {
		i, err := rand.Int(rand.Reader, big.NewInt(int64(pos+1))) // генерируем случайное число от 0 до pos+1
		if err != nil {
			panic(err)
		}
		d.cards[pos], d.cards[i.Int64()] = d.cards[i.Int64()], d.cards[pos] // меняем местами

	}
}

func (d *Deck) Print() {
	for _, card := range d.cards {
		fmt.Println(card)
	}
}

// Взять n карт из колоды
func (d *Deck) Draw(n int) ([]Card, error) {
	if n > len(d.cards) {
		return nil, fmt.Errorf("not enough cards")
	}
	res := make([]Card, n) // создаем слайс из n карт
	copy(res, d.cards[:n]) // копируем n карт из колоды в слайс
	d.cards = d.cards[n:]  // удаляем n карт из колоды
	return res, nil
}

func (d *Deck) Remaining() int {
	return len(d.cards)
}
