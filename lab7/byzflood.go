package main

import (
	"math/rand"
	"sync"
)

func calculeazaMajoritate(valori []int, n int) (int, int) {
	freqUnu := 0
	for _, valoare := range valori {
		if valoare == 1 {
			freqUnu++
		}
	}

	if freqUnu >= n/2+1 {
		return 1, freqUnu
	}

	return 0, len(valori) - freqUnu
}

func gasesteNoduriBizantine(noduri []*Nod, s int) []int {
	for _, nod := range noduri {
		nod.isByzantine = false
	}

	nrNoduriMalitioase := rand.Intn(s + 1)

	indiciAlesi := make(map[int]bool)
	cntIndiciAlesi := 0
	sliceIndici := make([]int, 0, nrNoduriMalitioase)
	for {
		if cntIndiciAlesi == nrNoduriMalitioase {
			break
		}

		index := rand.Intn(len(noduri))
		if !indiciAlesi[index] {
			noduri[index].isByzantine = true

			indiciAlesi[index] = true
			cntIndiciAlesi++

			sliceIndici = append(sliceIndici, index)
		}
	}

	return sliceIndici
}

func ruleazaInParalel(noduri []*Nod, metoda func(nod *Nod)) {
	var wg sync.WaitGroup
	for _, nod := range noduri {
		wg.Go(func() {
			metoda(nod)
		})
	}
	wg.Wait()
}

func runda1(noduri []*Nod) (majoritate []int, mults []int) {
	n := len(noduri)
	majoritate = make([]int, n)
	mults = make([]int, n)

	ruleazaInParalel(noduri, func(nod *Nod) {
		if nod.isByzantine {
			nod.MaliciousBcastState(noduri)
		} else {
			nod.Bcast(noduri, 1, nod.x)
		}
	})

	ruleazaInParalel(noduri, func(nod *Nod) {
		u := nod.receiveMessages(n)
		majoritate[nod.id], mults[nod.id] = calculeazaMajoritate(u, n)
	})

	return majoritate, mults
}

func runda2(noduri []*Nod, lider *Nod, majoritate []int, mults []int) {
	if lider.isByzantine {
		lider.MaliciousBcastTie(noduri)
	} else {
		lider.Bcast(noduri, 2, majoritate[lider.id])
	}

	ruleazaInParalel(noduri, func(nod *Nod) {
		tie := nod.receiveMessages(1)[0]

		if 2*mults[nod.id] > nod.n+2*nod.s {
			nod.x = majoritate[nod.id]
		} else {
			nod.x = tie
		}
	})
}

func valoareFinalaConsens(noduri []*Nod) int {
	valoare := -1
	for _, nod := range noduri {
		if nod.isByzantine {
			continue
		}

		if valoare == -1 {
			valoare = nod.x
		}
	}

	return valoare
}

func byzflood(noduri []*Nod, s int) int {
	n := len(noduri)
	for i := 0; i <= s+1; i++ {
		lider := noduri[i%n]

		gasesteNoduriBizantine(noduri, s)

		majoritate, mults := runda1(noduri)
		runda2(noduri, lider, majoritate, mults)
	}
	return valoareFinalaConsens(noduri)
}
