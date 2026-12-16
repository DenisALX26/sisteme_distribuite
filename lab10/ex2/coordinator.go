package main

import (
	"fmt"
	"math/rand"
)

type Coordonator struct {
	inbox  chan Message
	noduri []*Nod
}

func NewCoordonator(inbox chan Message, noduri []*Nod) *Coordonator {
	return &Coordonator{inbox: inbox, noduri: noduri}
}

func (c *Coordonator) AverageGossip(k int) {
	for range k {
		nod := c.noduri[rand.Intn(len(c.noduri))]
		c.cere(nod, StartSchimb, SchimbGata)
	}
}

func (c *Coordonator) CitesteValori() []float64 {
	valori := make([]float64, len(c.noduri))
	for i, nod := range c.noduri {
		valori[i] = c.cere(nod, Citire, Raspuns).Valoare
	}
	return valori
}

func (c *Coordonator) cere(nod *Nod, tipCerere, tipAsteptat MessageType) Message {
	nod.inbox <- Message{Tip: tipCerere}
	msg := <-c.inbox
	if msg.Tip != tipAsteptat {
		fmt.Printf("coordonator: asteptam %v, am primit %v", tipAsteptat, msg.Tip)
	}
	return msg
}
