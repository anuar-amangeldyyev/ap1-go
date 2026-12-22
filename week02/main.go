package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

// show works with ANY Finder: the real catalog or a test fake.
func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

// fakeFinder is a second type that satisfies catalog.Finder. It never says "implements" — having the method is enough.
type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{ID: id, Title: "Test Book", Author: "Nobody", Year: 2000}, nil
}

type Member struct {
	ID          int
	Name, Email string
}

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, b := range books {
		result[b.Author] = append(result[b.Author], b)
	}

	return result
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("books in catalog:", c.Len())
	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}

	show(c, 2)
	show(c, 42)

	_, err := c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)

	fmt.Println("\nB1:")
	m1 := Member{ID: 1, Name: "Anuar", Email: "anuar@example.com"}
	var m2 Member
	m2.ID = 2
	m2.Name = "Alex"
	m2.Email = "alex@example.com"
	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	fmt.Println("\nB2:")
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	fmt.Println("\nB3:")
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	names := []string{"aigerim", "daniyar", "timur"}

	for _, name := range names {
		score, ok := scores[name]
		if !ok {
			fmt.Println("no such student")
		} else if score == 0 {
			fmt.Println("score 0 (present)")
		} else {
			fmt.Println("score", score)
		}
	}

	fmt.Println("\nB4:")
	yearCount := make(map[int]int)

	for _, b := range books {
		yearCount[b.Year]++
	}

	fmt.Println("Books from 2022:", yearCount[2022])

	fmt.Println("\nI1:")
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))

	fmt.Println("\nI2:")
	authorBooks := byAuthor(books)
	for _, b := range authorBooks["Alex Edwards"] {
		fmt.Println(b.Title)
	}

	fmt.Println("\nI3:")
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	fmt.Println("\nI4:")
	show(emptyFinder{}, 7)
}
