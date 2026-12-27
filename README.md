# go-cronlite

定时任务不想上重量级调度框架，自己写个 `time.Sleep` 循环又不靠谱。

轻量定时任务调度器，零依赖（标准库 `time`）。

## 用法

```bash
go run . -run '*/5 * * * *'              # 算这个 spec 的下次触发时间
go run . -dry -conf jobs.txt -minutes 60 # 模拟未来 60 分钟会触发哪些任务
```

`jobs.txt` 每行一个任务：`名字 分 时 日 月 周 命令`。

spec 五段支持 `*`、`*/n`、`a-b`、`a,b` 四种写法，日和星期是「或」的关系（命中其一就触发），跟主流 cron 一致。

`-dry` 模式只模拟、不真执行命令——你拿它来验证调度逻辑对不对，真要执行命令的话把 `main.go` 里 `Tick` 的回调换成 `exec.Command` 即可。这里故意没接 `os/exec`，避免被拿去乱跑命令。
