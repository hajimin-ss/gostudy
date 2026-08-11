本地 Webook 启动在 `8080` 时：

```bash
wrk -t4 -c100 -d30s --latency \
  -s ./你的脚本.lua \
  http://127.0.0.1:8080
```

例如：

```bash
wrk -t4 -c100 -d30s --latency \
  -s ./signup.lua \
  http://127.0.0.1:8080/users/signup
```

参数含义：

- `-t4`：4 个线程
- `-c100`：100 个并发连接
- `-d30s`：持续 30 秒
- `--latency`：显示延迟统计
- `-s`：指定 Lua 脚本
- QPS = 请求总数 ÷ 实际耗时（秒）
# 压测结果：
 ~/Documents/gostudy/scripts/wrk   loading                                                                                                                                            11:36
❯ wrk -t4 -c100 -d30s --latency \
>   -s ./signup.lua \
>   http://127.0.0.1:8080/users/signup
Running 30s test @ http://127.0.0.1:8080/users/signup
4 threads and 100 connections
Thread Stats   Avg      Stdev     Max   +/- Stdev
Latency     1.52s   311.77ms   2.00s    58.12%
Req/Sec    16.44     21.96   148.00     87.50%
Latency Distribution
50%    1.56s
75%    1.78s
90%    1.92s
99%    1.99s
993 requests in 30.10s, 125.09KB read
Socket errors: connect 0, read 0, write 0, timeout 716
Requests/sec:     32.99
Transfer/sec:      4.16KB
❯ wrk -t4 -c100 -d30s --latency \
-s ./signup.lua \
http://127.0.0.1:8080/users/signup
Running 30s test @ http://127.0.0.1:8080/users/signup
4 threads and 100 connections
Thread Stats   Avg      Stdev     Max   +/- Stdev
Latency     1.38s   394.88ms   2.00s    65.24%
Req/Sec    17.07     21.39   212.00     89.59%
Latency Distribution
50%    1.45s
75%    1.73s
90%    1.84s
99%    1.98s
1378 requests in 30.08s, 173.60KB read
Socket errors: connect 0, read 0, write 0, timeout 584
Requests/sec:     45.80
Transfer/sec:      5.77KB
