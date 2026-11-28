//go:build wayland && !x11 && cgo

#define _GNU_SOURCE
#include "bridge.h"
#include "layer-shell.h"
#include <wayland-client.h>
#include <xkbcommon/xkbcommon.h>
#include <sys/mman.h>
#include <unistd.h>
#include <poll.h>
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <limits.h>

struct buffer { struct buffer *next; native_client *client; native_surface *surface; struct wl_buffer *proxy; void *data; size_t size; };
struct queued_event { native_event value; struct queued_event *next; };
struct native_output { struct native_output *next; struct wl_output *proxy; uint32_t global; char *name; };
struct native_surface { native_client *client; native_output *output; struct wl_surface *wl; struct zwlr_layer_surface_v1 *layer; int id, width, height, requested_width, requested_height, configured, closed, bar, bottom, buffers, tooltip, offset_x, offset_y; };
struct native_client {
 struct wl_display *display; struct wl_registry *registry; struct wl_compositor *compositor;
 struct wl_shm *shm; struct zwlr_layer_shell_v1 *shell; struct wl_seat *seat;
 struct wl_pointer *pointer; struct wl_keyboard *keyboard; struct wl_callback *sync;
 struct xkb_context *xkb; struct xkb_keymap *keymap; struct xkb_state *state;
 native_surface *pointer_surface, *key_surface;
 struct buffer *buffers; struct queued_event *head, *tail;
 native_output *outputs;
 int ready, sync_phase, x, y, rate, delay; uint32_t repeat_key; int64_t repeat_at; double axis[2];
 native_logger logger;
 char error[512];
};
static int64_t now_ms(void) { struct timespec t; clock_gettime(CLOCK_MONOTONIC, &t); return (int64_t)t.tv_sec*1000+t.tv_nsec/1000000; }
void native_set_logger(native_client *c, native_logger logger) { if(c)c->logger=logger; }
static void trace_surface(native_surface *s, const char *operation, uint32_t serial) {
 if(!s->client->logger)return;
 char message[512];
 snprintf(message,sizeof(message),"%s: surface_id=%d wl_surface=%u layer_surface=%u serial=%u configured=%d closed=%d bar=%d tooltip=%d size=%dx%d requested=%dx%d offset=%d,%d buffers=%d",operation,s->id,wl_proxy_get_id((struct wl_proxy*)s->wl),s->layer?wl_proxy_get_id((struct wl_proxy*)s->layer):0,serial,s->configured,s->closed,s->bar,s->tooltip,s->width,s->height,s->requested_width,s->requested_height,s->offset_x,s->offset_y,s->buffers);
 s->client->logger(0,message);
}
static void fail(native_client *c, const char *message) {
 int saved_errno=errno;
 if(c->error[0])return;
 if(c->display && wl_display_get_error(c->display)==EPROTO){
  const struct wl_interface *interface=NULL;uint32_t id=0;
  uint32_t code=wl_display_get_protocol_error(c->display,&interface,&id);
  snprintf(c->error,sizeof(c->error),"%s: %s (interface=%s object_id=%u protocol_code=%u)",message,strerror(saved_errno),interface?interface->name:"unknown",id,code);
 }else snprintf(c->error,sizeof(c->error),"%s: %s",message,strerror(saved_errno));
 if(c->logger)c->logger(1,c->error);
}
static void emit(native_client *c, int kind, native_surface *s, int button, uint32_t key) {
 if (!s || s->closed) return;
 struct queued_event *e=calloc(1,sizeof(*e)); if (!e) { fail(c,"allocate event"); return; }
 e->value=(native_event){kind,s->id,c->x,c->y,button,key};
 if(c->tail) c->tail->next=e; else c->head=e; c->tail=e;
}
static uint32_t symbol(native_client *c, uint32_t key) {
 if(!c->state) return 0;
 uint32_t sym=xkb_state_key_get_one_sym(c->state,key+8);
 int shift=xkb_state_mod_name_is_active(c->state,XKB_MOD_NAME_SHIFT,XKB_STATE_MODS_EFFECTIVE)>0;
 int ctrl=xkb_state_mod_name_is_active(c->state,XKB_MOD_NAME_CTRL,XKB_STATE_MODS_EFFECTIVE)>0;
 if(ctrl) { uint32_t ch=xkb_state_key_get_utf32(c->state,key+8); if(ch>=1 && ch<=26) return ch; if(sym>='a'&&sym<='z') return sym-'a'+1; if(sym>='A'&&sym<='Z') return sym-'A'+1; }
 if(shift && sym==XKB_KEY_Left) return 0x11000001;
 if(shift && sym==XKB_KEY_Right) return 0x11000002;
 return sym;
}
static void keymap(void *data, struct wl_keyboard *k, uint32_t format, int fd, uint32_t size) {
 (void)k; native_client *c=data;
 if(format!=WL_KEYBOARD_KEYMAP_FORMAT_XKB_V1 || !size) { close(fd); errno=EINVAL; fail(c,"unsupported keymap"); return; }
 char *map=mmap(NULL,size,PROT_READ,MAP_PRIVATE,fd,0); close(fd);
 if(map==MAP_FAILED) { fail(c,"map keymap"); return; }
 struct xkb_keymap *km=NULL;
 if(map[size-1]=='\0') km=xkb_keymap_new_from_string(c->xkb,map,XKB_KEYMAP_FORMAT_TEXT_V1,XKB_KEYMAP_COMPILE_NO_FLAGS);
 munmap(map,size);
 struct xkb_state *st=km?xkb_state_new(km):NULL;
 if(!st) { if(km)xkb_keymap_unref(km); errno=EINVAL; fail(c,"compile keymap"); return; }
 if(c->state)xkb_state_unref(c->state);
  if(c->keymap)xkb_keymap_unref(c->keymap);
 c->keymap=km; c->state=st; c->repeat_at=0;
}
static void key_enter(void *data, struct wl_keyboard *k, uint32_t serial, struct wl_surface *s, struct wl_array *keys) { (void)k;(void)serial;(void)keys; native_client *c=data; c->key_surface=wl_surface_get_user_data(s); c->repeat_at=0; }
static void key_leave(void *data, struct wl_keyboard *k, uint32_t serial, struct wl_surface *s) { (void)k;(void)serial;(void)s; native_client *c=data; c->key_surface=NULL;c->repeat_at=0; }
static void key(void *data, struct wl_keyboard *k, uint32_t serial, uint32_t time, uint32_t code, uint32_t state) {
 (void)k;(void)serial;(void)time; native_client *c=data;
 if(state==WL_KEYBOARD_KEY_STATE_PRESSED) {
 uint32_t sym=symbol(c,code); if(sym)emit(c,3,c->key_surface,0,sym);
 c->repeat_at=0;
 if(c->keymap && c->rate>0 && xkb_keymap_key_repeats(c->keymap,code+8)) { c->repeat_key=code; c->repeat_at=now_ms()+c->delay; }
 } else if(code==c->repeat_key)c->repeat_at=0;
}
static void modifiers(void *data, struct wl_keyboard *k, uint32_t serial, uint32_t depressed,uint32_t latched,uint32_t locked,uint32_t group) { (void)k;(void)serial; native_client *c=data; if(c->state)xkb_state_update_mask(c->state,depressed,latched,locked,0,0,group); }
static void repeat(void *data, struct wl_keyboard *k, int32_t rate, int32_t delay) { (void)k; native_client *c=data;c->rate=rate>1000?1000:rate;c->delay=delay<0?0:delay;if(rate<=0)c->repeat_at=0; }
static const struct wl_keyboard_listener keyboard_listener={keymap,key_enter,key_leave,key,modifiers,repeat};
static void pointer_enter(void *data,struct wl_pointer *p,uint32_t serial,struct wl_surface *s,wl_fixed_t x,wl_fixed_t y) { (void)p;(void)serial;native_client*c=data;c->pointer_surface=wl_surface_get_user_data(s);c->axis[0]=c->axis[1]=0;c->x=wl_fixed_to_int(x);c->y=wl_fixed_to_int(y);emit(c,1,c->pointer_surface,0,0); }
static void pointer_leave(void *data,struct wl_pointer *p,uint32_t serial,struct wl_surface *s) { (void)p;(void)serial;(void)s;native_client*c=data; c->x=-1;c->y=-1;emit(c,1,c->pointer_surface,0,0);c->pointer_surface=NULL; }
static void motion(void *data,struct wl_pointer *p,uint32_t time,wl_fixed_t x,wl_fixed_t y) { (void)p;(void)time;native_client*c=data;c->x=wl_fixed_to_int(x);c->y=wl_fixed_to_int(y);emit(c,1,c->pointer_surface,0,0); }
static void button(void *data,struct wl_pointer *p,uint32_t serial,uint32_t time,uint32_t code,uint32_t state) { (void)p;(void)serial;(void)time;native_client*c=data;if(state!=WL_POINTER_BUTTON_STATE_PRESSED)return;int b=code==0x110?1:code==0x112?2:code==0x111?3:0;if(b)emit(c,2,c->pointer_surface,b,0); }
static void axis(void *data,struct wl_pointer *p,uint32_t time,uint32_t axis,wl_fixed_t value) { (void)p;(void)time;native_client*c=data;if(axis>1)return;c->axis[axis]+=wl_fixed_to_double(value);while(c->axis[axis]>=10) {emit(c,2,c->pointer_surface,axis==0?5:7,0);c->axis[axis]-=10;}while(c->axis[axis]<=-10) {emit(c,2,c->pointer_surface,axis==0?4:6,0);c->axis[axis]+=10;} }
/* Bind pointer v4: continuous axes only, avoiding duplicate discrete/frame events. */
static const struct wl_pointer_listener pointer_listener={.enter=pointer_enter,.leave=pointer_leave,.motion=motion,.button=button,.axis=axis};
static void capabilities(void *data,struct wl_seat *seat,uint32_t caps) {
 native_client*c=data;
 if((caps&WL_SEAT_CAPABILITY_POINTER)&&!c->pointer) {c->pointer=wl_seat_get_pointer(seat);wl_pointer_add_listener(c->pointer,&pointer_listener,c);}
 if(!(caps&WL_SEAT_CAPABILITY_POINTER)&&c->pointer){wl_pointer_release(c->pointer);c->pointer=NULL;c->pointer_surface=NULL;}
 if((caps&WL_SEAT_CAPABILITY_KEYBOARD)&&!c->keyboard){c->keyboard=wl_seat_get_keyboard(seat);wl_keyboard_add_listener(c->keyboard,&keyboard_listener,c);}
 if(!(caps&WL_SEAT_CAPABILITY_KEYBOARD)&&c->keyboard){wl_keyboard_release(c->keyboard);c->keyboard=NULL;c->key_surface=NULL;c->repeat_at=0;}
}
static void seat_name(void *d,struct wl_seat*s,const char*n){(void)d;(void)s;(void)n;}
static const struct wl_seat_listener seat_listener={capabilities,seat_name};
static void output_geometry(void*d,struct wl_output*o,int32_t x,int32_t y,int32_t w,int32_t h,int32_t sub,const char*make,const char*model,int32_t transform){(void)d;(void)o;(void)x;(void)y;(void)w;(void)h;(void)sub;(void)make;(void)model;(void)transform;}
static void output_mode(void*d,struct wl_output*o,uint32_t flags,int32_t w,int32_t h,int32_t refresh){(void)d;(void)o;(void)flags;(void)w;(void)h;(void)refresh;}
static void output_done(void*d,struct wl_output*o){(void)d;(void)o;}
static void output_scale(void*d,struct wl_output*o,int32_t scale){(void)d;(void)o;(void)scale;}
static void output_name(void*d,struct wl_output*o,const char*name){(void)o;native_output*out=d;free(out->name);out->name=strdup(name);}
static void output_description(void*d,struct wl_output*o,const char*description){(void)d;(void)o;(void)description;}
static const struct wl_output_listener output_listener={output_geometry,output_mode,output_done,output_scale,output_name,output_description};
native_output *native_find_output(native_client*c,const char*name){if(!name||!name[0])return NULL;for(native_output*out=c->outputs;out;out=out->next)if(out->proxy&&out->name&&!strcmp(out->name,name))return out;return NULL;}
static void global(void *data,struct wl_registry*r,uint32_t name,const char *interface,uint32_t version){
 native_client*c=data;
 if(!strcmp(interface,"wl_compositor")&&!c->compositor)c->compositor=wl_registry_bind(r,name,&wl_compositor_interface,version<4?version:4);
 else if(!strcmp(interface,"wl_shm")&&!c->shm)c->shm=wl_registry_bind(r,name,&wl_shm_interface,1);
 else if(!strcmp(interface,"zwlr_layer_shell_v1")&&!c->shell)c->shell=wl_registry_bind(r,name,&zwlr_layer_shell_v1_interface,version<4?version:4);
 else if(!strcmp(interface,"wl_output")&&version>=4){native_output*out=calloc(1,sizeof(*out));if(!out){fail(c,"allocate output");return;}out->global=name;out->proxy=wl_registry_bind(r,name,&wl_output_interface,4);out->next=c->outputs;c->outputs=out;wl_output_add_listener(out->proxy,&output_listener,out);}
 else if(!strcmp(interface,"wl_seat")&&!c->seat&&version>=4){c->seat=wl_registry_bind(r,name,&wl_seat_interface,4);wl_seat_add_listener(c->seat,&seat_listener,c);}
}
static void removed(void*d,struct wl_registry*r,uint32_t n){(void)r;native_client*c=d;for(native_output*out=c->outputs;out;out=out->next)if(out->global==n&&out->proxy){wl_output_release(out->proxy);out->proxy=NULL;}}
static const struct wl_registry_listener registry_listener={global,removed};
static const struct wl_callback_listener sync_listener;
static void synced(void *data,struct wl_callback*cb,uint32_t serial){(void)serial;native_client*c=data;wl_callback_destroy(cb);c->sync=NULL;if(c->sync_phase++==0){/* Wait for output names from registry binds before exposing readiness. */c->sync=wl_display_sync(c->display);wl_callback_add_listener(c->sync,&sync_listener,c);}else c->ready=1;}
static const struct wl_callback_listener sync_listener={synced};
native_client *native_open(void){
 native_client*c=calloc(1,sizeof(*c));if(!c)return NULL;
 c->display=wl_display_connect(NULL);if(!c->display){fail(c,"connect Wayland display");return c;}
 c->xkb=xkb_context_new(XKB_CONTEXT_NO_FLAGS);if(!c->xkb){errno=ENOMEM;fail(c,"create xkb context");return c;}
 c->registry=wl_display_get_registry(c->display);wl_registry_add_listener(c->registry,&registry_listener,c);
 c->sync=wl_display_sync(c->display);wl_callback_add_listener(c->sync,&sync_listener,c);return c;
}
const char *native_error(native_client*c){return c?c->error:"allocate Wayland client failed";}
int native_ready(native_client*c){return c->ready&&c->compositor&&c->shm&&c->shell;}
int native_step(native_client*c,int timeout){
 if(!c->display||c->error[0])return -1;
 while(wl_display_prepare_read(c->display)!=0){if(wl_display_dispatch_pending(c->display)<0){fail(c,"dispatch pending");return -1;}}
 int want_write=0;
 if(wl_display_flush(c->display)<0){if(errno!=EAGAIN){wl_display_cancel_read(c->display);fail(c,"flush display");return -1;}want_write=POLLOUT;}
 if(c->repeat_at){int64_t left=c->repeat_at-now_ms();if(left<timeout)timeout=left<0?0:(int)left;}
 struct pollfd p={wl_display_get_fd(c->display),POLLIN|want_write,0};int n=poll(&p,1,timeout);
 if(n<0){wl_display_cancel_read(c->display);if(errno==EINTR)return 0;fail(c,"poll display");return -1;}
 if(p.revents&(POLLERR|POLLHUP|POLLNVAL)){wl_display_cancel_read(c->display);errno=EPIPE;fail(c,"display disconnected");return -1;}
 if(p.revents&POLLIN){if(wl_display_read_events(c->display)<0){fail(c,"read display");return -1;}}else wl_display_cancel_read(c->display);
 if(wl_display_dispatch_pending(c->display)<0){fail(c,"dispatch display");return -1;}
 if(c->repeat_at&&now_ms()>=c->repeat_at){emit(c,3,c->key_surface,0,symbol(c,c->repeat_key));c->repeat_at=now_ms()+1000/c->rate;}
 return c->error[0]?-1:0;
}
int native_event_next(native_client*c,native_event*event){struct queued_event*e=c->head;if(!e)return 0;*event=e->value;c->head=e->next;if(!c->head)c->tail=NULL;free(e);return 1;}
static void configure(void*data,struct zwlr_layer_surface_v1*l,uint32_t serial,uint32_t w,uint32_t h){native_surface*s=data;trace_surface(s,"configure received / acknowledging",serial);zwlr_layer_surface_v1_ack_configure(l,serial);if(w)s->width=w;if(h)s->height=h;s->configured=1;}
static void closed(void*data,struct zwlr_layer_surface_v1*l){(void)l;native_surface*s=data;trace_surface(s,"compositor closed surface",0);s->closed=1;}
static const struct zwlr_layer_surface_v1_listener layer_listener={configure,closed};
static void role(native_surface*s){
 if(s->output&&!s->output->proxy){s->closed=1;return;}
 if (!s->layer) {
  s->layer=zwlr_layer_shell_v1_get_layer_surface(s->client->shell,s->wl,s->output?s->output->proxy:NULL,s->bar?ZWLR_LAYER_SHELL_V1_LAYER_TOP:ZWLR_LAYER_SHELL_V1_LAYER_OVERLAY,"goact");
  zwlr_layer_surface_v1_add_listener(s->layer,&layer_listener,s);
 }
 zwlr_layer_surface_v1_set_size(s->layer,s->requested_width,s->requested_height);
 if(s->tooltip==2){
  /* A transparent output-sized overlay receives outside clicks without focus. */
  zwlr_layer_surface_v1_set_anchor(s->layer,ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT|ZWLR_LAYER_SURFACE_V1_ANCHOR_RIGHT|ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP|ZWLR_LAYER_SURFACE_V1_ANCHOR_BOTTOM);
  zwlr_layer_surface_v1_set_keyboard_interactivity(s->layer,ZWLR_LAYER_SURFACE_V1_KEYBOARD_INTERACTIVITY_NONE);
  zwlr_layer_surface_v1_set_exclusive_zone(s->layer,-1);
 }
 else if(s->tooltip){
  zwlr_layer_surface_v1_set_anchor(s->layer,ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT|(s->bottom?ZWLR_LAYER_SURFACE_V1_ANCHOR_BOTTOM:ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP));
  zwlr_layer_surface_v1_set_margin(s->layer,s->bottom?0:s->offset_y,0,s->bottom?s->offset_y:0,s->offset_x);
  zwlr_layer_surface_v1_set_keyboard_interactivity(s->layer,ZWLR_LAYER_SURFACE_V1_KEYBOARD_INTERACTIVITY_NONE);
  zwlr_layer_surface_v1_set_exclusive_zone(s->layer,-1);
 }
 else if(s->bar){zwlr_layer_surface_v1_set_anchor(s->layer,ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT|ZWLR_LAYER_SURFACE_V1_ANCHOR_RIGHT|(s->bottom?ZWLR_LAYER_SURFACE_V1_ANCHOR_BOTTOM:ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP));zwlr_layer_surface_v1_set_exclusive_zone(s->layer,s->height);}
 else {zwlr_layer_surface_v1_set_keyboard_interactivity(s->layer,ZWLR_LAYER_SURFACE_V1_KEYBOARD_INTERACTIVITY_EXCLUSIVE);zwlr_layer_surface_v1_set_exclusive_zone(s->layer,-1);}
 trace_surface(s,"role initial commit / remap",0);
 wl_surface_commit(s->wl);
}
native_surface*native_create(native_client*c,int id,int w,int h,int bar,int bottom,native_output*output){native_surface*s=calloc(1,sizeof(*s));if(!s){fail(c,"allocate surface");return NULL;}s->client=c;s->output=output;s->id=id;s->width=w;s->height=h;s->requested_width=w;s->requested_height=h;s->bar=bar;s->bottom=bottom;s->wl=wl_compositor_create_surface(c->compositor);wl_surface_set_user_data(s->wl,s);role(s);return s;}
native_surface*native_tooltip(native_surface*parent,int id,int w,int h,int x){
 native_client*c=parent->client;
 native_surface*s=calloc(1,sizeof(*s));if(!s){fail(c,"allocate tooltip");return NULL;}
 s->client=c;s->output=parent->output;s->id=id;s->width=w;s->height=h;s->requested_width=w;s->requested_height=h;
 s->tooltip=1;s->bottom=parent->bottom;s->offset_x=x;s->offset_y=parent->height+6;
 s->wl=wl_compositor_create_surface(c->compositor);wl_surface_set_user_data(s->wl,s);role(s);return s;
}
native_surface*native_popup(native_surface*parent,int id){
 native_client*c=parent->client;
 native_surface*s=calloc(1,sizeof(*s));if(!s){fail(c,"allocate popup");return NULL;}
 s->client=c;s->output=parent->output;s->id=id;s->tooltip=2;
 s->wl=wl_compositor_create_surface(c->compositor);wl_surface_set_user_data(s->wl,s);role(s);return s;
}
void native_tooltip_position(native_surface*s,int x){if(s->offset_x==x)return;s->offset_x=x;if(!s->layer)return;zwlr_layer_surface_v1_set_margin(s->layer,s->bottom?0:s->offset_y,0,s->bottom?s->offset_y:0,x);wl_surface_commit(s->wl);}
int native_configured(native_surface*s){return s->configured;}
int native_width(native_surface*s){return s->width;}
int native_height(native_surface*s){return s->height;}
int native_closed(native_surface*s){return s->closed||(s->output&&!s->output->proxy);}
void native_size(native_surface*s,int w,int h){s->width=w;s->height=h;s->requested_width=w;s->requested_height=h;if(!s->layer)return;zwlr_layer_surface_v1_set_size(s->layer,w,h);if(s->bar)zwlr_layer_surface_v1_set_exclusive_zone(s->layer,h);wl_surface_commit(s->wl);}
void native_hide(native_surface*s){
 if(!s->layer)return;
 trace_surface(s,"hide / retire layer role",0);
 wl_surface_attach(s->wl,NULL,0,0);wl_surface_commit(s->wl);
 /* Unmapping invalidates pending configure serials on the compositor. Retire
  * the proxy too: libwayland then discards queued events for the old role,
  * rather than acknowledging an invalid serial after the null commit. */
 zwlr_layer_surface_v1_destroy(s->layer);s->layer=NULL;s->configured=0;
}
void native_remap(native_surface*s){role(s);}
int native_input_region(native_surface*s,const int32_t*rects,size_t count){
 struct wl_region*region=wl_compositor_create_region(s->client->compositor);
 if(!region){fail(s->client,"allocate input region");return -1;}
 for(size_t i=0;i<count;i++)wl_region_add(region,rects[i*4],rects[i*4+1],rects[i*4+2],rects[i*4+3]);
 wl_surface_set_input_region(s->wl,region);wl_region_destroy(region);return 0;
}
static void free_buffer(struct buffer*b){native_client*c=b->client;struct buffer**p=&c->buffers;while(*p&&*p!=b)p=&(*p)->next;if(*p)*p=b->next;if(b->surface)b->surface->buffers--;wl_buffer_destroy(b->proxy);munmap(b->data,b->size);free(b);}
static void released(void*data,struct wl_buffer*proxy){(void)proxy;free_buffer(data);}
static const struct wl_buffer_listener buffer_listener={released};
int native_present(native_surface*s,const unsigned char*pixels,size_t length,int w,int h){
 native_client*c=s->client;if(!s->configured||s->buffers>=3)return 0;
 if(w<1||h<1||w>INT_MAX/4||h>INT_MAX/(w*4)||length!=(size_t)w*h*4){errno=EINVAL;fail(c,"invalid SHM dimensions");return -1;}
 int fd=memfd_create("goact-wayland",MFD_CLOEXEC);if(fd<0){fail(c,"create SHM fd");return -1;}
 if(ftruncate(fd,length)<0){fail(c,"resize SHM fd");close(fd);return -1;}
 void*map=mmap(NULL,length,PROT_READ|PROT_WRITE,MAP_SHARED,fd,0);if(map==MAP_FAILED){fail(c,"map SHM");close(fd);return -1;}
 struct buffer*b=calloc(1,sizeof(*b));if(!b){fail(c,"allocate buffer");munmap(map,length);close(fd);return -1;}
 memcpy(map,pixels,length);struct wl_shm_pool*pool=wl_shm_create_pool(c->shm,fd,length);close(fd);
 b->proxy=wl_shm_pool_create_buffer(pool,0,w,h,w*4,WL_SHM_FORMAT_ARGB8888);wl_shm_pool_destroy(pool);
 b->data=map;b->size=length;b->client=c;b->surface=s;b->next=c->buffers;c->buffers=b;s->buffers++;
 wl_buffer_add_listener(b->proxy,&buffer_listener,b);wl_surface_attach(s->wl,b->proxy,0,0);wl_surface_damage(s->wl,0,0,w,h);wl_surface_commit(s->wl);return 1;
}
void native_destroy(native_surface*s){trace_surface(s,"destroy",0);native_client*c=s->client;if(c->pointer_surface==s)c->pointer_surface=NULL;if(c->key_surface==s){c->key_surface=NULL;c->repeat_at=0;}struct buffer*b=c->buffers;while(b){struct buffer*next=b->next;/* Busy mappings outlive the surface until compositor release or disconnect. */if(b->surface==s)b->surface=NULL;b=next;}if(s->layer)zwlr_layer_surface_v1_destroy(s->layer);wl_surface_destroy(s->wl);free(s);}
void native_close(native_client*c){if(!c)return;while(c->outputs){native_output*out=c->outputs;c->outputs=out->next;if(out->proxy)wl_output_release(out->proxy);free(out->name);free(out);}while(c->buffers)free_buffer(c->buffers);while(c->head){struct queued_event*e=c->head;c->head=e->next;free(e);}if(c->keyboard)wl_keyboard_release(c->keyboard);if(c->pointer)wl_pointer_release(c->pointer);if(c->seat)wl_seat_destroy(c->seat);if(c->sync)wl_callback_destroy(c->sync);if(c->shell){if(zwlr_layer_shell_v1_get_version(c->shell)>=3)zwlr_layer_shell_v1_destroy(c->shell);else wl_proxy_destroy((struct wl_proxy*)c->shell);}if(c->shm)wl_shm_destroy(c->shm);if(c->compositor)wl_compositor_destroy(c->compositor);if(c->registry)wl_registry_destroy(c->registry);if(c->state)xkb_state_unref(c->state);if(c->keymap)xkb_keymap_unref(c->keymap);if(c->xkb)xkb_context_unref(c->xkb);if(c->display)wl_display_disconnect(c->display);free(c);}
