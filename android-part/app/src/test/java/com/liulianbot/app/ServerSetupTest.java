package com.liulianbot.app;

import static org.junit.Assert.*;

import android.content.Context;
import android.widget.EditText;
import org.junit.Test;
import org.junit.runner.RunWith;
import org.robolectric.Robolectric;
import org.robolectric.RobolectricTestRunner;
import org.robolectric.RuntimeEnvironment;
import org.robolectric.android.controller.ActivityController;
import org.robolectric.annotation.Config;

@RunWith(RobolectricTestRunner.class)
@Config(application = AppSession.class, sdk = 28)
public class ServerSetupTest {
  @Test
  public void firstLaunchAsksForServerWithoutMakingRequests() {
    AppSession session = (AppSession) RuntimeEnvironment.getApplication();
    assertNull(session.api);
    ActivityController<MainActivity> screen = Robolectric.buildActivity(MainActivity.class).setup();
    try {
      MainActivity activity = screen.get();
      boolean found = false;
      for (int i = 0; i < activity.area.getChildCount(); i++) {
        if (activity.area.getChildAt(i) instanceof EditText) {
          EditText address = (EditText) activity.area.getChildAt(i);
          assertEquals("HTTPS 根網址", address.getContentDescription());
          assertEquals("", address.getText().toString());
          found = true;
        }
      }
      assertTrue(found);
      assertFalse(activity.busy);
    } finally {
      screen.pause().stop().destroy();
    }
  }

  @Test
  public void existingServerPreferenceStillTakesPrecedenceOverLegacyAddress() {
    AppSession session = (AppSession) RuntimeEnvironment.getApplication();
    session.getSharedPreferences("MainActivity", Context.MODE_PRIVATE)
        .edit().putString("server", "https://legacy.example").commit();
    session.onCreate();
    assertEquals("https://legacy.example", session.api.server);
    session.getSharedPreferences("settings", Context.MODE_PRIVATE)
        .edit().putString("server", "https://portal.example").commit();
    session.onCreate();
    assertEquals("https://portal.example", session.api.server);
  }
}
