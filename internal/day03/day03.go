package day03

const tree = '#'

func hasTree(lines []string, line, col int) bool {
	return line >= 0 && line < len(lines) &&
		col >= 0 && col < len(lines[line]) &&
		lines[line][col] == tree
}
