# Go 语言学习教程

这是一个 Go 语言基础学习教程仓库，包含了 Go 语言核心概念的各种示例代码。

## 项目简介

本项目旨在通过详细的代码示例，帮助初学者掌握 Go 语言的基础知识和核心概念。涵盖了变量、常量、数据类型、控制流、函数、方法、接口、并发等 Go 语言的重要内容。

## 包含的主题

### 基础入门
- `hello.go` - Go 程序入门示例
- `var_go.go` - 变量定义与使用
- `const.go` - 常量定义

### 数据结构
- `array.go` - 数组
- `slice.go` / `slice2.go` / `sliceAppend.go` - 切片
- `map.go` / `map2.go` - 映射
- `stuct.go` - 结构体

### 核心特性
- `pointer.go` - 指针
- `function.go` - 函数
- `defer.go` - defer 延迟执行
- `interface.go` / `interface2.go` - 接口
- `goroutine.go` - 并发 (Goroutine)

### 测试
- `test.go` - 单元测试示例

## 环境要求

- Go 1.18 或更高版本

## 运行示例

```bash
# 运行 hello.go
go run hello.go

# 运行测试
go test ./...

# 编译项目
go build
```

## 学习建议

建议按照以下顺序学习：
1. 先看 `hello.go` 了解 Go 程序基本结构
2. 学习变量和常量 (`var_go.go`, `const.go`)
3. 掌握数据结构 (`array.go`, `slice.go`, `map.go`)
4. 理解函数和方法 (`function.go`)
5. 学习 defer 机制 (`defer.go`)
6. 了解接口 (`interface.go`, `interface2.go`)
7. 最后学习并发 (`goroutine.go`)

## 贡献

欢迎提交 Issue 和 Pull Request 来完善这个学习教程。

## 许可证

本项目仅供学习交流使用。