package domain

import "strconv"

type Suit int8

const (
    Spades   Suit = iota  // 0
    Hearts                // 1
    Diamonds              // 2
    Clubs                 // 3
)

type Rank int8

const (
    Two   Rank = iota + 2  // 2
    Three                  // 3
    Four                   // 4
    Five                   // 5
    Six                    // 6
    Seven                  // 7
    Eight                  // 8
    Nine                   // 9
    Ten                    // 10
    Jack                   // 11
    Queen                  // 12
    King                   // 13
    Ace                    // 14
)


type Card struct {
	Rank Rank
	Suit Suit
}

func (c Card) String() string {
    return c.Rank.String() + c.Suit.String()
}

func (s Suit) String() string {
	switch s {
	case Spades:
		return "♠"
	case Hearts:
		return "♥"
	case Diamonds:
		return "♦"
	case Clubs:
		return "♣"
	default:
		return "?"
	}
}
func (r Rank) String() string {
	switch r {
	case Ace:
		return "A"
	case King:
		return "K"
	case Queen:
		return "Q"
	case Jack:
		return "J"
	default:
		if r >= 2 && r <= 10 {
			return strconv.Itoa(int(r))
		}
		return "?"
	}
}