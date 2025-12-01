# TP-SSH 运行指南

## 1. 启动后端 (Golang)

确保你已经安装了 Go 环境。

```bash
# 进入项目根目录
cd d:\work\workspace\go\tp-ssh

# 下载依赖
go mod tidy

# 启动服务 (注意：不要只运行 main.go，需要运行当前目录下所有文件)
go run .
```

## 2. 启动前端 (Vue + Vite)

确保你已经安装了 Node.js (建议 v16+)。

```bash
# 进入前端目录
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

## 3. 访问

打开浏览器访问前端控制台显示的地址（通常是 `http://localhost:3000`）。

1. 点击左上角的 `+` 号。
2. 输入 SSH 连接信息 (Host, Port, Username, Password)。
3. 点击 Save 保存。
4. 点击左侧列表中的会话即可连接。
