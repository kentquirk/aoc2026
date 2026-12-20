package main

import (
	"fmt"
	"math/big"
)

// Matrix represents an augmented matrix for a system of linear equations
type Matrix struct {
	data      [][]big.Rat
	pivotCols []int
	rows      int
	cols      int
}

// NewMatrix creates a new matrix from a 2D slice
func NewMatrix(data [][]int) *Matrix {
	rdata := make([][]big.Rat, len(data))
	for i := range data {
		rdata[i] = make([]big.Rat, len(data[i]))
		for j := range data[i] {
			rdata[i][j].SetInt64(int64(data[i][j]))
		}
	}
	return &Matrix{
		data: rdata,
		rows: len(data),
		cols: len(data[0]),
	}
}

// GaussianElimination performs Gaussian elimination with partial pivoting
func (m *Matrix) GaussianElimination() {
	n := m.rows
	pivotRow := 0
	m.pivotCols = []int{}

	// Forward elimination
	for col := 0; col < m.cols-1 && pivotRow < m.rows; col++ {
		maxRow := pivotRow
		for r := pivotRow + 1; r < m.rows; r++ {
			if new(big.Rat).Abs(&m.data[r][col]).Cmp(
				new(big.Rat).Abs(&m.data[maxRow][col]),
			) > 0 {
				maxRow = r
			}
		}

		if m.data[maxRow][col].Sign() == 0 {
			continue // No pivot in this column.
		}

		m.data[pivotRow], m.data[maxRow] = m.data[maxRow], m.data[pivotRow]
		m.pivotCols = append(m.pivotCols, col)

		// Eliminate column entries below pivot
		for k := pivotRow + 1; k < n; k++ {
			factor := new(big.Rat).Quo(&m.data[k][col], &m.data[pivotRow][col])
			for j := col; j < m.cols; j++ {
				m.data[k][j].Sub(&m.data[k][j], new(big.Rat).Mul(factor, &m.data[pivotRow][j]))
			}
		}

		pivotRow++
	}
}

// BackSubstitution solves for variables using back substitution
// We have to use pivotCols to correctly perform back substitution (the other columns are free variables)
func (m *Matrix) BackSubstitution() ([]big.Rat, error) {
	nvars := m.cols - 1
	solution := make([]big.Rat, nvars) // Free variables start at zero.

	for i := len(m.pivotCols) - 1; i >= 0; i-- {
		col := m.pivotCols[i]
		value := new(big.Rat).Set(&m.data[i][nvars])

		for j := col + 1; j < nvars; j++ {
			value.Sub(value, new(big.Rat).Mul(&m.data[i][j], &solution[j]))
		}

		pivot := &m.data[i][col]
		solution[col].Quo(value, pivot)
	}
	return solution, nil
}

// Solve performs complete Gaussian elimination and returns the solution
func (m *Matrix) Solve() ([]big.Rat, error) {
	m.GaussianElimination()
	return m.BackSubstitution()
}

// Print displays the matrix in a readable format
func (m *Matrix) Print() {
	for i := 0; i < m.rows; i++ {
		fmt.Print("[ ")
		for j := 0; j < m.cols; j++ {
			if j == m.cols-1 {
				fmt.Printf("| %8s ", m.data[i][j].String())
			} else {
				fmt.Printf("%8s ", m.data[i][j].String())
			}
		}
		fmt.Println("]")
	}
}
