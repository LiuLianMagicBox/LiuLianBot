package com.liulianbot.app;

import android.app.Application;
import android.os.Handler;
import android.os.Looper;
import org.json.JSONObject;

public final class AppSession extends Application {
  volatile ApiClient api;
  final TransferQueue transfers = new TransferQueue();
  DocumentTransfer picker;

  void setUser(JSONObject next) {
    if (!user.optString("id").equals(next.optString("id"))) discardTransfers();
    user = next;
  }

  void discardTransfers() {
    transfers.clear();
    picker = null;
  }
  JSONObject user = new JSONObject();
  JSONObject pages = new JSONObject();
  private final Handler mainHandler = new Handler(Looper.getMainLooper());

  @Override
  public void onCreate() {
    super.onCreate();
    java.io.File[] partials = getCacheDir().listFiles((dir, name) -> name.startsWith("transfer-") && name.endsWith(".part"));
    if (partials != null) for (java.io.File part : partials) part.delete();
    String previous = getSharedPreferences("MainActivity", MODE_PRIVATE).getString("server", null);
    String server = getSharedPreferences("settings", MODE_PRIVATE).getString("server", previous);
    if (server == null) return;
    try {
      api = new ApiClient(server);
    } catch (IllegalArgumentException invalidAddress) {
      return;
    }
    attach(api);
    try {
      api.restoreCookies(ProfileStore.load(this, server, "session").optJSONArray("cookies"));
    } catch (Exception ignored) {
      ProfileStore.clear(this, server, "session");
    }
  }

  void attach(ApiClient client) {
    client.onSessionCleared =
        () -> {
          if (api != client) return;
          transfers.clear();
          ProfileStore.clear(this, client.server, "session");
          // 401 can arrive from OkHttp's worker thread. Keep the UI session state
          // in sync on the main thread, and ignore callbacks from a replaced client.
          mainHandler.post(
              () -> {
                if (api == client) {
                  discardTransfers();
                  user = new JSONObject();
                  pages = new JSONObject();
                }
              });
        };
  }

  String profileKind(String kind) {
    return ProfileStore.accountKind(user.isNull("id") ? "" : user.optString("id"), kind);
  }

  void remember(boolean enabled) throws Exception {
    if (enabled)
      ProfileStore.save(
          this, api.server, "session", ApiClient.object("cookies", api.persistentCookies()));
    else ProfileStore.clear(this, api.server, "session");
  }
}
