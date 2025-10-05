package main

import (
	"log"
	"math/rand"
)

type LaughPage struct {
	Sentence string `json:"sentence"`
	Index    int    `json:"index"`
}

type LaughBook struct {
	Book []LaughPage `json:"book"`
}

func (l *LaughBook) AddPage(page LaughPage) {
	l.Book = append(l.Book, page)
}

func (l *LaughBook) GetPage() LaughPage {
	all := len(l.Book)
	if all == 0 {
		log.Println("laugh book is empty")
		return LaughPage{Sentence: "无字天书", Index: -1}
	}
	idx := rand.Intn(all)
	log.Printf("get laugh page %s at index %d", l.Book[idx].Sentence, idx)
	return LaughPage{
		Sentence: l.Book[idx].Sentence,
		Index:    idx,
	}
}

func (l *LaughBook) DeletePage(page LaughPage) {
	for i, p := range l.Book {
		if p.Sentence == page.Sentence {
			l.Book = append(l.Book[:i], l.Book[i+1:]...)
			return
		}
	}
}
