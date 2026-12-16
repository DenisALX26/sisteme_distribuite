package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"sync"
)

func citireInput() (int, [][]int) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	n := citesteInt(scanner)
	m := citesteInt(scanner)
	s := citesteInt(scanner)

	adj := make([][]int, n)
	for range m {
		u := citesteInt(scanner)
		v := citesteInt(scanner)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	return s, adj
}

func citesteInt(scanner *bufio.Scanner) int {
	if !scanner.Scan() {
		fmt.Println("input incomplet")
	}
	val, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println(err)
		return 0
	}
	return val
}

func creeazaRetea(s int, adj [][]int, coordonator chan Message) []*Nod {
	noduri := make([]*Nod, len(adj))
	for i := range noduri {
		noduri[i] = NewNod(i, len(adj), adj[i], coordonator)
	}
	for _, nod := range noduri {
		nod.setNoduri(noduri)
	}
	noduri[s].state = I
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

func main() {
	s, adj := citireInput()
	if !esteConex(adj, s) {
		fmt.Println("Graful nu este conex")
		return
	}

	canalCoordonator := make(chan Message, len(adj))
	noduri := creeazaRetea(s, adj, canalCoordonator)
	coordonator := NewCoordonator(canalCoordonator, noduri)

	var wg sync.WaitGroup
	pornesteNoduri(noduri, &wg)

	runde, totalMesaje := coordonator.Simuleaza()

	opresteNoduri(noduri, &wg)

	fmt.Println(runde)
	fmt.Println(totalMesaje)
}
