package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Direction string

const (
	Left  Direction = "L"
	Right Direction = "R"
)

type Rotation struct {
	direction Direction
	clicks    uint
}

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	path := filepath.Join(cwd, "input")
	input, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(input), "\n")
	position := uint(50)
	count := 0
	fmt.Println(position)
	for _, line := range lines {
		rotation := parse(line)
		position = rotate(position, rotation)
		if position == 0 {
			count++
		}
		fmt.Println(line, position)
	}
	fmt.Println(count)
}

func parse(line string) Rotation {
	clicks, err := strconv.ParseUint(line[1:], 10, 64)
	if err != nil {
		log.Fatal(err)
	}
	return Rotation{direction: Direction(line[0]), clicks: uint(clicks)}
}

func rotate(position uint, rotation Rotation) uint {
	current := int(position)
	if rotation.direction == Left {
		current -= int(rotation.clicks) % 100
		if current < 0 {
			current += 100
		}
	}
	if rotation.direction == Right {
		current += int(rotation.clicks) % 100
		if current > 0 {
			current %= 100
		}
	}
	return uint(current)
}
