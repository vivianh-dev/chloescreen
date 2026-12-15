package main

import (
	"image"
	"image/color"
	"image/draw"
)

const scale = 8

var glyphs = map[rune][7]string{
	'0': {".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."},
	'1': {"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", "#####"},
	'2': {".###.", "#...#", "....#", "..##.", ".#...", "#...#", "#####"},
	'3': {".###.", "#...#", "....#", "..##.", "....#", "#...#", ".###."},
	'4': {"...##", "..#.#", ".#..#", "#...#", "#####", "....#", "....#"},
	'5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {"..##.", ".#...", "#....", "####.", "#...#", "#...#", ".###."},
	'7': {"#####", "#...#", "....#", "...#.", "..#..", "..#..", "..#.."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."},
	'9': {".###.", "#...#", "#...#", ".####", "....#", "...#.", ".##.."},
	'.': {".", ".", ".", ".", ".", ".", "#"},
}

func width(number string) int {
	w := 0
	for _, ch := range number {
		w += len(glyphs[ch][0]) + 1
	}
	return w - 1
}

func drawNumber(img *image.RGBA, number string, x, y, padding int, ink *image.Uniform) {
	for _, ch := range number {
		glyph := glyphs[ch]
		for row, line := range glyph {
			for col, pixel := range line {
				if pixel == '#' {
					left, top := (x+col)*scale, (y+row)*scale
					block := image.Rect(left, top, left+scale, top+scale)
					draw.Draw(img, block.Inset(-padding*scale), ink, image.Point{}, draw.Src)
				}
			}
		}
		x += len(glyph[0]) + 1
	}
}

func render(numbers []string) *image.RGBA {
	const margin, columnGap, rowGap, height = 1, 4, 3, 7
	inks := [2]*image.Uniform{
		image.NewUniform(color.RGBA{233, 109, 77, 255}),
		image.NewUniform(color.RGBA{69, 204, 101, 255}),
	}
	var columns [3]int
	w := 2*margin + 2*columnGap
	for col := range columns {
		columns[col] = max(width(numbers[col]), width(numbers[col+3]))
		w += columns[col]
	}
	h := 2*margin + 2*height + rowGap
	img := image.NewRGBA(image.Rect(0, 0, w*scale, h*scale))
	right := margin
	for col, span := range columns {
		right += span
		for row, ink := range inks {
			number := numbers[row*3+col]
			x, y := right-width(number), margin+row*(height+rowGap)
			drawNumber(img, number, x, y, 1, image.Black)
			drawNumber(img, number, x, y, 0, ink)
		}
		right += columnGap
	}
	return img
}
