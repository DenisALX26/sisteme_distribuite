package main

type MessageType int

const (
	ReadRequest MessageType = iota
	ReadResponse
	WriteRequest
	TransferRequest
	TransferResponse
	NewPrimary
	WriteDone
	SyncRequest
	Update
	Ack
	SyncDone
)

type Message struct {
	Tip      MessageType
	SenderID int
	Valoare  int
}
