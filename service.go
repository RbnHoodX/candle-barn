package main

type BarnService struct {
	candles map[int]Candle
	nextID  int
}

func NewBarnService() *BarnService {
	return &BarnService{candles: make(map[int]Candle), nextID: 1}
}

func (s *BarnService) FindAll() []Candle {
	result := make([]Candle, 0, len(s.candles))
	for _, c := range s.candles {
		result = append(result, c)
	}
	return result
}
