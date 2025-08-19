# Latencies reproducer

There is a weird interaction between `otelign`, `gin`, the handler of the cloudevents SDK and a client timeout. If I have the handler from CE SDK, the `otelgin` middleware
and the client disconnects when there is a timeout in one the middlewares the latencies skyrocket. To simulate this we use a `--max-time 1` on `curl` to make it fail before
completion, while adding a `time.Sleep(2 * time.Second)` on the Logger middleware that prints the latencies.

Test it with the following command and watch how the latencies go crazy:

```
go run standard/main.go
```

In another terminal run:

```
watch -n 1.5 bash curl.sh
```

Expected output on the server (high latencies in very few calls):

```
2025/08/19 11:26:06 INFO Served request latency=2.000691338s
2025/08/19 11:26:19 INFO Served request latency=12.059501069s
2025/08/19 11:26:22 INFO Served request latency=12.066858637s
```

The expected output is:


```
2025/08/19 11:30:29 INFO Served request latency=2.000225479s
2025/08/19 11:30:31 INFO Served request latency=2.000240132s
2025/08/19 11:30:34 INFO Served request latency=2.000218751s
2025/08/19 11:30:36 INFO Served request latency=2.000326222s
2025/08/19 11:30:39 INFO Served request latency=2.000349976s
2025/08/19 11:30:41 INFO Served request latency=2.000530727s
2025/08/19 11:30:44 INFO Served request latency=2.000339967s
2025/08/19 11:30:46 INFO Served request latency=2.0004277s
2025/08/19 11:30:49 INFO Served request latency=2.000457348s
```

In this project there are other folders that try variations of this problem. Some reproduce while some not. You can cancel the server and start and a new one
while `watch` is still running. Some folders contain its own `curl.sh` script to run.

* `no-otelgin`: does not reproduce the problem, here the otelgin middleware is disabled.
* `timeout-on-func`: does not reproduce the problem, the `time.Sleep` call is on the receiver function instead of the Logger middleware.
* `small-timeout`: does reproduce the problem if the client disconnects (see its own `curl.sh` where `--max-time` is `0.1`), does not reproduce the problem if used with the
outer `curl.sh` (`--max-time 1`). This has the sleep changed to `300 ms`.
* `no-gin`: does not reproduce the problem, Gin is removed and standard HTTP handlers and middlewares are used.
