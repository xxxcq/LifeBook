package main

import (
	"log"
	"math/rand"
)

type HappyPage struct {
	Sentence string `json:"sentence"`
	Index    int    `json:"index"`
}

type HappyBook struct {
	Book []HappyPage `json:"book"`
}

func (h *HappyBook) AddPage(page HappyPage) {
	h.Book = append(h.Book, page)
}

func (h *HappyBook) GetPage() HappyPage {
	all := len(h.Book)
	if all == 0 {
		log.Println("happy book is empty")
		return HappyPage{Sentence: "无字天书", Index: -1}
	}
	idx := rand.Intn(all)
	log.Printf("get happy page %s at index %d", h.Book[idx].Sentence, idx)
	return HappyPage{
		Sentence: h.Book[idx].Sentence,
		Index:    idx,
	}
}
func (h *HappyBook) DeletePage(page HappyPage) {
	for i, p := range h.Book {
		if p.Sentence == page.Sentence {
			h.Book = append(h.Book[:i], h.Book[i+1:]...)
			return
		}
	}
}
