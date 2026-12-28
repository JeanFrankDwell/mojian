# 墨间 · Mojian

面向 Windows 的本地诗词创作工具。支持近体格律与九种词牌逐字校验、横竖排编辑、意象与典故检索、名篇赏读、书斋存稿和带印章的 PNG 诗笺导出。

## 使用

直接打开 `index.html` 即可离线写诗。要使用 AI 先生，请先构建并启动 `Mojian.exe`，浏览器会打开 [本机工坊](http://127.0.0.1:18736/)。关闭启动器窗口即可停止服务。

诗稿保存在浏览器本地。离线网页和本机工坊分别存储，请从原入口导出备份后在新入口导入。AI 功能为可选项，发送前可预览内容。请勿提交密钥、诗稿或备份。

详见[使用说明](docs/使用说明.md)。

## 开发

Windows x64，Go 1.24 或更高版本。仅使用 Go 标准库。在仓库根目录运行以下 PowerShell 命令。

```powershell
.\scripts\build.ps1
.\Mojian.exe
```

也可以单独运行测试和构建。安装了 Node.js 时可另跑格律规则测试。

```powershell
go test ./...
node scripts/test_prosody.mjs
go build -trimpath -ldflags="-s -w" -o Mojian.exe .
```

## 目录

| 路径 | 用途 |
| --- | --- |
| `index.html` | 可直接打开的单文件页面，构建时嵌入启动器 |
| `main.go` | 本机监听和浏览器启动 |
| `server.go` | 页面服务、模型列表和对话接口 |
| `server_test.go` | 使用模拟响应的离线测试 |
| `scripts/` | 构建与格律规则测试脚本 |
| `docs/` | 使用说明 |
| `third_party/` | Go 许可声明，读音数据声明保留在网页末尾 |

修改页面后需重新构建启动器。可执行文件及本机历史备份不纳入版本控制。
