package main

import (
	"math"
	"strings"
	"time"
)

const (
	defaultRadius       = 14
	defaultCameraRadius = 36
	defaultOsuRadius    = 22
	defaultSpeed        = 12
	frameTime           = 4 * time.Millisecond
)

type point struct {
	x, y int32
}

type rect struct {
	left, top, right, bottom int32
}

type followingOrbit struct {
	center     point
	beforeMove point
	lastTarget point
	hasTarget  bool
}

func (o *followingOrbit) follow(cursor point, centers rect) {
	// If the cursor is still where it was before our last move, Windows may
	// not have applied that move yet.
	if !o.hasTarget || cursor == o.beforeMove {
		return
	}
	o.center.x = min(max(o.center.x+cursor.x-o.lastTarget.x, centers.left), centers.right-1)
	o.center.y = min(max(o.center.y+cursor.y-o.lastTarget.y, centers.top), centers.bottom-1)
}

func (o *followingOrbit) moved(from, target point) {
	o.beforeMove = from
	o.lastTarget = target
	o.hasTarget = true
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

func (r rect) intersect(other rect) rect {
	return rect{max(r.left, other.left), max(r.top, other.top), min(r.right, other.right), min(r.bottom, other.bottom)}
}

func (r rect) inset(margin int32) rect {
	return rect{r.left + margin, r.top + margin, r.right - margin, r.bottom - margin}
}

func isOsuExecutable(path string) bool {
	filename := strings.ToLower(path[strings.LastIndexAny(path, "/\\")+1:])
	return filename == "osu!.exe" || filename == "osu.exe" || filename == "osu.desktop.exe"
}

// Windows expects values from 0 to 65535 across the whole virtual screen.
func (r rect) absoluteInput(p point) (point, bool) {
	if !r.containsPoint(p) {
		return point{}, false
	}
	scale := func(pixel, origin, end int32) int32 {
		offset := int64(pixel) - int64(origin)
		width := int64(end) - int64(origin)
		return int32((2*offset + 1) * 65536 / (2 * width))
	}
	return point{scale(p.x, r.left, r.right), scale(p.y, r.top, r.bottom)}, true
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
