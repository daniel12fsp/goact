/* Minimal real Wayland server for exercising the Go/cgo transport, not a WM. */
#include <assert.h>
#include <stdlib.h>
#include <stdint.h>
#include <string.h>
#include <unistd.h>
#include <wayland-server.h>
#include "layer-shell-server.h"

struct test_surface {
 struct wl_resource *resource, *layer, *buffer;
 uint32_t width,height,anchor,keyboard,level;
 const char *output;
 int zone, configured, acked, attached;
};
static void destroy_request(struct wl_client *client,struct wl_resource *resource) {
 (void)client;wl_resource_destroy(resource);
}
static void surface_free(struct wl_resource *resource) {
 struct test_surface *s=wl_resource_get_user_data(resource);if(s->layer)wl_resource_destroy(s->layer);free(s);
}
static void attach(struct wl_client *client,struct wl_resource *resource,struct wl_resource *buffer,int32_t x,int32_t y) {
 (void)client;(void)x;(void)y;
 struct test_surface *s=wl_resource_get_user_data(resource);
 assert(!buffer || s->acked);s->buffer=buffer;s->attached=1;
}
static void damage(struct wl_client *client,struct wl_resource *resource,int32_t x,int32_t y,int32_t w,int32_t h) {
 (void)client;(void)resource;(void)x;(void)y;(void)w;(void)h;
}
static void commit(struct wl_client *client,struct wl_resource *resource) {
 (void)client;struct test_surface *s=wl_resource_get_user_data(resource);
 if(s->attached && !s->buffer){
  /* Model an in-flight configure crossing the client's unmap request. Its
   * serial is invalid once unmapping is processed, so it must not be acked. */
  if(s->layer)zwlr_layer_surface_v1_send_configure(s->layer,2,s->width,s->height);
  s->configured=0;s->acked=0;s->attached=0;return;
 }
 if(s->layer && !s->configured){
  assert(s->level==ZWLR_LAYER_SHELL_V1_LAYER_TOP || s->level==ZWLR_LAYER_SHELL_V1_LAYER_OVERLAY);
  if(s->level==ZWLR_LAYER_SHELL_V1_LAYER_TOP){assert(s->anchor);assert(s->zone==(int)s->height);assert(!s->keyboard);}
  else if(s->anchor){assert(s->anchor & ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT);assert(s->zone==-1);assert(s->keyboard==ZWLR_LAYER_SURFACE_V1_KEYBOARD_INTERACTIVITY_NONE);}
  else {assert(!s->anchor);assert(s->zone==-1);assert(s->keyboard==ZWLR_LAYER_SURFACE_V1_KEYBOARD_INTERACTIVITY_EXCLUSIVE);}
  zwlr_layer_surface_v1_send_configure(s->layer,1,s->width?s->width:(s->output && !strcmp(s->output,"HDMI-A-1")?1920:2560),s->height?s->height:1440);
  s->configured=1;
 }
 if(s->buffer){
  struct wl_shm_buffer *buffer=wl_shm_buffer_get(s->buffer);assert(buffer);
  wl_shm_buffer_begin_access(buffer);
  assert(wl_shm_buffer_get_width(buffer)>0 && wl_shm_buffer_get_height(buffer)>0);
  assert(wl_shm_buffer_get_data(buffer));
  wl_shm_buffer_end_access(buffer);
  wl_buffer_send_release(s->buffer);s->buffer=NULL;
 }
 s->attached=0;
}
static void input_region(struct wl_client *client,struct wl_resource *resource,struct wl_resource *region){(void)client;(void)resource;(void)region;}
static const struct wl_surface_interface surface_impl={.destroy=destroy_request,.attach=attach,.damage=damage,.commit=commit,.set_input_region=input_region};
static void create_surface(struct wl_client *client,struct wl_resource *resource,uint32_t id) {
 struct test_surface *s=calloc(1,sizeof(*s));assert(s);
 s->resource=wl_resource_create(client,&wl_surface_interface,wl_resource_get_version(resource),id);assert(s->resource);
 wl_resource_set_implementation(s->resource,&surface_impl,s,surface_free);
}
static void region_add(struct wl_client *client,struct wl_resource *resource,int32_t x,int32_t y,int32_t w,int32_t h){(void)client;(void)resource;assert(x>=0 && y>=0 && w>0 && h>0);}
static const struct wl_region_interface region_impl={.destroy=destroy_request,.add=region_add};
static void create_region(struct wl_client *client,struct wl_resource *resource,uint32_t id){
 (void)resource;struct wl_resource *region=wl_resource_create(client,&wl_region_interface,1,id);assert(region);
 wl_resource_set_implementation(region,&region_impl,NULL,NULL);
}
static const struct wl_compositor_interface compositor_impl={.create_surface=create_surface,.create_region=create_region};
static void bind_compositor(struct wl_client *client,void *data,uint32_t version,uint32_t id) {
 (void)data;struct wl_resource *resource=wl_resource_create(client,&wl_compositor_interface,version,id);assert(resource);
 wl_resource_set_implementation(resource,&compositor_impl,NULL,NULL);
}
static void size_request(struct wl_client *c,struct wl_resource *r,uint32_t w,uint32_t h){(void)c;struct test_surface*s=wl_resource_get_user_data(r);s->width=w;s->height=h;}
static void anchor_request(struct wl_client *c,struct wl_resource *r,uint32_t anchor){(void)c;struct test_surface*s=wl_resource_get_user_data(r);s->anchor=anchor;}
static void zone_request(struct wl_client *c,struct wl_resource *r,int32_t zone){(void)c;struct test_surface*s=wl_resource_get_user_data(r);s->zone=zone;}
static void keyboard_request(struct wl_client *c,struct wl_resource *r,uint32_t keyboard){(void)c;struct test_surface*s=wl_resource_get_user_data(r);s->keyboard=keyboard;}
static void margin_request(struct wl_client *c,struct wl_resource *r,int32_t top,int32_t right,int32_t bottom,int32_t left){(void)c;(void)r;assert(top>=0 && right==0 && bottom>=0 && left>=0);}
static void ack_request(struct wl_client *c,struct wl_resource *r,uint32_t serial){(void)c;assert(serial==1);struct test_surface*s=wl_resource_get_user_data(r);s->acked=1;}
static const struct zwlr_layer_surface_v1_interface layer_impl={.set_size=size_request,.set_anchor=anchor_request,.set_margin=margin_request,.set_exclusive_zone=zone_request,.set_keyboard_interactivity=keyboard_request,.ack_configure=ack_request,.destroy=destroy_request};
static void layer_free(struct wl_resource *r){struct test_surface*s=wl_resource_get_user_data(r);s->layer=NULL;s->configured=0;s->acked=0;}
static void get_layer(struct wl_client *client,struct wl_resource *resource,uint32_t id,struct wl_resource *surface,struct wl_resource *output,uint32_t level,const char *name) {
 (void)name;
 struct test_surface *s=wl_resource_get_user_data(surface);assert(!s->layer);s->level=level;
 s->output=output?wl_resource_get_user_data(output):NULL;
 s->layer=wl_resource_create(client,&zwlr_layer_surface_v1_interface,wl_resource_get_version(resource),id);assert(s->layer);
 wl_resource_set_implementation(s->layer,&layer_impl,s,layer_free);
}
static const struct zwlr_layer_shell_v1_interface shell_impl={.get_layer_surface=get_layer,.destroy=destroy_request};
static void bind_shell(struct wl_client *client,void *data,uint32_t version,uint32_t id) {
 (void)data;struct wl_resource *resource=wl_resource_create(client,&zwlr_layer_shell_v1_interface,version,id);assert(resource);
 wl_resource_set_implementation(resource,&shell_impl,NULL,NULL);
}

static const struct wl_output_interface output_impl={.release=destroy_request};
static void bind_output(struct wl_client *client,void *data,uint32_t version,uint32_t id) {
 struct wl_resource *r=wl_resource_create(client,&wl_output_interface,version,id);assert(r);
 wl_resource_set_implementation(r,&output_impl,data,NULL);
 wl_output_send_geometry(r,0,0,600,340,WL_OUTPUT_SUBPIXEL_UNKNOWN,"test","test",WL_OUTPUT_TRANSFORM_NORMAL);
 wl_output_send_mode(r,WL_OUTPUT_MODE_CURRENT,2560,1080,60000);
 wl_output_send_name(r,data);
 wl_output_send_done(r);
}

/* The client fd is inherited as descriptor 3. Exit when the client disconnects. */
struct server {struct wl_listener listener;struct wl_display *display;};
static void stop(struct wl_listener *listener,void *data){(void)data;struct server*s=wl_container_of(listener,s,listener);wl_display_terminate(s->display);}
int main(void) {
 struct wl_display *display=wl_display_create();assert(display);
 assert(wl_display_init_shm(display)==0);
 assert(wl_global_create(display,&wl_output_interface,4,"DP-1",bind_output));
 assert(wl_global_create(display,&wl_output_interface,4,"HDMI-A-1",bind_output));
 assert(wl_global_create(display,&wl_compositor_interface,4,NULL,bind_compositor));
 assert(wl_global_create(display,&zwlr_layer_shell_v1_interface,4,NULL,bind_shell));
 struct wl_client *client=wl_client_create(display,3);assert(client);
 struct server server={.listener={.notify=stop},.display=display};
 wl_client_add_destroy_listener(client,&server.listener);
 wl_display_run(display);
 wl_display_destroy_clients(display);
 wl_display_destroy(display);
 return 0;
}
