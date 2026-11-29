//go:build !linux

package ui

// Sin una medición por el núcleo, no se reutiliza la escala anterior.
func coverWindowCell(_, _ int) coverCell { return coverCell{} }
