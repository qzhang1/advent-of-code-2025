package one

import (
	"advent-of-code-2025/days"
	"bufio"
	"strconv"
	"strings"
)

type SecretEntrance struct {
	dial Dial
}

type Dial struct {
	numbers         []int
	currentPosition int
}

func (d *Dial) TurnRight(steps int) {
	d.currentPosition = (d.currentPosition + steps) % len(d.numbers)
}

func (d *Dial) TurnLeft(steps int) {
	steps = steps % len(d.numbers)
	d.currentPosition = (d.currentPosition - steps + len(d.numbers)) % len(d.numbers)
}

func (d *Dial) GetDialValue() int {
	return d.numbers[d.currentPosition]
}

func NewSecretEntrance(totalDialNum int, startingPosition int) *SecretEntrance {
	nums := make([]int, totalDialNum)
	for i := 0; i < totalDialNum; i++ {
		nums[i] = i
	}
	return &SecretEntrance{
		dial: Dial{numbers: nums, currentPosition: startingPosition},
	}
}

func (se *SecretEntrance) Solve(input string) string {
	fscanner := bufio.NewScanner(strings.NewReader(input))
	zeroCount := 0
	for fscanner.Scan() {
		instruction := fscanner.Text()
		steps, err := strconv.Atoi(instruction[1:])
		if err != nil {
			panic(err)
		}
		if strings.HasPrefix(instruction, "L") {
			se.dial.TurnLeft(steps)
		} else {
			se.dial.TurnRight(steps)
		}

		if se.dial.GetDialValue() == 0 {
			zeroCount++
		}
	}

	return strconv.Itoa(zeroCount)
}

func Register() {
	days.Register(1, func() days.ProblemSolver {
		return NewSecretEntrance(100, 50)
	})
}
