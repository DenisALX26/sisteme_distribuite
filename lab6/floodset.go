package main

import "math/rand"

func alegeCrash(noduri []Node, issues, s int) int {
	if issues >= s || rand.Intn(2) == 0 {
		return -1
	}

	activi := []int{}
	for _, nod := range noduri {
		if nod.Activ {
			activi = append(activi, nod.ID)
		}
	}
	if len(activi) == 0 {
		return -1
	}
	return activi[rand.Intn(len(activi))]
}

func sendMessage(noduri []Node, crashID int) []Memory {
	inbox := make([]Memory, len(noduri))
	for i := range inbox {
		inbox[i] = Memory{}
	}

	for _, nod := range noduri {
		if !nod.Activ {
			continue
		}

		destinatii := nod.Neighbors
		if nod.ID == crashID {
			destinatii = destinatii[:rand.Intn(len(destinatii)+1)]
		}

		for _, ngh := range destinatii {
			inbox[ngh].reuniune(nod.M)
		}
	}
	return inbox
}

func receiveMessage(noduri []Node, inbox []Memory) {
	for i := range noduri {
		if !noduri[i].Activ {
			noduri[i].M.reuniune(inbox[i])
		}
	}
}

func floodset(noduri []Node, s, diam int) int {
	issues := 0

	for t := 0; ; t++ {
		crashID := alegeCrash(noduri, issues, s)
		inbox := sendMessage(noduri, crashID)

		if crashID != -1 {
			noduri[crashID].Activ = false
			issues++
		}

		receiveMessage(noduri, inbox)

		if t > (s+1)*diam {
			return t
		}
	}
}

func nodCorect(noduri []Node) Node {
	for _, nod := range noduri {
		if nod.Activ {
			return nod
		}
	}
	return noduri[0]
}
