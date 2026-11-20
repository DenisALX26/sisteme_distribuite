package main

import "math/rand"

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Nod struct {
	id          int
	x           int
	s           int
	n           int
	isByzantine bool
	inbox       chan Message
}

func NewNod(id, valoareInitiala, s, n int) *Nod {
	return &Nod{
		id:    id,
		x:     valoareInitiala,
		s:     s,
		n:     n,
		inbox: make(chan Message, n),
	}
}

func (nod *Nod) sendMessage(dest *Nod, round, value int) {
	dest.inbox <- Message{SenderID: nod.id, Round: round, Value: value}
}

func (nod *Nod) Bcast(noduri []*Nod, round, value int) {
	for _, dest := range noduri {
		nod.sendMessage(dest, round, value)
	}
}

func (nod *Nod) MaliciousBcastState(noduri []*Nod) {
	for _, dest := range noduri {
		nod.sendMessage(dest, 1, rand.Intn(2))
	}
}

func (nod *Nod) MaliciousBcastTie(noduri []*Nod) {
	for _, dest := range noduri {
		nod.sendMessage(dest, 2, rand.Intn(2))
	}
}

func (nod *Nod) receiveMessages(cnt int) []int {
	vals := make([]int, 0, cnt)
	for i := 0; i < cnt; i++ {
		msg := <-nod.inbox
		vals = append(vals, msg.Value)
	}

	return vals
}
