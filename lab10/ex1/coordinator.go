package main

import "fmt"

type Coordonator struct {
	inbox  chan Message
	noduri []*Nod
}

func NewCoordonator(inbox chan Message, noduri []*Nod) *Coordonator {
	return &Coordonator{inbox: inbox, noduri: noduri}
}

func (c *Coordonator) Simuleaza() (int, int) {
	runde, totalMesaje := 0, 0
	nrInfectate := 1

	for nrInfectate < len(c.noduri) {
		runde++
		totalMesaje += c.trimitePush()
		nrInfectate = c.finalizeazaRunda()
	}

	return runde, totalMesaje
}

func (c *Coordonator) trimitePush() int {
	c.Bcast(Message{Tip: StartRunda})

	nrMesaje := 0
	for range c.noduri {
		nrMesaje += c.asteaptaMesaj(TrimitereGata).NrMesaje
	}
	return nrMesaje
}

func (c *Coordonator) finalizeazaRunda() int {
	c.Bcast(Message{Tip: FinalRunda})

	nrInfectate := 0
	for range c.noduri {
		if c.asteaptaMesaj(RaportStare).State == I {
			nrInfectate++
		}
	}
	return nrInfectate
}

func (c *Coordonator) Bcast(msg Message) {
	for _, nod := range c.noduri {
		nod.inbox <- msg
	}
}

func (c *Coordonator) asteaptaMesaj(tipAsteptat MessageType) Message {
	msg := <-c.inbox
	if msg.Tip != tipAsteptat {
		panic(fmt.Sprintf("coordonator: asteptam %v, am primit %v", tipAsteptat, msg.Tip))
	}
	return msg
}
