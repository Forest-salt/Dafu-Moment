# 大福食刻 DAFU MOMENT 1.1 · Docker 离线版

适用 Linux amd64 容器。Windows 使用 Docker Desktop 的 Linux 容器模式，先启动 Docker Desktop。建议给 Docker 至少 8 GB 内存，磁盘留出 10 GB。无需安装 Go、Node 或下载模型。

## 启动

完整解压到独立目录。Windows 双击 START.cmd，停止时双击 STOP.cmd。Linux 使用 Docker Compose v2、bash、openssl 和 sha256sum，执行 bash launch.sh，停止用 bash launch.sh stop。首次需导入七个镜像、加载 U²-Net 并初始化演示数据库，可能需要数分钟。

浏览器打开 http://127.0.0.1:8095/ 。启动完成后运行六个服务，种子镜像仅首次运行。Windows 如需其他端口，可用 powershell -NoProfile -ExecutionPolicy Bypass -File launch.ps1 start -Port 18095 。Linux 设置 DAFU_PORT。另一个副本使用相同项目名，不能在同一 Docker 引擎内并行安装。

## 数据与安全

仅供本机演示。DEBUG 已关闭，需手动输入图形验证码。可直接注册本地用户。未配置真实模型时自动使用平台真实数据推荐。数据库、对象存储、签名和加密密钥在首次运行生成，保存在本地 runtime.env。请妥善保管该文件和数据卷，勿将初始化后的整个目录转发。停止服务会保留数据。已有旧版数据库不会自动迁移。本包不包含个人数据卷、真实供应商凭据、安卓签名或原项目环境配置。演示种子包含课程示例账号。任何公网部署前必须更换所有示例账号口令并独立审核访问控制。

两份 tar 由 docker save 导出。services.tar 包含 MySQL、Redis、MinIO、抠图服务和一次性种子镜像。app.tar 包含 Go 后端和前端。启动器核验两份归档、模型、初始化 SQL 和 Compose 文件。安装目录中不要改写这些文件的换行符。测试概要见 TEST-RESULTS.md。

## 1.1.2 数据说明

catalog.csv 提供 184 道菜的点位、档口、估算价格、示意图网页、授权状态与演示评分样本量。所有菜价均为估算，图片不代表档口实拍，授权未核实的图片不能据此用于正式发布。页面中的演示评分来自项目种子，不能代表真实消费反馈。18 个点位的 171 条菜单参考单独展示，不进入真实在售目录、评分或推荐。校内 13 项历史菜品摘自福州大学新闻网 2021 年 11 月 12 日报道 https://news.fzu.edu.cn/info/1031/18406.htm ，未核实当前供应。

首次初始化使用 enrich.cjs 校正演示菜名、配图与评分说明。不对已有数据库自动覆盖，请保留旧版 runtime.env 和数据卷。此包用于新装，勿直接覆盖运行目录。
