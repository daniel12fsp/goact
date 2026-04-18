remove reference for plugin, the bar use the component framework all the responsibility of render, position is integrate on the framework, there is not need for registration, the modules are component.

the trigger need to have like setTimeout that trigger the render

the goal bar to be component that has many other components. Remove all the complexity beside of be component, no registration, simple complete

fusvg image is not respect the bar background when svg part translucid

Rearchetera
1 - three it will be four render(png, x11, text, debug)
2 - png, x11, text uses the position from flexbox engine
3 - debug is only informational
4 -

LOGS
logs must be saved in file /tmp/my_bar
add on the agents.md, every exception need to be print and saved on the logs

custom module
module can be custom bash command
the output of the command it will be text show for the module
icon can be customizavel buy using svg image
execution shedule this can happens for other module as well for default 60s, but configurabel by config
all module can be see as custom module. the command for all module it will on defaul config file. migrate all module to this simple struct and update default config

remove dead code
remove the max of external dependency
simplify some part of logic
improve coverage
remove old commits

improve documentation
release things for documentation
need to easy to install
