#ifndef OLFOX_TASKBAR_H
#define OLFOX_TASKBAR_H
#include <gtk/gtk.h>
void olfox_taskbar_attach(GtkApplication *app, GtkWindow *window, GtkWidget *content);
void olfox_taskbar_set_autohide(gboolean enabled);
gboolean olfox_taskbar_get_autohide(void);
#endif
