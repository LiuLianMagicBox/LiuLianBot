package com.liulianbot.app;

import android.content.ContentResolver;
import android.content.Context;
import android.database.Cursor;
import android.net.Uri;
import android.provider.OpenableColumns;
import java.io.*;
import org.json.JSONObject;

/** A picker request retains only application/session data across Activity recreation. */
final class DocumentTransfer {
  final ApiClient client;
  final String name, method, path, account;
  final JSONObject body;
  final byte[] local;
  final boolean upload;

  DocumentTransfer(AppSession session, String name, String method, String path,
      JSONObject body, byte[] local, boolean upload) {
    this.client = session.api;
    this.account = session.user.optString("id");
    this.name = name;
    this.method = method;
    this.path = path;
    this.body = body;
    this.local = local;
    this.upload = upload;
  }

  boolean matches(AppSession session) {
    return client == session.api && account.equals(session.user.optString("id"));
  }

  private static long size(ContentResolver resolver, Uri uri) {
    try (Cursor cursor = resolver.query(uri, new String[]{OpenableColumns.SIZE}, null, null, null)) {
      if (cursor != null && cursor.moveToFirst() && !cursor.isNull(0)) return cursor.getLong(0);
    } catch (RuntimeException ignored) {}
    return -1;
  }

  void transfer(Context context, Uri uri, TransferQueue.Job job) throws Exception {
    ContentResolver resolver = context.getContentResolver();
    if (upload) {
      long length = size(resolver, uri);
      job.bytes(0, length);
      client.upload(path, () -> resolver.openInputStream(uri), length, job);
      return;
    }
    File staging = File.createTempFile("transfer-", ".part", context.getCacheDir());
    try {
      try (OutputStream temp = new FileOutputStream(staging)) {
        if (local == null) client.download(method, path, body, temp, job);
        else {
          temp.write(local);
          job.bytes(local.length, local.length);
        }
      }
      job.checkActive();
      boolean opened = false;
      try (InputStream input = new FileInputStream(staging);
           OutputStream output = resolver.openOutputStream(uri, "wt")) {
        if (output == null) throw new IOException("無法寫入檔案");
        opened = true;
        byte[] buffer = new byte[65536];
        int n;
        while ((n = input.read(buffer)) != -1) {
          job.checkActive();
          output.write(buffer, 0, n);
        }
      } catch (IOException failure) {
        if (opened) {
          // The picker destination can be reused when the user retries.
          try (OutputStream reset = resolver.openOutputStream(uri, "wt")) {
            if (reset != null) reset.flush();
          } catch (IOException cleanup) { failure.addSuppressed(cleanup); }
        }
        throw failure;
      }
    } finally {
      staging.delete();
    }
  }
}
