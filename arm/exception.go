// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm

import (
	"runtime"
	"runtime/goos"
	"unsafe"

	"github.com/usbarmory/tamago/internal/exception"
	"github.com/usbarmory/tamago/internal/reg"
)

// ARM exception vector offsets
// (Table 11-1, ARM® Cortex™ -A Series Programmer’s Guide).
const (
	RESET          = 0x00
	UNDEFINED      = 0x04
	SUPERVISOR     = 0x08
	PREFETCH_ABORT = 0x0c
	DATA_ABORT     = 0x10
	IRQ            = 0x18
	FIQ            = 0x1c
)

// linknamed by application as needed
var vecTableStart uint32

// excStack is the exception stack address set by initVectorTable,
// read by exception_v5.s which cannot use the ARMv6+ banked SP MRS.
var excStack uint32

const (
	vecTableJump   = 0xe59ff018 // ldr pc, [pc, #24]
	excStackOffset = 0x8000     // 32 kB
	excStackSize   = 0x4000     // 16 kB
)

// defined in exception.s or exception_v5.s (see build constraints)
func read_spsr() uint32
func set_exc_stack(addr uint32)
func set_vbar(addr uint32)
func set_mvbar(addr uint32)
func resetHandler()
func undefinedHandler()
func supervisorHandler()
func prefetchAbortHandler()
func dataAbortHandler()
func irqHandler()
func fiqHandler()
func nullHandler()

var (
	offset     int
	eip        uintptr
	isThrowing bool

	// interrupted goroutine
	excG uint32
	// resume the interrupted goroutine in exceptionPanic
	inject bool
	// link register for exceptionPanic, unchanged if zero
	injectLR uintptr
)

const (
	// Program Status Register
	psrThumb    = 1 << 5
	psrModeMask = 0x1f

	// str lr, [sp, #-n]!
	pushLR     = 0xe52de000
	pushLRMask = 0xfffff000

	// number of instructions searched for pushLR
	prologueLen = 8
)

// linkSaved returns whether the function executing pc already saved its link
// register on the stack.
func linkSaved(pc uintptr) bool {
	fn := runtime.FuncForPC(pc)

	if fn == nil {
		return false
	}

	for p := fn.Entry(); p < pc && p < fn.Entry()+4*prologueLen; p += 4 {
		if reg.Read(uint32(p))&pushLRMask == pushLR {
			return true
		}
	}

	return false
}

// ExceptionHandler represents an exception vector entry point, reached through
// a jump table entry which loads its address in the program counter (see
// [CPU.SetVectorTable]), with the stack pointer of all exception modes set to
// a single shared exception stack.
//
// The handler must be an assembly function marked NOSPLIT|NOFRAME, as it is
// invoked directly at exception entry. Fatal exceptions can be handled in Go
// by overriding [SystemExceptionHandler].
type ExceptionHandler func()

func vector(fn ExceptionHandler) uint32 {
	return **((**uint32)(unsafe.Pointer(&fn)))
}

type VectorTable struct {
	Reset         ExceptionHandler
	Undefined     ExceptionHandler
	Supervisor    ExceptionHandler
	PrefetchAbort ExceptionHandler
	DataAbort     ExceptionHandler
	IRQ           ExceptionHandler
	FIQ           ExceptionHandler
}

// DefaultExceptionHandler handles an exception by panicking on the
// interrupted goroutine with an [ExceptionError], which can be recovered.
//
// Exceptions taken outside of a goroutine are printed before halting.
func DefaultExceptionHandler() {
	if isThrowing {
		goos.Exit(1)
	}

	if spsr := read_spsr(); spsr&psrModeMask == SYS_MODE && spsr&psrThumb == 0 && excG != 0 {
		// without a frame of its own (e.g. leaf function) the
		// traceback starts at the caller of the faulting function
		injectLR = 0

		if linkSaved(eip) {
			injectLR = eip
		}

		inject = true
		return
	}

	isThrowing = true

	print("exception: vector ", offset, " mode ", int(read_cpsr()&psrModeMask), "\n")
	exception.Print(eip)
	goos.Exit(1)
}

// exceptionPanic runs on the interrupted goroutine, see resumeException.
//
//go:noinline
func exceptionPanic() {
	panic(ExceptionError{Vector: offset, PC: eip})
}

// ExceptionError is the [runtime.Error] raised by [DefaultExceptionHandler].
type ExceptionError struct {
	// Vector is the exception vector offset
	Vector int
	// PC is the address of the faulting instruction
	PC uintptr
}

// Error implements the error interface.
func (e ExceptionError) Error() string {
	return "unhandled exception: " + VectorName(e.Vector)
}

// RuntimeError implements [runtime.Error].
func (ExceptionError) RuntimeError() {}

// SystemExceptionHandler allows to override the default exception handler
// executed at any exception by the table returned by SystemVectorTable(),
// which is used by default when initializing the CPU instance (e.g.
// CPU.Init()).
//
// The handler executes on the stack and goroutine (g) of the interrupted code,
// with interrupts masked, and must not return. It should avoid allocations,
// locks or any runtime state which might be inconsistent at exception time.
var SystemExceptionHandler = DefaultExceptionHandler

// SystemVectorTable returns a vector table that, for all exceptions, switches
// to system mode and calls the SystemExceptionHandler on the Go runtime stack
// within goroutine g0.
func SystemVectorTable() VectorTable {
	return VectorTable{
		Reset:         resetHandler,
		Undefined:     undefinedHandler,
		Supervisor:    supervisorHandler,
		PrefetchAbort: prefetchAbortHandler,
		DataAbort:     dataAbortHandler,
		IRQ:           irqHandler,
		FIQ:           fiqHandler,
	}
}

// VectorName returns the exception vector offset name.
func VectorName(off int) string {
	switch off {
	case RESET:
		return "RESET"
	case UNDEFINED:
		return "UNDEFINED"
	case SUPERVISOR:
		return "SUPERVISOR"
	case PREFETCH_ABORT:
		return "PREFETCH_ABORT"
	case DATA_ABORT:
		return "DATA_ABORT"
	case IRQ:
		return "IRQ"
	case FIQ:
		return "FIQ"
	}

	return "Unknown"
}

// SetVectorTable updates the CPU exception handling vector table with the
// addresses of the functions defined in the passed structure.
func (cpu *ARM) SetVectorTable(t VectorTable) {
	vecTable := cpu.vbar + 8*4

	// set handler pointers
	// Table 11-1 ARM® Cortex™ -A Series Programmer’s Guide

	reg.Write(vecTable+RESET, vector(t.Reset))
	reg.Write(vecTable+UNDEFINED, vector(t.Undefined))
	reg.Write(vecTable+SUPERVISOR, vector(t.Supervisor))
	reg.Write(vecTable+PREFETCH_ABORT, vector(t.PrefetchAbort))
	reg.Write(vecTable+DATA_ABORT, vector(t.DataAbort))
	reg.Write(vecTable+IRQ, vector(t.IRQ))
	reg.Write(vecTable+FIQ, vector(t.FIQ))
}

//go:nosplit
func (cpu *ARM) initVectorTable() {
	// 32-bytes alignment is required
	cpu.vbar = uint32(goos.RamStart)

	// the application is allowed to override the reserved area
	if vecTableStart != 0 {
		cpu.vbar = vecTableStart
	}

	// initialize jump table
	// Table 11-1 ARM® Cortex™ -A Series Programmer’s Guide
	for i := range uint32(8) {
		reg.Write(cpu.vbar+4*i, vecTableJump)
	}

	// set exception handlers
	cpu.SetVectorTable(SystemVectorTable())

	// Do not set VBAR on cores with fixed exception vectors (e.g. ARMv5)
	// which have no VBAR/MVBAR registers.
	if cpu.vbar != 0 {
		set_vbar(cpu.vbar)

		if cpu.Secure() {
			// set monitor vector base address register
			set_mvbar(cpu.vbar)
		}
	}

	// Set the stack pointer for exception modes to provide a stack when
	// summoned by exception vectors.
	excStack = cpu.vbar + excStackOffset + excStackSize
	set_exc_stack(excStack)
}
