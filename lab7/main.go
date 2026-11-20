package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func citireInput() (int, int, []int) {
	var n, s int

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	n = citesteInt(scanner)
	s = citesteInt(scanner)

	valori := make([]int, n)
	for i := range valori {
		valori[i] = citesteInt(scanner)
	}

	return n, s, valori
}

func citesteInt(scanner *bufio.Scanner) int {
	if !scanner.Scan() {
		panic("input incomplet")
	}
	val, err := strconv.Atoi(scanner.Text())
	if err != nil {
		panic(err)
	}
	return val
}

func creeazaNoduri(n, s int, valori []int) []*Nod {
	noduri := make([]*Nod, n)

	for i := range noduri {
		noduri[i] = NewNod(i, valori[i], s, n)
	}

	return noduri
}

func main() {
	n, s, valori := citireInput()
	noduri := creeazaNoduri(n, s, valori)

	fmt.Println("Final: ", byzflood(noduri, s))
}
