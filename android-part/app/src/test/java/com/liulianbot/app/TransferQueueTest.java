package com.liulianbot.app;

import static org.junit.Assert.*;
import java.io.IOException;
import java.util.ArrayDeque;
import java.util.concurrent.atomic.AtomicInteger;
import okhttp3.*;
import org.junit.Test;

public class TransferQueueTest {
  @Test public void failedTransferRetriesFromZeroAndReleasesCompletedOperation() {
    ArrayDeque<Runnable> tasks = new ArrayDeque<>();
    TransferQueue queue = new TransferQueue(tasks::add);
    AtomicInteger attempts = new AtomicInteger();
    TransferQueue.Job job = queue.add("report", item -> {
      assertEquals(0, item.transferred);
      item.bytes(2, 4);
      if (attempts.incrementAndGet() == 1) throw new IOException("connection lost");
      item.bytes(4, 4);
    });
    tasks.remove().run();
    assertEquals(TransferQueue.State.FAILED, job.state);
    assertEquals(2, job.transferred);
    queue.retry(job);
    tasks.remove().run();
    assertEquals(TransferQueue.State.COMPLETE, job.state);
    assertEquals(4, job.transferred);
    queue.retry(job);
    assertTrue(tasks.isEmpty());
  }

  @Test public void cancellationStopsActiveCallAndClearedJobsCannotRunOrRetry() {
    ArrayDeque<Runnable> tasks = new ArrayDeque<>();
    TransferQueue queue = new TransferQueue(tasks::add);
    Call call = new OkHttpClient().newCall(new Request.Builder().url("https://fixture.invalid/").build());
    TransferQueue.Job first = queue.add("first", item -> {
      item.attach(call);
      item.cancel();
      assertTrue(call.isCanceled());
      item.bytes(1, 5);
    });
    TransferQueue.Job second = queue.add("second", item -> fail("cancelled job ran"));
    tasks.remove().run();
    assertEquals(TransferQueue.State.CANCELLED, first.state);
    queue.clear();
    tasks.remove().run();
    queue.retry(second);
    assertTrue(tasks.isEmpty());
    assertTrue(queue.items().isEmpty());
  }
}
