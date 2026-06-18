package domain

import (
	"fmt"
	"sort"
	"testing"

)

func TestIsRoyalFlush(t *testing.T) {
	cards := []Card{
		{Queen, Spades}, {King, Spades}, {Ace, Spades}, {Jack, Spades}, {Ten, Spades},
	}
	Hand := Evaluate5(cards)
	if Hand.Category != RoyalFlush {
		t.Errorf("Expected RoyalFlush, got %v", Hand)
	}
	fmt.Println(Hand)
}

func TestIsStraightFlush(t *testing.T) {
	cards := []Card{
		{Queen, Spades}, {King, Spades}, {Nine, Spades}, {Jack, Spades}, {Ten, Spades},
	}
	Hand := Evaluate5(cards)
	if Hand.Category != StraightFlush {
		t.Errorf("Expected StraightFlush, got %v", Hand)
	}
	fmt.Println(Hand)
}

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

func TestIsFourOfAKind(t *testing.T) {
	cards := []Card{
		{Three, Spades}, {Three, Hearts}, {Ace, Diamonds}, {Three, Clubs}, {Three, Spades},
	}
	Hand := Evaluate5(cards)
	if Hand.Category != FourOfAKind {
		t.Errorf("Expected FourOfAKind, got %v", Hand)
	}
	fmt.Println(Hand)
}

func TestIsFullHouse(t *testing.T) {
	cards := []Card{
		{Four, Spades}, {Two, Hearts}, {Four, Diamonds}, {Two, Clubs}, {Two, Spades},
	}
	Hand := Evaluate5(cards)
	if Hand.Category != FullHouse {
		t.Errorf("Expected FullHouse, got %v", Hand)
	}
	fmt.Println(Hand)
}

func TestIsFlush(t *testing.T) {
	cards := []Card{
		{Ace, Spades}, {King, Spades}, {Queen, Spades}, {Two, Spades}, {Three, Spades},
	}
	Hand := Evaluate5(cards)
	if Hand.Category != Flush {
		t.Errorf("Expected Flush, got %v", Hand)
	}
	fmt.Println(Hand)
}

func TestIsThreeOfAKind(t *testing.T) {
	cards := []Card{
		{Three, Spades}, {Three, Hearts}, {Three, Diamonds}, {King, Clubs}, {Seven, Spades},
	}
	Hand := Evaluate5(cards)
	if Hand.Category != ThreeOfAKind {
		t.Errorf("Expected ThreeOfAKind, got %v", Hand)
	}
	fmt.Println(Hand)
}


func TestIsTwoPair(t *testing.T) {
	cards := []Card{
		{Three, Spades}, {Three, Hearts}, {King, Diamonds}, {King, Clubs}, {Seven, Spades},
	}
	Hand := Evaluate5(cards)
	if Hand.Category != TwoPairs {
		t.Errorf("Expected TwoPairs, got %v", Hand)
	}
	fmt.Println(Hand)
}