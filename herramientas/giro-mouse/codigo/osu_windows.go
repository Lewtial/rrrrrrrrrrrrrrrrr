package main

import (
	"fmt"
	"time"
	"unsafe"
)

const (
	vkMouse4        = 0x05
	vkMouse5        = 0x06
	vkShift         = 0x10
	vkCtrl          = 0x11
	mouseAbsolute   = 0x8000
	mouseVirtual    = 0x4000
	smXVirtual      = 76
	smYVirtual      = 77
	smWidthVirtual  = 78
	smHeightVirtual = 79
)

var (
	getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	getCursorPos     = user32.NewProc("GetCursorPos")
	getSystemMetrics = user32.NewProc("GetSystemMetrics")
)

type osuOrbit struct {
	followingOrbit
	limits   rect
	screen   rect
	start    time.Time
	verified bool
}

func runOsu(button, radius, speed int) {
	fmt.Printf("l4d2center v%s — Modo osu! · Mouse%d\n", version, button)
	fmt.Printf("Radio de %d px · %d vueltas por segundo\n", radius, speed)
	fmt.Println("Mientras gira, mueve el mouse para desplazar el centro.")
	fmt.Println("Esperando a que osu! esté en primer plano.")
	fmt.Println("Para salir, cierra esta ventana o usa Ctrl+Mayús+F9.")

	ticker := time.NewTicker(frameTime)
	defer ticker.Stop()

	var window uintptr
	var focused bool
	var active *osuOrbit
	previous := sideButtons()
	for now := range ticker.C {
		if keyDown(vkF9) && keyDown(vkCtrl) && keyDown(vkShift) {
			return
		}
		buttons := sideButtons()
		pressed := buttons &^ previous
		previous = buttons

		foreground, _, _ := getForegroundWindow.Call()
		if foreground != window {
			window = foreground
			focused = isOsuWindow(window)
			if active != nil {
				active = nil
				fmt.Println("Giro detenido al cambiar de ventana.")
			}
			if focused {
				fmt.Printf("osu! detectado. Pulsa Mouse%d dentro del juego.\n", button)
			}
		}
		if !focused {
			continue
		}

		chosen := uint8(1 << (button - 4))
		if pressed&chosen != 0 {
			fmt.Printf("Mouse%d detectado.\n", button)
			if active != nil {
				active = nil
				fmt.Println("Giro detenido.")
				continue
			}
			origin, ok := cursorPos()
			if !ok {
				fmt.Println("No se pudo leer la posición del cursor. Vuelve a pulsar el botón lateral.")
				continue
			}
			limits := cursorBounds(origin)
			if !limits.intersect(clientBounds(window)).containsOrbit(origin, int32(radius)) {
				fmt.Printf("Coloca el cursor dentro de osu!, al menos a %d px del borde.\n", radius+1)
				continue
			}
			active = &osuOrbit{
				followingOrbit: followingOrbit{center: origin},
				limits:         limits, screen: virtualScreen(), start: now,
			}
			fmt.Printf("Giro activado alrededor de (%d, %d).\n", origin.x, origin.y)
		} else if pressed != 0 {
			otherButton := 4 + 5 - button
			fmt.Printf("Se detectó Mouse%d. Abre «osu - Mouse%d.cmd» para usar ese botón.\n", otherButton, otherButton)
		}
		if active == nil {
			continue
		}
		centers := active.limits.intersect(clientBounds(window)).inset(int32(radius) + 1)
		if !centers.containsPoint(active.center) {
			active = nil
			fmt.Println("Giro detenido al cambiar el área de osu!.")
			continue
		}
		if !active.move(radius, speed, now, centers) {
			active = nil
			fmt.Println("Windows rechazó el movimiento. El giro se detuvo.")
		}
	}
}

func sideButtons() uint8 {
	var buttons uint8
	if keyDown(vkMouse4) {
		buttons |= 1
	}
	if keyDown(vkMouse5) {
		buttons |= 2
	}
	return buttons
}

func keyDown(key uintptr) bool {
	state, _, _ := getAsyncKeyState.Call(key)
	return state&0x8000 != 0
}

func cursorPos() (point, bool) {
	var position point
	ok, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&position)))
	return position, ok != 0
}

func virtualScreen() rect {
	x, _, _ := getSystemMetrics.Call(smXVirtual)
	y, _, _ := getSystemMetrics.Call(smYVirtual)
	width, _, _ := getSystemMetrics.Call(smWidthVirtual)
	height, _, _ := getSystemMetrics.Call(smHeightVirtual)
	return rect{int32(x), int32(y), int32(x) + int32(width), int32(y) + int32(height)}
}

func (o *osuOrbit) move(radius, speed int, now time.Time, centers rect) bool {
	cursor, ok := cursorPos()
	if !ok {
		return false
	}
	elapsed := now.Sub(o.start)
	if !o.verified && elapsed >= 200*time.Millisecond {
		if cursor != o.center {
			fmt.Println("Windows registró movimiento del cursor.")
		} else {
			fmt.Println("Windows todavía muestra el cursor en el centro del giro.")
		}
		o.verified = true
	}
	o.follow(cursor, centers)
	offset := orbitOffset(radius, speed, elapsed)
	position := point{o.center.x + offset.x, o.center.y + offset.y}
	absolute, ok := o.screen.absoluteInput(position)
	if !ok || !sendMouse(mouseInput{x: absolute.x, y: absolute.y, flags: mouseMove | mouseAbsolute | mouseVirtual}) {
		if !move(position) {
			return false
		}
	}
	o.moved(cursor, position)
	return true
}
