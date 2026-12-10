package main

import (
	"math"
	"strings"
	"time"
)

const (
	defaultRadius       = 14
	defaultCameraRadius = 36
	defaultSpeed        = 12
	frameTime           = 4 * time.Millisecond
)

type point struct {
	x, y int32
}

type rect struct {
	left, top, right, bottom int32
}

type relativeOrbit struct {
	previous point
}

func (o *relativeOrbit) step(next point) point {
	delta := point{next.x - o.previous.x, next.y - o.previous.y}
	o.previous = next
	return delta
}

func (r rect) containsOrbit(center point, radius int32) bool {
	margin := radius + 1
	return r.containsPoint(point{center.x - margin, center.y - margin}) &&
		r.containsPoint(point{center.x + margin, center.y + margin})
}

func (r rect) containsPoint(p point) bool {
	return p.x >= r.left && p.x < r.right && p.y >= r.top && p.y < r.bottom
}

func isOsuExecutable(path string) bool {
	filename := path[strings.LastIndexAny(path, "/\\")+1:]
	return strings.EqualFold(filename, "osu!.exe")
}

func orbitOffset(radius, speed int, elapsed time.Duration) point {
	turn := math.Mod(elapsed.Seconds()*float64(speed), 1)
	angle := 2 * math.Pi * turn
	distance := float64(radius) + 0.7*math.Sin(3*angle+0.4) + 0.3*math.Cos(5*angle-0.7)
	return point{
		x: int32(math.Round(distance * math.Cos(angle))),
		y: int32(math.Round(distance * math.Sin(angle))),
	}
}
