package domain

type HandCategory int8

const (
    HighCard HandCategory = iota  // 0 — старшая карта
    Pair                          // 1 — пара
    TwoPair                       // 2 — две пары
    ThreeOfAKind                  // 3 — тройка
    Straight                      // 4 — стрит
    Flush                         // 5 — флеш
    FullHouse                     // 6 — фулл-хаус
    FourOfAKind                   // 7 — каре
    StraightFlush                 // 8 — стрит-флеш
    RoyalFlush                    // 9 — роял-флеш
)

type HandRank struct {
    Category HandCategory  // категория (0-9)
    Tiebreakers []Rank     // для разрешения ничьей внутри категории
}