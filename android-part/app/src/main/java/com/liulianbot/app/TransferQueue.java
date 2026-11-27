package com.liulianbot.app;

import java.io.InterruptedIOException;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Executor;
import java.util.concurrent.Executors;
import okhttp3.Call;

/** Process-wide queue. Each operation reopens its source and starts at byte zero on retry. */
final class TransferQueue {
  enum State { QUEUED, ACTIVE, CANCELLING, CANCELLED, FAILED, COMPLETE }

  interface Operation {
    void run(Job job) throws Exception;
  }

  static final class Job implements ApiClient.TransferProgress {
    final String name;
    private Operation operation;
    volatile State state = State.QUEUED;
    volatile long transferred, total = -1;
    volatile String error = "";
    private Call call;
    private int attempt;

    Job(String name, Operation operation) {
      this.name = name;
      this.operation = operation;
    }

    @Override
    public synchronized void attach(Call next) {
      call = next;
      if (state != State.ACTIVE) next.cancel();
    }

    synchronized void checkActive() throws InterruptedIOException {
      if (state != State.ACTIVE) throw new InterruptedIOException("已取消");
    }

    @Override
    public void bytes(long done, long length) throws InterruptedIOException {
      checkActive();
      transferred = done;
      total = length;
    }

    synchronized void cancel() {
      if (state == State.QUEUED) state = State.CANCELLED;
      if (state == State.ACTIVE) {
        state = State.CANCELLING;
        if (call != null) call.cancel();
      }
    }
  }

  private final List<Job> jobs = new ArrayList<>();
  private final Executor worker;

  TransferQueue() { this(Executors.newSingleThreadExecutor()); }
  TransferQueue(Executor worker) { this.worker = worker; }

  synchronized Job add(String name, Operation op) {
    Job job = new Job(name, op);
    jobs.add(job);
    submit(job);
    return job;
  }

  synchronized List<Job> items() { return new ArrayList<>(jobs); }

  synchronized void retry(Job job) {
    if (!jobs.contains(job)) return;
    synchronized (job) {
      if (job.state != State.CANCELLED && job.state != State.FAILED) return;
      job.transferred = 0;
      job.total = -1;
      job.error = "";
      job.attempt++;
      job.state = State.QUEUED;
    }
    submit(job);
  }

  synchronized void clear() {
    for (Job job : jobs) job.cancel();
    jobs.clear();
  }

  private void submit(Job job) {
    int attempt = job.attempt;
    worker.execute(() -> {
      Operation operation;
      synchronized (job) {
        if (job.state != State.QUEUED || attempt != job.attempt) return;
        job.state = State.ACTIVE;
        operation = job.operation;
      }
      Exception failure = null;
      try {
        operation.run(job);
      } catch (Exception e) {
        failure = e;
      }
      synchronized (job) {
        job.call = null;
        if (job.state == State.CANCELLING) job.state = State.CANCELLED;
        else if (failure != null) {
          job.error = failure.getLocalizedMessage();
          job.state = State.FAILED;
        } else {
          job.operation = null;
          job.state = State.COMPLETE;
        }
      }
    });
  }
}
