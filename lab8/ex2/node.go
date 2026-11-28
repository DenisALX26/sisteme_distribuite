package main

import "fmt"

const IDNodPrincipalInitial = 0

type Nod struct {
	id             int
	valoareLocala  int
	idNodPrincipal int
	inbox          chan Message
	noduri         []*Nod
	client         chan Message
}

func NewNod(id, n int, client chan Message) *Nod {
	return &Nod{
		id:             id,
		idNodPrincipal: IDNodPrincipalInitial,
		inbox:          make(chan Message, n),
		client:         client,
	}
}

func (nod *Nod) setNoduri(noduri []*Nod) {
	nod.noduri = noduri
}

func (nod *Nod) esteNodPrincipal() bool {
	return nod.id == nod.idNodPrincipal
}

func (nod *Nod) sendMessage(dest chan Message, msg Message) {
	msg.SenderID = nod.id
	dest <- msg
}

func (nod *Nod) trimiteLaNod(idDest int, msg Message) {
	nod.sendMessage(nod.noduri[idDest].inbox, msg)
}

func (nod *Nod) trimiteLaClient(msg Message) {
	nod.sendMessage(nod.client, msg)
}

func (nod *Nod) trimiteLaCeilalti(msg Message) {
	for _, dest := range nod.noduri {
		if dest.id != nod.id {
			nod.trimiteLaNod(dest.id, msg)
		}
	}
}

func (nod *Nod) asteaptaMesaj(tipAsteptat MessageType) Message {
	msg := <-nod.inbox
	if msg.Tip != tipAsteptat {
		panic(fmt.Sprintf("nodul %d: asteptam %v, am primit %v", nod.id, tipAsteptat, msg.Tip))
	}
	return msg
}

func (nod *Nod) ruleaza() {
	for msg := range nod.inbox {
		switch msg.Tip {
		case ReadRequest:
			nod.handleReadRequest()
		case WriteRequest:
			nod.handleWriteRequest(msg)
		case TransferRequest:
			nod.handleTransferRequest(msg)
		case NewPrimary:
			nod.handleNewPrimary(msg)
		case SyncRequest:
			nod.handleSyncRequest()
		case Update:
			nod.handleUpdate(msg)
		default:
			panic(fmt.Sprintf("nodul %d: mesaj neasteptat %v", nod.id, msg.Tip))
		}
	}
}

func (nod *Nod) handleReadRequest() {
	nod.trimiteLaClient(Message{Tip: ReadResponse, Valoare: nod.valoareLocala})
}

func (nod *Nod) handleWriteRequest(msg Message) {
	if !nod.esteNodPrincipal() {
		nod.preiaRolulDePrincipal()
	}

	nod.valoareLocala = msg.Valoare
	nod.trimiteLaClient(Message{Tip: WriteDone})
}

func (nod *Nod) preiaRolulDePrincipal() {
	nod.trimiteLaNod(nod.idNodPrincipal, Message{Tip: TransferRequest})
	raspuns := nod.asteaptaMesaj(TransferResponse)

	nod.valoareLocala = raspuns.Valoare
	nod.idNodPrincipal = nod.id
	nod.trimiteLaCeilalti(Message{Tip: NewPrimary})
}

func (nod *Nod) handleTransferRequest(msg Message) {
	nod.trimiteLaNod(msg.SenderID, Message{Tip: TransferResponse, Valoare: nod.valoareLocala})
	nod.idNodPrincipal = msg.SenderID
}

func (nod *Nod) handleNewPrimary(msg Message) {
	nod.idNodPrincipal = msg.SenderID
}

func (nod *Nod) handleSyncRequest() {
	if !nod.esteNodPrincipal() {
		nod.trimiteLaNod(nod.idNodPrincipal, Message{Tip: SyncRequest})
		return
	}

	nod.trimiteLaCeilalti(Message{Tip: Update, Valoare: nod.valoareLocala})
	nod.asteaptaAckuri()
	nod.trimiteLaClient(Message{Tip: SyncDone})
}

func (nod *Nod) asteaptaAckuri() {
	nrBackupuri := len(nod.noduri) - 1
	for range nrBackupuri {
		nod.asteaptaMesaj(Ack)
	}
}

func (nod *Nod) handleUpdate(msg Message) {
	nod.valoareLocala = msg.Valoare
	nod.trimiteLaNod(msg.SenderID, Message{Tip: Ack})
}
