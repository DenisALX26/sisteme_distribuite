package main

type MessageType int

const (
	StartRunda MessageType = iota
	Push
	TrimitereGata
	FinalRunda
	RaportStare
)

type Message struct {
	Tip      MessageType
	SenderID int
	NrMesaje int
	State    State
}
