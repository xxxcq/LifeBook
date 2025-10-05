package main

import (
	"log"
	"math/rand"
)

type RandomPage struct {
	Sentence string `json:"sentence"`
	Index    int    `json:"index"`
}

type RandomBook struct {
	Book []RandomPage `json:"book"`
}

func (r *RandomBook) AddPage(page RandomPage) {
	r.Book = append(r.Book, page)
}

func (r *RandomBook) GetPage() RandomPage {
	all := len(r.Book)
	if all == 0 {
		log.Println("random book is empty")
		return RandomPage{Sentence: "无字天书", Index: -1}
	}
	idx := rand.Intn(all)
	log.Printf("get random page %s at index %d", r.Book[idx].Sentence, idx)
	return RandomPage{
		Sentence: r.Book[idx].Sentence,
		Index:    idx,
	}
}

func (r *RandomBook) DeletePage(page RandomPage) {
	for i, p := range r.Book {
		if p.Sentence == page.Sentence {
			r.Book = append(r.Book[:i], r.Book[i+1:]...)
			return
		}
	}
}
