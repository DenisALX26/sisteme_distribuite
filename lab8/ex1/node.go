package main

import "fmt"

const IDNodPrincipal = 0

type Nod struct {
	id            int
	valoareLocala int
	inbox         chan Message
	noduri        []*Nod
	client        chan Message
}

func NewNod(id, n int, client chan Message) *Nod {
	return &Nod{
		id:     id,
		inbox:  make(chan Message, n),
		client: client,
	}
}

func (nod *Nod) setNoduri(noduri []*Nod) {
	nod.noduri = noduri
}

func (nod *Nod) esteNodPrincipal() bool {
	return nod.id == IDNodPrincipal
}

func (nod *Nod) nodPrincipal() *Nod {
	return nod.noduri[IDNodPrincipal]
}

func (nod *Nod) sendMessage(dest chan Message, msg Message) {
	msg.SenderID = nod.id
	dest <- msg
}

func (nod *Nod) ruleaza() {
	for msg := range nod.inbox {
		switch msg.Tip {
		case ReadRequest:
			nod.handleReadRequest()
		case WriteRequest:
			nod.handleWriteRequest(msg)
		case ForwardWrite:
			nod.handleForwardWrite(msg)
		case Update:
			nod.handleUpdate(msg)
		case WriteDone:
			nod.handleWriteDone()
		default:
			panic(fmt.Sprintf("nodul %d: mesaj neasteptat %v", nod.id, msg.Tip))
		}
	}
}

func (nod *Nod) handleReadRequest() {
	nod.sendMessage(nod.client, Message{Tip: ReadResponse, Valoare: nod.valoareLocala})
}

func (nod *Nod) handleWriteRequest(msg Message) {
	if nod.esteNodPrincipal() {
		nod.executaScriere(nod.id, msg.Valoare)
		return
	}

	nod.sendMessage(nod.nodPrincipal().inbox, Message{
		Tip:         ForwardWrite,
		InitiatorID: nod.id,
		Valoare:     msg.Valoare,
	})
}

func (nod *Nod) handleForwardWrite(msg Message) {
	nod.executaScriere(msg.InitiatorID, msg.Valoare)
}

func (nod *Nod) executaScriere(initiatorID, valoare int) {
	nod.valoareLocala = valoare
	nod.trimiteUpdateLaBackup(valoare)
	nod.asteaptaAckuri()
	nod.confirmaScriere(initiatorID)
}

func (nod *Nod) trimiteUpdateLaBackup(valoare int) {
	for _, backup := range nod.noduri {
		if backup.id == nod.id {
			continue
		}
		nod.sendMessage(backup.inbox, Message{Tip: Update, Valoare: valoare})
	}
}

func (nod *Nod) asteaptaAckuri() {
	nrBackupuri := len(nod.noduri) - 1
	for range nrBackupuri {
		msg := <-nod.inbox
		if msg.Tip != Ack {
			panic(fmt.Sprintf("nodul principal: asteptam ACK, am primit %v", msg.Tip))
		}
	}
}

func (nod *Nod) confirmaScriere(initiatorID int) {
	if initiatorID == nod.id {
		nod.sendMessage(nod.client, Message{Tip: WriteDone})
		return
	}
	nod.sendMessage(nod.noduri[initiatorID].inbox, Message{Tip: WriteDone})
}

func (nod *Nod) handleUpdate(msg Message) {
	nod.valoareLocala = msg.Valoare
	nod.sendMessage(nod.nodPrincipal().inbox, Message{Tip: Ack})
}

func (nod *Nod) handleWriteDone() {
	nod.sendMessage(nod.client, Message{Tip: WriteDone})
}
