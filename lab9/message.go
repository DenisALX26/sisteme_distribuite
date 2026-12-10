package main

type MessageType int

const (
	OperatieLocala MessageType = iota
	Citire
	Sincronizare
	TrimiteOperatie
	OperatieServer
	Ack
	Gata
	Raspuns
)

type Message struct {
	Tip      MessageType
	SenderID int
	Op       Operatie
	Document string
}
