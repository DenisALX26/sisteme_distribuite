package main

type MessageType int

const (
	Grad MessageType = iota
	Estimare
)

type Message struct {
	Tip  MessageType
	Grad int
	X    []float64
}
