package main

func esteConex(adj [][]int, start int) bool {
	vizitat := make([]bool, len(adj))
	vizitat[start] = true
	nrVizitate := 1
	queue := []int{start}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range adj[u] {
			if !vizitat[v] {
				vizitat[v] = true
				nrVizitate++
				queue = append(queue, v)
			}
		}
	}

	return nrVizitate == len(adj)
}
