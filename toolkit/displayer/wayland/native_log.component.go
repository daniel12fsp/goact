//go:build wayland && !x11 && cgo

package wayland

/*
#include "bridge.h"
extern void goWaylandLog(int error, char *message);
static inline void install_native_logger(native_client *c) {
 native_set_logger(c, goWaylandLog);
}
*/
import "C"

import "toolkit/log"

func (c *nativeConnection) installLogger() { C.install_native_logger(c.ptr) }

//export goWaylandLog
func goWaylandLog(isError C.int, message *C.char) {
	if isError != 0 {
		log.Error("wayland: native failure", "detail", C.GoString(message))
		return
	}
	log.Info("wayland: native surface lifecycle", "detail", C.GoString(message))
}
