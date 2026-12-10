package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"sync"
)

type Comanda struct {
	Tip      string
	ClientID int
	Pos      int
	Char     rune
}

func citireInput() (int, []Comanda) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	n := citesteInt(scanner)
	m := citesteInt(scanner)

	comenzi := make([]Comanda, m)
	for i := range comenzi {
		comenzi[i] = citesteComanda(scanner)
	}

	return n, comenzi
}

func citesteComanda(scanner *bufio.Scanner) Comanda {
	cmd := Comanda{Tip: citesteCuvant(scanner)}
	switch cmd.Tip {
	case "INS":
		cmd.ClientID = citesteInt(scanner)
		cmd.Pos = citesteInt(scanner)
		cmd.Char = []rune(citesteCuvant(scanner))[0]
	case "DEL":
		cmd.ClientID = citesteInt(scanner)
		cmd.Pos = citesteInt(scanner)
	case "READ":
		cmd.ClientID = citesteInt(scanner)
	case "SYNC":
	}
	return cmd
}

func citesteCuvant(scanner *bufio.Scanner) string {
	if !scanner.Scan() {
		fmt.Println("input incomplet")
	}
	return scanner.Text()
}

func citesteInt(scanner *bufio.Scanner) int {
	val, err := strconv.Atoi(citesteCuvant(scanner))
	if err != nil {
		fmt.Println(err)
	}
	return val
}

func creeazaRetea(n int, raspunsuri chan Message) (*Server, []*Client) {
	server := NewServer(n)
	clienti := make([]*Client, n)
	for i := range clienti {
		clienti[i] = NewClient(i, server, raspunsuri)
	}
	server.setClienti(clienti)
	return server, clienti
}

func pornesteNoduri(server *Server, clienti []*Client, wg *sync.WaitGroup) {
	wg.Go(server.ruleaza)
	for _, client := range clienti {
		wg.Go(client.ruleaza)
	}
}

func opresteNoduri(server *Server, clienti []*Client, wg *sync.WaitGroup) {
	close(server.inbox)
	for _, client := range clienti {
		close(client.inbox)
	}
	wg.Wait()
}

func cere(client *Client, raspunsuri chan Message, msg Message) Message {
	client.inbox <- msg
	return <-raspunsuri
}

func executaComenzi(clienti []*Client, raspunsuri chan Message, comenzi []Comanda) {
	for _, cmd := range comenzi {
		switch cmd.Tip {
		case "INS":
			op := Operatie{Tip: Ins, Pos: cmd.Pos, Char: cmd.Char}
			cere(clienti[cmd.ClientID], raspunsuri, Message{Tip: OperatieLocala, Op: op})
		case "DEL":
			op := Operatie{Tip: Del, Pos: cmd.Pos}
			cere(clienti[cmd.ClientID], raspunsuri, Message{Tip: OperatieLocala, Op: op})
		case "READ":
			raspuns := cere(clienti[cmd.ClientID], raspunsuri, Message{Tip: Citire})
			fmt.Printf("\"%s\"\n", raspuns.Document)
		case "SYNC":
			for _, client := range clienti {
				cere(client, raspunsuri, Message{Tip: Sincronizare})
			}
		}
	}
}

func main() {
	n, comenzi := citireInput()

	raspunsuri := make(chan Message, 1)
	server, clienti := creeazaRetea(n, raspunsuri)

	var wg sync.WaitGroup
	pornesteNoduri(server, clienti, &wg)

	executaComenzi(clienti, raspunsuri, comenzi)

	opresteNoduri(server, clienti, &wg)
}
