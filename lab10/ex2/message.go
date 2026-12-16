package main

type MessageType int

const (
	StartSchimb MessageType = iota
	Push
	Pull
	SchimbGata
	Citire
	Raspuns
)

type Message struct {
	Tip      MessageType
	SenderID int
	Valoare  float64
}
