package domain

import (
	"sort"
	"testing"
)

func TestIsStraight_Regular(t *testing.T) {
	cards := []Card{
		{Ten, Spades}, {Nine, Hearts}, {Eight, Diamonds},
		{Seven, Clubs}, {Six, Spades},
	}
	// отсортируй перед вызовом
	sort.Slice(cards, func(i, j int) bool { return cards[i].Rank > cards[j].Rank })

	ok, high := IsStraight(cards)
	if !ok || high != Ten {
		t.Errorf("Expected straight 10-high, got ok=%v high=%v", ok, high)
	}
}

func TestIsStraight_Wheel(t *testing.T) {
	cards := []Card{
		{Ace, Spades}, {Two, Hearts}, {Three, Diamonds},
		{Four, Clubs}, {Five, Spades},
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].Rank > cards[j].Rank })

	ok, high := IsStraight(cards)
	if !ok || high != Five {
		t.Errorf("Expected wheel straight 5-high, got ok=%v high=%v", ok, high)
	}
}