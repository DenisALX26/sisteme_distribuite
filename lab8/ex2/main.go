package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"sync"
)

type Operatie struct {
	Tip     string
	NodID   int
	Valoare int
}

func citireInput() (int, []Operatie) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	n := citesteInt(scanner)
	m := citesteInt(scanner)

	operatii := make([]Operatie, m)
	for i := range operatii {
		operatii[i] = citesteOperatie(scanner)
	}

	return n, operatii
}

func citesteOperatie(scanner *bufio.Scanner) Operatie {
	op := Operatie{Tip: citesteCuvant(scanner)}

	switch op.Tip {
	case "R":
		op.NodID = citesteInt(scanner)
	case "W":
		op.NodID = citesteInt(scanner)
		op.Valoare = citesteInt(scanner)
	}

	return op
}

func citesteCuvant(scanner *bufio.Scanner) string {
	if !scanner.Scan() {
		panic("input incomplet")
	}
	return scanner.Text()
}

func citesteInt(scanner *bufio.Scanner) int {
	val, err := strconv.Atoi(citesteCuvant(scanner))
	if err != nil {
		panic(err)
	}
	return val
}

func creeazaRetea(n int, client chan Message) []*Nod {
	noduri := make([]*Nod, n)
	for i := range noduri {
		noduri[i] = NewNod(i, n, client)
	}
	for _, nod := range noduri {
		nod.setNoduri(noduri)
	}
	return noduri
}

func pornesteNoduri(noduri []*Nod, wg *sync.WaitGroup) {
	for _, nod := range noduri {
		wg.Go(nod.ruleaza)
	}
}

func opresteNoduri(noduri []*Nod, wg *sync.WaitGroup) {
	for _, nod := range noduri {
		close(nod.inbox)
	}
	wg.Wait()
}

func executaOperatii(client *Client, operatii []Operatie) {
	for _, op := range operatii {
		switch op.Tip {
		case "R":
			fmt.Println(client.Citeste(op.NodID))
		case "W":
			client.Scrie(op.NodID, op.Valoare)
		case "SYNC":
			client.Sincronizeaza()
		default:
			panic("operatie necunoscuta: " + op.Tip)
		}
	}
}

func main() {
	n, operatii := citireInput()

	canalClient := make(chan Message, n)
	noduri := creeazaRetea(n, canalClient)
	client := NewClient(canalClient, noduri)

	var wg sync.WaitGroup
	pornesteNoduri(noduri, &wg)

	executaOperatii(client, operatii)

	opresteNoduri(noduri, &wg)
}
