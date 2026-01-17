package deck

import (
	"fmt"
	"math/rand/v2"
	"strconv"
)

type Suit int

const (
	Spades Suit = iota
	Harts
	Diamonds
	Clubs
)

func (s Suit) String() string {
	switch s {
	case Spades:
		return "Spades"
	case Harts:
		return "Harts"
	case Diamonds:
		return "Diamonds"
	case Clubs:
		return "Clubs"
	default:
		panic("invalid suit")
	}
}

func suitToUnicode(suit Suit) string {
	switch suit {
	case Spades:
		return "♠"
	case Harts:
		return "♥"
	case Diamonds:
		return "♦"
	case Clubs:
		return "♣"
	default:
		panic("invalid suit")
	}
}

type Card struct {
	Suit  Suit
	Value int
}

func NewCard(suit Suit, value int) Card {
	if value > 13 {
		panic("the value of card cannot be greater than 13")
	}

	return Card{
		Suit:  suit,
		Value: value,
	}
}

func (c Card) String() string {
	valueStr := strconv.Itoa(c.Value)
	if c.Value == 1 {
		valueStr = "ACE"
	}
	return fmt.Sprintf("{suit: %s, value: %s}", suitToUnicode(c.Suit), valueStr)
}

type Deck [52]Card

func NewDeck() Deck {

	var (
		nSuits = 4
		nCards = 13
	)

	deck := Deck{}
	x := 0
	for suit := range nSuits {
		for card := range nCards {
			deck[x] = NewCard(Suit(suit), card+1)
			x++
		}
	}
	return deck
}

func Shuffle(d Deck) Deck {
	rand.Shuffle(len(d), func(i, j int) {
		d[i], d[j] = d[j], d[i]
	})
	return d
}
