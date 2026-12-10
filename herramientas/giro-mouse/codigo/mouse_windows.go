package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	version       = "1.2"
	whMouseLL     = 14
	wmXButtonDown = 0x020b
	wmXButtonUp   = 0x020c
	wmHotkey      = 0x0312
	wmToggle      = 0x8001
	wmFrame       = 0x8002
	injectedMouse = 1
	exitHotkeyID  = 1
	ctrlShift     = 0x0006
	modNoRepeat   = 0x4000
	vkF9          = 0x78
	inputMouse    = 0
	mouseMove     = 0x0001
	queryProcess  = 0x1000
	windowsPath   = 32768
)

type mode int

const (
	desktopMode mode = iota
	cameraMode
	osuMode
)

var packagedMode = "escritorio"

var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	setWindowsHookEx       = user32.NewProc("SetWindowsHookExW")
	unhookWindowsHookEx    = user32.NewProc("UnhookWindowsHookEx")
	callNextHookEx         = user32.NewProc("CallNextHookEx")
	getMessage             = user32.NewProc("GetMessageW")
	peekMessage            = user32.NewProc("PeekMessageW")
	postThreadMessage      = user32.NewProc("PostThreadMessageW")
	setCursorPos           = user32.NewProc("SetCursorPos")
	sendInput              = user32.NewProc("SendInput")
	getForegroundWindow    = user32.NewProc("GetForegroundWindow")
	getWindowProcessID     = user32.NewProc("GetWindowThreadProcessId")
	getClientRect          = user32.NewProc("GetClientRect")
	clientToScreen         = user32.NewProc("ClientToScreen")
	getClipCursor          = user32.NewProc("GetClipCursor")
	monitorFromRect        = user32.NewProc("MonitorFromRect")
	getMonitorInfo         = user32.NewProc("GetMonitorInfoW")
	registerHotKey         = user32.NewProc("RegisterHotKey")
	unregisterHotKey       = user32.NewProc("UnregisterHotKey")
	setDPIAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	setProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	getModuleHandle        = kernel32.NewProc("GetModuleHandleW")
	getCurrentThreadID     = kernel32.NewProc("GetCurrentThreadId")
	setConsoleOutputCP     = kernel32.NewProc("SetConsoleOutputCP")
	createMutex            = kernel32.NewProc("CreateMutexW")
	openProcess            = kernel32.NewProc("OpenProcess")
	queryProcessImage      = kernel32.NewProc("QueryFullProcessImageNameW")
	closeHandle            = kernel32.NewProc("CloseHandle")
)

type mouseHookInfo struct {
	position point
	data     uint32
	flags    uint32
	time     uint32
	extra    uintptr
}

type message struct {
	window  uintptr
	id      uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	point   point
	private uint32
}

type monitorInfo struct {
	size   uint32
	screen rect
	work   rect
	flags  uint32
}

type mouseInput struct {
	x, y  int32
	data  uint32
	flags uint32
	time  uint32
	extra uintptr
}

type input struct {
	kind  uint32
	mouse mouseInput
}

type orbit struct {
	center     point
	start      time.Time
	done       chan struct{}
	queued     atomic.Bool
	foreground uintptr
	camera     bool
	relative   relativeOrbit
}

func main() {
	setConsoleOutputCP.Call(65001)
	button := flag.Int("boton", 4, "botón lateral, 4 o 5")
	camera := flag.Bool("camara", false, "usar movimiento relativo para controlar la vista en un juego")
	osu := flag.Bool("osu", false, "mover el cursor solo dentro de la ventana de osu!")
	radius := flag.Int("radio", 0, "radio de 2 a 500 (por defecto, 14 en escritorio y 36 en cámara)")
	speed := flag.Int("vueltas", defaultSpeed, "vueltas por segundo, de 1 a 25")
	flag.Parse()

	selectedMode := desktopMode
	switch {
	case *camera:
		selectedMode = cameraMode
	case *osu || packagedMode == "osu":
		selectedMode = osuMode
	}

	if *radius == 0 {
		*radius = defaultRadius
		if *camera {
			*radius = defaultCameraRadius
		}
	}
	if (*button != 4 && *button != 5) || *radius < 2 || *radius > 500 ||
		*speed < 1 || *speed > 25 || flag.NArg() != 0 || (*camera && *osu) {
		fmt.Println("Usa un modo, botón, radio y velocidad válidos.")
		flag.PrintDefaults()
		os.Exit(2)
	}

	if err := run(*button, *radius, *speed, selectedMode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Println("Presiona Enter para cerrar.")
		fmt.Scanln()
		os.Exit(1)
	}
}

func run(button, radius, speed int, selectedMode mode) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if setDPIAwarenessContext.Find() == nil {
		enabled, _, _ := setDPIAwarenessContext.Call(^uintptr(3))
		if enabled == 0 {
			setProcessDPIAware.Call()
		}
	} else {
		setProcessDPIAware.Call()
	}

	name, _ := syscall.UTF16PtrFromString("Local\\GiroMouse")
	mutex, _, err := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if mutex == 0 {
		return fmt.Errorf("No se pudo iniciar el programa: %w", err)
	}
	defer closeHandle.Call(mutex)
	if err == syscall.ERROR_ALREADY_EXISTS {
		return errors.New("Ya hay una ventana de Giro Mouse abierta. Ciérrala para cambiar de botón.")
	}

	thread, _, _ := getCurrentThreadID.Call()
	var msg message
	peekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)

	var buttonDown bool
	callback := syscall.NewCallback(func(code int32, action uintptr, event *mouseHookInfo) uintptr {
		if code == 0 && (action == wmXButtonDown || action == wmXButtonUp) &&
			event.flags&injectedMouse == 0 && int(event.data>>16) == button-3 {
			if buttonDown {
				buttonDown = action == wmXButtonDown
				return 1
			}
			if action == wmXButtonDown && (selectedMode != osuMode || osuUnderPointer(event.position)) {
				posted, _, _ := postThreadMessage.Call(thread, wmToggle, uintptr(event.position.x), uintptr(event.position.y))
				if posted != 0 {
					buttonDown = true
					return 1
				}
			}
		}
		next, _, _ := callNextHookEx.Call(0, uintptr(code), action, uintptr(unsafe.Pointer(event)))
		return next
	})
	module, _, _ := getModuleHandle.Call(0)
	hook, _, err := setWindowsHookEx.Call(whMouseLL, callback, module, 0)
	if hook == 0 {
		return fmt.Errorf("No se pudo leer el botón lateral: %w", err)
	}
	defer unhookWindowsHookEx.Call(hook)

	registered, _, _ := registerHotKey.Call(0, exitHotkeyID, ctrlShift|modNoRepeat, vkF9)
	if registered != 0 {
		defer unregisterHotKey.Call(0, exitHotkeyID)
	}
	fmt.Printf("Giro Mouse v%s — Mouse%d para iniciar o parar\n", version, button)
	switch selectedMode {
	case cameraMode:
		fmt.Printf("Modo cámara · Radio de %d unidades de movimiento · %d vueltas por segundo\n", radius, speed)
		fmt.Println("Entra al juego, apunta al centro del giro y pulsa el botón lateral.")
	case osuMode:
		fmt.Printf("Modo osu! · Radio de %d px · %d vueltas por segundo\n", radius, speed)
		fmt.Println("Coloca el cursor dentro de osu! y pulsa el botón lateral para girar sin pausa.")
	default:
		fmt.Printf("Modo escritorio · Radio de %d px · %d vueltas por segundo\n", radius, speed)
		fmt.Println("Coloca el cursor donde quieres que quede el centro y pulsa el botón lateral.")
	}
	if registered != 0 {
		fmt.Println("Para salir, cierra esta ventana o usa Ctrl+Mayús+F9.")
	} else {
		fmt.Println("Para salir, cierra esta ventana.")
	}

	var active *orbit
	var sequence uintptr
	defer func() {
		if active != nil {
			active.stop()
		}
	}()

	for {
		result, _, lastErr := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) == -1 {
			return fmt.Errorf("Falló la lectura de eventos de Windows: %w", lastErr)
		}
		if result == 0 || (msg.id == wmHotkey && msg.wParam == exitHotkeyID) {
			return nil
		}

		switch msg.id {
		case wmToggle:
			if active != nil {
				active.stop()
				active = nil
				fmt.Println("Giro detenido.")
				continue
			}
			center := point{int32(msg.wParam), int32(msg.lParam)}
			var foreground uintptr
			switch selectedMode {
			case cameraMode:
				foreground, _, _ = getForegroundWindow.Call()
				if foreground == 0 {
					fmt.Println("Enfoca la ventana del juego y vuelve a pulsar el botón lateral.")
					continue
				}
			case osuMode:
				foreground, _, _ = getForegroundWindow.Call()
				if !isOsuWindow(foreground) {
					continue
				}
				if !clientBounds(foreground).containsOrbit(center, int32(radius)) || !canMove(center, int32(radius)) {
					fmt.Printf("Coloca el centro al menos a %d px de los bordes y vuelve a pulsar.\n", radius+1)
					continue
				}
			default:
				if !canMove(center, int32(radius)) {
					fmt.Printf("Mueve el cursor al menos %d px del borde del área disponible e inténtalo otra vez.\n", radius+1)
					continue
				}
			}
			sequence++
			active = &orbit{
				center: center, start: time.Now(), done: make(chan struct{}),
				foreground: foreground, camera: selectedMode == cameraMode,
			}
			go active.scheduleFrames(thread, sequence)
			if selectedMode == cameraMode {
				fmt.Println("Giro de cámara activado.")
			} else {
				fmt.Printf("Girando alrededor de (%d, %d).\n", center.x, center.y)
			}
		case wmFrame:
			if active == nil || msg.wParam != sequence {
				continue
			}
			active.queued.Store(false)
			offset := orbitOffset(radius, speed, time.Since(active.start))
			if active.foreground != 0 {
				foreground, _, _ := getForegroundWindow.Call()
				if foreground != active.foreground {
					active.stop()
					active = nil
					fmt.Println("Giro detenido al cambiar de ventana.")
					continue
				}
			}
			if selectedMode == osuMode && !clientBounds(active.foreground).containsOrbit(active.center, int32(radius)) {
				active.stop()
				active = nil
				fmt.Println("Giro detenido al cambiar el área de osu!.")
				continue
			}
			if !active.move(offset) {
				active.stop()
				active = nil
				fmt.Println("Windows interrumpió el movimiento del cursor. Pulsa el botón lateral para reintentar.")
			}
		}
	}
}

func (o *orbit) stop() {
	close(o.done)
	if o.foreground == 0 {
		move(o.center)
	}
}

func (o *orbit) move(offset point) bool {
	if !o.camera {
		return move(point{o.center.x + offset.x, o.center.y + offset.y})
	}
	delta := o.relative.step(offset)
	if delta == (point{}) {
		return true
	}
	event := input{kind: inputMouse, mouse: mouseInput{x: delta.x, y: delta.y, flags: mouseMove}}
	count, _, _ := sendInput.Call(1, uintptr(unsafe.Pointer(&event)), unsafe.Sizeof(event))
	return count == 1
}

func osuUnderPointer(position point) bool {
	window, _, _ := getForegroundWindow.Call()
	return isOsuWindow(window) && clientBounds(window).containsPoint(position)
}

func isOsuWindow(window uintptr) bool {
	if window == 0 {
		return false
	}
	var pid uint32
	getWindowProcessID.Call(window, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	process, _, _ := openProcess.Call(queryProcess, 0, uintptr(pid))
	if process == 0 {
		return false
	}
	defer closeHandle.Call(process)

	path := make([]uint16, windowsPath)
	size := uint32(len(path))
	ok, _, _ := queryProcessImage.Call(process, 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&size)))
	return ok != 0 && isOsuExecutable(syscall.UTF16ToString(path[:size]))
}

func clientBounds(window uintptr) rect {
	var bounds rect
	ok, _, _ := getClientRect.Call(window, uintptr(unsafe.Pointer(&bounds)))
	if ok == 0 {
		return rect{}
	}
	topLeft := point{bounds.left, bounds.top}
	bottomRight := point{bounds.right, bounds.bottom}
	first, _, _ := clientToScreen.Call(window, uintptr(unsafe.Pointer(&topLeft)))
	last, _, _ := clientToScreen.Call(window, uintptr(unsafe.Pointer(&bottomRight)))
	if first == 0 || last == 0 {
		return rect{}
	}
	return rect{topLeft.x, topLeft.y, bottomRight.x, bottomRight.y}
}

func (o *orbit) scheduleFrames(thread, sequence uintptr) {
	ticker := time.NewTicker(frameTime)
	defer ticker.Stop()
	for {
		select {
		case <-o.done:
			return
		case <-ticker.C:
			if o.queued.CompareAndSwap(false, true) {
				ok, _, _ := postThreadMessage.Call(thread, wmFrame, sequence, 0)
				if ok == 0 {
					o.queued.Store(false)
				}
			}
		}
	}
}

func canMove(center point, radius int32) bool {
	area := rect{center.x, center.y, center.x + 1, center.y + 1}
	monitor, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&area)), 0)
	if monitor == 0 {
		return false
	}
	info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 || !info.screen.containsOrbit(center, radius) {
		return false
	}
	var clip rect
	ok, _, _ = getClipCursor.Call(uintptr(unsafe.Pointer(&clip)))
	return ok != 0 && clip.containsOrbit(center, radius)
}

func move(position point) bool {
	ok, _, _ := setCursorPos.Call(uintptr(position.x), uintptr(position.y))
	return ok != 0
}
