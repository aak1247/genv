# genv

[![Go Reference](https://pkg.go.dev/badge/github.com/aak1247/genv.svg)](https://pkg.go.dev/github.com/aak1247/genv)
[![Go Report Card](https://goreportcard.com/badge/github.com/aak1247/genv)](https://goreportcard.com/report/github.com/aak1247/genv)
[![Go Version](https://img.shields.io/github/go-mod/go-version/aak1247/genv)](go.mod)

[English](README.md) | 简体中文

`genv` 是一个通过结构体标签把环境变量解析到 Go 配置结构体的轻量库。

它从生产项目 `lovetalk.ai` 的环境变量方案中抽离而来，保留原有标签习惯，并补齐了可复用场景下的边界处理。

## 安装

```bash
go get github.com/aak1247/genv@latest
```

## 快速开始

```go
package main

import (
	"fmt"
	"time"

	"github.com/aak1247/genv"
)

type Config struct {
	Server struct {
		Host string `default:"0.0.0.0"`
		Port int    `default:"8080"`
	}
	OpenAI struct {
		Keys       []string      `env:"OPENAI_KEYS" slice_sep:"," require:"true"`
		Timeout    time.Duration `env:"OPENAI_TIMEOUT" default:"10s"`
		UseProxy   bool          `env:"OPENAI_USE_PROXY" default:"false"`
		ProxyURL   string        `env:"OPENAI_PROXY"`
		RetryTimes int           `env:"OPENAI_RETRY_TIMES" default:"3"`
	}
}

func main() {
	var cfg Config
	if err := genv.Fill(&cfg); err != nil {
		panic(err)
	}

	fmt.Println(cfg.Server.Host, cfg.Server.Port)
}
```

## 泛型单例配置

你可以按配置类型注册并获取单例：

```go
type Config struct {
	Server struct {
		Host string `default:"127.0.0.1"`
	}
}

// 可选：预注册并提前初始化（同一类型首次注册的选项生效）
if err := genv.Register[Config](genv.WithIgnorePrefix(true)); err != nil {
	panic(err)
}

cfg, err := genv.Get[Config]()
if err != nil {
	panic(err)
}

// 或者启动阶段直接强制注册（失败即 panic）：
genv.MustRegister[Config](genv.WithIgnorePrefix(true))
_ = cfg
```

## 标签说明

- `env`: 显式指定环境变量名；`env:"-"` 表示跳过该字段
- `default`: 环境变量未设置时的默认值
- `require`: 是否必填（`true/false`）
- `sep`: 生成嵌套字段变量名时，自定义连接符
- `slice_sep`: 切片分隔符，默认 `;`

## 变量名生成规则

当字段没有 `env` 标签时，`genv` 自动生成变量名：

- 根前缀：根结构体名转大写（可通过 `WithIgnorePrefix(true)` 或 `IgnorePrefix()` 关闭）
- 嵌套字段：`父级 + "_" + 字段名大写`（或 `sep` 指定的连接符）

示例：

- 根结构体类型：`Config`
- 字段：`Database.Host`
- 生成变量名：`CONFIG_DATABASE_HOST`

## API

- `genv.Fill(&cfg)`: 使用全局解析器
- `genv.MustFill(&cfg)`: 出错时直接 panic
- `genv.Parse(&cfg, genv.WithIgnorePrefix(true))`: 使用一次性解析选项
- `genv.IgnorePrefix()`: 修改全局解析器，忽略根结构体前缀
- `genv.Register[T](opts...)`: 预注册并初始化 `T` 的单例
- `genv.MustRegister[T](opts...)`: 注册失败时直接 panic（用于启动期 fail-fast）
- `genv.Get[T]()`:
  懒加载/获取 `T` 的单例配置

## 支持类型

- 标量：`string`、`bool`、所有 `int*`、所有 `uint*`、`float32`、`float64`
- `time.Duration`
- 上述类型对应切片
- 实现了 `encoding.TextUnmarshaler` 的自定义类型
