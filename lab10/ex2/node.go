package main

import (
	"fmt"
	"math/rand"
)

type Nod struct {
	id          int
	x           float64
	vecini      []int
	inbox       chan Message
	noduri      []*Nod
	coordonator chan Message
}

func NewNod(id int, valoareInitiala float64, vecini []int, coordonator chan Message) *Nod {
	return &Nod{
		id:          id,
		x:           valoareInitiala,
		vecini:      vecini,
		inbox:       make(chan Message, 1),
		coordonator: coordonator,
	}
}

func (nod *Nod) setNoduri(noduri []*Nod) {
	nod.noduri = noduri
}

func (nod *Nod) sendMessage(dest chan Message, msg Message) {
	msg.SenderID = nod.id
	dest <- msg
}

func (nod *Nod) alegeVecin() *Nod {
	return nod.noduri[nod.vecini[rand.Intn(len(nod.vecini))]]
}

func (nod *Nod) actualizeaza(valoareVecin float64) {
	nod.x = (nod.x + valoareVecin) / 2
}

func (nod *Nod) ruleaza() {
	for msg := range nod.inbox {
		switch msg.Tip {
		case StartSchimb:
			nod.handleStartSchimb()
		case Push:
			nod.handlePush(msg)
		case Pull:
			nod.handlePull(msg)
		case Citire:
			nod.handleCitire()
		default:
			panic(fmt.Sprintf("nodul %d: mesaj neasteptat %v", nod.id, msg.Tip))
		}
	}
}

func (nod *Nod) handleStartSchimb() {
	if len(nod.vecini) == 0 {
		nod.sendMessage(nod.coordonator, Message{Tip: SchimbGata})
		return
	}
	nod.sendMessage(nod.alegeVecin().inbox, Message{Tip: Push, Valoare: nod.x})
}

func (nod *Nod) handlePush(msg Message) {
	nod.sendMessage(nod.noduri[msg.SenderID].inbox, Message{Tip: Pull, Valoare: nod.x})
	nod.actualizeaza(msg.Valoare)
}

func (nod *Nod) handlePull(msg Message) {
	nod.actualizeaza(msg.Valoare)
	nod.sendMessage(nod.coordonator, Message{Tip: SchimbGata})
}

func (nod *Nod) handleCitire() {
	nod.sendMessage(nod.coordonator, Message{Tip: Raspuns, Valoare: nod.x})
}
