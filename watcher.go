package etcd_watcher

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// Logger 日志接口，允许用户自定义日志实现
type Logger interface {
	Infof(format string, args ...interface{})
	Errorf(format string, args ...interface{})
}

// defaultLogger 默认日志实现（输出到标准输出）
type defaultLogger struct{}

func (l *defaultLogger) Infof(format string, args ...interface{}) {
	fmt.Printf("[INFO] "+format+"\n", args...)
}

func (l *defaultLogger) Errorf(format string, args ...interface{}) {
	fmt.Printf("[ERROR] "+format+"\n", args...)
}

// options 内部配置选项（非泛型）
type options struct {
	logger    Logger
	unmarshal func([]byte, any) error
}

// Option 配置选项函数
type Option func(*options)

// WithLogger 设置自定义日志
func WithLogger(logger Logger) Option {
	return func(o *options) {
		o.logger = logger
	}
}

// WithUnmarshal 设置自定义反序列化函数
func WithUnmarshal(unmarshal func([]byte, any) error) Option {
	return func(o *options) {
		o.unmarshal = unmarshal
	}
}

// ConfigWatcher 封装 etcd 配置监听逻辑，使用泛型支持任意配置类型
type ConfigWatcher[T any] struct {
	client        *clientv3.Client
	key           string
	configMu      sync.RWMutex
	currentConfig T
	onChange      func(T)
	logger        Logger
	unmarshal     func([]byte, any) error
}

// NewConfigWatcher 创建配置监听器并获取初始配置
func NewConfigWatcher[T any](hosts []string, key string, opts ...Option) (*ConfigWatcher[T], error) {
	// 构建选项
	o := &options{
		logger:    &defaultLogger{},
		unmarshal: json.Unmarshal,
	}
	for _, opt := range opts {
		// 传递指针，从内部修改选项
		opt(o)
	}

	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   hosts,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to etcd: %w", err)
	}

	w := &ConfigWatcher[T]{
		client:    cli,
		key:       key,
		logger:    o.logger,
		unmarshal: o.unmarshal,
	}

	// 获取初始配置
	resp, err := cli.Get(context.Background(), key)
	if err != nil {
		cli.Close()
		return nil, fmt.Errorf("failed to get config from etcd: %w", err)
	}

	if len(resp.Kvs) == 0 {
		cli.Close()
		return nil, fmt.Errorf("config key %s not found in etcd", key)
	}

	var c T
	if err := w.unmarshal(resp.Kvs[0].Value, &c); err != nil {
		cli.Close()
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	w.currentConfig = c
	return w, nil
}

// GetConfig 获取当前配置
func (w *ConfigWatcher[T]) GetConfig() T {
	w.configMu.RLock()
	defer w.configMu.RUnlock()
	return w.currentConfig
}

// SetOnChange 设置配置变更回调
func (w *ConfigWatcher[T]) SetOnChange(fn func(T)) {
	w.onChange = fn
}

// Watch 开始监听配置变化（阻塞，建议在 goroutine 中调用）
func (w *ConfigWatcher[T]) Watch(ctx context.Context) {
	watchChan := w.client.Watch(ctx, w.key)

	for {
		select {
		case <-ctx.Done():
			w.logger.Infof("Watch stopped: context cancelled")
			return
		case watchResp, ok := <-watchChan:
			if !ok {
				w.logger.Errorf("Watch channel closed")
				return
			}

			for _, event := range watchResp.Events {
				switch event.Type {
				case clientv3.EventTypePut:
					var newConfig T
					if err := w.unmarshal(event.Kv.Value, &newConfig); err != nil {
						w.logger.Errorf("Failed to unmarshal config: %v", err)
						continue
					}

					w.configMu.Lock()
					w.currentConfig = newConfig
					w.configMu.Unlock()

					w.logger.Infof("Config updated from etcd, key: %s", w.key)

					if w.onChange != nil {
						w.onChange(newConfig)
					}

				case clientv3.EventTypeDelete:
					w.logger.Errorf("Config key %s was deleted", w.key)
				}
			}
		}
	}
}

// Close 关闭 etcd 客户端
func (w *ConfigWatcher[T]) Close() error {
	return w.client.Close()
}

// Client 获取底层 etcd 客户端（高级用法）
func (w *ConfigWatcher[T]) Client() *clientv3.Client {
	return w.client
}
