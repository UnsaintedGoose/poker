package domain

import "testing"

func TestNewDeck_Has52Cards(t *testing.T) {
	d := NewDeck()
	if got := d.Remaining(); got != 52 {
		t.Errorf("Expected 52 cards, got %d", got)
	}
}

func TestNewDeck_AllCardsUnique(t *testing.T) {
    d := NewDeck()
    seen := make(map[Card]bool, 52)
    for _, c := range d.cards {
        if seen[c] {
            t.Errorf("Duplicate card: %v", c)
        }
        seen[c] = true
    }
    if len(seen) != 52 {
        t.Errorf("Expected 52 unique cards, got %d", len(seen))
    }
}

func TestNewDeck_ContainsAllRanksAndSuits(t *testing.T) {
    d := NewDeck()
    seen := make(map[Card]bool)
    for _, c := range d.cards {
        seen[c] = true
    }
    for suit := Spades; suit <= Clubs; suit++ {
        for rank := Two; rank <= Ace; rank++ {
            c := Card{Suit: suit, Rank: rank}
            if !seen[c] {
                t.Errorf("Missing card: %v", c)
            }
        }
    }
}

func TestShuffle_PreservesAllCards(t *testing.T) {
    d := NewDeck()
    original := make([]Card, 52)
    copy(original, d.cards)
    
    d.Shuffle()
    
    if len(d.cards) != 52 {
        t.Fatalf("Expected 52 cards after shuffle, got %d", len(d.cards))
    }
    
    // Проверяем, что набор карт тот же (порядок может отличаться)
    originalSet := make(map[Card]bool)
    for _, c := range original {
        originalSet[c] = true
    }
    for _, c := range d.cards {
        if !originalSet[c] {
            t.Errorf("Card %v appeared after shuffle but wasn't in original deck", c)
        }
    }
}


func TestShuffle_ChangesOrder(t *testing.T) {
    // Прогоняем много раз. Если хотя бы раз порядок изменился — тест прошёл.
    // С вероятностью 1/52! колода случайно совпадёт после тасования —
    // это настолько мало, что можно игнорировать.
    for trial := 0; trial < 100; trial++ {
        d := NewDeck()
        original := make([]Card, 52)
        copy(original, d.cards)
        
        d.Shuffle()
        
        changed := false
        for i := range original {
            if original[i] != d.cards[i] {
                changed = true
                break
            }
        }
        if changed {
            return // Хотя бы раз изменился — тест прошёл
        }
    }
    t.Error("Shuffle didn't change order in 100 trials — something is wrong")
}

func TestDraw_ReturnsCorrectCount(t *testing.T) {
    d := NewDeck()
    cards, err := d.Draw(5)
    if err != nil {
        t.Fatalf("Unexpected error: %v", err)
    }
    if len(cards) != 5 {
        t.Errorf("Expected 5 cards, got %d", len(cards))
    }
    if d.Remaining() != 47 {
        t.Errorf("Expected 47 remaining, got %d", d.Remaining())
    }
}

func TestDraw_TooManyCards_ReturnsError(t *testing.T) {
    d := NewDeck()
    _, err := d.Draw(53)
    if err == nil {
        t.Error("Expected error when drawing more cards than available")
    }
    if d.Remaining() != 52 {
        t.Errorf("Deck should remain unchanged on error, got %d cards", d.Remaining())
    }
}

func TestDraw_AllCardsOneByOne(t *testing.T) {
    d := NewDeck()
    for i := 0; i < 52; i++ {
        cards, err := d.Draw(1)
        if err != nil {
            t.Fatalf("Draw %d failed: %v", i, err)
        }
        if len(cards) != 1 {
            t.Errorf("Expected 1 card, got %d", len(cards))
        }
    }
    if d.Remaining() != 0 {
        t.Errorf("Expected empty deck, got %d cards", d.Remaining())
    }
    _, err := d.Draw(1)
    if err == nil {
        t.Error("Expected error when drawing from empty deck")
    }
}