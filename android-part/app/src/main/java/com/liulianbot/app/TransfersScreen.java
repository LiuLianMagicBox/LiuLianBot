package com.liulianbot.app;

import android.os.Handler;
import android.os.Looper;
import android.view.View;
import android.widget.Button;
import android.widget.TextView;
import java.util.ArrayList;
import java.util.List;

final class TransfersScreen {
  private final MainActivity activity;
  private final Handler handler = new Handler(Looper.getMainLooper());
  private final List<Runnable> updates = new ArrayList<>();

  TransfersScreen(MainActivity activity) { this.activity = activity; }

  void show() {
    activity.screen("檔案傳輸", "上傳與下載進度");
    TransferQueue queue = activity.session.transfers;
    List<TransferQueue.Job> items = queue.items();
    if (items.isEmpty()) activity.text("目前沒有傳輸。", 16);
    for (TransferQueue.Job job : items) {
      activity.card(job.name);
      TextView progress = activity.text("", 14);
      Button cancel = activity.button("取消傳輸", job::cancel);
      Button retry = activity.button("重新傳輸整個檔案", () -> queue.retry(job));
      updates.add(() -> {
        TransferQueue.State state = job.state;
        String label;
        switch (state) {
          case QUEUED: label = "等候中"; break;
          case ACTIVE: label = "傳輸中"; break;
          case CANCELLING: label = "正在取消"; break;
          case CANCELLED: label = "已取消"; break;
          case FAILED: label = "失敗：" + job.error; break;
          default: label = "完成";
        }
        progress.setText(job.total >= 0
            ? activity.getString(R.string.transfer_bytes_total, label, job.transferred, job.total)
            : activity.getString(R.string.transfer_bytes, label, job.transferred));
        cancel.setVisibility(state == TransferQueue.State.ACTIVE || state == TransferQueue.State.QUEUED ? View.VISIBLE : View.GONE);
        retry.setVisibility(state == TransferQueue.State.CANCELLED || state == TransferQueue.State.FAILED ? View.VISIBLE : View.GONE);
      });
    }
    Runnable refresh = new Runnable() {
      @Override public void run() {
        if (!items.equals(queue.items())) {
          new TransfersScreen(activity).show();
          return;
        }
        for (Runnable update : updates) update.run();
        handler.postDelayed(this, 350);
      }
    };
    activity.cleanup = () -> handler.removeCallbacks(refresh);
    refresh.run();
  }
}
