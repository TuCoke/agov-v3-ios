//go:build android

#include <dlfcn.h>
#include "widgets.h"

const AgovWidgets* agov_widgets;
int agov_bind_widgets(void* library) {
    const AgovWidgets* (*get_widgets)(void) = dlsym(library, AGOV_WIDGET_SYMBOL);
    if (get_widgets == NULL) return 0;
    agov_widgets = get_widgets();
    return agov_widgets != NULL;
}
