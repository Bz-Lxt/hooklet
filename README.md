# hooklet

进程内 hook 注册器。按名字登记 `func(string) (string, error)`，再按名字调用。不加载外部插件文件。

```go
r := hooklet.New()
_ = r.Register("echo", func(s string) (string, error) { return s, nil })
out, err := r.Run("echo", "hi")
```

演示命令：

```bash
go run ./cmd/hooklet hello
```
