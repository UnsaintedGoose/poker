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
	sort.Slice(cards, func(i, j int) bool {
    return cards[i].Rank > cards[j].Rank
	})

	//2
	//Если все масти одинаковы
	if cards[0].Suit == cards[1].Suit && 
	cards[1].Suit == cards[2].Suit && 
	cards[2].Suit == cards[3].Suit && 
	cards[3].Suit == cards[4].Suit { 
		if stright, high:= IsStraight(cards); stright { // И есть стрит
			res:= make([]Rank,0,5)
			res = append(res, high)
			if cards[0].Rank == Ace && cards[1].Rank == King{ // Если старшая карта туз, а следующая король, то это флеш-рояль
				return HandRank{
					Category: RoyalFlush,
					Tiebreakers: res,
			}
			}else{ // иначе это стрит-флеш
			return HandRank{
				Category: StraightFlush,
				Tiebreakers: res,
			}
		}
		}
		res:= make([]Rank,0,5)
		for _, c:= range cards {
			res = append(res, c.Rank)
			}
		
		return HandRank{ // Иначе это флеш
			Category: Flush,
			Tiebreakers: res,
	}
}
	if stright, high:= IsStraight(cards); stright { // Проверка на стрит
		res:= make([]Rank,0,5)
		res = append(res, high)


	}


	return HandRank{}
}

// Возвращает: является ли стритом, и если да — какая карта старшая
func IsStraight(sortedDesc []Card) (bool, Rank) {
    // Особый случай: A-5-4-3-2 (колесо)
    if sortedDesc[0].Rank == Ace && 
       sortedDesc[1].Rank == Five && 
       sortedDesc[2].Rank == Four && 
       sortedDesc[3].Rank == Three && 
       sortedDesc[4].Rank == Two {
        return true, Five  // старшая = 5 (в колесе старшая карта всегда 5)
    }
    
    // Обычный стрит
    for i := 0; i < 4; i++ {
        if sortedDesc[i].Rank != sortedDesc[i+1].Rank+1 {
            return false, 0
        }
    }
    return true, sortedDesc[0].Rank  // старшая = первая карта (уже отсортирована)
}