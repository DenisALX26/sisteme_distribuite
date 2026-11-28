package main

type Client struct {
	inbox  chan Message
	noduri []*Nod
}

func NewClient(inbox chan Message, noduri []*Nod) *Client {
	return &Client{inbox: inbox, noduri: noduri}
}

func (c *Client) Citeste(id int) int {
	c.noduri[id].inbox <- Message{Tip: ReadRequest}
	raspuns := c.asteaptaRaspuns(ReadResponse)
	return raspuns.Valoare
}

func (c *Client) Scrie(id, valoare int) {
	c.noduri[id].inbox <- Message{Tip: WriteRequest, Valoare: valoare}
	c.asteaptaRaspuns(WriteDone)
}

func (c *Client) Sincronizeaza() {
	c.noduri[IDNodPrincipalInitial].inbox <- Message{Tip: SyncRequest}
	c.asteaptaRaspuns(SyncDone)
}

func (c *Client) asteaptaRaspuns(tipAsteptat MessageType) Message {
	msg := <-c.inbox
	if msg.Tip != tipAsteptat {
		panic("client: raspuns neasteptat")
	}
	return msg
}
