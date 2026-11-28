#define _GNU_SOURCE
#include <gtk/gtk.h>
#include <glib/gstdio.h>
#include <gtk4-layer-shell.h>
#include "taskbar.h"
#include <dirent.h>
#include <errno.h>
#include <limits.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

static GtkApplication *app;
static const char *current_mode = "shell";
static GtkWidget *main_window;
static GtkWidget *main_body;
static GtkWidget *status_label;
static char filehub_path[PATH_MAX];
static GtkWidget *welcome_widgets[13];
static pid_t selected_pid = -1;
static GtkWidget *vm_name_entry;
static GtkWidget *vm_memory_spin;
static GtkWidget *vm_cpu_spin;
static GtkWidget *vm_disk_spin;
static GtkWidget *vm_iso_entry;
static GtkWidget *vm_output_label;
static GtkWidget *backup_source_entry;
static GtkWidget *backup_archive_entry;
static GtkWidget *backup_restore_target_entry;
static GtkWidget *backup_password_entry;
static GtkWidget *backup_status_label;
static GtkTextBuffer *security_buffer;
static GtkWidget *security_app_entry;
static GtkWidget *security_permission_entry;
static GtkWidget *notes_view;
static GtkWidget *notes_status;

static const char *CSS =
"* { font-family: Inter, Noto Sans, sans-serif; font-size: 13px; }"
"window { background: #101923; color: #edf3f7; }"
".root { background: #101923; color: #edf3f7; padding: 22px; }"
".panel { background: rgba(23,35,48,0.96); border: 1px solid #35495b; border-radius: 18px; padding: 12px; box-shadow: 0 12px 30px rgba(0,0,0,0.28); }"
".card { background: linear-gradient(145deg,#1d2c3b,#172431); border: 1px solid #34495c; border-radius: 16px; padding: 16px; box-shadow: 0 7px 18px rgba(0,0,0,0.22), inset 0 1px 0 rgba(255,255,255,0.035); }"
".title { color: #f5f8fa; font-size: 24px; font-weight: 720; }"
".subtitle { color: #a7b6c3; font-size: 12px; }"
"button { color: #edf4f8; background: linear-gradient(180deg,#2c4052,#223446); border: 1px solid #3b5368; border-radius: 11px; padding: 9px 14px; box-shadow: 0 2px 6px rgba(0,0,0,0.2); }"
"button:hover { background: linear-gradient(180deg,#38536a,#294156); border-color: #5b7c97; }"
"button:active { background: #1d3040; box-shadow: inset 0 2px 5px rgba(0,0,0,0.3); }"
"button.primary { background: linear-gradient(180deg,#258ca6,#17667f); border-color: #48a7bd; color: white; font-weight: 700; }"
"button.danger { background: linear-gradient(180deg,#733d48,#512c37); border-color: #a95e6b; }"
"entry { background: #131f2a; color: #f3f7f9; border: 1px solid #3a5265; border-radius: 10px; padding: 10px; }"
".muted { color: #9aabba; }"
".warning { color: #ffe0aa; background: #3a3024; border: 1px solid #705e42; border-radius: 12px; padding: 12px; }"
".good { color: #b6ecd6; background: #1b3c34; border: 1px solid #3f7565; border-radius: 12px; padding: 12px; }"
".edge { background: alpha(#68c5d2,0.75); min-height: 3px; }";

static void style_display(void) {
    GtkCssProvider *p = gtk_css_provider_new();
    gtk_css_provider_load_from_data(p, CSS, -1);
    gtk_style_context_add_provider_for_display(gdk_display_get_default(), GTK_STYLE_PROVIDER(p), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);
    g_object_unref(p);
}
static GtkWidget *box(GtkOrientation orientation, int spacing) { return gtk_box_new(orientation, spacing); }
static GtkWidget *label(const char *text, const char *css) {
    GtkWidget *w = gtk_label_new(text); gtk_label_set_xalign(GTK_LABEL(w), 0.0f);
    if (css) gtk_widget_add_css_class(w, css); gtk_label_set_wrap(GTK_LABEL(w), TRUE); return w;
}
static GtkWidget *button(const char *text, const char *css, GCallback cb) {
    GtkWidget *w = gtk_button_new_with_label(text); if (css) gtk_widget_add_css_class(w, css); if (cb) g_signal_connect(w, "clicked", cb, NULL); return w;
}
static void set_status(const char *text) { if (status_label) gtk_label_set_text(GTK_LABEL(status_label), text); }
static void launch_mode(const char *mode) {
    char *argv[] = {"/usr/bin/olfox-shell", (char *)mode, NULL};
    gchar **env = g_get_environ();
    if (filehub_path[0]) env = g_environ_setenv(env, "OLFOX_FILEHUB_PATH", filehub_path, TRUE);
    GError *err = NULL;
    if (!g_spawn_async(NULL, argv, env, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, &err)) {
        if (err) { set_status(err->message); g_error_free(err); }
    }
    g_strfreev(env);
}
static void command_async(char *const argv[]);
static void cb_open_settings(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("settings"); }
static void cb_open_backup(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("backup"); }
static void cb_open_security(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("security"); }
static void cb_open_notes(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("notes"); }
static void cb_open_quick_menu(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("quick-menu"); }
static void cb_open_search(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("spotlight"); }
static void cb_open_store(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("store"); }
static void cb_open_files(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("filehub"); }
static void cb_open_tasks(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("task-manager"); }
static void cb_open_quick(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("quick-settings"); }
static void cb_open_installer(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("installer"); }
static void cb_open_recovery(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("recovery"); }
static void cb_open_welcome(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("welcome"); }
static void cb_open_tv(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("tv"); }
static void cb_open_vms(GtkButton *b, gpointer d) { (void)b; (void)d; launch_mode("vms"); }
static void cb_open_browser(GtkButton *b, gpointer d) { (void)b; (void)d; char *argv[]={"olfox",NULL}; command_async(argv); }
static void cb_quit(GtkButton *b, gpointer d) { (void)b; (void)d; g_application_quit(G_APPLICATION(app)); }

static GtkWidget *card(const char *title, const char *body) {
    GtkWidget *c = box(GTK_ORIENTATION_VERTICAL, 8); gtk_widget_add_css_class(c, "card");
    gtk_box_append(GTK_BOX(c), label(title, "title")); gtk_box_append(GTK_BOX(c), label(body, "muted")); return c;
}
static void cb_launch_mode(GtkButton *button, gpointer unused) {
    (void)unused;
    const char *mode = g_object_get_data(G_OBJECT(button), "om-mode");
    if (g_strcmp0(mode, "lock") == 0) {
        char *argv[] = {"loginctl", "lock-session", NULL}; command_async(argv); return;
    }
    if (g_strcmp0(mode, "capture") == 0) {
        char *argv[] = {"fox-capture", "screenshot", NULL}; command_async(argv); return;
    }
    launch_mode(mode);
}
static void append_action(GtkWidget *parent, const char *name, const char *description, const char *mode) {
    GtkWidget *b = box(GTK_ORIENTATION_VERTICAL, 4); gtk_widget_add_css_class(b, "card");
    gtk_box_append(GTK_BOX(b), label(name, NULL)); gtk_box_append(GTK_BOX(b), label(description, "muted"));
    GtkWidget *go = gtk_button_new_with_label("Open");
    g_object_set_data_full(G_OBJECT(go), "om-mode", g_strdup(mode), g_free);
    g_signal_connect(go, "clicked", G_CALLBACK(cb_launch_mode), NULL);
    gtk_box_append(GTK_BOX(b), go); gtk_box_append(GTK_BOX(parent), b);
}

static gboolean command_capture(char *const argv[], char **output) {
    GError *err = NULL; gchar *out = NULL; gint status = 0;
    gboolean ok = g_spawn_sync(NULL, argv, NULL, G_SPAWN_SEARCH_PATH | G_SPAWN_STDERR_TO_STDOUT, NULL, NULL, &out, NULL, &status, &err);
    if (!ok) { if (output) *output = g_strdup(err ? err->message : "Could not start command"); if (err) g_error_free(err); return FALSE; }
    if (output) *output = out ? out : g_strdup(""); else g_free(out);
    return status == 0;
}
static void command_async(char *const argv[]) {
    GError *err = NULL;
    if (!g_spawn_async(NULL, argv, NULL, G_SPAWN_SEARCH_PATH, NULL, NULL, NULL, &err)) {
        set_status(err ? err->message : "Command could not be started");
        if (err) g_error_free(err);
    }
}
static GtkWidget *new_window(const char *title, int width, int height) {
    GtkWidget *w = gtk_application_window_new(app);
    gtk_window_set_title(GTK_WINDOW(w), title);
    gtk_window_set_default_size(GTK_WINDOW(w), width, height);
    gtk_window_set_resizable(GTK_WINDOW(w), TRUE);
    return w;
}
static GtkWidget *new_page(const char *heading, const char *description, GtkWidget **body_out) {
    GtkWidget *root = box(GTK_ORIENTATION_VERTICAL, 16);
    gtk_widget_add_css_class(root, "root");
    GtkWidget *header = box(GTK_ORIENTATION_VERTICAL, 5);
    gtk_box_append(GTK_BOX(header), label(heading, "title"));
    if (description) gtk_box_append(GTK_BOX(header), label(description, "subtitle"));
    gtk_box_append(GTK_BOX(root), header);
    GtkWidget *body = box(GTK_ORIENTATION_VERTICAL, 12);
    gtk_widget_set_vexpand(body, TRUE);
    gtk_box_append(GTK_BOX(root), body);
    GtkWidget *footer = label("olfoxOS 1.0 · Development build", "muted");
    gtk_box_append(GTK_BOX(root), footer);
    if (body_out) *body_out = body;
    return root;
}
static GtkWidget *scroller(void) {
    GtkWidget *s = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(s, TRUE); gtk_widget_set_hexpand(s, TRUE);
    gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(s), GTK_POLICY_NEVER, GTK_POLICY_AUTOMATIC);
    return s;
}


typedef struct {
    GtkWidget *window;
    GtkWidget *username;
    GtkWidget *visible_input;
    GtkWidget *secret_input;
    GtkWidget *prompt_label;
    GtkWidget *status;
    GtkWidget *submit;
    GSubprocess *process;
    GDataInputStream *output;
    GOutputStream *input;
    gboolean waiting_for_response;
    gboolean started;
} LoginState;

static char *decode_field(const char *encoded) {
    if (!encoded) return g_strdup("");
    gsize length = 0;
    guchar *bytes = g_base64_decode(encoded, &length);
    char *value = g_strndup((const char *)bytes, length);
    g_free(bytes);
    return value;
}
static void login_read_next(LoginState *state);
static void login_submit(GtkButton *button, gpointer user_data) {
    (void)button;
    LoginState *state = user_data;
    if (!state->started) {
        const char *username = gtk_editable_get_text(GTK_EDITABLE(state->username));
        if (!username || !*username) { gtk_label_set_text(GTK_LABEL(state->status), "Enter your account username."); return; }
        char *argv[] = {"fox-greeter-bridge", (char *)username, NULL};
        GSubprocessLauncher *launcher = g_subprocess_launcher_new(G_SUBPROCESS_FLAGS_STDIN_PIPE | G_SUBPROCESS_FLAGS_STDOUT_PIPE | G_SUBPROCESS_FLAGS_STDERR_SILENCE);
        GError *error = NULL;
        state->process = g_subprocess_launcher_spawnv(launcher, (const gchar * const *)argv, &error);
        g_object_unref(launcher);
        if (!state->process) {
            gtk_label_set_text(GTK_LABEL(state->status), error ? error->message : "Could not start the login service.");
            if (error) g_error_free(error);
            return;
        }
        state->input = g_subprocess_get_stdin_pipe(state->process);
        state->output = g_data_input_stream_new(g_subprocess_get_stdout_pipe(state->process));
        state->started = TRUE;
        gtk_widget_set_sensitive(state->username, FALSE);
        gtk_button_set_label(GTK_BUTTON(state->submit), "Continue");
        gtk_label_set_text(GTK_LABEL(state->status), "Contacting the login service…");
        login_read_next(state);
        return;
    }
    if (!state->waiting_for_response) return;
    GtkWidget *active = gtk_widget_get_visible(state->secret_input) ? state->secret_input : state->visible_input;
    const char *answer = gtk_editable_get_text(GTK_EDITABLE(active));
    char *encoded = g_base64_encode((const guchar *)answer, strlen(answer));
    char *line = g_strconcat(encoded, "\n", NULL);
    GError *error = NULL;
    if (!g_output_stream_write_all(state->input, line, strlen(line), NULL, NULL, &error)) {
        gtk_label_set_text(GTK_LABEL(state->status), error ? error->message : "Could not send the authentication response.");
        if (error) g_error_free(error);
        g_free(encoded); g_free(line); return;
    }
    gtk_editable_set_text(GTK_EDITABLE(state->secret_input), "");
    gtk_editable_set_text(GTK_EDITABLE(state->visible_input), "");
    g_free(encoded); g_free(line);
    state->waiting_for_response = FALSE;
    gtk_widget_set_visible(state->secret_input, FALSE);
    gtk_widget_set_visible(state->visible_input, FALSE);
    gtk_widget_set_sensitive(state->submit, FALSE);
    gtk_label_set_text(GTK_LABEL(state->status), "Verifying response…");
    login_read_next(state);
}
static void login_read_done(GObject *source, GAsyncResult *result, gpointer user_data) {
    LoginState *state = user_data;
    GError *error = NULL;
    gsize length = 0;
    gchar *line = g_data_input_stream_read_line_finish(G_DATA_INPUT_STREAM(source), result, &length, &error);
    if (!line) {
        gtk_widget_set_sensitive(state->submit, TRUE);
        gtk_label_set_text(GTK_LABEL(state->status), error ? error->message : "Login service ended without starting a session.");
        if (error) g_error_free(error);
        gtk_widget_set_sensitive(state->username, TRUE);
        state->started = FALSE;
        return;
    }
    char **parts = g_strsplit(line, "\t", 3);
    if (g_strcmp0(parts[0], "DONE") == 0) {
        g_strfreev(parts); g_free(line);
        g_application_quit(G_APPLICATION(app));
        return;
    }
    if (g_strcmp0(parts[0], "ERROR") == 0) {
        char *message = decode_field(parts[2] ? parts[2] : "");
        gtk_label_set_text(GTK_LABEL(state->status), message);
        gtk_widget_set_sensitive(state->username, TRUE);
        gtk_widget_set_sensitive(state->submit, TRUE);
        gtk_button_set_label(GTK_BUTTON(state->submit), "Try again");
        state->started = FALSE;
        g_free(message); g_strfreev(parts); g_free(line); return;
    }
    if (g_strcmp0(parts[0], "PROMPT") == 0) {
        char *message = decode_field(parts[2] ? parts[2] : "");
        gtk_label_set_text(GTK_LABEL(state->prompt_label), message);
        if (g_strcmp0(parts[1], "secret") == 0 || g_strcmp0(parts[1], "visible") == 0) {
            gtk_widget_set_visible(state->secret_input, g_strcmp0(parts[1], "secret") == 0);
            gtk_widget_set_visible(state->visible_input, g_strcmp0(parts[1], "visible") == 0);
            state->waiting_for_response = TRUE;
            gtk_widget_set_sensitive(state->submit, TRUE);
            gtk_widget_grab_focus(g_strcmp0(parts[1], "secret") == 0 ? state->secret_input : state->visible_input);
            gtk_label_set_text(GTK_LABEL(state->status), "Enter the requested authentication response.");
        } else {
            gtk_widget_set_visible(state->secret_input, FALSE);
            gtk_widget_set_visible(state->visible_input, FALSE);
            gtk_widget_set_sensitive(state->submit, FALSE);
            gtk_label_set_text(GTK_LABEL(state->status), "Reading authentication status…");
            login_read_next(state);
        }
        g_free(message);
    } else {
        gtk_label_set_text(GTK_LABEL(state->status), "Received an unrecognized response from the login service.");
    }
    g_strfreev(parts); g_free(line);
}
static void login_read_next(LoginState *state) {
    g_data_input_stream_read_line_async(state->output, G_PRIORITY_DEFAULT, NULL, login_read_done, state);
}
static void build_greeter(void) {
    GtkWidget *w = new_window("olfoxOS Sign in", 760, 650);
    main_window = w;
    gtk_window_set_decorated(GTK_WINDOW(w), FALSE);
    gtk_window_fullscreen(GTK_WINDOW(w));
    GtkWidget *outer = box(GTK_ORIENTATION_VERTICAL, 20);
    gtk_widget_add_css_class(outer, "root");
    gtk_widget_set_halign(outer, GTK_ALIGN_CENTER);
    gtk_widget_set_valign(outer, GTK_ALIGN_CENTER);
    gtk_widget_set_size_request(outer, 440, -1);
    gtk_box_append(GTK_BOX(outer), label("olfoxOS", "title"));
    gtk_box_append(GTK_BOX(outer), label("Welcome back", "title"));
    gtk_box_append(GTK_BOX(outer), label("Sign in to continue to your desktop", "subtitle"));
    LoginState *state = g_new0(LoginState, 1);
    state->window = w;
    state->username = gtk_entry_new();
    gtk_entry_set_placeholder_text(GTK_ENTRY(state->username), "Username");
    state->prompt_label = label("", "muted");
    state->visible_input = gtk_entry_new();
    gtk_entry_set_placeholder_text(GTK_ENTRY(state->visible_input), "Response");
    state->secret_input = gtk_password_entry_new();
    gtk_password_entry_set_placeholder_text(GTK_PASSWORD_ENTRY(state->secret_input), "Password or authentication code");
    gtk_widget_set_visible(state->visible_input, FALSE);
    gtk_widget_set_visible(state->secret_input, FALSE);
    state->status = label("Your password is sent only to the local PAM login service.", "muted");
    state->submit = button("Sign in", "primary", NULL);
    g_signal_connect(state->submit, "clicked", G_CALLBACK(login_submit), state);
    gtk_box_append(GTK_BOX(outer), state->username);
    gtk_box_append(GTK_BOX(outer), state->prompt_label);
    gtk_box_append(GTK_BOX(outer), state->visible_input);
    gtk_box_append(GTK_BOX(outer), state->secret_input);
    gtk_box_append(GTK_BOX(outer), state->submit);
    gtk_box_append(GTK_BOX(outer), state->status);
    gtk_box_append(GTK_BOX(outer), label("Power options are available from the system menu.", "subtitle"));
    gtk_window_set_child(GTK_WINDOW(w), outer);
    gtk_window_present(GTK_WINDOW(w));
    gtk_widget_grab_focus(state->username);
}

static void build_shell(void) {
    GtkWidget *w = new_window("olfoxOS Desktop", 1280, 60);
    main_window = w;
    gtk_window_set_decorated(GTK_WINDOW(w), FALSE);
    GtkWidget *bar = box(GTK_ORIENTATION_HORIZONTAL, 8);
    gtk_widget_add_css_class(bar, "panel");
    gtk_widget_set_margin_start(bar, 16); gtk_widget_set_margin_end(bar, 16);
    gtk_widget_set_margin_top(bar, 5); gtk_widget_set_margin_bottom(bar, 5);
    gtk_box_append(GTK_BOX(bar), button("◈  olfoxOS", "primary", G_CALLBACK(cb_open_search)));
    gtk_box_append(GTK_BOX(bar), button("Search", "panel-button", G_CALLBACK(cb_open_search)));
    gtk_box_append(GTK_BOX(bar), button("Files", "panel-button", G_CALLBACK(cb_open_files)));
    gtk_box_append(GTK_BOX(bar), button("Store", "panel-button", G_CALLBACK(cb_open_store)));
    gtk_box_append(GTK_BOX(bar), button("Settings", "panel-button", G_CALLBACK(cb_open_settings)));
    gtk_box_append(GTK_BOX(bar), button("Tasks", "panel-button", G_CALLBACK(cb_open_tasks)));
    gtk_box_append(GTK_BOX(bar), button("Backup", "panel-button", G_CALLBACK(cb_open_backup)));
    gtk_box_append(GTK_BOX(bar), button("Notes", "panel-button", G_CALLBACK(cb_open_notes)));
    gtk_box_append(GTK_BOX(bar), button("TV", "panel-button", G_CALLBACK(cb_open_tv)));
    gtk_box_append(GTK_BOX(bar), button("VMs", "panel-button", G_CALLBACK(cb_open_vms)));
    gtk_box_append(GTK_BOX(bar), button("Olfox", "panel-button", G_CALLBACK(cb_open_browser)));
    GtkWidget *spacer = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0); gtk_widget_set_hexpand(spacer, TRUE); gtk_box_append(GTK_BOX(bar), spacer);
    gtk_box_append(GTK_BOX(bar), button("Quick settings", "panel-button", G_CALLBACK(cb_open_quick)));
    GtkWidget *clock = label("olfoxOS", "subtitle"); gtk_widget_set_margin_start(clock, 14); gtk_box_append(GTK_BOX(bar), clock);
    gtk_window_set_child(GTK_WINDOW(w), bar);
    olfox_taskbar_attach(app, GTK_WINDOW(w), bar);
    gtk_window_present(GTK_WINDOW(w));
}

static void spotlight_activate(GtkEntry *entry, gpointer user_data) {
    (void)user_data;
    const char *text = gtk_editable_get_text(GTK_EDITABLE(entry));
    if (!text || !*text) return;
    if (text[0] == '=') {
        char *argv[] = {"fox-calc", (char *)text+1, NULL}; char *out = NULL;
        command_capture(argv, &out);
        set_status(out ? out : "Calculator error"); g_free(out); return;
    }
    if (g_strrstr(text, "settings")) launch_mode("settings");
    else if (g_strrstr(text, "files") || g_strrstr(text, "documents")) launch_mode("filehub");
    else if (g_strrstr(text, "store") || g_strrstr(text, "apps")) launch_mode("store");
    else if (g_strrstr(text, "tasks") || g_strrstr(text, "process")) launch_mode("task-manager");
    else if (g_strrstr(text, "backup") || g_strrstr(text, "restore")) launch_mode("backup");
    else if (g_strrstr(text, "notes") || g_strrstr(text, "note")) launch_mode("notes");
    else if (g_strrstr(text, "permission") || g_strrstr(text, "security")) launch_mode("security");
    else if (g_strrstr(text, "play store") || g_strrstr(text, "android apps")) { char *argv[]={"fox-store","open-playstore",NULL}; command_async(argv); }
    else if (g_strrstr(text, "feedback") || g_strrstr(text, "report a bug")) { char *argv[]={"fox-feedback",NULL}; command_async(argv); }
    else if (g_strrstr(text, "screenshot")) { char *argv[] = {"fox-capture", "screenshot", NULL}; command_async(argv); }
    else if (g_strrstr(text, "start recording") || g_strrstr(text, "screen record")) { char *argv[]={"fox-capture","record-start",NULL}; command_async(argv); }
    else if (g_strrstr(text, "stop recording")) { char *argv[]={"fox-capture","record-stop",NULL}; command_async(argv); }
    else if (g_strrstr(text, "virtual machine") || g_strrstr(text, " vms") || g_strrstr(text, "vm manager")) launch_mode("vms");
    else if (g_strrstr(text, "quick menu") || g_strrstr(text, "power options")) launch_mode("quick-menu");
    else { set_status("No match. Try Settings, Files, Store, Tasks, Backup, Security, Play Store, Feedback or =2*(3+4)."); }
}
static void build_spotlight(void) {
    GtkWidget *w = new_window("Olfox Search", 760, 440); main_window = w;
    GtkWidget *body; GtkWidget *root = new_page("Search everything", "Apps, settings, actions and quick calculations", &body);
    GtkWidget *e = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(e), "Type an app, setting, action or =expression");
    g_signal_connect(e, "activate", G_CALLBACK(spotlight_activate), NULL); gtk_box_append(GTK_BOX(body), e);
    GtkWidget *grid = gtk_grid_new(); gtk_grid_set_row_spacing(GTK_GRID(grid), 10); gtk_grid_set_column_spacing(GTK_GRID(grid), 10);
    const char *names[] = {"App Center", "Settings", "File Hub", "Task Manager", "Backups", "Security", "Screenshot", "TV mode"};
    const char *modes[] = {"store", "settings", "filehub", "task-manager", "backup", "security", "capture", "tv"};
    for (int i=0;i<8;i++) { GtkWidget *b=button(names[i],NULL,G_CALLBACK(cb_launch_mode)); g_object_set_data_full(G_OBJECT(b),"om-mode",g_strdup(modes[i]),g_free); gtk_grid_attach(GTK_GRID(grid),b,i%2,i/2,1,1); }
    gtk_box_append(GTK_BOX(body), grid);
    status_label = label("Tip: type =12/3 to calculate without opening Calculator.", "muted"); gtk_box_append(GTK_BOX(body), status_label);
    gtk_window_set_child(GTK_WINDOW(w), root); gtk_window_present(GTK_WINDOW(w)); gtk_widget_grab_focus(e);
}

static void quick_action(GtkButton *button, gpointer user_data) {
    (void)user_data;
    const char *action = g_object_get_data(G_OBJECT(button), "om-action");
    char *wifi_on[] = {"nmcli", "radio", "wifi", "on", NULL};
    char *wifi_off[] = {"nmcli", "radio", "wifi", "off", NULL};
    char *bt_on[] = {"bluetoothctl", "power", "on", NULL};
    char *bt_off[] = {"bluetoothctl", "power", "off", NULL};
    char *lock[] = {"loginctl", "lock-session", NULL};
    if (g_strcmp0(action,"wifi-on")==0) command_async(wifi_on);
    else if (g_strcmp0(action,"wifi-off")==0) command_async(wifi_off);
    else if (g_strcmp0(action,"bt-on")==0) command_async(bt_on);
    else if (g_strcmp0(action,"bt-off")==0) command_async(bt_off);
    else if (g_strcmp0(action,"lock")==0) command_async(lock);
    else if (g_strcmp0(action,"tasks")==0) launch_mode("task-manager");
    else if (g_strcmp0(action,"settings")==0) launch_mode("settings");
    else if (g_strcmp0(action,"shot")==0) { char *argv[]={"fox-capture","screenshot",NULL}; command_async(argv); }
    else if (g_strcmp0(action,"record-start")==0) { char *argv[]={"fox-capture","record-start",NULL}; command_async(argv); }
    else if (g_strcmp0(action,"record-stop")==0) { char *argv[]={"fox-capture","record-stop",NULL}; command_async(argv); }
}
static GtkWidget *quick_button(const char *name,const char *action) {
    GtkWidget *b=button(name,NULL,G_CALLBACK(quick_action)); g_object_set_data_full(G_OBJECT(b),"om-action",g_strdup(action),g_free); return b;
}
static void build_quick_settings(void) {
    GtkWidget *w=new_window("Quick Settings",430,570); main_window=w;
    GtkWidget *body; GtkWidget *root=new_page("Quick settings","Fast controls for the current session",&body);
    GtkWidget *grid=gtk_grid_new(); gtk_grid_set_row_spacing(GTK_GRID(grid),8); gtk_grid_set_column_spacing(GTK_GRID(grid),8);
    GtkWidget *items[]={quick_button("Wi-Fi on","wifi-on"),quick_button("Wi-Fi off","wifi-off"),quick_button("Bluetooth on","bt-on"),quick_button("Bluetooth off","bt-off"),quick_button("Screenshot","shot"),quick_button("Start recording","record-start"),quick_button("Stop recording","record-stop"),quick_button("Task manager","tasks"),quick_button("Settings","settings"),quick_button("Lock session","lock")};
    for(int i=0;i<10;i++) gtk_grid_attach(GTK_GRID(grid),items[i],i%2,i/2,1,1);
    gtk_box_append(GTK_BOX(body),grid);
    gtk_box_append(GTK_BOX(body),label("Brightness and audio sliders require their hardware service integration. Screen capture uses grim; recording uses wf-recorder when installed.","muted"));
    gtk_window_set_child(GTK_WINDOW(w),root); gtk_window_present(GTK_WINDOW(w));
}


static void taskbar_preference_changed(GObject *object,GParamSpec *pspec,gpointer unused){
    (void)pspec;(void)unused;olfox_taskbar_set_autohide(gtk_switch_get_active(GTK_SWITCH(object)));
}
static void update_action(GtkButton *button, gpointer user_data) {
    (void)button; const char *action=user_data;
    char *argv_status[]={"fox-updatectl","status",NULL};
    char *argv_check[]={"fox-updatectl","check",NULL};
    char *argv_apply[]={"fox-updatectl","apply",NULL};
    if(g_strcmp0(action,"status")==0) command_async(argv_status);
    else if(g_strcmp0(action,"check")==0) command_async(argv_check);
    else if(g_strcmp0(action,"apply")==0) command_async(argv_apply);
}
static void build_settings(void) {
    GtkWidget *w=new_window("Settings",920,680); main_window=w;
    GtkWidget *body; GtkWidget *root=new_page("Settings","One place for your device, accounts, privacy and system updates",&body);
    GtkWidget *split=gtk_box_new(GTK_ORIENTATION_HORIZONTAL,14);
    GtkWidget *nav=box(GTK_ORIENTATION_VERTICAL,6); gtk_widget_set_size_request(nav,190,-1);
    const char *pages[]={"System & updates","Accounts","Privacy & security","Display & touch","Network & Bluetooth","Storage","Default apps","Accessibility"};
    for(int i=0;i<8;i++){GtkWidget *b=button(pages[i],NULL,NULL); if(i==0)gtk_widget_add_css_class(b,"primary");gtk_box_append(GTK_BOX(nav),b);}
    GtkWidget *right=box(GTK_ORIENTATION_VERTICAL,12); gtk_widget_set_hexpand(right,TRUE);
    gtk_box_append(GTK_BOX(right),card("System update","Operating-system updates are managed here, not in the application Store."));
    GtkWidget *actions=box(GTK_ORIENTATION_HORIZONTAL,8);
    GtkWidget *s=button("Status",NULL,NULL); g_signal_connect(s,"clicked",G_CALLBACK(update_action),(gpointer)"status");
    GtkWidget *c=button("Check for updates", "primary",NULL); g_signal_connect(c,"clicked",G_CALLBACK(update_action),(gpointer)"check");
    GtkWidget *a=button("Install downloaded update",NULL,NULL); g_signal_connect(a,"clicked",G_CALLBACK(update_action),(gpointer)"apply");
    gtk_box_append(GTK_BOX(actions),s);gtk_box_append(GTK_BOX(actions),c);gtk_box_append(GTK_BOX(actions),a);gtk_box_append(GTK_BOX(right),actions);
    gtk_box_append(GTK_BOX(right),card("Security","TPM2 status, Secure Boot, encryption and app permissions will be shown here when the system security broker is connected."));
    gtk_box_append(GTK_BOX(right),card("Accounts","Each account has separate browser, app, Windows and Android data. Administrator policies control who can install software."));
    gtk_box_append(GTK_BOX(right),card("Display","Refresh rate, scaling, night light, HDR and multi-monitor configuration are provided by the display service."));
    gtk_box_append(GTK_BOX(right),card("Storage","System slots are read-only. Disk Utility can inspect and resize supported olfoxOS partitions, not create arbitrary layouts."));
    GtkWidget *desktop_card = box(GTK_ORIENTATION_VERTICAL, 8); gtk_widget_add_css_class(desktop_card, "card");
    gtk_box_append(GTK_BOX(desktop_card), label("Desktop behaviour", "title"));
    GtkWidget *hide_row = box(GTK_ORIENTATION_HORIZONTAL, 12);
    GtkWidget *hide_label = label("Automatically hide the taskbar", NULL); gtk_widget_set_hexpand(hide_label, TRUE);
    GtkWidget *hide_switch = gtk_switch_new(); gtk_switch_set_active(GTK_SWITCH(hide_switch), olfox_taskbar_get_autohide());
    g_signal_connect(hide_switch, "notify::active", G_CALLBACK(taskbar_preference_changed), NULL);
    gtk_box_append(GTK_BOX(hide_row), hide_label); gtk_box_append(GTK_BOX(hide_row), hide_switch);
    gtk_box_append(GTK_BOX(desktop_card), hide_row);
    gtk_box_append(GTK_BOX(desktop_card), label("Window snapping and keyboard tiling are provided by the compositor. Touch mode follows the detected input devices.", "muted"));
    gtk_box_append(GTK_BOX(right), desktop_card);
    gtk_box_append(GTK_BOX(right), card("Cloud and account dashboard", "The website can publish releases and docs. Remote device management remains disabled until a separately hosted, authenticated control service is configured."));
    gtk_box_append(GTK_BOX(split),nav);gtk_box_append(GTK_BOX(split),right);gtk_box_append(GTK_BOX(body),split);
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}

static gboolean path_inside(const char *path,const char *root) {
    size_t n=strlen(root); return strncmp(path,root,n)==0 && (path[n]=='\0'||path[n]=='/');
}
static gboolean path_allowed(const char *path) {
    char resolved[PATH_MAX]; if(!realpath(path,resolved))return FALSE;
    const char *home=g_get_home_dir(); char *home_real=realpath(home,NULL);
    char *shared=g_build_filename("/data","shared",g_get_user_name(),NULL); char *shared_real=realpath(shared,NULL);
    gboolean ok=(home_real&&path_inside(resolved,home_real))||(shared_real&&path_inside(resolved,shared_real));
    free(home_real); free(shared_real); g_free(shared); return ok;
}
static void file_open_clicked(GtkButton *button,gpointer unused) {
    (void)unused; const char *path=g_object_get_data(G_OBJECT(button),"om-path");
    if(!path||!path_allowed(path)){set_status("Access denied: this file hub only opens your account's home and approved shared folders.");return;}
    if(g_file_test(path,G_FILE_TEST_IS_DIR)) { g_strlcpy(filehub_path,path,sizeof(filehub_path)); launch_mode("filehub"); return; }
    char *uri=g_filename_to_uri(path,NULL,NULL); if(uri){g_app_info_launch_default_for_uri(uri,NULL,NULL);g_free(uri);}
}
static void filehub_add_dir(GtkWidget *list,const char *path) {
    GError *err=NULL; GDir *dir=g_dir_open(path,0,&err);
    if(!dir){gtk_box_append(GTK_BOX(list),label(err?err->message:"Folder could not be opened","warning"));if(err)g_error_free(err);return;}
    const char *name; int count=0;
    while((name=g_dir_read_name(dir))!=NULL&&count<500){
        if(name[0]=='.')continue;
        char *full=g_build_filename(path,name,NULL);
        if(!path_allowed(full)){g_free(full);continue;}
        gboolean isdir=g_file_test(full,G_FILE_TEST_IS_DIR);
        char *shown=g_strdup_printf("%s  %s",isdir?"▣":"▤",name);
        GtkWidget *b=button(shown,NULL,G_CALLBACK(file_open_clicked));
        g_object_set_data_full(G_OBJECT(b),"om-path",full,g_free); gtk_box_append(GTK_BOX(list),b);
        g_free(shown);count++;
    }
    g_dir_close(dir);
}
static void filehub_home(GtkButton *button,gpointer data){(void)button;(void)data;g_strlcpy(filehub_path,g_get_home_dir(),sizeof(filehub_path));launch_mode("filehub");}
static void filehub_downloads(GtkButton *button,gpointer data){(void)button;(void)data;char *p=g_build_filename(g_get_home_dir(),"Downloads",NULL);g_strlcpy(filehub_path,p,sizeof(filehub_path));g_free(p);launch_mode("filehub");}
static void filehub_shared(GtkButton *button,gpointer data){(void)button;(void)data;char *p=g_build_filename("/data","shared",g_get_user_name(),NULL);if(!path_allowed(p)){set_status("The shared folder is not mounted or is not accessible.");g_free(p);return;}g_strlcpy(filehub_path,p,sizeof(filehub_path));g_free(p);launch_mode("filehub");}
static void build_filehub(void) {
    GtkWidget *w=new_window("File Hub",980,680);main_window=w;
    GtkWidget *body;GtkWidget *root=new_page("File Hub","Your files and approved shared locations. System partitions are not exposed here.",&body);
    GtkWidget *nav=box(GTK_ORIENTATION_HORIZONTAL,8);
    gtk_box_append(GTK_BOX(nav),button("Home",NULL,G_CALLBACK(filehub_home)));
    gtk_box_append(GTK_BOX(nav),button("Downloads",NULL,G_CALLBACK(filehub_downloads)));
    gtk_box_append(GTK_BOX(nav),button("Shared",NULL,G_CALLBACK(filehub_shared)));
    gtk_box_append(GTK_BOX(body),nav);
    const char *from_env=g_getenv("OLFOX_FILEHUB_PATH");
    if (from_env && *from_env) g_strlcpy(filehub_path,from_env,sizeof(filehub_path));
    const char *initial=filehub_path[0]?filehub_path:g_get_home_dir();
    if(!path_allowed(initial))initial=g_get_home_dir();
    g_strlcpy(filehub_path,initial,sizeof(filehub_path));
    gtk_box_append(GTK_BOX(body),label(filehub_path,"subtitle"));
    GtkWidget *s=scroller();GtkWidget *list=box(GTK_ORIENTATION_VERTICAL,5);filehub_add_dir(list,filehub_path);gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(s),list);gtk_box_append(GTK_BOX(body),s);
    gtk_box_append(GTK_BOX(body),label("The file hub is a scoped file portal, not a root filesystem browser. Applications receive file access through explicit grants.","muted"));
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}

static gboolean numeric_name(const char *s){if(!s||!*s)return FALSE;for(;*s;s++)if(*s<'0'||*s>'9')return FALSE;return TRUE;}
static void select_pid(GtkButton *b,gpointer unused){(void)unused;selected_pid=(pid_t)GPOINTER_TO_INT(g_object_get_data(G_OBJECT(b),"om-pid"));}
static void end_selected(GtkButton *b,gpointer unused){(void)b;(void)unused;if(selected_pid<=1){set_status("Select a user process first.");return;}if(kill(selected_pid,SIGTERM)==0)set_status("End-task signal sent. System services are protected by permissions.");else set_status(strerror(errno));}
static void build_task_manager(void) {
    GtkWidget *w=new_window("Task Manager",900,660);main_window=w;
    GtkWidget *body;GtkWidget *root=new_page("Task Manager","Review running processes and end an app that is not responding",&body);
    GtkWidget *top=box(GTK_ORIENTATION_HORIZONTAL,8);GtkWidget *end=button("End task", "danger",G_CALLBACK(end_selected));gtk_box_append(GTK_BOX(top),end);gtk_box_append(GTK_BOX(top),label("Only processes permitted to your account can be ended.","muted"));gtk_box_append(GTK_BOX(body),top);
    GtkWidget *s=scroller();GtkWidget *list=box(GTK_ORIENTATION_VERTICAL,3);
    DIR *d=opendir("/proc");struct dirent *de;int count=0;
    if(d){while((de=readdir(d))!=NULL&&count<400){if(!numeric_name(de->d_name))continue;pid_t pid=(pid_t)atoi(de->d_name);char path[PATH_MAX];snprintf(path,sizeof(path),"/proc/%s/comm",de->d_name);FILE *f=fopen(path,"r");if(!f)continue;char name[256]={0};if(!fgets(name,sizeof(name),f)){fclose(f);continue;}fclose(f);name[strcspn(name,"\n")]=0;char text[320];snprintf(text,sizeof(text),"PID %-7d  %s",pid,name);GtkWidget *row=button(text,NULL,G_CALLBACK(select_pid));g_object_set_data(G_OBJECT(row),"om-pid",GINT_TO_POINTER((int)pid));gtk_box_append(GTK_BOX(list),row);count++;}closedir(d);}
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(s),list);gtk_box_append(GTK_BOX(body),s);
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}

static void dialog_close(GtkDialog *dialog, gint response, gpointer unused) {
    (void)response; (void)unused; gtk_window_destroy(GTK_WINDOW(dialog));
}

static void show_command_result(const char *title, gboolean ok, const char *output) {
    GtkWidget *dialog = gtk_message_dialog_new(GTK_WINDOW(main_window), GTK_DIALOG_MODAL,
        ok ? GTK_MESSAGE_INFO : GTK_MESSAGE_ERROR, GTK_BUTTONS_OK, "%s", title);
    gtk_message_dialog_format_secondary_text(GTK_MESSAGE_DIALOG(dialog), "%s",
        output && *output ? output : (ok ? "Completed." : "No diagnostic output was returned."));
    g_signal_connect(dialog, "response", G_CALLBACK(dialog_close), NULL);
    gtk_window_present(GTK_WINDOW(dialog));
}

/* A backup passphrase is never put in argv or the environment. The temporary
 * file is private, short-lived, and removed immediately after the CLI exits. */
static gboolean run_backup_command(const char *verb, const char *path_a,
                                   const char *path_b, const char *password,
                                   char **output) {
    if (!password || strlen(password) < 12) {
        if (output) *output = g_strdup("Use a passphrase containing at least 12 characters.");
        return FALSE;
    }
    char *tmp_path = NULL;
    GError *err = NULL;
    int fd = g_file_open_tmp("olfox-backup-key-XXXXXX", &tmp_path, &err);
    if (fd < 0) {
        if (output) *output = g_strdup(err ? err->message : "Could not create a private passphrase file.");
        if (err) g_error_free(err);
        g_free(tmp_path);
        return FALSE;
    }
    (void)fchmod(fd, 0600);
    size_t password_len = strlen(password);
    ssize_t written = write(fd, password, password_len);
    gboolean stored = written >= 0 && (size_t)written == password_len && fsync(fd) == 0;
    close(fd);
    if (!stored) {
        if (output) *output = g_strdup("Could not securely write the temporary passphrase file.");
        g_unlink(tmp_path);
        g_free(tmp_path);
        return FALSE;
    }
    char *argv_create[] = {"fox-backup", "create", "--source", (char *)path_a,
        "--out", (char *)path_b, "--passphrase-file", tmp_path, NULL};
    char *argv_restore[] = {"fox-backup", "restore", "--file", (char *)path_a,
        "--destination", (char *)path_b, "--passphrase-file", tmp_path, NULL};
    gboolean ok = command_capture(g_strcmp0(verb, "create") == 0 ? argv_create : argv_restore, output);
    g_unlink(tmp_path);
    g_free(tmp_path);
    return ok;
}

static void backup_create_clicked(GtkButton *button, gpointer unused) {
    (void)button; (void)unused;
    const char *source = gtk_editable_get_text(GTK_EDITABLE(backup_source_entry));
    const char *archive = gtk_editable_get_text(GTK_EDITABLE(backup_archive_entry));
    const char *password = gtk_editable_get_text(GTK_EDITABLE(backup_password_entry));
    if (!source || !*source || !archive || !*archive) {
        show_command_result("Choose a source folder and a backup file", FALSE, "Both paths are required.");
        return;
    }
    char *out = NULL;
    gboolean ok = run_backup_command("create", source, archive, password, &out);
    gtk_editable_set_text(GTK_EDITABLE(backup_password_entry), "");
    show_command_result(ok ? "Encrypted backup created" : "Backup could not be created", ok, out);
    g_free(out);
}

static void backup_restore_clicked(GtkButton *button, gpointer unused) {
    (void)button; (void)unused;
    const char *archive = gtk_editable_get_text(GTK_EDITABLE(backup_archive_entry));
    const char *destination = gtk_editable_get_text(GTK_EDITABLE(backup_restore_target_entry));
    const char *password = gtk_editable_get_text(GTK_EDITABLE(backup_password_entry));
    if (!archive || !*archive || !destination || !*destination) {
        show_command_result("Choose a backup and a new destination", FALSE, "Both paths are required. Restore never overwrites an existing destination.");
        return;
    }
    char *out = NULL;
    gboolean ok = run_backup_command("restore", archive, destination, password, &out);
    gtk_editable_set_text(GTK_EDITABLE(backup_password_entry), "");
    show_command_result(ok ? "Backup restored" : "Restore could not be completed", ok, out);
    g_free(out);
}

static void backup_info_clicked(GtkButton *button, gpointer unused) {
    (void)button; (void)unused;
    const char *archive = gtk_editable_get_text(GTK_EDITABLE(backup_archive_entry));
    if (!archive || !*archive) {
        show_command_result("Select a backup file", FALSE, "Enter the path to a .foxbackup file.");
        return;
    }
    char *argv[] = {"fox-backup", "info", "--file", (char *)archive, NULL};
    char *out = NULL; gboolean ok = command_capture(argv, &out);
    show_command_result(ok ? "Backup details" : "Backup could not be inspected", ok, out);
    g_free(out);
}

static void build_backup(void) {
    GtkWidget *w = new_window("olfoxOS Backup", 900, 680); main_window = w;
    GtkWidget *body; GtkWidget *root = new_page("Backup & Restore",
        "Encrypted, user-data-only snapshots. System images, boot files and partitions are never included.", &body);
    GtkWidget *create = box(GTK_ORIENTATION_VERTICAL, 8); gtk_widget_add_css_class(create, "card");
    gtk_box_append(GTK_BOX(create), label("Create a backup", "title"));
    backup_source_entry = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(backup_source_entry), "Folder to back up, e.g. /home/you/Documents");
    backup_archive_entry = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(backup_archive_entry), "Backup file, e.g. /home/you/Backups/olfox.foxbackup");
    backup_password_entry = gtk_password_entry_new(); gtk_password_entry_set_placeholder_text(GTK_PASSWORD_ENTRY(backup_password_entry), "Backup passphrase (12 characters minimum)");
    gtk_box_append(GTK_BOX(create), backup_source_entry); gtk_box_append(GTK_BOX(create), backup_archive_entry); gtk_box_append(GTK_BOX(create), backup_password_entry);
    gtk_box_append(GTK_BOX(create), button("Create encrypted backup", "primary", G_CALLBACK(backup_create_clicked)));
    gtk_box_append(GTK_BOX(body), create);
    GtkWidget *restore = box(GTK_ORIENTATION_VERTICAL, 8); gtk_widget_add_css_class(restore, "card");
    gtk_box_append(GTK_BOX(restore), label("Restore a backup", "title"));
    backup_restore_target_entry = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(backup_restore_target_entry), "New, empty destination folder");
    gtk_box_append(GTK_BOX(restore), backup_restore_target_entry);
    GtkWidget *actions = box(GTK_ORIENTATION_HORIZONTAL, 8);
    gtk_box_append(GTK_BOX(actions), button("Inspect backup", NULL, G_CALLBACK(backup_info_clicked)));
    gtk_box_append(GTK_BOX(actions), button("Restore into new folder", "primary", G_CALLBACK(backup_restore_clicked)));
    gtk_box_append(GTK_BOX(restore), actions); gtk_box_append(GTK_BOX(body), restore);
    backup_status_label = label("Safety: restores refuse existing destinations. Keep a second copy of important backups on separate storage. Cloud sync is a separate, opt-in data feature.", "warning");
    gtk_box_append(GTK_BOX(body), backup_status_label);
    gtk_window_set_child(GTK_WINDOW(w), root); gtk_window_present(GTK_WINDOW(w));
}

static void security_refresh_clicked(GtkButton *button, gpointer unused) {
    (void)button; (void)unused;
    char *argv[] = {"fox-perms", "list", NULL};
    char *out = NULL; gboolean ok = command_capture(argv, &out);
    if (security_buffer) gtk_text_buffer_set_text(security_buffer, out ? out : "", -1);
    if (!ok) set_status(out ? out : "Could not read the permission list.");
    g_free(out);
}

static void security_change_clicked(GtkButton *button, gpointer unused) {
    (void)unused;
    const char *verb = g_object_get_data(G_OBJECT(button), "fox-perm-verb");
    const char *app_id = gtk_editable_get_text(GTK_EDITABLE(security_app_entry));
    const char *permission = gtk_editable_get_text(GTK_EDITABLE(security_permission_entry));
    if (!app_id || !*app_id || !permission || !*permission) {
        set_status("Enter an app ID and a permission name."); return;
    }
    char *argv[] = {"fox-perms", (char *)(verb ? verb : "grant"), "--app", (char *)app_id,
        "--permission", (char *)permission, NULL};
    char *out = NULL; gboolean ok = command_capture(argv, &out);
    set_status(out ? out : (ok ? "Permission updated." : "Permission update failed."));
    g_free(out); security_refresh_clicked(NULL, NULL);
}

static void build_security(void) {
    GtkWidget *w = new_window("olfoxOS Security", 920, 680); main_window = w;
    GtkWidget *body; GtkWidget *root = new_page("App permissions & security",
        "Third-party apps run without system privileges. Grants are per account and can be revoked.", &body);
    gtk_box_append(GTK_BOX(body), card("System access is not an app permission",
        "No store app can request root, kernel, account administration, repository management or storage-formatting access. Built-in Olfox uses a narrow system broker, not an unrestricted root shell."));
    GtkWidget *form = gtk_grid_new(); gtk_grid_set_row_spacing(GTK_GRID(form), 8); gtk_grid_set_column_spacing(GTK_GRID(form), 8);
    security_app_entry = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(security_app_entry), "App ID, e.g. com.example.editor");
    security_permission_entry = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(security_permission_entry), "Permission, e.g. files.read-selected");
    gtk_grid_attach(GTK_GRID(form), label("App", NULL), 0, 0, 1, 1); gtk_grid_attach(GTK_GRID(form), security_app_entry, 1, 0, 1, 1);
    gtk_grid_attach(GTK_GRID(form), label("Permission", NULL), 0, 1, 1, 1); gtk_grid_attach(GTK_GRID(form), security_permission_entry, 1, 1, 1, 1);
    gtk_box_append(GTK_BOX(body), form);
    GtkWidget *actions = box(GTK_ORIENTATION_HORIZONTAL, 8);
    GtkWidget *grant = button("Allow for this account", "primary", NULL);
    g_object_set_data_full(G_OBJECT(grant), "fox-perm-verb", g_strdup("grant"), g_free);
    g_signal_connect(grant, "clicked", G_CALLBACK(security_change_clicked), NULL);
    GtkWidget *revoke = button("Revoke", "danger", NULL);
    g_object_set_data_full(G_OBJECT(revoke), "fox-perm-verb", g_strdup("revoke"), g_free);
    g_signal_connect(revoke, "clicked", G_CALLBACK(security_change_clicked), NULL);
    gtk_box_append(GTK_BOX(actions), grant); gtk_box_append(GTK_BOX(actions), revoke);
    gtk_box_append(GTK_BOX(actions), button("Refresh", NULL, G_CALLBACK(security_refresh_clicked)));
    gtk_box_append(GTK_BOX(body), actions);
    GtkWidget *scroll = scroller(); GtkWidget *view = gtk_text_view_new(); gtk_text_view_set_editable(GTK_TEXT_VIEW(view), FALSE);
    gtk_text_view_set_monospace(GTK_TEXT_VIEW(view), TRUE); security_buffer = gtk_text_view_get_buffer(GTK_TEXT_VIEW(view));
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), view); gtk_box_append(GTK_BOX(body), scroll);
    gtk_box_append(GTK_BOX(body), label("These controls manage user-level grants only. System broker policy, SELinux enforcement and verified boot must be enabled and audited in the installed image before this is a production security boundary.", "warning"));
    gtk_window_set_child(GTK_WINDOW(w), root); gtk_window_present(GTK_WINDOW(w)); security_refresh_clicked(NULL, NULL);
}


static void notes_save_clicked(GtkButton *button, gpointer unused) {
    (void)button; (void)unused;
    GtkTextIter start, end;
    GtkTextBuffer *buffer = gtk_text_view_get_buffer(GTK_TEXT_VIEW(notes_view));
    gtk_text_buffer_get_bounds(buffer, &start, &end);
    char *text = gtk_text_buffer_get_text(buffer, &start, &end, FALSE);
    char *directory = g_build_filename(g_get_user_data_dir(), "olfoxos", "notes", NULL);
    char *path = g_build_filename(directory, "quick-note.md", NULL);
    if (g_mkdir_with_parents(directory, 0700) != 0) {
        gtk_label_set_text(GTK_LABEL(notes_status), "Could not create the private notes folder.");
    } else if (!g_file_set_contents(path, text, -1, NULL) || g_chmod(path, 0600) != 0) {
        gtk_label_set_text(GTK_LABEL(notes_status), "Could not save this note.");
    } else {
        gtk_label_set_text(GTK_LABEL(notes_status), "Saved privately for this account.");
    }
    g_free(text); g_free(path); g_free(directory);
}
static void build_notes(void) {
    GtkWidget *w = new_window("olfoxOS Notes", 820, 650); main_window = w;
    GtkWidget *body; GtkWidget *root = new_page("Quick notes", "A private scratchpad stored inside this account's data folder.", &body);
    notes_view = gtk_text_view_new();
    gtk_text_view_set_wrap_mode(GTK_TEXT_VIEW(notes_view), GTK_WRAP_WORD_CHAR);
    gtk_widget_set_vexpand(notes_view, TRUE);
    GtkWidget *scroll = scroller(); gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), notes_view);
    gtk_box_append(GTK_BOX(body), scroll);
    notes_status = label("Notes are stored per account with file permissions set to 0600.", "muted");
    gtk_box_append(GTK_BOX(body), notes_status);
    GtkWidget *save = button("Save note", "primary", G_CALLBACK(notes_save_clicked));
    gtk_box_append(GTK_BOX(body), save);
    char *path = g_build_filename(g_get_user_data_dir(), "olfoxos", "notes", "quick-note.md", NULL);
    char *contents = NULL; gsize length = 0;
    if (g_file_get_contents(path, &contents, &length, NULL)) {
        gtk_text_buffer_set_text(gtk_text_view_get_buffer(GTK_TEXT_VIEW(notes_view)), contents, (gint)length);
        g_free(contents);
    }
    g_free(path);
    gtk_window_set_child(GTK_WINDOW(w), root); gtk_window_present(GTK_WINDOW(w));
}

static void build_quick_menu(void) {
    GtkWidget *w = new_window("olfoxOS Quick Menu", 500, 520); main_window = w;
    GtkWidget *body; GtkWidget *root = new_page("Quick menu", "Session controls and emergency shortcuts", &body);
    GtkWidget *grid = gtk_grid_new(); gtk_grid_set_row_spacing(GTK_GRID(grid), 10); gtk_grid_set_column_spacing(GTK_GRID(grid), 10);
    const char *names[] = {"Task Manager", "Settings", "App Center", "Backups", "Security", "Quick Settings", "Lock session", "Screenshot"};
    const char *modes[] = {"task-manager", "settings", "store", "backup", "security", "quick-settings", "lock", "capture"};
    for (int i = 0; i < 8; i++) {
        GtkWidget *b = button(names[i], NULL, G_CALLBACK(cb_launch_mode));
        g_object_set_data_full(G_OBJECT(b), "om-mode", g_strdup(modes[i]), g_free);
        gtk_grid_attach(GTK_GRID(grid), b, i % 2, i / 2, 1, 1);
    }
    gtk_box_append(GTK_BOX(body), grid);
    gtk_box_append(GTK_BOX(body), label("Power actions are delegated to the session manager. The quick menu does not expose a root terminal or unrestricted system controls.", "muted"));
    gtk_window_set_child(GTK_WINDOW(w), root); gtk_window_present(GTK_WINDOW(w));
}
static void installer_plan(GtkButton *button,gpointer unused) {
    (void)button;(void)unused;
    GtkWidget *dialog=gtk_message_dialog_new(GTK_WINDOW(main_window),GTK_DIALOG_MODAL,GTK_MESSAGE_WARNING,GTK_BUTTONS_OK,"The disk planner is read-only in this source release.");
    gtk_message_dialog_format_secondary_text(GTK_MESSAGE_DIALOG(dialog),"olfoxOS 1.0 does not ship a disk writer or a signed system image. No partition will be changed. Use 'fox-layout --disk-gib 128' to inspect a proposed layout only.");
    g_signal_connect(dialog,"response",G_CALLBACK(dialog_close),NULL);gtk_window_present(GTK_WINDOW(dialog));
}
static void cb_launch_live(GtkButton *button, gpointer unused) { (void)button; (void)unused; launch_mode("shell"); }
static void create_support_bundle(GtkButton *button,gpointer unused){
    (void)button;(void)unused;
    GDateTime *now=g_date_time_new_now_local();
    char *stamp=g_date_time_format(now,"%Y%m%d-%H%M%S");
    char *downloads=g_build_filename(g_get_home_dir(),"Downloads",NULL);
    char *name=g_strdup_printf("olfoxOS-support-%s.tar.gz",stamp);
    char *path=g_build_filename(downloads,name,NULL);
    g_mkdir_with_parents(downloads,0700);
    char *argv[]={"fox-doctor","--out",path,NULL};
    char *output=NULL;gboolean ok=command_capture(argv,&output);
    GtkWidget *dialog=gtk_message_dialog_new(GTK_WINDOW(main_window),GTK_DIALOG_MODAL,ok?GTK_MESSAGE_INFO:GTK_MESSAGE_ERROR,GTK_BUTTONS_OK,ok?"Support bundle created":"Could not create support bundle");
    gtk_message_dialog_format_secondary_text(GTK_MESSAGE_DIALOG(dialog),"%s\n\nReview the archive before sharing. Automatic redaction cannot detect every private value.",output?output:path);
    g_signal_connect(dialog,"response",G_CALLBACK(dialog_close),NULL);gtk_window_present(GTK_WINDOW(dialog));
    g_free(output);g_free(path);g_free(name);g_free(downloads);g_free(stamp);g_date_time_unref(now);
}
static void build_installer(void) {
    GtkWidget *w=new_window("olfoxOS Installer",1020,700);main_window=w;
    GtkWidget *body;GtkWidget *root=new_page("Install olfoxOS","Choose what you need. The live environment remains usable while you inspect options.",&body);
    GtkWidget *grid=gtk_grid_new();gtk_grid_set_row_spacing(GTK_GRID(grid),12);gtk_grid_set_column_spacing(GTK_GRID(grid),12);
    GtkWidget *re=card("Reinstall","Choose a target disk. A valid existing Data partition is retained automatically. Custom partition editing is not offered.");
    GtkWidget *repair=card("Repair","Run optional diagnostics, inspect copied warnings and restore the system slot without formatting user data.");
    GtkWidget *test=card("Test","Use the live desktop and hardware checks without installing.");
    GtkWidget *reset=card("Reset","Reset user data only. This is separate from system repair and requires a deliberate confirmation.");
    GtkWidget *b1=button("Choose disk", "primary",G_CALLBACK(installer_plan));
    GtkWidget *b2=button("Create support bundle",NULL,G_CALLBACK(create_support_bundle));
    GtkWidget *b3=button("Open live desktop",NULL,G_CALLBACK(cb_launch_live));
    GtkWidget *b4=button("Reset is unavailable in this build", "danger",NULL);gtk_widget_set_sensitive(b4,FALSE);
    gtk_box_append(GTK_BOX(re),b1);gtk_box_append(GTK_BOX(repair),b2);gtk_box_append(GTK_BOX(test),b3);gtk_box_append(GTK_BOX(reset),b4);
    gtk_grid_attach(GTK_GRID(grid),re,0,0,1,1);gtk_grid_attach(GTK_GRID(grid),repair,1,0,1,1);gtk_grid_attach(GTK_GRID(grid),test,0,1,1,1);gtk_grid_attach(GTK_GRID(grid),reset,1,1,1,1);gtk_box_append(GTK_BOX(body),grid);
    gtk_box_append(GTK_BOX(body),label("Not a release installer yet: the image deployment, disk writer, encrypted-data setup and recovery-image creation are not included. This UI cannot install or erase a disk.","warning"));
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}

static void build_recovery(void) {
    GtkWidget *w=new_window("olfoxOS Recovery",900,650);main_window=w;
    GtkWidget *body;GtkWidget *root=new_page("Recovery","Repair the operating system without mixing it with personal-data reset",&body);
    gtk_box_append(GTK_BOX(body),card("Diagnostics","Collect boot, storage, service, network and hardware summaries. Support bundles are copyable and should be reviewed before sharing."));
    gtk_box_append(GTK_BOX(body),button("Create support bundle",NULL,G_CALLBACK(create_support_bundle)));
    gtk_box_append(GTK_BOX(body),card("Rollback","Switch to the previous verified System slot. Requires the boot deployment service, which is not yet integrated."));
    gtk_box_append(GTK_BOX(body),card("Reinstall system","Replace the System slot using the signed recovery image while keeping Data. Recovery image writer is not yet present."));
    gtk_box_append(GTK_BOX(body),card("Reset user data","Separate destructive operation. It must not be used as a repair shortcut and is unavailable in this development build."));
    gtk_box_append(GTK_BOX(body),label("Recovery UI is a working design surface; recovery partition population, signed image verification and restore execution remain integration work.","warning"));
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}

static void save_welcome(GtkButton *button,gpointer data){
    (void)button; (void)data; GtkWidget **widgets=welcome_widgets;
    const char *name=gtk_editable_get_text(GTK_EDITABLE(widgets[0]));
    const char *user=gtk_editable_get_text(GTK_EDITABLE(widgets[1]));
    guint theme=gtk_drop_down_get_selected(GTK_DROP_DOWN(widgets[2]));
    const char *themes[]={"dark","light","system"};
    const char *locks[]={"1","5","10","15","30"};
    const char *locales[]={"nl_BE.UTF-8","en_US.UTF-8","fr_BE.UTF-8"};
    const char *keyboards[]={"be","us"};
    const char *touch_modes[]={"auto","desktop","tablet"};
    const char *backup_days[]={"0","7","14","30","90"};
    guint lock_choice=gtk_drop_down_get_selected(GTK_DROP_DOWN(widgets[7]));
    guint locale_choice=gtk_drop_down_get_selected(GTK_DROP_DOWN(widgets[8]));
    guint keyboard_choice=gtk_drop_down_get_selected(GTK_DROP_DOWN(widgets[9]));
    guint touch_choice=gtk_drop_down_get_selected(GTK_DROP_DOWN(widgets[10]));
    guint backup_choice=gtk_drop_down_get_selected(GTK_DROP_DOWN(widgets[12]));
    char *argv[]={"fox-firstboot","--name",(char *)name,"--username",(char *)user,
        "--theme",(char *)themes[theme<3?theme:0],
        "--telemetry",gtk_check_button_get_active(GTK_CHECK_BUTTON(widgets[3]))?"true":"false",
        "--personalized-ads",gtk_check_button_get_active(GTK_CHECK_BUTTON(widgets[4]))?"true":"false",
        "--taskbar-auto-hide",gtk_check_button_get_active(GTK_CHECK_BUTTON(widgets[5]))?"true":"false",
        "--cloud-sync",gtk_check_button_get_active(GTK_CHECK_BUTTON(widgets[6]))?"true":"false",
        "--auto-lock-minutes",(char *)locks[lock_choice<5?lock_choice:1],
        "--locale",(char *)locales[locale_choice<3?locale_choice:0],
        "--keyboard",(char *)keyboards[keyboard_choice<2?keyboard_choice:0],
        "--touch-mode",(char *)touch_modes[touch_choice<3?touch_choice:0],
        "--reduced-motion",gtk_check_button_get_active(GTK_CHECK_BUTTON(widgets[11]))?"true":"false",
        "--backup-reminder-days",(char *)backup_days[backup_choice<5?backup_choice:1],NULL};
    char *out=NULL;command_capture(argv,&out);set_status(out?out:"Preferences saved");g_free(out);
}
static void build_welcome(void) {
    GtkWidget *w=new_window("Welcome to olfoxOS",820,760);main_window=w;
    GtkWidget *body;GtkWidget *root=new_page("Welcome to olfoxOS","A few first-run choices. Privacy and cloud sync are opt-in, and everything can be changed later.",&body);
    GtkWidget *name=gtk_entry_new();gtk_entry_set_placeholder_text(GTK_ENTRY(name),"Display name");gtk_box_append(GTK_BOX(body),label("Your name",NULL));gtk_box_append(GTK_BOX(body),name);
    GtkWidget *user=gtk_entry_new();gtk_entry_set_placeholder_text(GTK_ENTRY(user),"username");gtk_box_append(GTK_BOX(body),label("Profile username preference",NULL));gtk_box_append(GTK_BOX(body),user);
    const char *themes[]={"Dark","Light","Follow system",NULL};GtkWidget *theme=gtk_drop_down_new_from_strings(themes);gtk_box_append(GTK_BOX(body),label("Appearance",NULL));gtk_box_append(GTK_BOX(body),theme);
    GtkWidget *telemetry=gtk_check_button_new_with_label("Allow optional diagnostic uploads");
    GtkWidget *ads=gtk_check_button_new_with_label("Allow personalized app recommendations");
    GtkWidget *autohide=gtk_check_button_new_with_label("Automatically hide the taskbar");gtk_check_button_set_active(GTK_CHECK_BUTTON(autohide),TRUE);
    GtkWidget *cloud=gtk_check_button_new_with_label("Enable optional encrypted user-data cloud sync");
    gtk_check_button_set_active(GTK_CHECK_BUTTON(telemetry),FALSE);gtk_check_button_set_active(GTK_CHECK_BUTTON(ads),FALSE);gtk_check_button_set_active(GTK_CHECK_BUTTON(cloud),FALSE);
    gtk_box_append(GTK_BOX(body),label("Privacy",NULL));gtk_box_append(GTK_BOX(body),telemetry);gtk_box_append(GTK_BOX(body),ads);gtk_box_append(GTK_BOX(body),cloud);
    gtk_box_append(GTK_BOX(body),label("Desktop preferences",NULL));gtk_box_append(GTK_BOX(body),autohide);
    const char *lock_choices[]={"1 minute","5 minutes","10 minutes","15 minutes","30 minutes",NULL};
    GtkWidget *lock=gtk_drop_down_new_from_strings(lock_choices);gtk_drop_down_set_selected(GTK_DROP_DOWN(lock),1);
    gtk_box_append(GTK_BOX(body),label("Automatically lock after",NULL));gtk_box_append(GTK_BOX(body),lock);
    const char *locale_choices[]={"Nederlands (België)","English (United States)","Français (Belgique)",NULL};
    GtkWidget *locale=gtk_drop_down_new_from_strings(locale_choices);gtk_box_append(GTK_BOX(body),label("Display language",NULL));gtk_box_append(GTK_BOX(body),locale);
    const char *keyboard_choices[]={"Belgian AZERTY","US QWERTY",NULL};
    GtkWidget *keyboard=gtk_drop_down_new_from_strings(keyboard_choices);gtk_box_append(GTK_BOX(body),label("Keyboard layout",NULL));gtk_box_append(GTK_BOX(body),keyboard);
    const char *touch_choices[]={"Automatic","Desktop controls","Tablet controls",NULL};
    GtkWidget *touch=gtk_drop_down_new_from_strings(touch_choices);gtk_box_append(GTK_BOX(body),label("Touch and pointer mode",NULL));gtk_box_append(GTK_BOX(body),touch);
    GtkWidget *motion=gtk_check_button_new_with_label("Reduce nonessential animations");gtk_check_button_set_active(GTK_CHECK_BUTTON(motion),TRUE);gtk_box_append(GTK_BOX(body),motion);
    const char *backup_choices[]={"No reminder","Every week","Every two weeks","Every month","Every three months",NULL};
    GtkWidget *backup=gtk_drop_down_new_from_strings(backup_choices);gtk_drop_down_set_selected(GTK_DROP_DOWN(backup),1);gtk_box_append(GTK_BOX(body),label("Backup reminder",NULL));gtk_box_append(GTK_BOX(body),backup);
    gtk_box_append(GTK_BOX(body),label("Cloud sync starts disabled. Only selected user data may sync. System files, operating-system updates and recovery images are never included.","muted"));
    gtk_box_append(GTK_BOX(body),label("Essential security updates remain separate from the app store and personalization settings.","muted"));
    welcome_widgets[0]=name; welcome_widgets[1]=user; welcome_widgets[2]=theme; welcome_widgets[3]=telemetry; welcome_widgets[4]=ads; welcome_widgets[5]=autohide; welcome_widgets[6]=cloud; welcome_widgets[7]=lock; welcome_widgets[8]=locale; welcome_widgets[9]=keyboard; welcome_widgets[10]=touch; welcome_widgets[11]=motion; welcome_widgets[12]=backup;
    GtkWidget *save=button("Save preferences", "primary",NULL);g_signal_connect(save,"clicked",G_CALLBACK(save_welcome),NULL);gtk_box_append(GTK_BOX(body),save);
    status_label=label("The account-creation service is separate; this page saves your per-user preferences.","muted");gtk_box_append(GTK_BOX(body),status_label);
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}

static void store_install(GtkButton *button,gpointer unused){
    (void)unused;
    const char *id=g_object_get_data(G_OBJECT(button),"fox-app-id");
    if(!id){set_status("No app selected.");return;}
    char *argv[]={"fox-store","install","--id",(char *)id,NULL};
    char *out=NULL; gboolean ok=command_capture(argv,&out);
    GtkWidget *dialog=gtk_message_dialog_new(GTK_WINDOW(main_window),GTK_DIALOG_MODAL,ok?GTK_MESSAGE_INFO:GTK_MESSAGE_ERROR,GTK_BUTTONS_OK,ok?"App installed for this account":"App installation failed");
    gtk_message_dialog_format_secondary_text(GTK_MESSAGE_DIALOG(dialog),"%s\n\nShared package installation requires administrator authorization. The app itself remains unprivileged and its data stays per-account.",out?out:"No output.");
    g_signal_connect(dialog,"response",G_CALLBACK(dialog_close),NULL);gtk_window_present(GTK_WINDOW(dialog));g_free(out);
}
static void store_add_flatpak(GtkWidget *parent,const char *id,const char *name,const char *description){
    GtkWidget *row=box(GTK_ORIENTATION_HORIZONTAL,12);gtk_widget_add_css_class(row,"card");
    GtkWidget *detail=box(GTK_ORIENTATION_VERTICAL,4);gtk_widget_set_hexpand(detail,TRUE);
    gtk_box_append(GTK_BOX(detail),label(name,"title"));gtk_box_append(GTK_BOX(detail),label(description,"muted"));
    GtkWidget *install=button("Install for me","primary",G_CALLBACK(store_install));g_object_set_data_full(G_OBJECT(install),"fox-app-id",g_strdup(id),g_free);
    gtk_box_append(GTK_BOX(row),detail);gtk_box_append(GTK_BOX(row),install);gtk_box_append(GTK_BOX(parent),row);
}
static void android_apk_response(GtkNativeDialog *dialog,gint response,gpointer unused){
    (void)unused;
    if(response==GTK_RESPONSE_ACCEPT){GFile *file=gtk_file_chooser_get_file(GTK_FILE_CHOOSER(dialog));if(file){char *path=g_file_get_path(file);if(path){char *argv[]={"fox-store","install-apk","--file",path,NULL};command_async(argv);g_free(path);}g_object_unref(file);}}
    g_object_unref(dialog);
}
static void store_choose_apk(GtkButton *button,gpointer unused){
    (void)button;(void)unused;
    GtkFileChooserNative *chooser=gtk_file_chooser_native_new("Choose an Android APK",GTK_WINDOW(main_window),GTK_FILE_CHOOSER_ACTION_OPEN,"Install","Cancel");
    GtkFileFilter *filter=gtk_file_filter_new();gtk_file_filter_set_name(filter,"Android packages (*.apk)");gtk_file_filter_add_pattern(filter,"*.apk");gtk_file_chooser_add_filter(GTK_FILE_CHOOSER(chooser),filter);
    g_signal_connect(chooser,"response",G_CALLBACK(android_apk_response),NULL);gtk_native_dialog_show(GTK_NATIVE_DIALOG(chooser));
}
static void store_open_play_clicked(GtkButton *button, gpointer unused) {
    (void)button; (void)unused;
    char *argv[] = {"fox-store", "open-playstore", NULL};
    command_async(argv);
}
static void build_store(void) {
    GtkWidget *w=new_window("olfoxOS App Center",1020,760);main_window=w;
    GtkWidget *body;GtkWidget *root=new_page("App Center","One place for Linux, Windows and Android apps. Operating-system updates stay in Settings.",&body);
    GtkWidget *search=gtk_entry_new();gtk_entry_set_placeholder_text(GTK_ENTRY(search),"Search the catalogue");gtk_box_append(GTK_BOX(body),search);
    GtkWidget *grid=gtk_grid_new();gtk_grid_set_row_spacing(GTK_GRID(grid),12);gtk_grid_set_column_spacing(GTK_GRID(grid),12);
    GtkWidget *linux=box(GTK_ORIENTATION_VERTICAL,10);gtk_widget_set_hexpand(linux,TRUE);
    gtk_box_append(GTK_BOX(linux),label("Linux apps", "title"));
    store_add_flatpak(linux,"org.mozilla.firefox","Firefox","Alternative browser. Olfox remains the system web and web-app browser.");
    store_add_flatpak(linux,"org.libreoffice.LibreOffice","LibreOffice","Documents, spreadsheets and presentations.");
    store_add_flatpak(linux,"org.gimp.GIMP","GIMP","Image editing and graphics.");
    store_add_flatpak(linux,"io.mpv.Mpv","mpv","Lightweight video and audio player.");
    GtkWidget *android=box(GTK_ORIENTATION_VERTICAL,10);gtk_widget_set_hexpand(android,TRUE);
    gtk_box_append(GTK_BOX(android),label("Android apps", "title"));
    gtk_box_append(GTK_BOX(android),card("Google Play website","Browse Google Play inside Olfox. The website itself cannot install Android packages into Waydroid; installation uses a local APK and Android package verification."));
    GtkWidget *play=button("Open Google Play in Olfox",NULL,G_CALLBACK(store_open_play_clicked));
    GtkWidget *apk=button("Install an APK", "primary",G_CALLBACK(store_choose_apk));
    gtk_box_append(GTK_BOX(android),play);gtk_box_append(GTK_BOX(android),apk);
    gtk_box_append(GTK_BOX(android),label("Windows apps", "title"));
    gtk_box_append(GTK_BOX(android),card("Wine / Proton","Windows applications use isolated per-app prefixes and the compatibility launcher. Some applications, drivers and protected games will not work."));
    gtk_grid_attach(GTK_GRID(grid),linux,0,0,1,1);gtk_grid_attach(GTK_GRID(grid),android,1,0,1,1);gtk_box_append(GTK_BOX(body),grid);
    gtk_box_append(GTK_BOX(body),label("Third-party apps never receive system permissions. Shared Flatpak installs require a separate administrator authorization step. OMPK archives require a trusted repository signature; the OMPK payload runner is not enabled in this build.","warning"));
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}
static void vm_action(GtkButton *button, gpointer unused) {
    (void)unused;
    const char *action = g_object_get_data(G_OBJECT(button), "om-vm-action");
    const char *name = gtk_editable_get_text(GTK_EDITABLE(vm_name_entry));
    if (g_strcmp0(action, "list") == 0) {
        char *argv[] = {"fox-vmctl", "list", NULL};
        char *out = NULL; command_capture(argv, &out);
        gtk_label_set_text(GTK_LABEL(vm_output_label), out ? out : "No output."); g_free(out); return;
    }
    if (!name || !*name) { gtk_label_set_text(GTK_LABEL(vm_output_label), "Enter a VM name first."); return; }
    if (g_strcmp0(action, "create") == 0) {
        const char *iso = gtk_editable_get_text(GTK_EDITABLE(vm_iso_entry));
        char cpus[16], memory[16], disk[16];
        g_snprintf(cpus, sizeof(cpus), "%d", gtk_spin_button_get_value_as_int(GTK_SPIN_BUTTON(vm_cpu_spin)));
        g_snprintf(memory, sizeof(memory), "%d", gtk_spin_button_get_value_as_int(GTK_SPIN_BUTTON(vm_memory_spin)));
        g_snprintf(disk, sizeof(disk), "%d", gtk_spin_button_get_value_as_int(GTK_SPIN_BUTTON(vm_disk_spin)));
        char *argv[13] = {"fox-vmctl", "create", "--name", (char *)name, "--cpus", cpus, "--memory", memory, "--disk", disk, NULL, NULL, NULL};
        if (iso && *iso) { argv[10] = "--iso"; argv[11] = (char *)iso; }
        char *out = NULL; command_capture(argv, &out);
        gtk_label_set_text(GTK_LABEL(vm_output_label), out ? out : "VM creation returned no output."); g_free(out); return;
    }
    if (g_strcmp0(action, "start") == 0 || g_strcmp0(action, "stop") == 0) {
        char *argv[] = {"fox-vmctl", (char *)action, (char *)name, NULL};
        command_async(argv);
        gtk_label_set_text(GTK_LABEL(vm_output_label), g_strcmp0(action,"start")==0 ? "Starting QEMU. The guest window should appear shortly." : "Sending a stop request to the selected VM."); return;
    }
    if (g_strcmp0(action, "remove") == 0 || g_strcmp0(action, "logs") == 0 || g_strcmp0(action, "status") == 0) {
        char *argv[] = {"fox-vmctl", (char *)action, (char *)name, NULL};
        char *out = NULL; command_capture(argv, &out);
        gtk_label_set_text(GTK_LABEL(vm_output_label), out ? out : "No output."); g_free(out); return;
    }
}

static GtkWidget *vm_action_button(const char *text, const char *action, const char *css) {
    GtkWidget *b = button(text, css, G_CALLBACK(vm_action));
    g_object_set_data_full(G_OBJECT(b), "om-vm-action", g_strdup(action), g_free);
    return b;
}

static void build_vms(void) {
    GtkWidget *w = new_window("olfoxOS Virtual Machines", 920, 680); main_window = w;
    GtkWidget *body; GtkWidget *root = new_page("Virtual machines", "Create and run per-account QEMU virtual machines", &body);
    GtkWidget *form = gtk_grid_new();
    gtk_grid_set_row_spacing(GTK_GRID(form), 9); gtk_grid_set_column_spacing(GTK_GRID(form), 12);
    vm_name_entry = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(vm_name_entry), "e.g. test-linux");
    vm_cpu_spin = gtk_spin_button_new_with_range(1,16,1); gtk_spin_button_set_value(GTK_SPIN_BUTTON(vm_cpu_spin),2);
    vm_memory_spin = gtk_spin_button_new_with_range(512,8192,256); gtk_spin_button_set_value(GTK_SPIN_BUTTON(vm_memory_spin),2048);
    vm_disk_spin = gtk_spin_button_new_with_range(8,256,4); gtk_spin_button_set_value(GTK_SPIN_BUTTON(vm_disk_spin),32);
    vm_iso_entry = gtk_entry_new(); gtk_entry_set_placeholder_text(GTK_ENTRY(vm_iso_entry), "Optional ISO path");
    gtk_grid_attach(GTK_GRID(form),label("VM name",NULL),0,0,1,1); gtk_grid_attach(GTK_GRID(form),vm_name_entry,1,0,1,1);
    gtk_grid_attach(GTK_GRID(form),label("Virtual CPUs",NULL),0,1,1,1); gtk_grid_attach(GTK_GRID(form),vm_cpu_spin,1,1,1,1);
    gtk_grid_attach(GTK_GRID(form),label("Memory (MiB)",NULL),0,2,1,1); gtk_grid_attach(GTK_GRID(form),vm_memory_spin,1,2,1,1);
    gtk_grid_attach(GTK_GRID(form),label("Disk (GiB)",NULL),0,3,1,1); gtk_grid_attach(GTK_GRID(form),vm_disk_spin,1,3,1,1);
    gtk_grid_attach(GTK_GRID(form),label("Installer ISO",NULL),0,4,1,1); gtk_grid_attach(GTK_GRID(form),vm_iso_entry,1,4,1,1);
    gtk_box_append(GTK_BOX(body),form);
    GtkWidget *row1=box(GTK_ORIENTATION_HORIZONTAL,8);
    gtk_box_append(GTK_BOX(row1),vm_action_button("Create VM","create","primary"));
    gtk_box_append(GTK_BOX(row1),vm_action_button("Start","start",NULL));
    gtk_box_append(GTK_BOX(row1),vm_action_button("Stop","stop",NULL));
    gtk_box_append(GTK_BOX(body),row1);
    GtkWidget *row2=box(GTK_ORIENTATION_HORIZONTAL,8);
    gtk_box_append(GTK_BOX(row2),vm_action_button("List","list",NULL));
    gtk_box_append(GTK_BOX(row2),vm_action_button("Status","status",NULL));
    gtk_box_append(GTK_BOX(row2),vm_action_button("Show logs","logs",NULL));
    gtk_box_append(GTK_BOX(row2),vm_action_button("Remove stopped VM","remove","danger"));
    gtk_box_append(GTK_BOX(body),row2);
    vm_output_label=label("VM output appears here. QEMU opens its own guest window; log output is stored in the VM folder.","muted");
    gtk_widget_set_size_request(vm_output_label,-1,120); gtk_box_append(GTK_BOX(body),vm_output_label);
    gtk_box_append(GTK_BOX(body),label("Resource limits: 1-16 vCPUs, 512-8192 MiB RAM and 8-256 GiB disk. Networking uses QEMU user-mode NAT by default. KVM is enabled only when the current account can open /dev/kvm; otherwise QEMU falls back to software emulation.","muted"));
    gtk_box_append(GTK_BOX(body),label("VM data and logs are private to this account. Snapshots, USB passthrough, shared folders and cross-architecture guest support are not included yet.","warning"));
    gtk_window_set_child(GTK_WINDOW(w),root); gtk_window_present(GTK_WINDOW(w));
}

static void cb_steam_mode(GtkButton *button, gpointer unused) {
    (void)button; (void)unused; char *argv[]={"steam","-tenfoot",NULL}; command_async(argv);
}
static void build_tv(void) {
    GtkWidget *w=new_window("olfoxOS TV",1280,720);main_window=w;gtk_window_set_decorated(GTK_WINDOW(w),FALSE);
    GtkWidget *body;GtkWidget *root=new_page("olfoxOS TV","A controller-first full-screen layout. Use the same installed apps and account data.",&body);
    GtkWidget *grid=gtk_grid_new();gtk_grid_set_row_spacing(GTK_GRID(grid),12);gtk_grid_set_column_spacing(GTK_GRID(grid),12);
    const char *names[]={"Games","Media","YouTube","Netflix","Steam Controller Mode","Desktop","Settings","Power"};
    for(int i=0;i<8;i++){
        GtkWidget *b=button(names[i],NULL,NULL);
        if(i==4) g_signal_connect(b,"clicked",G_CALLBACK(cb_steam_mode),NULL);
        if(i==6) g_signal_connect(b,"clicked",G_CALLBACK(cb_open_settings),NULL);
        if(i==5) g_signal_connect(b,"clicked",G_CALLBACK(cb_open_search),NULL);
        if(i==7) g_signal_connect(b,"clicked",G_CALLBACK(cb_quit),NULL);
        gtk_grid_attach(GTK_GRID(grid),b,i%4,i/4,1,1);
    }
    gtk_box_append(GTK_BOX(body),grid);
    gtk_box_append(GTK_BOX(body),label("Streaming providers must use their official web apps or supported clients. Provider availability, DRM and hardware decoding are not guaranteed by olfoxOS.","muted"));
    gtk_window_set_child(GTK_WINDOW(w),root);gtk_window_present(GTK_WINDOW(w));
}

static void activate(GtkApplication *application,gpointer user_data) {
    (void)application;(void)user_data;style_display();
    if(g_strcmp0(current_mode,"shell")==0)build_shell();
    else if(g_strcmp0(current_mode,"spotlight")==0)build_spotlight();
    else if(g_strcmp0(current_mode,"quick-settings")==0)build_quick_settings();
    else if(g_strcmp0(current_mode,"settings")==0)build_settings();
    else if(g_strcmp0(current_mode,"filehub")==0)build_filehub();
    else if(g_strcmp0(current_mode,"task-manager")==0)build_task_manager();
    else if(g_strcmp0(current_mode,"installer")==0)build_installer();
    else if(g_strcmp0(current_mode,"recovery")==0)build_recovery();
    else if(g_strcmp0(current_mode,"welcome")==0)build_welcome();
    else if(g_strcmp0(current_mode,"greeter")==0)build_greeter();
    else if(g_strcmp0(current_mode,"store")==0)build_store();
    else if(g_strcmp0(current_mode,"backup")==0)build_backup();
    else if(g_strcmp0(current_mode,"notes")==0)build_notes();
    else if(g_strcmp0(current_mode,"security")==0)build_security();
    else if(g_strcmp0(current_mode,"quick-menu")==0)build_quick_menu();
    else if(g_strcmp0(current_mode,"tv")==0)build_tv();
    else if(g_strcmp0(current_mode,"vms")==0)build_vms();
    else build_shell();
}

int main(int argc,char **argv) {
    if(argc>1)current_mode=argv[1];
    const char *initial_path=g_getenv("OLFOX_FILEHUB_PATH");
    if(initial_path && *initial_path) g_strlcpy(filehub_path,initial_path,sizeof(filehub_path));
    app=gtk_application_new("io.olfoxos.shell",G_APPLICATION_NON_UNIQUE);
    g_signal_connect(app,"activate",G_CALLBACK(activate),NULL);
    int status=g_application_run(G_APPLICATION(app),1,argv);
    g_object_unref(app);return status;
}
