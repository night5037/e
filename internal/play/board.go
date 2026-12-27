package play

import (
	"strings"
	"time"
)

const snapshotURL = "https://ragegpt-production.up.railway.app/board#"

func (s *State) size() (int, int, int) {
	if s.kind == "connect4" {
		return 6, 7, 4
	}
	return 3, 3, 3
}
func (s *State) turn() (string, byte) {
	if s.moves%2 == 0 {
		return s.host, 'X'
	}
	return s.guest, 'O'
}
func (s *State) draw() string {
	height, width, _ := s.size()
	rows := []string{"ABC"}
	if s.kind == "connect4" {
		rows[0] = "1234567"
	}
	for y := 0; y < height; y++ {
		row := make([]byte, width)
		for x := range row {
			row[x] = s.cells[y][x]
			if row[x] == 0 {
				row[x] = '.'
			}
		}
		if width == 3 {
			rows = append(rows, string(byte('1'+y))+":"+string(row))
		} else {
			rows = append(rows, string(row))
		}
	}
	if s.kind == "connect4" {
		return "Board → " + snapshotURL + "c" + strings.ReplaceAll(strings.Join(rows[1:], ""), ".", "0")
	}
	return strings.Join(rows, " / ")
}
func (s *State) grid() string {
	if s.guest == "" {
		return s.kind + " • " + s.host + " opened a lobby. Other profile joins with -play."
	}
	user, mark := s.turn()
	action := "-place B2"
	if s.kind == "connect4" {
		action = "-drop 1–7"
	}
	return s.draw() + " • " + user + " (" + string(mark) + ") • " + action
}
func (s *State) move(user, name, input string, now time.Time) string {
	turn, mark := s.turn()
	if s.guest == "" || name == "place" && s.kind != "tictactoe" || name == "drop" && s.kind != "connect4" {
		return s.grid()
	}
	if user != turn {
		return "Wait your turn. " + s.grid()
	}
	h, w, goal := s.size()
	var x, y int
	if name == "place" {
		if len(input) != 2 || input[0] < 'a' || input[0] > 'c' || input[1] < '1' || input[1] > '3' {
			return "Use -place A1 through C3."
		}
		x, y = int(input[0]-'a'), int(input[1]-'1')
		if s.cells[y][x] != 0 {
			return "Square occupied."
		}
	} else {
		if len(input) != 1 || input[0] < '1' || input[0] > '7' {
			return "Choose a column from 1 to 7."
		}
		x, y = int(input[0]-'1'), h-1
		for y >= 0 && s.cells[y][x] != 0 {
			y--
		}
		if y < 0 {
			return "Column full."
		}
	}
	s.cells[y][x] = mark
	s.moves++
	s.active = now
	for _, d := range [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}} {
		total := 1
		for _, dir := range []int{-1, 1} {
			dx, dy := d[0]*dir, d[1]*dir
			for a, b := x+dx, y+dy; a >= 0 && a < w && b >= 0 && b < h && s.cells[b][a] == mark; a, b = a+dx, b+dy {
				total++
			}
		}
		if total >= goal {
			return s.finish(user + " wins • " + s.draw())
		}
	}
	if s.moves == h*w {
		return s.finish("Draw • " + s.draw())
	}
	return s.grid()
}
