package domain

import "testing"

func TestCard_String(t *testing.T) {
	tests := []struct {
		name string
		card Card
		want string
	}{
		{"Ace of Spades", Card{Ace, Spades}, "A♠"},
		{"King of Hearts", Card{King, Hearts}, "K♥"},
		{"Queen of Diamonds", Card{Queen, Diamonds}, "Q♦"},
		{"Jack of Clubs", Card{Jack, Clubs}, "J♣"},
		{"Ten of Spades", Card{Ten, Spades}, "10♠"},
		{"Two of Hearts", Card{Two, Hearts}, "2♥"},
		// ... добавь все 52 для полноты, или хотя бы по одному на ранг
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.card.String()
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}



func TestCard_String_InvalidValues(t *testing.T) {
    tests := []struct {
        name string
        card Card
    }{
        {"Invalid rank", Card{Rank(99), Spades}},
        {"Invalid suit", Card{Ace, Suit(99)}},
        {"Both invalid", Card{Rank(99), Suit(99)}},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            defer func() {
                if r := recover(); r != nil {
                    t.Errorf("String() panicked: %v", r)
                }
            }()
            _ = tt.card.String()
        })
    }
}