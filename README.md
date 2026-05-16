# 项目说明

该项目采用 Go 语言开发，目录结构如下：

- `cmd/`：程序唯一入口，负责初始化和启动服务。
- `internal/`：私有应用和库代码，外部无法引用。
  - `api/`：控制器层，解析请求参数并调用 service。
  - `model/`：数据库映射结构体（GORM models）。
  - `service/`：核心业务逻辑层。
  - `router/`：Gin 路由注册。
- `pkg/`：公共包，如数据库连接配置、日志工具、Redis 工具等。
- `config/`：配置文件（yaml/json）。
- `go.mod`：依赖管理。
- `README.md`：项目说明文档。
