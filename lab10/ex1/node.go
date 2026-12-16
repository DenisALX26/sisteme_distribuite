package main

import (
	"fmt"
	"math/rand"
)

type State int

const (
	S State = iota
	I
)

type Nod struct {
	id          int
	state       State
	aPrimitPush bool
	vecini      []int
	inbox       chan Message
	noduri      []*Nod
	coordonator chan Message
}

func NewNod(id, n int, vecini []int, coordonator chan Message) *Nod {
	return &Nod{
		id:          id,
		state:       S,
		vecini:      vecini,
		inbox:       make(chan Message, n+1),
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

func (nod *Nod) ruleaza() {
	for msg := range nod.inbox {
		switch msg.Tip {
		case StartRunda:
			nod.handleStartRunda()
		case Push:
			nod.handlePush()
		case FinalRunda:
			nod.handleFinalRunda()
		default:
			fmt.Printf("nodul %d: mesaj neasteptat %v", nod.id, msg.Tip)
		}
	}
}

func (nod *Nod) handleStartRunda() {
	nrMesaje := 0
	if nod.state == I {
		nod.sendMessage(nod.alegeVecin().inbox, Message{Tip: Push})
		nrMesaje++
	}
	nod.sendMessage(nod.coordonator, Message{Tip: TrimitereGata, NrMesaje: nrMesaje})
}

func (nod *Nod) handlePush() {
	nod.aPrimitPush = true
}

func (nod *Nod) handleFinalRunda() {
	if nod.aPrimitPush {
		nod.state = I
	}
	nod.sendMessage(nod.coordonator, Message{Tip: RaportStare, State: nod.state})
}
