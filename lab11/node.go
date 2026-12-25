package main

import "fmt"

type Vecin struct {
	trimite  chan<- Message
	primeste <-chan Message
	pondere  float64
}

type Nod struct {
	id             int
	a              []float64
	b              float64
	x              []float64
	vecini         []*Vecin
	pondereProprie float64
}

func NewNod(id int, a []float64, b float64) *Nod {
	return &Nod{
		id: id,
		a:  a,
		b:  b,
		x:  make([]float64, len(a)),
	}
}

func (nod *Nod) adaugaVecin(trimite chan<- Message, primeste <-chan Message) {
	nod.vecini = append(nod.vecini, &Vecin{trimite: trimite, primeste: primeste})
}

func (nod *Nod) ruleaza(nrIteratii int) {
	nod.calculeazaPonderi()
	for range nrIteratii {
		z := nod.calculeazaMedia()
		nod.x = nod.proiecteaza(z)
	}
}

func (nod *Nod) calculeazaPonderi() {
	grad := len(nod.vecini)
	nod.Bcast(Message{Tip: Grad, Grad: grad})

	nod.pondereProprie = 1
	for _, vecin := range nod.vecini {
		gradVecin := nod.asteaptaMesaj(vecin, Grad).Grad
		vecin.pondere = 1 / float64(1+max(grad, gradVecin))
		nod.pondereProprie -= vecin.pondere
	}
}

func (nod *Nod) calculeazaMedia() []float64 {
	nod.Bcast(Message{Tip: Estimare, X: nod.x})

	z := make([]float64, len(nod.x))
	adunaScalat(z, nod.pondereProprie, nod.x)
	for _, vecin := range nod.vecini {
		adunaScalat(z, vecin.pondere, nod.asteaptaMesaj(vecin, Estimare).X)
	}
	return z
}

func (nod *Nod) proiecteaza(z []float64) []float64 {
	normaPatrat := produsScalar(nod.a, nod.a)
	if normaPatrat == 0 {
		return z
	}
	adunaScalat(z, -(produsScalar(nod.a, z)-nod.b)/normaPatrat, nod.a)
	return z
}

func (nod *Nod) Bcast(msg Message) {
	for _, vecin := range nod.vecini {
		vecin.trimite <- msg
	}
}

func (nod *Nod) asteaptaMesaj(vecin *Vecin, tipAsteptat MessageType) Message {
	msg := <-vecin.primeste
	if msg.Tip != tipAsteptat {
		panic(fmt.Sprintf("nodul %d: asteptam %v, am primit %v", nod.id, tipAsteptat, msg.Tip))
	}
	return msg
}
