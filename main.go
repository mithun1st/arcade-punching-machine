package main

import (
	"fmt"
	"time"
)

// Input Value
var _input = 30

// Input Range
var _inputRangeA int = 20
var _inputRangeB int = 80

// Delay Range
var _minDelay int = 10
var _maxDelay int = 500

func _percent(rangeA int, rangeB int, input int, rangeX int, rangeY int) int {
	per := (float64(input) - float64(rangeA)) / (float64(rangeB) - float64(rangeA))
	value := float64(rangeX) + per*float64(rangeY-rangeX)
	return int(value)
}

func _counterDisplay(count int) {
	for i := range count {
		delayTime := _percent(0, count, i, _minDelay, _maxDelay)
		time.Sleep(time.Millisecond * time.Duration(delayTime))
		fmt.Println(i)
	}
}

func main() {
	counter := _percent(_inputRangeA, _inputRangeB, _input, 0, 999)
	_counterDisplay(counter)
}
