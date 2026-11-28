package main

type MessageType int

const (
	ReadRequest MessageType = iota
	ReadResponse
	WriteRequest
	ForwardWrite
	Update
	Ack
	WriteDone
)

type Message struct {
	Tip         MessageType
	SenderID    int
	InitiatorID int
	Valoare     int
}
