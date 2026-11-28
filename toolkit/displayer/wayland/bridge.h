// Native bridge; all calls are serialized by the Go backend connection lock.
#ifndef GOACT_WAYLAND_BRIDGE_H
#define GOACT_WAYLAND_BRIDGE_H
#include <stdint.h>
#include <stddef.h>
typedef struct native_client native_client;
typedef struct native_surface native_surface;
typedef struct native_output native_output;
typedef struct { int kind, id, x, y, button; uint32_t key; } native_event;
typedef void (*native_logger)(int error, char *message);
void native_set_logger(native_client *c, native_logger logger);
native_client *native_open(void);
const char *native_error(native_client *c);
int native_ready(native_client *c);
int native_step(native_client *c, int timeout);
int native_event_next(native_client *c, native_event *event);
void native_close(native_client *c);
native_output *native_find_output(native_client *c, const char *name);
native_surface *native_create(native_client *c, int id, int width, int height, int bar, int bottom, native_output *output);
native_surface *native_tooltip(native_surface *parent, int id, int width, int height, int x);
native_surface *native_popup(native_surface *parent, int id);
void native_tooltip_position(native_surface *s, int x);
int native_configured(native_surface *s);
int native_width(native_surface *s);
int native_height(native_surface *s);
int native_closed(native_surface *s);
void native_size(native_surface *s, int width, int height);
void native_hide(native_surface *s);
void native_remap(native_surface *s);
void native_destroy(native_surface *s);
int native_input_region(native_surface *s, const int32_t *rects, size_t count);
int native_present(native_surface *s, const unsigned char *pixels, size_t length, int width, int height);
#endif
