//go:build ios

#include "includes/cimgui_ios.h"
#include <stdlib.h>

extern char* goTextInputCallback(char* currentText);

const char* bridgeTextInputCallback(const char* current_text) {
    return (const char*)goTextInputCallback((char*)current_text);
}

void cimgui_ios_setup_text_input(void) {
    cimgui_ios_set_text_input_callback(bridgeTextInputCallback);
}
