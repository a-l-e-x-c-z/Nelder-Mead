package main

import (
    "fmt"
    "math"
)

// nelder-mead structure
type NelderMead struct {
    Initial []float64
    Simplex [][]float64
}

// create N+1 simplex vertices
func FillSimplex(nm *NelderMead, vertexLength float64) {
    n := len(nm.Initial)

    nm.Simplex = make([][]float64, n+1)

    for i := range nm.Simplex {
        nm.Simplex[i] = make([]float64, n)
        copy(nm.Simplex[i], nm.Initial)
    }

    for i := 0; i < n; i++ {
        nm.Simplex[i+1][i] += vertexLength
    }
}

// print simplex vertices and their function values
func PrintSimplex(
    nm *NelderMead,
    objective func([]float64) float64,
) {
    for _, vertex := range nm.Simplex {
        fmt.Printf("point: %v value: %f\n",
            vertex, objective(vertex))
    }
}

// perform one minimization step
func MinimizeStep(
    nm *NelderMead,
    objective func([]float64) float64,
) float64 {

    n := len(nm.Initial)

    // find the worst vertex
    largestIndex := 0
    largestValue := objective(nm.Simplex[0])

    for i := 1; i < len(nm.Simplex); i++ {
        value := objective(nm.Simplex[i])

        if value > largestValue {
            largestIndex = i
            largestValue = value
        }
    }

    // calculate centroid excluding the worst vertex
    centroid := make([]float64, n)

    for i, vertex := range nm.Simplex {
        if i == largestIndex {
            continue
        }

        for j := range centroid {
            centroid[j] += vertex[j]
        }
    }

    for i := range centroid {
        centroid[i] /= float64(n)
    }

    worst := nm.Simplex[largestIndex]

    // reflection
    reflected := make([]float64, n)

    for i := range reflected {
        reflected[i] = 2*centroid[i] - worst[i]
    }

    reflectedValue := objective(reflected)

    if reflectedValue < largestValue {

        // expansion
        expanded := make([]float64, n)

        for i := range expanded {
            expanded[i] = 3*centroid[i] - 2*worst[i]
        }

        expandedValue := objective(expanded)

        if expandedValue <= reflectedValue {
            copy(worst, expanded)
        } else {
            copy(worst, reflected)
        }

    } else {

        // contraction
        for i := range worst {
            worst[i] = (centroid[i] + worst[i]) / 2
        }
    }

    // calculate convergence error
    calcError := 0.0

    for i := 0; i < len(nm.Simplex)-1; i++ {
        calcError += math.Abs(
            objective(nm.Simplex[i]) -
                objective(nm.Simplex[i+1]),
        )
    }

    calcError /= float64(n * (n + 1))

    return calcError
}

// perform the complete minimization
func Minimize(
    nm *NelderMead,
    objective func([]float64) float64,
    tolerance float64,
    vertexLength float64,
) []float64 {

    if len(nm.Initial) == 0 {
        return nil
    }

    FillSimplex(nm, vertexLength)

    calcError := math.Inf(1)

    for i := 0; i < 1000 && calcError > tolerance; i++ {
        calcError = MinimizeStep(nm, objective)
    }

    // find the best remaining simplex vertex
    bestIndex := 0
    bestValue := objective(nm.Simplex[0])

    for i := 1; i < len(nm.Simplex); i++ {
        value := objective(nm.Simplex[i])

        if value < bestValue {
            bestIndex = i
            bestValue = value
        }
    }

    minimum := make([]float64, len(nm.Initial))
    copy(minimum, nm.Simplex[bestIndex])

    return minimum
}


// function to minimize
func paraboloid(p []float64) float64 {
    x := p[0]
    y := p[1]

    return (x-6.6)*(x-6.6) + (y-18)*(y-18)
}


// ----------- test main ------------
func main() {
    nm := NelderMead{
        Initial: []float64{10.0, 10.0},
    }

    minimum := Minimize(
        &nm,
        paraboloid,
        1e-6,
        1.0,
    )

    fmt.Println("minimum:", minimum)
    fmt.Println("minimum value:", paraboloid(minimum))

    PrintSimplex(&nm, paraboloid)
}
