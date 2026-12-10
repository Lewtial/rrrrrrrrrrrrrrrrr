package main

import (
	"math"
	"testing"
	"time"
)

func TestOrbitMakesOneSmallIrregularTurn(t *testing.T) {
	period := time.Second / defaultSpeed
	minDistance, maxDistance := math.Inf(1), 0.0
	for step := range 360 {
		offset := orbitOffset(defaultRadius, defaultSpeed, period*time.Duration(step)/360)
		distance := math.Hypot(float64(offset.x), float64(offset.y))
		minDistance = math.Min(minDistance, distance)
		maxDistance = math.Max(maxDistance, distance)
	}
	if minDistance < 12.2 || maxDistance > 15.8 || maxDistance-minDistance < 1 {
		t.Fatalf("distancia desde el centro: %.2f–%.2f px", minDistance, maxDistance)
	}

	for _, sample := range []struct {
		at   time.Duration
		want point
	}{
		{0, point{15, 0}},
		{period / 4, point{0, 14}},
		{period / 2, point{-13, 0}},
		{3 * period / 4, point{0, -14}},
		{period, point{15, 0}},
	} {
		if got := orbitOffset(defaultRadius, defaultSpeed, sample.at); got != sample.want {
			t.Errorf("a los %v: %v, se esperaba %v", sample.at, got, sample.want)
		}
	}
}

func TestOrbitFitsOnSecondaryMonitor(t *testing.T) {
	screen := rect{-1920, 0, 0, 1080}
	if !screen.containsOrbit(point{-960, 540}, defaultRadius) {
		t.Fatal("debe admitir una pantalla a la izquierda de la principal")
	}
	if screen.containsOrbit(point{-15, 540}, defaultRadius) {
		t.Fatal("el límite derecho de la pantalla queda fuera del área visible")
	}
	if !screen.containsOrbit(point{-16, 540}, defaultRadius) {
		t.Fatal("la órbita completa debería caber incluyendo la variación")
	}
}

func TestCameraMotionReturnsToTheSameOffsetAfterAFullTurn(t *testing.T) {
	var relative relativeOrbit
	var position point
	start := orbitOffset(defaultCameraRadius, defaultSpeed, 0)
	period := time.Second / defaultSpeed
	for _, elapsed := range []time.Duration{0, 4 * time.Millisecond, 11 * time.Millisecond, period / 2, period} {
		offset := orbitOffset(defaultCameraRadius, defaultSpeed, elapsed)
		delta := relative.step(offset)
		position.x += delta.x
		position.y += delta.y
		if position != offset {
			t.Fatalf("a los %v: posición %v, se esperaba %v", elapsed, position, offset)
		}
	}
	if position != start {
		t.Fatalf("la vuelta terminó en %v y empezó en %v", position, start)
	}
}

func TestOsuModeIdentifiesTheGameExecutable(t *testing.T) {
	for _, sample := range []struct {
		path string
		want bool
	}{
		{`C:\Users\player\AppData\Local\osu!\osu!.exe`, true},
		{`D:\osu!\current\OSU!.EXE`, true},
		{`D:\lazer\osu.Desktop.exe`, true},
		{`D:\juegos\osu.exe`, true},
		{`C:\Users\player\osu!\Update.exe`, false},
		{`C:\Tools\osu!-helper.exe`, false},
		{"", false},
	} {
		if got := isOsuExecutable(sample.path); got != sample.want {
			t.Errorf("isOsuExecutable(%q) = %v, se esperaba %v", sample.path, got, sample.want)
		}
	}
}

func TestAbsoluteInputUsesTheVirtualDesktopOrigin(t *testing.T) {
	screen := rect{-1920, -200, 1920, 1080}
	for _, p := range []point{{-1920, -200}, {-70, -1}, {0, 0}, {1919, 1079}} {
		absolute, ok := screen.absoluteInput(p)
		if !ok {
			t.Fatalf("el punto %v debería caber", p)
		}
		actual := point{
			screen.left + absolute.x*(screen.right-screen.left)/65536,
			screen.top + absolute.y*(screen.bottom-screen.top)/65536,
		}
		if actual != p {
			t.Errorf("el punto %v se convierte en %v con coordenadas %v", p, actual, absolute)
		}
	}
	if _, ok := screen.absoluteInput(point{1920, 0}); ok {
		t.Fatal("el borde excluido no debe generar movimiento")
	}
}

func TestOrbitCenterFollowsMouseMotionWithoutCountingTheOrbit(t *testing.T) {
	o := followingOrbit{center: point{100, 100}}
	centers := rect{0, 0, 200, 200}.inset(defaultOsuRadius + 1)

	o.moved(point{100, 100}, point{122, 100})
	o.follow(point{122, 100}, centers)
	if o.center != (point{100, 100}) {
		t.Fatalf("el movimiento de la órbita desplazó el centro: %v", o.center)
	}
	o.follow(point{130, 95}, centers)
	if o.center != (point{108, 95}) {
		t.Fatalf("el centro no siguió el movimiento del mouse: %v", o.center)
	}

	o.moved(point{130, 95}, point{108, 117})
	o.follow(point{130, 95}, centers)
	if o.center != (point{108, 95}) {
		t.Fatalf("un movimiento pendiente desplazó el centro: %v", o.center)
	}
	o.follow(point{500, 0}, centers)
	if o.center != (point{centers.right - 1, centers.top}) || !(rect{0, 0, 200, 200}).containsOrbit(o.center, defaultOsuRadius) {
		t.Fatalf("el círculo completo debe caber dentro de la ventana: %v", o.center)
	}
}
