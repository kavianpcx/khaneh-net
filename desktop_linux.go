//go:build linux && native && cgo

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <stdlib.h>
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

static gboolean khaneh_decide_policy(WebKitWebView *view, WebKitPolicyDecision *decision, WebKitPolicyDecisionType type, gpointer data) {
  (void)view;
  switch (type) {
    case WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION:
      webkit_policy_decision_ignore(decision);
      return TRUE;
    case WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION: {
      WebKitNavigationPolicyDecision *nav = WEBKIT_NAVIGATION_POLICY_DECISION(decision);
      WebKitNavigationAction *action = webkit_navigation_policy_decision_get_navigation_action(nav);
      WebKitURIRequest *request = webkit_navigation_action_get_request(action);
      const gchar *uri = webkit_uri_request_get_uri(request);
      if (!uri || !g_str_has_prefix(uri, (const gchar *)data)) {
        webkit_policy_decision_ignore(decision);
        return TRUE;
      }
    }
    default:
      return FALSE;
  }
}

static gboolean khaneh_permission(WebKitWebView *view, WebKitPermissionRequest *request, gpointer data) {
  (void)view;
  (void)data;
  webkit_permission_request_deny(request);
  return TRUE;
}

static gboolean khaneh_context_menu(WebKitWebView *view, WebKitContextMenu *menu, GdkEvent *event, WebKitHitTestResult *site, gpointer data) {
  (void)view; (void)menu; (void)event; (void)site; (void)data;
  return TRUE;
}

static int khaneh_desktop(const char *url) {
  if (!gtk_init_check(NULL, NULL)) return 0;
  GtkWidget *window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
  gtk_window_set_title(GTK_WINDOW(window), "Khaneh Net");
  gtk_window_set_default_size(GTK_WINDOW(window), 1160, 780);
  gtk_window_set_position(GTK_WINDOW(window), GTK_WIN_POS_CENTER);
  g_signal_connect(window, "destroy", G_CALLBACK(gtk_main_quit), NULL);

  WebKitWebContext *context = webkit_web_context_new_ephemeral();
  GtkWidget *widget = webkit_web_view_new_with_context(context);
  g_object_unref(context);
  WebKitWebView *webview = WEBKIT_WEB_VIEW(widget);
  WebKitSettings *settings = webkit_web_view_get_settings(webview);
  webkit_settings_set_enable_developer_extras(settings, FALSE);
  webkit_settings_set_javascript_can_open_windows_automatically(settings, FALSE);

  g_signal_connect(webview, "decide-policy", G_CALLBACK(khaneh_decide_policy), (gpointer)url);
  g_signal_connect(webview, "permission-request", G_CALLBACK(khaneh_permission), NULL);
  g_signal_connect(webview, "context-menu", G_CALLBACK(khaneh_context_menu), NULL);
  gtk_container_add(GTK_CONTAINER(window), widget);
  webkit_web_view_load_uri(webview, url);
  gtk_widget_show_all(window);
  gtk_main();
  return 1;
}
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

func runDesktop(address string) error {
	if !sameDesktopOrigin(address, address) {
		return errors.New("Khaneh Net: invalid desktop service origin")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	url := C.CString(address + "/")
	defer C.free(unsafe.Pointer(url))
	if C.khaneh_desktop(url) == 0 {
		return errors.New("Khaneh Net: could not open the desktop window. Start from a graphical session or use explicit --no-browser CLI mode.")
	}
	return nil
}
