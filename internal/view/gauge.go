package view

import "gorm.io/gorm"

import "strings"

const maxGaugeCells = 10

func gauge(count, limit int, p Palette) string {
	if limit == 0 || !p.decorated {
		return ""
	}

	cells := min(limit, maxGaugeCells)
	filled := min(count*cells/limit, cells)

	if count > 0 {
		filled = max(filled, 1)
	}

	return p.cyan(strings.Repeat("━", filled)) + p.faint(strings.Repeat("─", cells-filled)) + " "
}

var _ gorm.DB
