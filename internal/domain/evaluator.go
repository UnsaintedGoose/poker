package domain

import (
	"sort"
)

// Evaluate5 оценивает ровно 5 карт и возвращает HandRank.
func Evaluate5(cards []Card) HandRank {
	// 1. Сортируем карты по рангу (убывание)
	// 2. Проверяем флеш (все масти одинаковы)
	// 3. Проверяем стрит (5 последовательных + особый случай A-2-3-4-5)
	// 4. Группируем по рангу, считаем размеры групп
	// 5. По распределению определяем категорию
	// 6. Формируем tiebreakers согласно категории
	// 7. Возвращаем HandRank

	//1
	 sorted := make([]Card, len(cards))
    copy(sorted, cards)
    sort.Slice(sorted, func(i, j int) bool { return sorted[i].Rank > sorted[j].Rank })
	sort.Slice(cards, func(i, j int) bool {
		return cards[i].Rank > cards[j].Rank
	})

	//2
	//Если все масти одинаковы
	if cards[0].Suit == cards[1].Suit &&
		cards[1].Suit == cards[2].Suit &&
		cards[2].Suit == cards[3].Suit &&
		cards[3].Suit == cards[4].Suit {
		if stright, high := IsStraight(cards); stright { // И есть стрит
			res := make([]Rank, 0, 5)
			res = append(res, high)
			if cards[0].Rank == Ace && cards[1].Rank == King { // Если старшая карта туз, а следующая король, то это флеш-рояль
				return HandRank{
					Category:    RoyalFlush,
					Tiebreakers: res,
				}
			} else { // иначе это стрит-флеш
				return HandRank{
					Category:    StraightFlush,
					Tiebreakers: res,
				}
			}
		}
		res := make([]Rank, 0, 5)
		for _, c := range cards {
			res = append(res, c.Rank)
		}

		return HandRank{ // Иначе это флеш
			Category:    Flush,
			Tiebreakers: res,
		}
	}
	if stright, high := IsStraight(cards); stright { // Проверка на стрит
		res := make([]Rank, 0, 5)
		res = append(res, high)
		return HandRank{
			Category:    Straight,
			Tiebreakers: res,
		}
	}
	mapRank := make(map[Rank]int) // Создаем мапу с подсчетом повторений в руке.
	for _, c := range cards {
		mapRank[c.Rank]++
	}
	// 3. Сгруппировать по рангу
    rankCount := make(map[Rank]int)
    for _, c := range sorted {
        rankCount[c.Rank]++
    }
    
    // Собрать "профиль": для каждого count — список рангов
    groups := make(map[int][]Rank)
    for rank, cnt := range rankCount {
        groups[cnt] = append(groups[cnt], rank)
    }
    
    // Отсортировать каждую группу по убыванию
    for _, ranks := range groups {
        sort.Slice(ranks, func(i, j int) bool { return ranks[i] > ranks[j] })
    }
    
    // 4. Определить категорию по профилю
    switch {
    case len(groups[4]) == 1:
        // FourOfAKind: [4,4,4,4, kicker]
        return HandRank{FourOfAKind, []Rank{
            groups[4][0], groups[4][0], groups[4][0], groups[4][0],
            groups[1][0],
        }}
        
    case len(groups[3]) == 1 && len(groups[2]) == 1:
        // FullHouse: [3,3,3, 2,2]
        return HandRank{FullHouse, []Rank{
            groups[3][0], groups[3][0], groups[3][0],
            groups[2][0], groups[2][0],
        }}
        
    case len(groups[3]) == 1:
        // ThreeOfAKind: [3,3,3, kicker1, kicker2]
        return HandRank{ThreeOfAKind, []Rank{
            groups[3][0], groups[3][0], groups[3][0],
            groups[1][0], groups[1][1],
        }}
        
    case len(groups[2]) == 2:
        // TwoPair: [pair1, pair1, pair2, pair2, kicker]
        return HandRank{TwoPairs, []Rank{
            groups[2][0], groups[2][0], groups[2][1], groups[2][1],
            groups[1][0],
        }}
        
    case len(groups[2]) == 1:
        // Pair: [pair, pair, kicker1, kicker2, kicker3]
        return HandRank{Pair, []Rank{
            groups[2][0], groups[2][0],
            groups[1][0], groups[1][1], groups[1][2],
        }}
        
    default:
        // HighCard: все 5 рангов по убыванию
        return HandRank{HighCard, []Rank{
            sorted[0].Rank, sorted[1].Rank, sorted[2].Rank,
            sorted[3].Rank, sorted[4].Rank,
        }}
    }
}

// Возвращает: является ли стритом, и если да — какая карта старшая
func IsStraight(sortedDesc []Card) (bool, Rank) {
	// Особый случай: A-5-4-3-2 (колесо)
	if sortedDesc[0].Rank == Ace &&
		sortedDesc[1].Rank == Five &&
		sortedDesc[2].Rank == Four &&
		sortedDesc[3].Rank == Three &&
		sortedDesc[4].Rank == Two {
		return true, Five // старшая = 5 (в колесе старшая карта всегда 5)
	}

	// Обычный стрит
	for i := 0; i < 4; i++ {
		if sortedDesc[i].Rank != sortedDesc[i+1].Rank+1 {
			return false, 0
		}
	}
	return true, sortedDesc[0].Rank // старшая = первая карта (уже отсортирована)
}
