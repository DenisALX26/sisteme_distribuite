package main

import "fmt"

type Server struct {
	document []rune
	inbox    chan Message
	clienti  []*Client
}

func NewServer(n int) *Server {
	return &Server{inbox: make(chan Message, n)}
}

func (s *Server) setClienti(clienti []*Client) {
	s.clienti = clienti
}

func (s *Server) ruleaza() {
	for msg := range s.inbox {
		switch msg.Tip {
		case TrimiteOperatie:
			s.handleTrimiteOperatie(msg)
		}
	}
}

func (s *Server) handleTrimiteOperatie(msg Message) {
	s.document = aplica(s.document, msg.Op)
	s.retransmite(msg.SenderID, msg.Op)
	s.asteaptaAckuri()
	s.clienti[msg.SenderID].inbox <- Message{Tip: Gata}
}

func (s *Server) retransmite(senderID int, op Operatie) {
	for _, client := range s.clienti {
		if client.id == senderID {
			continue
		}
		client.inbox <- Message{Tip: OperatieServer, Op: op}
	}
}

func (s *Server) asteaptaAckuri() {
	for range len(s.clienti) - 1 {
		msg := <-s.inbox
		if msg.Tip != Ack {
			fmt.Printf("server: asteptam Ack, am primit %v", msg.Tip)
		}
	}
}
