package main

import "fmt"

type Client struct {
	id         int
	document   []rune
	buffer     []Operatie
	inbox      chan Message
	server     *Server
	raspunsuri chan Message
}

func NewClient(id int, server *Server, raspunsuri chan Message) *Client {
	return &Client{
		id:         id,
		inbox:      make(chan Message, 1),
		server:     server,
		raspunsuri: raspunsuri,
	}
}

func (c *Client) sendMessage(dest chan Message, msg Message) {
	msg.SenderID = c.id
	dest <- msg
}

func (c *Client) ruleaza() {
	for msg := range c.inbox {
		switch msg.Tip {
		case OperatieLocala:
			c.handleOperatieLocala(msg.Op)
		case Citire:
			c.handleCitire()
		case Sincronizare:
			c.handleSincronizare()
		case OperatieServer:
			c.handleOperatieServer(msg.Op)
		}
	}
}

func (c *Client) handleOperatieLocala(op Operatie) {
	op.ClientID = c.id
	c.document = aplica(c.document, op)
	c.buffer = append(c.buffer, op)
	c.sendMessage(c.raspunsuri, Message{Tip: Gata})
}

func (c *Client) handleCitire() {
	c.sendMessage(c.raspunsuri, Message{Tip: Raspuns, Document: string(c.document)})
}

func (c *Client) handleSincronizare() {
	for _, op := range c.buffer {
		c.sendMessage(c.server.inbox, Message{Tip: TrimiteOperatie, Op: op})
		c.asteaptaConfirmare()
	}
	c.buffer = nil
	c.sendMessage(c.raspunsuri, Message{Tip: Gata})
}

func (c *Client) asteaptaConfirmare() {
	msg := <-c.inbox
	if msg.Tip != Gata {
		fmt.Printf("clientul %d: asteptam Gata, am primit %v", c.id, msg.Tip)
	}
}

func (c *Client) handleOperatieServer(s Operatie) {
	bufferNou := make([]Operatie, 0, len(c.buffer))
	for _, l := range c.buffer {
		bufferNou = append(bufferNou, IT(l, s))
		s = IT(s, l)
	}
	c.buffer = bufferNou
	c.document = aplica(c.document, s)
	c.sendMessage(c.server.inbox, Message{Tip: Ack})
}
