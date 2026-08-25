Go 实现的阿克曼转向几何分析服务，默认启动 HTTP 在 :8080 提供内外轮转角与转弯半径计算接口并托管交互式前端页面，也可通过命令行参数直接计算单组转向数据。

## 构建与启动

```bash
go build -o ackermann-st .
./ackermann-st                          # 启动 HTTP 服务 :8080
./ackermann-st --L 2.7 --W 1.5 --deltaI 30  # 命令行计算
```

## 评测镜像

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh ackermann-st
```
