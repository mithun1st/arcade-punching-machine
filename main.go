package main

import (
	"flag"
	"fmt"
	"time"
)

// Input Range
var _inputRangeA int = 20
var _inputRangeB int = 80

// Delay Range
var _minDelay int = 5
var _maxDelay int = 70

func _calculatePercent(rangeA int, rangeB int, input int, rangeX int, rangeY int) int {
	per := (float64(input) - float64(rangeA)) / (float64(rangeB) - float64(rangeA))
	value := float64(rangeX) + per*float64(rangeY-rangeX)
	return int(value)
}

func _showDelayDisplay(text string, milliSec int) {
	time.Sleep(time.Millisecond * time.Duration(milliSec))
	fmt.Print(text)
}

func main() {
	var input int
	flag.IntVar(&input, "hit", 1, "Enter input value?")
	flag.Parse()

	var i int = 0
	count := _calculatePercent(_inputRangeA, _inputRangeB, input, 0, 999)

	for i < count {
		var countPercent int = _calculatePercent(0, count, i, 0, 100)

		if countPercent < 50 {
			i += 9
		} else if countPercent < 70 {
			i += 7
		} else {
			i++
		}

		var delayTime int
		if countPercent >= 99 {
			delayTime = _maxDelay * 5
		} else if countPercent >= 95 {
			delayTime = _maxDelay * 2
		} else {
			delayTime = _calculatePercent(0, count, i, _minDelay, _maxDelay)
		}

		_showDelayDisplay(fmt.Sprintf("%d ", i), delayTime)
		if i == count {
			_showDelayDisplay("", 2000)
			for range 3 {
				_showDelayDisplay(fmt.Sprintf("(%d) ", i), 200)
			}
		}
	}
	fmt.Println()
}
