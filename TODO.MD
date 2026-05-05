config is not necessary anymore remove @internal/config and the references. if some config need to be added for any component need to be update inside of component in internal/bar/component. config as props on DSL is prefere

svg handle need to be more generic accept other types of images
create component DSL formmat able to render images, svg, png
props it will be width, height, size, props images suggest some import props that i need to add, in case the image not exist have fall back "no image" + file name
update bar package components to use this new DSL component

Rearchetera
1 - three it will be four render(png, x11, text, debug)
2 - png, x11, text uses the position from flexbox engine
3 - debug is only informational
4 -

LOGS
logs must be saved in file /tmp/ui_toolkit
add on the agents.md, every exception need to be print and saved on the logs

remove dead code
remove the max of external dependency
simplify some part of logic
improve coverage
remove old commits

improve documentation
release things for documentation
need to easy to install
