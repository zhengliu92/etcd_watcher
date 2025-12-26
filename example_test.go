package etcd_watcher_test

import (
	"context"
	"fmt"
	"time"

	etcd_watcher "github.com/zhengliu92/etcd_watcher"
)

// MyConfig 示例配置结构
type MyConfig struct {
	Name     string `json:"Name"`
	Host     string `json:"Host"`
	Port     int    `json:"Port"`
	LogLevel string `json:"LogLevel"`
}

func Example() {
	// 创建配置监听器
	watcher, err := etcd_watcher.NewConfigWatcher[MyConfig](
		[]string{"localhost:2379"},
		"/config/myapp",
	)
	if err != nil {
		fmt.Printf("Failed to create watcher: %v\n", err)
		return
	}
	defer watcher.Close()

	// 获取当前配置
	config := watcher.GetConfig()
	fmt.Printf("Current config: %+v\n", config)

	// 设置配置变更回调
	watcher.SetOnChange(func(newConfig MyConfig) {
		fmt.Printf("Config changed: %+v\n", newConfig)
		// 在这里处理配置变更，例如重新初始化服务
	})

	// 启动监听（在后台 goroutine 中）
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go watcher.Watch(ctx)

	// 你的应用逻辑...
	time.Sleep(time.Second)
}

// customLogger 自定义日志实现
type customLogger struct{}

func (l *customLogger) Infof(format string, args ...interface{}) {
	fmt.Printf("[CUSTOM-INFO] "+format+"\n", args...)
}

func (l *customLogger) Errorf(format string, args ...interface{}) {
	fmt.Printf("[CUSTOM-ERROR] "+format+"\n", args...)
}

// Example_withCustomLogger 使用自定义选项的示例
func Example_withCustomLogger() {
	// 使用自定义日志创建监听器
	watcher, err := etcd_watcher.NewConfigWatcher[MyConfig](
		[]string{"localhost:2379"},
		"/config/myapp",
		etcd_watcher.WithLogger(&customLogger{}),
	)
	if err != nil {
		fmt.Printf("Failed to create watcher: %v\n", err)
		return
	}
	defer watcher.Close()
}
