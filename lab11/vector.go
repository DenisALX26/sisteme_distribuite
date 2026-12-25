package main

func produsScalar(u, v []float64) float64 {
	suma := 0.0
	for k := range u {
		suma += u[k] * v[k]
	}
	return suma
}

func adunaScalat(dest []float64, scalar float64, v []float64) {
	for k := range dest {
		dest[k] += scalar * v[k]
	}
}
