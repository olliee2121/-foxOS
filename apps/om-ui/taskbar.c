#include "taskbar.h"
#include <gtk4-layer-shell.h>
#include <glib/gstdio.h>

static GtkApplication *app_ref;
static GtkWidget *bar_window;
static GtkWidget *edge_window;
static guint hide_source;
static guint poll_source;
static gboolean auto_hide = TRUE;

static char *settings_path(void) {
    return g_build_filename(g_get_user_config_dir(), "olfoxos", "shell.ini", NULL);
}
static gboolean read_preference(void) {
    char *path = settings_path();
    GKeyFile *key = g_key_file_new();
    gboolean value = TRUE;
    if (g_key_file_load_from_file(key, path, G_KEY_FILE_NONE, NULL)) {
        GError *error = NULL;
        value = g_key_file_get_boolean(key, "desktop", "taskbar-auto-hide", &error);
        if (error) { g_error_free(error); value = TRUE; }
    }
    g_key_file_unref(key);
    g_free(path);
    return value;
}
static void write_preference(gboolean value) {
    char *path = settings_path();
    char *directory = g_path_get_dirname(path);
    if (g_mkdir_with_parents(directory, 0700) == 0) {
        GKeyFile *key = g_key_file_new();
        (void)g_key_file_load_from_file(key, path, G_KEY_FILE_KEEP_COMMENTS, NULL);
        g_key_file_set_boolean(key, "desktop", "taskbar-auto-hide", value);
        gsize length = 0;
        GError *error = NULL;
        char *data = g_key_file_to_data(key, &length, &error);
        if (data) {
            if (!g_file_set_contents(path, data, (gssize)length, &error) && error) {
                g_warning("Could not save taskbar setting: %s", error->message);
            }
            g_free(data);
        }
        if (error) g_error_free(error);
        g_key_file_unref(key);
    }
    g_free(directory);
    g_free(path);
}
static gboolean hide_bar(gpointer unused) {
    (void)unused;
    hide_source = 0;
    if (auto_hide && bar_window) gtk_widget_set_visible(bar_window, FALSE);
    return G_SOURCE_REMOVE;
}
static void cancel_hide(void) {
    if (hide_source) { g_source_remove(hide_source); hide_source = 0; }
}
static void show_bar(GtkEventControllerMotion *controller, double x, double y, gpointer unused) {
    (void)controller; (void)x; (void)y; (void)unused;
    cancel_hide();
    if (bar_window) gtk_widget_set_visible(bar_window, TRUE);
}
static void schedule_hide(GtkEventControllerMotion *controller, gpointer unused) {
    (void)controller; (void)unused;
    if (auto_hide && !hide_source) hide_source = g_timeout_add(850, hide_bar, NULL);
}
static void create_edge(void) {
    if (edge_window || !app_ref) return;
    edge_window = gtk_application_window_new(app_ref);
    gtk_window_set_title(GTK_WINDOW(edge_window), "olfoxOS Taskbar Reveal");
    gtk_window_set_default_size(GTK_WINDOW(edge_window), 1, 3);
    gtk_window_set_decorated(GTK_WINDOW(edge_window), FALSE);
    gtk_layer_init_for_window(GTK_WINDOW(edge_window));
    gtk_layer_set_layer(GTK_WINDOW(edge_window), GTK_LAYER_SHELL_LAYER_TOP);
    gtk_layer_set_anchor(GTK_WINDOW(edge_window), GTK_LAYER_SHELL_EDGE_BOTTOM, TRUE);
    gtk_layer_set_anchor(GTK_WINDOW(edge_window), GTK_LAYER_SHELL_EDGE_LEFT, TRUE);
    gtk_layer_set_anchor(GTK_WINDOW(edge_window), GTK_LAYER_SHELL_EDGE_RIGHT, TRUE);
    gtk_layer_set_exclusive_zone(GTK_WINDOW(edge_window), 0);
    gtk_layer_set_keyboard_mode(GTK_WINDOW(edge_window), GTK_LAYER_SHELL_KEYBOARD_MODE_NONE);
    GtkWidget *edge = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    gtk_widget_add_css_class(edge, "edge");
    gtk_window_set_child(GTK_WINDOW(edge_window), edge);
    GtkEventController *motion = gtk_event_controller_motion_new();
    g_signal_connect(motion, "enter", G_CALLBACK(show_bar), NULL);
    gtk_widget_add_controller(edge, motion);
    gtk_window_present(GTK_WINDOW(edge_window));
}
static void apply_preference(gboolean enabled) {
    auto_hide = enabled;
    if (!bar_window) return;
    if (enabled) {
        create_edge();
        if (edge_window) gtk_widget_set_visible(edge_window, TRUE);
        if (!hide_source) hide_source = g_timeout_add(1100, hide_bar, NULL);
    } else {
        cancel_hide();
        if (edge_window) gtk_widget_set_visible(edge_window, FALSE);
        gtk_widget_set_visible(bar_window, TRUE);
    }
}
static gboolean poll_preference(gpointer unused) {
    (void)unused;
    gboolean next = read_preference();
    if (next != auto_hide) apply_preference(next);
    return G_SOURCE_CONTINUE;
}
void olfox_taskbar_attach(GtkApplication *app, GtkWindow *window, GtkWidget *content) {
    app_ref = app;
    bar_window = GTK_WIDGET(window);
    gtk_layer_init_for_window(window);
    gtk_layer_set_layer(window, GTK_LAYER_SHELL_LAYER_TOP);
    gtk_layer_set_anchor(window, GTK_LAYER_SHELL_EDGE_BOTTOM, TRUE);
    gtk_layer_set_anchor(window, GTK_LAYER_SHELL_EDGE_LEFT, TRUE);
    gtk_layer_set_anchor(window, GTK_LAYER_SHELL_EDGE_RIGHT, TRUE);
    gtk_layer_set_exclusive_zone(window, 0);
    gtk_layer_set_keyboard_mode(window, GTK_LAYER_SHELL_KEYBOARD_MODE_NONE);
    GtkEventController *motion = gtk_event_controller_motion_new();
    g_signal_connect(motion, "enter", G_CALLBACK(show_bar), NULL);
    g_signal_connect(motion, "leave", G_CALLBACK(schedule_hide), NULL);
    gtk_widget_add_controller(content, motion);
    auto_hide = read_preference();
    apply_preference(auto_hide);
    if (!poll_source) poll_source = g_timeout_add_seconds(2, poll_preference, NULL);
}
void olfox_taskbar_set_autohide(gboolean enabled) {
    write_preference(enabled);
    apply_preference(enabled);
}
gboolean olfox_taskbar_get_autohide(void) { return read_preference(); }
