TamaGo - bare metal Go - ARM 64-bit support
===========================================

tamago | https://github.com/usbarmory/tamago  

Copyright (c) The TamaGo Authors. All Rights Reserved.  

![TamaGo gopher](https://github.com/usbarmory/tamago/wiki/images/tamago.svg?sanitize=true)

Authors
=======

Andrea Barisani  
andrea@inversepath.com  

Andrej Rosano  
andrej@inversepath.com  

Introduction
============

TamaGo is a framework that enables compilation and execution of unencumbered Go
applications on bare metal processors.

The [arm](https://github.com/usbarmory/tamago/tree/master/arm) package provides
support for ARM 64-bit CPUs.

Documentation
=============

[![Go Reference](https://pkg.go.dev/badge/github.com/usbarmory/tamago.svg)](https://pkg.go.dev/github.com/usbarmory/tamago)

For TamaGo see its [repository](https://github.com/usbarmory/tamago) and
[project wiki](https://github.com/usbarmory/tamago/wiki) for information.

The package API documentation can be found on
[pkg.go.dev](https://pkg.go.dev/github.com/usbarmory/tamago).

Supported hardware
==================

| CPU                     | Related platform packages                                                                          | Core drivers                                                     |
|-------------------------|----------------------------------------------------------------------------------------------------|------------------------------------------------------------------|
| ARM Cortex-A53 (ARMv8A) | [nxp/imx8mpevk](https://github.com/usbarmory/tamago/tree/master/board/nxp/imx8mpevk)               | [GIC](https://github.com/usbarmory/tamago/tree/master/arm64/gic) |
| ARM Cortex-A53 (ARMv8A) | [microchip/lan9696evb](https://github.com/usbarmory/tamago/tree/master/board/microchip/lan9696evb) | [GIC](https://github.com/usbarmory/tamago/tree/master/arm/gic) |
| ARM64 (QEMU)            | [qemu/virt](https://github.com/usbarmory/tamago/tree/master/board/qemu/virt)                       | [GIC](https://github.com/usbarmory/tamago/tree/master/arm64/gic), [pl011](https://github.com/usbarmory/tamago/tree/master/soc/arm/pl011) |

Build tags
==========

The following build tags allow applications to override the package own
definition for the `runtime/goos` overlay:

* `linkramstart`: exclude `ramStart` from `mem.go`
* `linkcpuinit`: exclude `cpuinit` from `init.s`
* `linkhwinit0`: exclude `Init` from `init.go`
* `el1secure`: drop to EL1 Secure state when started as EL3

License
=======

tamago | https://github.com/usbarmory/tamago  
Copyright (c) The TamaGo Authors. All Rights Reserved.

These source files are distributed under the BSD-style license found in the
[LICENSE](https://github.com/usbarmory/tamago/blob/master/LICENSE) file.

The TamaGo logo is adapted from the Go gopher designed by Renee French and
licensed under the Creative Commons 3.0 Attributions license. Go Gopher vector
illustration by Hugo Arganda.
