/* Socket-free server simulation: exercises the actual bridge, xkb and SHM ownership.
 * Requests are written to a socketpair; server callbacks are delivered explicitly.
 * This is not a substitute for an end-to-end Sway test.
 */
#include "../bridge.c"
#include <assert.h>
#include <sys/socket.h>

static void expect_event(native_client *c, int kind, int button_value, uint32_t sym) {
 native_event e;
 assert(native_event_next(c, &e));
 assert(e.kind == kind && e.id == 7 && e.button == button_value && e.key == sym);
}

static void test_input(native_client *c, native_surface *s) {
 struct xkb_rule_names names = {.layout="us"};
 c->xkb=xkb_context_new(XKB_CONTEXT_NO_FLAGS);
 assert(c->xkb);
 c->keymap=xkb_keymap_new_from_names(c->xkb,&names,XKB_KEYMAP_COMPILE_NO_FLAGS);
 assert(c->keymap);
 c->state=xkb_state_new(c->keymap);
 assert(c->state);
 c->key_surface=s;
 assert(symbol(c,30)=='a');
 xkb_mod_index_t shift=xkb_keymap_mod_get_index(c->keymap,XKB_MOD_NAME_SHIFT);
 xkb_mod_index_t ctrl=xkb_keymap_mod_get_index(c->keymap,XKB_MOD_NAME_CTRL);
 modifiers(c,NULL,0,1u<<shift,0,0,0);
 assert(symbol(c,30)=='A');
 assert(symbol(c,105)==0x11000001);
 assert(symbol(c,106)==0x11000002);
 assert(symbol(c,15)==XKB_KEY_ISO_Left_Tab);
 modifiers(c,NULL,0,1u<<ctrl,0,0,0);
 assert(symbol(c,30)==1);
 assert(symbol(c,46)==3);
 assert(symbol(c,47)==22);
 modifiers(c,NULL,0,0,0,0,0);
 assert(symbol(c,103)==XKB_KEY_Up);
 assert(symbol(c,108)==XKB_KEY_Down);
 assert(symbol(c,28)==XKB_KEY_Return);
 assert(symbol(c,1)==XKB_KEY_Escape);
 assert(symbol(c,14)==XKB_KEY_BackSpace);
 repeat(c,NULL,25,400);
 key(c,NULL,0,0,30,WL_KEYBOARD_KEY_STATE_PRESSED);
 expect_event(c,3,0,'a');
 assert(c->repeat_at>now_ms());
 key(c,NULL,0,0,30,WL_KEYBOARD_KEY_STATE_RELEASED);
 assert(!c->repeat_at);
 repeat(c,NULL,0,0);
 key(c,NULL,0,0,30,WL_KEYBOARD_KEY_STATE_PRESSED);
 expect_event(c,3,0,'a');
 assert(!c->repeat_at);
 repeat(c,NULL,100000,-1);
 assert(c->rate==1000 && c->delay==0);
 key(c,NULL,0,0,30,WL_KEYBOARD_KEY_STATE_PRESSED);
 expect_event(c,3,0,'a');
 key_leave(c,NULL,0,NULL);
 assert(!c->repeat_at && !c->key_surface);
 c->pointer_surface=s;
 motion(c,NULL,0,wl_fixed_from_int(12),wl_fixed_from_int(18));
 expect_event(c,1,0,0);
 button(c,NULL,0,0,0x110,WL_POINTER_BUTTON_STATE_PRESSED);
 expect_event(c,2,1,0);
 button(c,NULL,0,0,0x111,WL_POINTER_BUTTON_STATE_PRESSED);
 expect_event(c,2,3,0);
 button(c,NULL,0,0,0x112,WL_POINTER_BUTTON_STATE_PRESSED);
 expect_event(c,2,2,0);
 button(c,NULL,0,0,0x110,WL_POINTER_BUTTON_STATE_RELEASED);
 axis(c,NULL,0,0,wl_fixed_from_int(-10));expect_event(c,2,4,0);
 axis(c,NULL,0,0,wl_fixed_from_int(10));expect_event(c,2,5,0);
 axis(c,NULL,0,1,wl_fixed_from_int(-10));expect_event(c,2,6,0);
 axis(c,NULL,0,1,wl_fixed_from_int(10));expect_event(c,2,7,0);
 pointer_leave(c,NULL,0,NULL);expect_event(c,1,0,0);
 assert(!c->pointer_surface && c->x==-1 && c->y==-1);
 native_event e;assert(!native_event_next(c,&e));
}

int main(void) {
 int pair[2];assert(socketpair(AF_UNIX,SOCK_STREAM,0,pair)==0);
 native_client *c=calloc(1,sizeof(*c));assert(c);
 c->display=wl_display_connect_to_fd(pair[0]);assert(c->display);
 c->registry=wl_display_get_registry(c->display);
 global(c,c->registry,1,"wl_compositor",4);
 global(c,c->registry,2,"wl_shm",1);
 global(c,c->registry,3,"zwlr_layer_shell_v1",4);
 global(c,c->registry,4,"wl_output",4);
 global(c,c->registry,5,"wl_output",4);
 native_output *second=c->outputs,*first=second->next;
 output_name(first,first->proxy,"DP-1");
 output_name(second,second->proxy,"HDMI-A-1");
 assert(native_find_output(c,"DP-1")==first);
 assert(native_find_output(c,"HDMI-A-1")==second);
 assert(!native_find_output(c,"missing")&&!native_find_output(c,""));
 c->ready=1;assert(native_ready(c));
 native_surface *s=native_create(c,7,2,2,0,0,NULL);assert(s);
 unsigned char pixels[16]={0,0,128,128};
 assert(!native_configured(s));
 assert(native_present(s,pixels,sizeof(pixels),2,2)==0);
 configure(s,s->layer,1,2,2);
 assert(native_configured(s) && native_width(s)==2 && native_height(s)==2);
 test_input(c,s);
 for(int i=0;i<3;i++)assert(native_present(s,pixels,sizeof(pixels),2,2)==1);
 assert(s->buffers==3);
 assert(memcmp(c->buffers->data,pixels,sizeof(pixels))==0);
 assert(native_present(s,pixels,sizeof(pixels),2,2)==0);
 released(c->buffers,c->buffers->proxy);
 assert(s->buffers==2);
 assert(native_present(s,pixels,sizeof(pixels),2,2)==1);
 native_hide(s);assert(!native_configured(s) && !s->layer);
 /* Hidden geometry changes are staged without committing the retired role. */
 native_size(s,3,3);native_tooltip_position(s,5);
 assert(!s->layer && s->requested_width==3 && s->offset_x==5);
 native_hide(s); /* Hiding twice must not dereference the retired proxy. */
 native_remap(s);assert(!native_configured(s) && s->layer);
 configure(s,s->layer,2,0,0);assert(native_configured(s));
 native_size(s,4,3);assert(native_width(s)==4 && native_height(s)==3);
 closed(s,s->layer);assert(native_closed(s));
 native_destroy(s);
 native_surface *selected=native_create(c,8,2,2,1,0,second);assert(selected);
 removed(c,c->registry,5);
 assert(!native_find_output(c,"HDMI-A-1"));
 assert(native_find_output(c,"DP-1")==first);
 assert(native_closed(selected));
 native_remap(selected);assert(native_closed(selected));
 native_destroy(selected);
 removed(c,c->registry,999);
 assert(c->buffers && !c->buffers->surface);
 while(c->buffers)released(c->buffers,c->buffers->proxy);
 assert(native_step(c,1)==0);
 close(pair[1]);
 assert(native_step(c,1)==-1);
 assert(native_error(c)[0]);
 native_close(c);
 native_close(NULL);
 return 0;
}
