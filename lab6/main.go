package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func citesteLinie(line string) []int {
	nums := []int{}
	for _, camp := range strings.Fields(line) {
		num, err := strconv.Atoi(camp)
		if err == nil {
			nums = append(nums, num)
		}
	}
	return nums
}

func citesteInput() (int, []int, [][]int) {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	line := citesteLinie(scanner.Text())
	n, s := line[0], line[1]

	scanner.Scan()
	tokens := citesteLinie(scanner.Text())

	adj := make([][]int, n)
	for i := 0; i < n; i++ {
		scanner.Scan()
		line := citesteLinie(scanner.Text())
		adj[i] = line
	}

	return s, tokens, adj
}

func creeazaNoduri(tokens []int, adj [][]int) []Node {
	noduri := make([]Node, len(adj))
	for i := range noduri {
		noduri[i] = Node{
			ID:        i,
			Neighbors: adj[i],
			M:         Memory{{ID: i, Value: tokens[i]}: struct{}{}},
			Activ:     true,
		}
	}
	return noduri
}

func afiseazaMemorie(m Memory) {
	pairs := []string{}
	for _, info := range m.sort() {
		pairs = append(pairs, fmt.Sprintf("%d:%d", info.ID, info.Value))
	}
	fmt.Println(strings.Join(pairs, " "))
}

func main() {
	s, tokens, adj := citesteInput()

	diam := diametru(adj)
	noduri := creeazaNoduri(tokens, adj)

	t := floodset(noduri, s, diam)
	fmt.Println("Iteratia la care s-a oprit: ", t)
	afiseazaMemorie(nodCorect(noduri).M)
}
