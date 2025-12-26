# etcd_watcher

一个轻量级的 Go 库，用于监听 etcd 中的配置变更并自动热更新。使用 Go 泛型支持任意配置类型。

## 特性

- **泛型支持** - 支持任意配置结构体类型
- **热更新** - 实时监听 etcd 配置变更，自动更新本地配置
- **变更回调** - 支持配置变更时触发自定义回调函数
- **线程安全** - 使用读写锁保证并发安全
- **可扩展日志** - 支持自定义日志实现
- **灵活序列化** - 默认 JSON，支持自定义反序列化（YAML、TOML 等）
- **优雅关闭** - 支持 Context 取消

## 安装

```bash
go get github.com/zhengliu92/etcd_watcher
```

## 快速开始

```go
package main

import (
    "context"
    "fmt"
    "log"

    etcd_watcher "github.com/zhengliu92/etcd_watcher"
)

// 定义配置结构
type AppConfig struct {
    Name     string `json:"Name"`
    Host     string `json:"Host"`
    Port     int    `json:"Port"`
    LogLevel string `json:"LogLevel"`
}

func main() {
    // 创建配置监听器
    watcher, err := etcd_watcher.NewConfigWatcher[AppConfig](
        []string{"localhost:2379"}, // etcd 地址
        "/config/myapp",            // 配置 key
    )
    if err != nil {
        log.Fatalf("Failed to create watcher: %v", err)
    }
    defer watcher.Close()

    // 获取当前配置
    config := watcher.GetConfig()
    fmt.Printf("Current config: %+v\n", config)

    // 设置配置变更回调
    watcher.SetOnChange(func(newConfig AppConfig) {
        fmt.Printf("Config changed: %+v\n", newConfig)
        // 在这里处理配置变更，例如重新初始化服务
    })

    // 启动监听（在后台 goroutine 中）
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    go watcher.Watch(ctx)

    // 你的应用逻辑...
    select {}
}
```

## API 参考

### NewConfigWatcher

```go
func NewConfigWatcher[T any](hosts []string, key string, opts ...Option) (*ConfigWatcher[T], error)
```

创建配置监听器并从 etcd 获取初始配置。

**参数：**
- `hosts` - etcd 服务器地址列表
- `key` - 配置在 etcd 中的 key
- `opts` - 可选配置项

### GetConfig

```go
func (w *ConfigWatcher[T]) GetConfig() T
```

获取当前配置（线程安全）。

### SetOnChange

```go
func (w *ConfigWatcher[T]) SetOnChange(fn func(T))
```

设置配置变更回调函数。

### Watch

```go
func (w *ConfigWatcher[T]) Watch(ctx context.Context)
```

开始监听配置变化。该方法会阻塞，建议在 goroutine 中调用。通过取消 context 可优雅关闭监听。

### Close

```go
func (w *ConfigWatcher[T]) Close() error
```

关闭 etcd 客户端连接。

### Client

```go
func (w *ConfigWatcher[T]) Client() *clientv3.Client
```

获取底层 etcd 客户端（高级用法）。

## 配置选项

### WithLogger

自定义日志实现：

```go
type customLogger struct{}

func (l *customLogger) Infof(format string, args ...interface{}) {
    log.Printf("[INFO] "+format, args...)
}

func (l *customLogger) Errorf(format string, args ...interface{}) {
    log.Printf("[ERROR] "+format, args...)
}

watcher, err := etcd_watcher.NewConfigWatcher[AppConfig](
    hosts,
    key,
    etcd_watcher.WithLogger(&customLogger{}),
)
```

### WithUnmarshal

自定义反序列化函数（例如使用 YAML）：

```go
import "gopkg.in/yaml.v3"

watcher, err := etcd_watcher.NewConfigWatcher[AppConfig](
    hosts,
    key,
    etcd_watcher.WithUnmarshal(yaml.Unmarshal),
)
```

## 在 etcd 中设置配置

```bash
# 设置 JSON 配置
etcdctl put /config/myapp '{"Name":"MyApp","Host":"0.0.0.0","Port":8080,"LogLevel":"info"}'

# 更新配置（会触发热更新）
etcdctl put /config/myapp '{"Name":"MyApp","Host":"0.0.0.0","Port":9090,"LogLevel":"debug"}'
```

## 本地开发

如果在本地项目中引用此库，可以在 `go.mod` 中使用 replace：

```
replace github.com/zhengliu92/etcd_watcher => /path/to/etcd_watcher
```

## 依赖

- [etcd/client/v3](https://pkg.go.dev/go.etcd.io/etcd/client/v3) - etcd Go 客户端

## License

MIT

